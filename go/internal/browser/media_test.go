package browser

import (
	"os"
	"strings"
	"testing"

	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

func TestDecodeDataURL(t *testing.T) {
	cases := []struct{ url, mime, data string }{
		{"data:image/png;base64,iVBORw==", "image/png", "\x89PNG"},
		{"data:image/png;base64,iVBORw", "image/png", "\x89PNG"},
		{"data:,hello%20world", "text/plain", "hello world"},
		{"data:image/svg+xml;charset=utf-8,%3Csvg%2F%3E", "image/svg+xml", "<svg/>"},
	}
	for _, c := range cases {
		mt, b, err := decodeDataURL(c.url)
		if err != nil || mt != c.mime || string(b) != c.data {
			t.Errorf("%s: %q %q %v", c.url, mt, b, err)
		}
	}
	if _, _, err := decodeDataURL("data:image/png;base64"); err == nil {
		t.Error("no comma accepted")
	}
}

func TestSaveDataURL(t *testing.T) {
	chdirTemp(t)
	os.MkdirAll("m", 0o755)
	u := "data:image/png;base64," + strings.Repeat("A", 100)
	m, err := saveDataURL(u, u, "m", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"url": "data:image/png;base64,AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA...", "file": "m/data.png", "bytes": 75, "mimeType": "image/png"}`
	if got := omap.Marshal(m, 0); got != want {
		t.Errorf("got %s", got)
	}
	if m, _ := saveDataURL(u, u, "m", 0); m == nil || omap.Marshal(m, 0) == want {
		t.Error("second file not unique")
	}
	if _, err := saveDataURL(u, u, "m", 10); err == nil {
		t.Error("maxBytes ignored")
	}
}

func TestFilterURLs(t *testing.T) {
	urls := []string{"https://a/x.jpg", "https://a/y.png", "https://a/x.jpg", "https://a/z.jpg"}
	if got := filterURLs(urls, `\.jpg$`, 10); strings.Join(got, " ") != "https://a/x.jpg https://a/z.jpg" {
		t.Errorf("pattern: %v", got)
	}
	if got := filterURLs(urls, "", 2); strings.Join(got, " ") != "https://a/x.jpg https://a/y.png" {
		t.Errorf("limit: %v", got)
	}
}
