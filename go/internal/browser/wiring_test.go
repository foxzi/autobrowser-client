package browser

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/fingerprint"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/scenario"
)

func TestBuildArgsGeoAndFontMetrics(t *testing.T) {
	args := BuildArgs("cloakbrowser", []string{"--lang=de", "--fingerprint-windows-font-metrics", "--enable-features=A"}, true, "Europe/Berlin", "de-DE")
	joined := strings.Join(args, " ")
	for _, w := range []string{"--fingerprint-timezone=Europe/Berlin", "--lang=de-DE", "--fingerprint-locale=de-DE", "--enable-features=A,MediaRouter"} {
		if !strings.Contains(joined, w) {
			t.Errorf("missing %s in %s", w, joined)
		}
	}
	if strings.Contains(joined, "--lang=de ") || strings.Contains(BuildArgs("cloakbrowser", nil, true, "", "")[0], "timezone") {
		t.Errorf("unexpected args: %s", joined)
	}
	if got := strings.Join(BuildArgs("cloakbrowser", []string{"--fingerprint-windows-font-metrics"}, true, "", ""), " "); !strings.HasSuffix(got, "--enable-features=MediaRouter") {
		t.Errorf("font metrics alone: %s", got)
	}
}

func TestBuildArgsOtherEngines(t *testing.T) {
	for _, engine := range []string{"clearcote", "fingerprint-chromium"} {
		args := BuildArgs(engine, []string{"--fingerprint-windows-font-metrics"}, true, "Europe/Berlin", "de-DE")
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "--no-sandbox") {
			t.Errorf("%s: unexpected --no-sandbox in %s", engine, joined)
		}
		for _, w := range []string{"--fingerprint=", "--fingerprint-platform=", "--timezone=Europe/Berlin", "--accept-lang=de-DE"} {
			if !strings.Contains(joined, w) {
				t.Errorf("%s: missing %s in %s", engine, w, joined)
			}
		}
		for _, bad := range []string{"MediaRouter", "--fingerprint-timezone", "--fingerprint-locale", "--lang="} {
			if strings.Contains(joined, bad) {
				t.Errorf("%s: unexpected %s in %s", engine, bad, joined)
			}
		}
	}
}

func TestBuildArgsChrome(t *testing.T) {
	joined := strings.Join(BuildArgs("chrome", nil, true, "Europe/Berlin", "de-DE"), " ")
	if !strings.Contains(joined, "--accept-lang=de-DE") {
		t.Errorf("missing --accept-lang in %s", joined)
	}
	for _, bad := range []string{"--fingerprint", "--timezone", "--lang="} {
		if strings.Contains(joined, bad) {
			t.Errorf("unexpected %s in %s", bad, joined)
		}
	}
}

func TestFingerprintPlatform(t *testing.T) {
	for ua, want := range map[string]string{
		"":                                "windows",
		"Mozilla/5.0 (X11; Linux x86_64)": "linux",
		"Mozilla/5.0 (Linux; Android 13)": "windows", // mobile flag decides android
	} {
		if got := fingerprintPlatform(ua, false); string(got) != want {
			t.Errorf("%q: %s", ua, got)
		}
	}
	if fingerprintPlatform("x", true) != "android" {
		t.Error("mobile must be android")
	}
}

func TestWebrtcPolicy(t *testing.T) {
	s := &config.Settings{}
	if got := webrtcPolicy(s, false); got != "" {
		t.Errorf("none: %q", got)
	}
	if got := webrtcPolicy(s, true); got != "disable_non_proxied_udp" {
		t.Errorf("proxy: %q", got)
	}
	p := "default"
	s.Browser.WebrtcPolicy = &p
	if got := webrtcPolicy(s, true); got != "default" {
		t.Errorf("explicit: %q", got)
	}
}

func TestWriteWebrtcPolicy(t *testing.T) {
	read := func(dir string) map[string]any {
		data, err := os.ReadFile(filepath.Join(dir, "Default", "Preferences"))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	dir := t.TempDir()
	if err := writeWebrtcPolicy(dir, "default"); err != nil {
		t.Fatal(err)
	}
	if got := read(dir)["webrtc"].(map[string]any)["ip_handling_policy"]; got != "default" {
		t.Fatalf("fresh: %v", got)
	}
	// existing prefs are merged, other keys kept
	prefs := filepath.Join(dir, "Default", "Preferences")
	if err := os.WriteFile(prefs, []byte(`{"a":1,"webrtc":{"x":2,"ip_handling_policy":"default"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeWebrtcPolicy(dir, "disable_non_proxied_udp"); err != nil {
		t.Fatal(err)
	}
	m := read(dir)
	w := m["webrtc"].(map[string]any)
	if m["a"] != float64(1) || w["x"] != float64(2) || w["ip_handling_policy"] != "disable_non_proxied_udp" {
		t.Fatalf("merge: %v", m)
	}
	// not a JSON object: start from empty
	if err := os.WriteFile(prefs, []byte(`[1, 2`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeWebrtcPolicy(dir, "default"); err != nil {
		t.Fatal(err)
	}
	if got := read(dir); len(got) != 1 {
		t.Fatalf("invalid: %v", got)
	}
}

func TestFingerprintOptionArgs(t *testing.T) {
	i := func(v int) *int { return &v }
	str := func(v string) *string { return &v }
	all := config.FingerprintOptions{
		HardwareConcurrency: i(8), DeviceMemory: i(16), Brand: str("Edge"), BrandVersion: str("140.0.3485.54"),
		PlatformVersion: str("10.0.0"), ScreenWidth: i(1920), ScreenHeight: i(1080),
		GpuVendor: str("NVIDIA"), GpuRenderer: str("RTX 3060"),
	}
	full := []string{
		"--fingerprint-hardware-concurrency=8",
		"--fingerprint-device-memory=16",
		"--fingerprint-brand=Edge",
		"--fingerprint-brand-version=140.0.3485.54",
		"--fingerprint-platform-version=10.0.0",
		"--fingerprint-screen-width=1920",
		"--fingerprint-screen-height=1080",
		"--fingerprint-gpu-vendor=NVIDIA",
		"--fingerprint-gpu-renderer=RTX 3060",
	}
	fpc := []string{
		"--fingerprint-hardware-concurrency=8",
		"--fingerprint-memory=16",
		"--fingerprint-brand=Edge",
		"--fingerprint-brand-version=140.0.3485.54",
		"--fingerprint-platform-version=10.0.0",
	}
	for engine, want := range map[string][]string{
		"clearcote": full, "cloakbrowser": full, "fingerprint-chromium": fpc, "patchright": nil, "chrome": nil,
	} {
		if got := fingerprintOptionArgs(engine, all); strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: %q, want %q", engine, got, want)
		}
	}
	if got := fingerprintOptionArgs("clearcote", config.FingerprintOptions{}); len(got) != 0 {
		t.Errorf("unset: %q", got)
	}
}

func TestFingerprintOptionArgsWarnsOnce(t *testing.T) {
	var buf strings.Builder
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(prev)
	warnedOptions.Clear()
	o := config.FingerprintOptions{ScreenWidth: new(int)}
	fingerprintOptionArgs("fingerprint-chromium", o)
	fingerprintOptionArgs("fingerprint-chromium", o)
	want := "browser.fingerprintOptions.screenWidth is not supported by fingerprint-chromium, ignored"
	if n := strings.Count(buf.String(), want); n != 1 {
		t.Fatalf("warned %d times: %s", n, buf.String())
	}
}

func startWith(t *testing.T, edit func(*config.Settings), opts Options) *Session {
	t.Helper()
	requireBrowser(t)
	st, err := config.LoadSettings("", nil, map[string]string{"AUTOBROWSER_BROWSER_ENGINE": "cloakbrowser", "AUTOBROWSER_BROWSER_SANDBOX": "false"})
	if err != nil {
		t.Fatal(err)
	}
	st.Browser.Headless = true
	if edit != nil {
		edit(st)
	}
	s, err := Start(st, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(false) })
	return s
}

// The fingerprint script runs in the first tab and in popups before page scripts.
func TestFingerprintInjection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<script>
const gl = document.createElement('canvas').getContext('webgl');
const ext = gl && gl.getExtension('WEBGL_debug_renderer_info');
window.renderer = ext ? gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) : 'none';
</script><a id="pop" href="/p" target="_blank">pop</a>`)
	}))
	defer srv.Close()
	seed := 12345
	s := startWith(t, nil, Options{Fingerprint: &scenario.FingerprintOverrides{Seed: &seed}})
	run, ok := runner(t, s)
	ok(run("open", "url", srv.URL))
	want := fmt.Sprintf(`{"result": %q}`, fingerprint.Generate(&seed, "windows").WebglRenderer)
	if got := ok(run("evaluate", "script", "window.renderer")); got != want {
		t.Errorf("first tab: %s, want %s", got, want)
	}
	ok(run("click", "locator", omap.New("type", "id", "value", "pop")))
	var got string
	for i := 0; i < 50; i++ {
		if r := s.ExecuteStep(step(t, "evaluate", "script", "window.renderer"), "page_1"); r.Success {
			if got = omap.Marshal(r.Data, 0); got != `{"result": null}` {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got != want {
		t.Errorf("popup: %s, want %s", got, want)
	}
}

// An Android user agent turns on mobile metrics and touch, in new tabs too.
func TestMobileEmulation(t *testing.T) {
	s := startWith(t, func(st *config.Settings) {
		ua := "Mozilla/5.0 (Linux; Android 13; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Mobile Safari/537.36"
		st.Browser.UserAgent = &ua
		st.Browser.Viewport = config.ViewportSettings{Width: 412, Height: 915}
	}, Options{})
	run, ok := runner(t, s)
	// innerWidth is 980: a page without a viewport meta tag gets the mobile
	// layout width, as in Python
	script := "[navigator.maxTouchPoints > 0, matchMedia('(pointer: coarse)').matches, innerWidth, screen.orientation.type, navigator.userAgent.includes('Android')]"
	want := `{"result": [true, true, 981, "portrait-primary", true]}`
	if got := ok(run("evaluate", "script", script)); got != want {
		t.Errorf("first tab: %s, want %s", got, want)
	}
	if _, err := s.newTab(); err != nil {
		t.Fatal(err)
	}
	if got := ok(s.ExecuteStep(step(t, "evaluate", "script", script), "page_1")); got != want {
		t.Errorf("new tab: %s, want %s", got, want)
	}
}

// With a proxy the browser goes through the relay, which adds the upstream
// credentials; the relay stops with the session.
func TestProxyRelay(t *testing.T) {
	// socks2http on PATH tunnels plain HTTP via CONNECT; test the built-in relay
	t.Setenv("PATH", t.TempDir())
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "example.test" || r.Header.Get("Proxy-Authorization") == "" {
			http.Error(w, "not proxied", http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, "<title>via upstream</title>")
	}))
	defer upstream.Close()
	port := upstream.Listener.Addr().(*net.TCPAddr).Port
	host, user, pwd := "127.0.0.1", "u", "p"
	s := startWith(t, func(st *config.Settings) {
		st.Proxy = config.ProxySettings{Enabled: true, Scheme: "http", Host: &host, Port: &port, Username: &user, Password: &pwd, LocalPort: 0}
	}, Options{})
	run, ok := runner(t, s)
	ok(run("open", "url", "http://example.test/"))
	if got := ok(run("evaluate", "script", "document.title")); got != `{"result": "via upstream"}` {
		t.Errorf("title: %s", got)
	}
	relayURL := s.relay.HTTPProxyURL()
	s.Close(false)
	if c, err := net.Dial("tcp", strings.TrimPrefix(relayURL, "http://")); err == nil {
		c.Close()
		t.Errorf("relay %s still listens after Close", relayURL)
	}
}

// A profile session uses the fingerprint.json of the profile.
func TestProfileFingerprint(t *testing.T) {
	dir := t.TempDir()
	s := startWith(t, func(st *config.Settings) { st.Profiles.Dir = dir }, Options{Profile: "p1"})
	fp, err := fingerprint.Load(filepath.Join(dir, "p1"), "windows")
	if err != nil {
		t.Fatal(err)
	}
	run, ok := runner(t, s)
	ok(run("open", "url", "data:text/html,<title>x</title>"))
	script := "(() => { const gl = document.createElement('canvas').getContext('webgl'); return gl.getParameter(gl.getExtension('WEBGL_debug_renderer_info').UNMASKED_RENDERER_WEBGL) })()"
	if got, want := ok(run("evaluate", "script", script)), fmt.Sprintf(`{"result": %q}`, fp.WebglRenderer); got != want {
		t.Errorf("renderer: %s, want %s", got, want)
	}
}

func TestApplyGPUOptions(t *testing.T) {
	v, r := "NVIDIA", "RTX 3060"
	for engine, want := range map[string][2]string{
		"clearcote": {v, r}, "cloakbrowser": {v, r}, "patchright": {"V", "R"}, "fingerprint-chromium": {"V", "R"},
	} {
		fp := &fingerprint.Config{WebglVendor: "V", WebglRenderer: "R"}
		applyGPUOptions(fp, engine, config.FingerprintOptions{GpuVendor: &v, GpuRenderer: &r})
		if got := [2]string{fp.WebglVendor, fp.WebglRenderer}; got != want {
			t.Errorf("%s: %v, want %v", engine, got, want)
		}
	}
	fp := &fingerprint.Config{WebglVendor: "V", WebglRenderer: "R"}
	applyGPUOptions(fp, "clearcote", config.FingerprintOptions{GpuRenderer: &r})
	if fp.WebglVendor != "V" || fp.WebglRenderer != r {
		t.Errorf("partial: %q %q", fp.WebglVendor, fp.WebglRenderer)
	}
}

func TestEffectiveProxy(t *testing.T) {
	host := "g.example"
	global := config.ProxySettings{Enabled: true, Scheme: "http", Host: &host, LocalPort: 7}
	off := config.ProxySettings{Scheme: "http", Host: &host}
	cases := []struct {
		name, opt, profile string
		global             config.ProxySettings
		wantHost           string // "" = no proxy
		wantSource         string
	}{
		{"global", "", "", global, "g.example", sourceSettings},
		{"no proxy", "", "", off, "", sourceSettings},
		{"profile over global", "", "socks5://p.example:1080", global, "p.example", sourceProfile},
		{"profile over disabled global", "", "socks5h://p.example:1080", off, "p.example", sourceProfile},
		{"option over profile", "http://o.example:3128", "socks5://p.example:1080", global, "o.example", sourceOption},
		{"none over profile", "none", "socks5://p.example:1080", global, "", ""},
		{"NONE over global", "NoNe", "", global, "", ""},
	}
	for _, c := range cases {
		p, source, err := effectiveProxy(c.opt, c.profile, c.global)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if c.wantHost == "" && p.Enabled || c.wantHost != "" && (!p.Enabled || *p.Host != c.wantHost) || source != c.wantSource {
			t.Errorf("%s: %+v %q", c.name, p, source)
		}
	}
	p, _, _ := effectiveProxy("", "socks5://u:p@p.example:1080", global)
	if p.LocalPort != 7 || *p.Username != "u" || *p.Password != "p" || *p.Port != 1080 {
		t.Errorf("profile proxy settings: %+v", p)
	}
	for _, bad := range []string{"http://", "ftp://h:1", "socks5://h:abc"} {
		if _, _, err := effectiveProxy(bad, "", global); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
