package browser

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/proxy"
)

// chdirTemp runs the test in an empty working directory.
func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	wd, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(wd) })
	os.Chdir(dir)
	return dir
}

// A URL download goes through the relay to the upstream proxy with the cookies.
func TestHTTPGetThroughRelay(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // the built-in relay, not socks2http
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "files.test" || r.Header.Get("Proxy-Authorization") == "" {
			http.Error(w, "not proxied", http.StatusBadGateway)
			return
		}
		if r.Header.Get("Cookie") != "sid=1" {
			http.Error(w, "no cookie", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="../report 1.pdf"`)
		fmt.Fprint(w, "%PDF-data")
	}))
	defer upstream.Close()
	port := upstream.Listener.Addr().(*net.TCPAddr).Port
	host, user, pwd := "127.0.0.1", "u", "p"
	relay := proxy.NewRelay(config.ProxySettings{Enabled: true, Scheme: "http", Host: &host, Port: &port,
		Username: &user, Password: &pwd})
	if err := relay.Start(); err != nil {
		t.Fatal(err)
	}
	defer relay.Stop()
	chdirTemp(t)

	h := http.Header{"Cookie": {"sid=1"}}
	resp, cancel, err := httpGet("http://files.test/get?id=1", h, relay.HTTPProxyURL(), 5000)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	m, err := saveResponse(resp, "http://files.test/get?id=1", "out", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"file": "out/report_1.pdf", "bytes": 9, "url": "http://files.test/get?id=1", "mimeType": "application/pdf"}`
	if got := omap.Marshal(m, 0); got != want {
		t.Errorf("got %s", got)
	}
	if b, _ := os.ReadFile("out/report_1.pdf"); string(b) != "%PDF-data" {
		t.Errorf("content %q", b)
	}

	if _, _, err := httpGet("http://files.test/get", http.Header{}, relay.HTTPProxyURL(), 5000); err == nil ||
		!strings.Contains(err.Error(), "HTTP 403") {
		t.Errorf("without cookie: %v", err)
	}
}

func TestSaveResponseMaxBytes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", 100))
	}))
	defer srv.Close()
	chdirTemp(t)
	resp, cancel, err := httpGet(srv.URL+"/big.bin", http.Header{}, "", 5000)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	if _, err := saveResponse(resp, srv.URL, "out", "", 10); err == nil || !strings.Contains(err.Error(), "maxBytes") {
		t.Errorf("err %v", err)
	}
	if _, err := os.Stat("out/big.bin"); !os.IsNotExist(err) {
		t.Errorf("partial file left: %v", err)
	}
	if _, _, err := httpGet("file:///etc/passwd", http.Header{}, "", 5000); err == nil {
		t.Error("file URL fetched")
	}
}

func TestSafeName(t *testing.T) {
	cases := []struct{ name, mime, want string }{
		{"../../etc/passwd", "", "passwd"},
		{`..\..\win.ini`, "", "win.ini"},
		{"a b?.jpg", "", "a_b_.jpg"},
		{"", "image/png", "file.png"},
		{"..", "", "file"},
		{"photo", "image/jpeg", "photo.jpg"},
		{"фото.webp", "", "фото.webp"},
	}
	for _, c := range cases {
		if got := safeName(c.name, c.mime); got != c.want {
			t.Errorf("safeName(%q, %q) = %q, want %q", c.name, c.mime, got, c.want)
		}
	}
}

func TestOutputTarget(t *testing.T) {
	dir := chdirTemp(t)
	for _, bad := range []string{"../x", filepath.Join(dir, "abs")} {
		if _, err := target(bad, "", "a.txt"); err == nil {
			t.Errorf("dir %q accepted", bad)
		}
		if _, err := target("ok", bad, "a.txt"); err == nil {
			t.Errorf("file %q accepted", bad)
		}
	}
	p, err := target("out", "", "a.txt")
	if err != nil || p != "out/a.txt" {
		t.Fatalf("%q %v", p, err)
	}
	os.WriteFile(p, nil, 0o644)
	if p, _ := target("out", "", "a.txt"); p != "out/a-1.txt" {
		t.Errorf("unique: %q", p)
	}
}

func TestCheckMaxBytes(t *testing.T) {
	chdirTemp(t)
	os.WriteFile("f", []byte("12345"), 0o644)
	if err := checkMaxBytes("f", 5); err != nil {
		t.Fatal(err)
	}
	if err := checkMaxBytes("f", 4); err == nil || err.Error() != "larger than maxBytes 4" {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat("f"); !os.IsNotExist(err) {
		t.Error("file kept")
	}
}
