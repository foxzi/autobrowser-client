package browser

import (
	"encoding/base64"
	"errors"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"

	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/scenario"
)

const (
	defaultCaptureLimit    = 100
	defaultCaptureMaxBytes = 1 << 20
)

// capture records the bodies of the responses matching a URL pattern and
// resource types: the last limit ones, each at most maxBytes.
type capture struct {
	re       *regexp.Regexp
	types    map[string]bool
	limit    int
	maxBytes int
	pending  map[proto.NetworkRequestID]*captured
	inflight int
	items    []*captured
}

type captured struct {
	url, method, typ, mimeType string
	status                     int
	body                       []byte
	truncated                  bool
}

// captureStart starts a new capture of the tab; an earlier one is dropped.
func (t *tab) captureStart(step *scenario.Step) {
	c := &capture{types: map[string]bool{}, limit: defaultCaptureLimit, maxBytes: defaultCaptureMaxBytes,
		pending: map[proto.NetworkRequestID]*captured{}}
	if step.Pattern != "" {
		c.re = regexp.MustCompile(step.Pattern) // validated with the step
	}
	for _, k := range step.Types {
		c.types[strings.ToLower(k)] = true
	}
	if step.Limit != nil && *step.Limit > 0 {
		c.limit = *step.Limit
	}
	if step.MaxBytes != nil && *step.MaxBytes > 0 {
		c.maxBytes = *step.MaxBytes
	}
	t.net.mu.Lock()
	t.net.capture = c
	t.net.mu.Unlock()
}

// captureStop ends the capture of the tab and drops its bodies.
func (t *tab) captureStop() {
	t.net.mu.Lock()
	t.net.capture = nil
	t.net.mu.Unlock()
}

// captureResponse notes a response the capture wants; its body is read when
// it has finished loading. Called with t.net.mu held.
func (t *tab) captureResponse(req *proto.NetworkRequestWillBeSent, resp *proto.NetworkResponse) {
	c := t.net.capture
	typ := resourceType(req)
	if c == nil || (len(c.types) > 0 && !c.types[typ]) || (c.re != nil && !c.re.MatchString(req.Request.URL)) {
		return
	}
	c.pending[req.RequestID] = &captured{url: req.Request.URL, method: req.Request.Method, typ: typ,
		mimeType: resp.MIMEType, status: resp.Status}
}

// onFinished reads the body of a captured response.
func (t *tab) onFinished(e *proto.NetworkLoadingFinished) {
	t.net.mu.Lock()
	c := t.net.capture
	var item *captured
	if c != nil {
		item = c.pending[e.RequestID]
		delete(c.pending, e.RequestID)
	}
	if item != nil {
		c.inflight++
	}
	t.net.mu.Unlock()
	if item == nil {
		return
	}
	go func() {
		body, err := proto.NetworkGetResponseBody{RequestID: e.RequestID}.Call(t.page)
		if err == nil {
			item.body = []byte(body.Body)
			if body.Base64Encoded {
				item.body, err = base64.StdEncoding.DecodeString(body.Body)
			}
		}
		if err != nil {
			item.body = nil
		}
		t.net.mu.Lock()
		defer t.net.mu.Unlock()
		c.inflight--
		if len(item.body) > c.maxBytes {
			item.body, item.truncated = item.body[:c.maxBytes], true
		}
		c.items = append(c.items, item)
		if len(c.items) > c.limit {
			c.items = c.items[len(c.items)-c.limit:]
		}
	}()
}

// captureGet returns the captured responses, oldest first, after the bodies
// being read (at most ms); with dir it also writes the bodies to files.
func (t *tab) captureGet(step *scenario.Step, ms int) ([]any, error) {
	if step.Dir != "" {
		if _, err := outputDir(step.Dir); err != nil {
			return nil, err
		}
	}
	deadline := time.Now().Add(time.Duration(ms) * time.Millisecond)
	t.net.mu.Lock()
	c := t.net.capture
	for c != nil && c.inflight > 0 && time.Now().Before(deadline) {
		t.net.mu.Unlock()
		time.Sleep(50 * time.Millisecond)
		t.net.mu.Lock()
	}
	if c == nil {
		t.net.mu.Unlock()
		return nil, errors.New("capture is not started: run capture-start first")
	}
	items := c.items
	if step.Clear {
		c.items = nil
	}
	t.net.mu.Unlock()

	out := []any{}
	for _, it := range items {
		m := omap.New("url", it.url, "method", it.method, "status", it.status, "resourceType", it.typ,
			"mimeType", it.mimeType)
		body, isBase64 := bodyValue(it)
		m.Set("body", body)
		m.Set("base64", isBase64)
		m.Set("truncated", it.truncated)
		if step.Dir != "" {
			file := uniquePath(step.Dir, safeName(urlName(it.url), it.mimeType))
			if err := os.WriteFile(file, it.body, 0o644); err != nil {
				return nil, err
			}
			m.Set("file", file)
		}
		out = append(out, m)
	}
	return out, nil
}

// bodyValue is a JSON body as a value (when complete), a text body as a
// string, other bodies as base64.
func bodyValue(it *captured) (any, bool) {
	mt := strings.ToLower(it.mimeType)
	isJSON := strings.Contains(mt, "json")
	if isJSON && !it.truncated {
		if v, err := omap.ParseJSON(it.body); err == nil {
			return v, false
		}
	}
	if isJSON || strings.HasPrefix(mt, "text/") || strings.Contains(mt, "javascript") || strings.Contains(mt, "xml") {
		return strings.ToValidUTF8(string(it.body), ""), false
	}
	return base64.StdEncoding.EncodeToString(it.body), true
}
