package browser

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/scenario"
)

const (
	defaultMediaDir   = "media"
	defaultMediaLimit = 100
	mediaSelector     = "img, video, audio"
	// blobMaxBytes bounds a blob: URL read through the page without maxBytes.
	blobMaxBytes = 10 << 20
)

// mediaURLs is run on each element: the largest srcset candidate or the
// current source of an image, the sources of video and audio, the href of a
// link; absolute URLs.
const mediaURLs = `function() {
	const out = [];
	const add = u => { if (u) out.push(new URL(u, document.baseURI).href) };
	const largest = set => {
		let best = null, size = -1;
		for (const part of (set || '').split(',')) {
			const [u, d] = part.trim().split(/\s+/);
			const n = parseFloat(d) || 1;
			if (u && n > size) { best = u; size = n }
		}
		return best;
	};
	const tag = this.tagName.toLowerCase();
	if (tag === 'img' || tag === 'source') add(largest(this.getAttribute('srcset')) || this.currentSrc || this.getAttribute('src'));
	else if (tag === 'video' || tag === 'audio') {
		add(this.currentSrc || this.getAttribute('src'));
		for (const s of this.querySelectorAll('source')) add(s.getAttribute('src'));
	} else if (tag === 'a') add(this.getAttribute('href'));
	else add(this.getAttribute('src') || this.getAttribute('href'));
	return out;
}`

// saveMedia saves the media of the page to a directory: the sources of the
// matching elements and/or the network log responses of the given types.
func (t *tab) saveMedia(step *scenario.Step, ms int) (*omap.Map, error) {
	dir := step.Dir
	if dir == "" {
		dir = defaultMediaDir
	}
	if _, err := outputDir(dir); err != nil {
		return nil, err
	}
	limit := defaultMediaLimit
	if step.Limit != nil && *step.Limit > 0 {
		limit = *step.Limit
	}
	var maxBytes int64
	if step.MaxBytes != nil {
		maxBytes = int64(*step.MaxBytes)
	}
	var urls []string
	if step.Locator != nil || len(step.Types) == 0 {
		loc := scenario.Locator{Type: "css", Value: mediaSelector}
		if step.Locator != nil {
			loc = *step.Locator
		}
		l, err := t.locator(loc, nil)
		if err != nil {
			return nil, err
		}
		els, err := l.all()
		if err != nil {
			return nil, err
		}
		for _, el := range els {
			r, err := el.Eval(mediaURLs)
			if err != nil {
				return nil, err
			}
			for _, u := range r.Value.Arr() {
				urls = append(urls, u.Str())
			}
		}
	}
	urls = append(urls, t.networkURLs(step.Types)...)
	urls = filterURLs(urls, step.Pattern, limit)

	saved, skipped := []any{}, []any{}
	for _, u := range urls {
		m, err := t.saveOne(u, dir, maxBytes, ms)
		if err != nil {
			skipped = append(skipped, omap.New("url", shortURL(u), "reason", err.Error()))
			continue
		}
		saved = append(saved, m)
	}
	return omap.New("saved", saved, "skipped", skipped), nil
}

// networkURLs are the URLs of the successful network log responses of the types.
func (t *tab) networkURLs(types []string) []string {
	if len(types) == 0 {
		return nil
	}
	want := map[string]bool{}
	for _, k := range types {
		want[strings.ToLower(k)] = true
	}
	t.net.mu.Lock()
	defer t.net.mu.Unlock()
	var out []string
	for _, item := range t.net.logs["network"] {
		m := item.(*omap.Map)
		typ, _ := m.Get("resourceType")
		status, _ := m.Get("status")
		u, _ := m.Get("url")
		if code, ok := status.(int); ok && code < 400 && want[typ.(string)] {
			out = append(out, u.(string))
		}
	}
	return out
}

// filterURLs keeps the URLs matching pattern (all without one), without
// repeats, at most limit.
func filterURLs(urls []string, pattern string, limit int) []string {
	var re *regexp.Regexp
	if pattern != "" {
		re = regexp.MustCompile(pattern) // validated with the step
	}
	seen := map[string]bool{}
	var out []string
	for _, u := range urls {
		if seen[u] || (re != nil && !re.MatchString(u)) {
			continue
		}
		seen[u] = true
		out = append(out, u)
		if len(out) == limit {
			break
		}
	}
	return out
}

// saveOne writes one media URL to dir: data: URLs are decoded, blob: URLs
// read through the page, http(s) URLs fetched like download.
func (t *tab) saveOne(u, dir string, maxBytes int64, ms int) (*omap.Map, error) {
	switch {
	case strings.HasPrefix(u, "data:"):
		return saveDataURL(u, u, dir, maxBytes)
	case strings.HasPrefix(u, "blob:"):
		limit := maxBytes
		if limit <= 0 {
			limit = blobMaxBytes
		}
		v, err := t.evaluate(`async ([u, max]) => {
			const b = await (await fetch(u)).blob();
			if (b.size > max) return 'larger than ' + max + ' bytes';
			return await new Promise(ok => { const r = new FileReader(); r.onload = () => ok(r.result); r.readAsDataURL(b) });
		}`, []any{u, limit})
		if err != nil {
			return nil, err
		}
		s, _ := v.(string)
		if !strings.HasPrefix(s, "data:") {
			return nil, fmt.Errorf("blob not saved: %s", s)
		}
		return saveDataURL(s, u, dir, maxBytes)
	case strings.HasPrefix(u, "http:") || strings.HasPrefix(u, "https:"):
		m, err := t.downloadURL(u, dir, "", maxBytes, ms)
		if err != nil {
			return nil, err
		}
		get := func(k string) any { v, _ := m.Get(k); return v }
		return omap.New("url", u, "file", get("file"), "bytes", get("bytes"), "mimeType", get("mimeType")), nil
	}
	return nil, fmt.Errorf("unsupported URL scheme")
}

// decodeDataURL is the media type and the bytes of a data: URL.
func decodeDataURL(u string) (string, []byte, error) {
	meta, data, ok := strings.Cut(strings.TrimPrefix(u, "data:"), ",")
	if !ok {
		return "", nil, fmt.Errorf("invalid data URL")
	}
	mt, isBase64 := strings.CutSuffix(meta, ";base64")
	mt, _, _ = strings.Cut(mt, ";")
	if mt == "" {
		mt = "text/plain"
	}
	text, err := url.PathUnescape(data)
	if err != nil {
		return "", nil, fmt.Errorf("invalid data URL: %w", err)
	}
	if !isBase64 {
		return mt, []byte(text), nil
	}
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		b, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(text, "="))
	}
	if err != nil {
		return "", nil, fmt.Errorf("invalid base64 in data URL")
	}
	return mt, b, nil
}

// saveDataURL writes a data: URL to a unique file "data.<ext>" in dir;
// source is the URL reported.
func saveDataURL(u, source, dir string, maxBytes int64) (*omap.Map, error) {
	mt, b, err := decodeDataURL(u)
	if err != nil {
		return nil, err
	}
	if maxBytes > 0 && int64(len(b)) > maxBytes {
		return nil, fmt.Errorf("larger than maxBytes %d", maxBytes)
	}
	out := uniquePath(dir, safeName("data", mt))
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return nil, err
	}
	return omap.New("url", shortURL(source), "file", out, "bytes", len(b), "mimeType", mt), nil
}

// shortURL cuts long data: URLs in results.
func shortURL(u string) string {
	if strings.HasPrefix(u, "data:") && len(u) > 64 {
		return u[:64] + "..."
	}
	return u
}
