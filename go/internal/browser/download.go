package browser

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/engine"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

// defaultDownloadDir is where download saves files without 'dir'.
const defaultDownloadDir = "downloads"

// fetch requests a URL the way the tab would: through the proxy relay, with
// the session cookies for the URL, the user agent and the page as referer.
func (t *tab) fetch(rawURL string, ms int) (*http.Response, context.CancelFunc, error) {
	h := http.Header{}
	cookies, err := t.s.CookiesFor([]string{rawURL})
	if err != nil {
		return nil, nil, err
	}
	var pairs []string
	for _, c := range cookies {
		m := c.(*omap.Map)
		name, _ := m.Get("name")
		value, _ := m.Get("value")
		pairs = append(pairs, fmt.Sprintf("%s=%s", name, value))
	}
	if len(pairs) > 0 {
		h.Set("Cookie", strings.Join(pairs, "; "))
	}
	ua := t.s.ua
	if ua == "" {
		if v, err := t.evaluate("navigator.userAgent", nil); err == nil {
			ua, _ = v.(string)
		}
	}
	if ua != "" {
		h.Set("User-Agent", ua)
	}
	if ref, err := t.url(); err == nil && strings.HasPrefix(ref, "http") {
		h.Set("Referer", ref)
	}
	proxyURL := ""
	if t.s.relay != nil && t.s.relay.IsRunning() {
		proxyURL = t.s.relay.HTTPProxyURL()
	}
	return httpGet(rawURL, h, proxyURL, ms)
}

// httpGet is a GET with the headers, through proxyURL when set; an HTTP
// error status is an error. cancel releases the request.
func httpGet(rawURL string, h http.Header, proxyURL string, ms int) (*http.Response, context.CancelFunc, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, nil, apperr.Invalid("Only http and https URLs can be fetched: " + rawURL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ms)*time.Millisecond)
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	req.Header = h
	tr := &http.Transport{}
	if proxyURL != "" {
		p, _ := url.Parse(proxyURL)
		tr.Proxy = http.ProxyURL(p)
	}
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		cancel()
		return nil, nil, fmt.Errorf("Fetch %s: %w", rawURL, err)
	}
	if resp.StatusCode >= 400 {
		resp.Body.Close()
		cancel()
		return nil, nil, fmt.Errorf("Fetch %s: HTTP %d", rawURL, resp.StatusCode)
	}
	return resp, cancel, nil
}

// mediaType is the Content-Type without parameters.
func mediaType(contentType string) string {
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	return mt
}

// preferredExt overrides the first (alphabetical) extension of the mime table.
var preferredExt = map[string]string{"image/jpeg": ".jpg", "text/plain": ".txt", "text/html": ".html"}

var unsafeName = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// safeName makes a file name of a URL or a suggested name: no directories,
// no characters outside letters, digits, dot, dash and underscore; an
// extension of the media type is added when the name has none.
func safeName(name, mimeType string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.Trim(unsafeName.ReplaceAllString(name, "_"), "._")
	if r := []rune(name); len(r) > 100 {
		name = string(r[len(r)-100:])
	}
	if name == "" {
		name = "file"
	}
	if filepath.Ext(name) == "" && mimeType != "" {
		if ext, ok := preferredExt[mimeType]; ok {
			name += ext
		} else if exts, _ := mime.ExtensionsByType(mimeType); len(exts) > 0 {
			name += exts[0]
		}
	}
	return name
}

// urlName is the last path segment of a URL.
func urlName(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return path.Base(u.Path)
}

// uniquePath is dir/name, or dir/name-N.ext when that file exists.
func uniquePath(dir, name string) string {
	p := filepath.Join(dir, name)
	ext := filepath.Ext(name)
	for i := 1; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
		p = filepath.Join(dir, strings.TrimSuffix(name, ext)+"-"+strconv.Itoa(i)+ext)
	}
}

// outputDir validates a relative output directory and creates it.
func outputDir(dir string) (string, error) {
	if _, err := engine.ValidateOutputPath(dir); err != nil {
		return "", err
	}
	return dir, os.MkdirAll(dir, 0o755)
}

// target is the output file: file when set, else a unique file in dir.
func target(dir, file, name string) (string, error) {
	if file != "" {
		if _, err := engine.ValidateOutputPath(file); err != nil {
			return "", err
		}
		return file, os.MkdirAll(filepath.Dir(file), 0o755)
	}
	d, err := outputDir(dir)
	if err != nil {
		return "", err
	}
	return uniquePath(d, name), nil
}

// writeLimited streams r to out; more than maxBytes (when positive) is an
// error and leaves no file.
func writeLimited(out string, r io.Reader, maxBytes int64) (int64, error) {
	f, err := os.Create(out)
	if err != nil {
		return 0, err
	}
	if maxBytes > 0 {
		r = io.LimitReader(r, maxBytes+1)
	}
	n, err := io.Copy(f, r)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && maxBytes > 0 && n > maxBytes {
		err = fmt.Errorf("larger than maxBytes %d", maxBytes)
	}
	if err != nil {
		os.Remove(out)
		return 0, err
	}
	return n, nil
}

// downloadURL saves a URL fetched with the tab's cookies to dir or file.
func (t *tab) downloadURL(rawURL, dir, file string, maxBytes int64, ms int) (*omap.Map, error) {
	resp, cancel, err := t.fetch(rawURL, ms)
	if err != nil {
		return nil, err
	}
	defer cancel()
	return saveResponse(resp, rawURL, dir, file, maxBytes)
}

// saveResponse streams a response body to file, or to dir under the name
// of Content-Disposition or the URL.
func saveResponse(resp *http.Response, rawURL, dir, file string, maxBytes int64) (*omap.Map, error) {
	defer resp.Body.Close()
	mt := mediaType(resp.Header.Get("Content-Type"))
	name := urlName(resp.Request.URL.String())
	if _, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); err == nil && params["filename"] != "" {
		name = params["filename"]
	}
	out, err := target(dir, file, safeName(name, mt))
	if err != nil {
		return nil, err
	}
	n, err := writeLimited(out, resp.Body, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("Download %s: %w", rawURL, err)
	}
	return omap.New("file", out, "bytes", int(n), "url", resp.Request.URL.String(), "mimeType", mt), nil
}

// downloadClick clicks the element and waits until the browser has saved
// the download it starts; the file gets the suggested name.
func (t *tab) downloadClick(l *loc, dir, file string, maxBytes int64, ms int) (*omap.Map, error) {
	tmp, err := outputDir(dir)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(tmp)
	if err != nil {
		return nil, err
	}
	b := t.s.ctx
	if err := (proto.BrowserSetDownloadBehavior{Behavior: proto.BrowserSetDownloadBehaviorBehaviorAllowAndName,
		BrowserContextID: b.BrowserContextID, DownloadPath: abs, EventsEnabled: true}).Call(b); err != nil {
		return nil, err
	}
	defer proto.BrowserSetDownloadBehavior{Behavior: proto.BrowserSetDownloadBehaviorBehaviorDefault,
		BrowserContextID: b.BrowserContextID}.Call(b)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ms)*time.Millisecond)
	defer cancel()
	var begin *proto.BrowserDownloadWillBegin
	var state proto.BrowserDownloadProgressState
	done := make(chan struct{})
	wait := b.Context(ctx).EachEvent(func(e *proto.BrowserDownloadWillBegin) {
		if begin == nil {
			begin = e
		}
	}, func(e *proto.BrowserDownloadProgress) bool {
		if begin != nil && e.GUID == begin.GUID && e.State != proto.BrowserDownloadProgressStateInProgress {
			state = e.State
			return true
		}
		return false
	})
	go func() { wait(); close(done) }()
	if err := l.pointer("click", ms); err != nil {
		return nil, err
	}
	<-done // the handler saw the end of the download or the timeout expired
	if begin == nil || state == "" {
		return nil, fmt.Errorf("Download: no completed download within %dms", ms)
	}
	if state != proto.BrowserDownloadProgressStateCompleted {
		return nil, fmt.Errorf("Download %s: %s", begin.URL, state)
	}
	saved := filepath.Join(tmp, begin.GUID)
	if err := checkMaxBytes(saved, maxBytes); err != nil {
		return nil, err
	}
	mt := mime.TypeByExtension(filepath.Ext(begin.SuggestedFilename))
	out, err := target(dir, file, safeName(begin.SuggestedFilename, mediaType(mt)))
	if err != nil {
		os.Remove(saved)
		return nil, err
	}
	if err := os.Rename(saved, out); err != nil {
		return nil, err
	}
	st, err := os.Stat(out)
	if err != nil {
		return nil, err
	}
	return omap.New("file", out, "bytes", int(st.Size()), "url", begin.URL, "mimeType", mediaType(mt)), nil
}

// checkMaxBytes removes a file larger than maxBytes (when positive) and
// reports it.
func checkMaxBytes(file string, maxBytes int64) error {
	st, err := os.Stat(file)
	if err != nil || maxBytes <= 0 || st.Size() <= maxBytes {
		return err
	}
	os.Remove(file)
	return fmt.Errorf("larger than maxBytes %d", maxBytes)
}
