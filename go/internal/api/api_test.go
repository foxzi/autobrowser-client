package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/foxzi/autobrowser-client/go/internal/cloak"
	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

func newServer(t *testing.T, overrides map[string]any) (*Server, *config.Settings) {
	t.Helper()
	if overrides == nil {
		overrides = map[string]any{}
	}
	overrides["profiles"] = map[string]any{"dir": filepath.Join(t.TempDir(), "profiles")}
	st, err := config.LoadSettings("", overrides, map[string]string{"AUTOBROWSER_BROWSER_ENGINE": "cloakbrowser", "AUTOBROWSER_BROWSER_SANDBOX": "false"})
	if err != nil {
		t.Fatal(err)
	}
	s := New(st, "1.2.3")
	t.Cleanup(s.Close)
	return s, st
}

// do sends a request and returns the status and the body.
func do(t *testing.T, s *Server, method, path, body string, header ...string) (int, string) {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func expect(t *testing.T, s *Server, method, path, body string, status int, want string) {
	t.Helper()
	code, got := do(t, s, method, path, body)
	if code != status || got != want {
		t.Errorf("%s %s %s: got %d %s, want %d %s", method, path, body, code, got, status, want)
	}
}

func TestServiceRoutes(t *testing.T) {
	s, _ := newServer(t, nil)
	expect(t, s, "GET", "/health", "", 200, `{"status":"ok"}`)
	expect(t, s, "GET", "/ready", "", 200, `{"status":"ready"}`)
	expect(t, s, "GET", "/api/v1/info", "", 200,
		`{"name":"autobrowser-client","version":"1.2.3","api":{"host":"127.0.0.1","port":8080}}`)
	expect(t, s, "GET", "/api/v1/sessions", "", 200, `{"success":true,"sessions":[]}`)
	expect(t, s, "GET", "/api/v1/session/nope", "", 404,
		`{"success":false,"error":{"code":"SESSION_NOT_FOUND","message":"Session not found: nope"}}`)
	expect(t, s, "POST", "/api/v1/session/nope/stop", "", 404,
		`{"success":false,"error":{"code":"SESSION_NOT_FOUND","message":"Session not found: nope"}}`)
	expect(t, s, "POST", "/api/v1/session/nope/script", `{"script":{"steps":[]}}`, 404,
		`{"success":false,"error":{"code":"SESSION_NOT_FOUND","message":"Session not found: nope"}}`)
}

func TestProfiles(t *testing.T) {
	s, st := newServer(t, nil)
	expect(t, s, "GET", "/api/v1/profiles", "", 200, `{"success":true,"profiles":[]}`)
	dir := filepath.Join(st.Profiles.Dir, "test_prof")
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":" test_prof "}`, 200,
		`{"success":true,"profile":"test_prof","path":"`+dir+`"}`)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("profile dir: %v", err)
	}
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":"test_prof"}`, 409,
		`{"success":false,"error":{"code":"PROFILE_EXISTS","message":"Profile 'test_prof' already exists"}}`)
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":"../escape"}`, 400,
		`{"detail":"Invalid profile name '../escape': starts with '.'"}`)
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":"a/b"}`, 400,
		`{"detail":"Invalid profile name 'a/b': character '/' is not allowed (use letters, digits, space, '.', '_', '-')"}`)
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":".hidden"}`, 400,
		`{"detail":"Invalid profile name '.hidden': starts with '.'"}`)
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":""}`, 400, `{"detail":"Invalid profile name '': empty"}`)
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":"alpha"}`, 200,
		`{"success":true,"profile":"alpha","path":"`+filepath.Join(st.Profiles.Dir, "alpha")+`"}`)
	expect(t, s, "GET", "/api/v1/profiles", "", 200, `{"success":true,"profiles":["alpha","test_prof"]}`)
}

func TestProfileManagement(t *testing.T) {
	s, st := newServer(t, nil)
	root := st.Profiles.Dir
	dir := func(n string) string { return filepath.Join(root, n) }
	errBody := func(code, msg string) string {
		return `{"success":false,"error":{"code":"` + code + `","message":"` + msg + `"}}`
	}
	write := func(n, rel, data string) {
		p := filepath.Join(dir(n), rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":"work"}`, 200, `{"success":true,"profile":"work","path":"`+dir("work")+`"}`)
	write("work", "Default/Cookies", "c")
	write("work", "Default/History", "h")
	write("work", "Default/Cache/data", "x")
	write("work", "fingerprint.json", `{"Seed":7,"WebglVendor":"V","WebglRenderer":"R"}`)

	// list with details, plain list unchanged
	expect(t, s, "GET", "/api/v1/profiles", "", 200, `{"success":true,"profiles":["work"]}`)
	_, got := do(t, s, "GET", "/api/v1/profiles?details=true", "")
	if !strings.HasPrefix(got, `{"success":true,"profiles":[{"name":"work","path":"`+dir("work")+`","sizeBytes":`) {
		t.Errorf("details: %s", got)
	}

	// info
	code, got := do(t, s, "GET", "/api/v1/profile/work", "")
	if code != 200 || !strings.HasPrefix(got, `{"success":true,"name":"work"`) ||
		!strings.Contains(got, `"fingerprint":{"seed":7,"webglVendor":"V","webglRenderer":"R"}`) {
		t.Errorf("info: %d %s", code, got)
	}
	expect(t, s, "GET", "/api/v1/profile/nope", "", 404,
		errBody("PROFILE_NOT_FOUND", "Profile 'nope' not found at "+dir("nope")))
	expect(t, s, "GET", "/api/v1/profile/.bad", "", 400,
		errBody("INVALID_ARGUMENT", "Invalid profile name '.bad': starts with '.'"))

	// copy
	expect(t, s, "POST", "/api/v1/profile/work/copy", `{"newName":"work2"}`, 200,
		`{"success":true,"profile":"work2","from":"work","path":"`+dir("work2")+`","note":"caches and fingerprint.json are not copied; a new fingerprint is generated at the first start"}`)
	if _, err := os.Stat(filepath.Join(dir("work2"), "Default/Cookies")); err != nil {
		t.Errorf("copy lost cookies: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir("work2"), "fingerprint.json")); err == nil {
		t.Error("copy has fingerprint.json")
	}
	expect(t, s, "POST", "/api/v1/profile/work/copy", `{"newName":"work2"}`, 409,
		errBody("PROFILE_EXISTS", "Profile 'work2' already exists"))
	expect(t, s, "POST", "/api/v1/profile/work/copy", `{"newName":"a/b"}`, 400,
		errBody("INVALID_ARGUMENT", "Invalid profile name 'a/b': character '/' is not allowed (use letters, digits, space, '.', '_', '-')"))
	expect(t, s, "POST", "/api/v1/profile/work/copy", `{}`, 422,
		`{"detail":[{"type":"missing","loc":["body","newName"],"msg":"Field required","input":{}}]}`)

	// rename
	expect(t, s, "POST", "/api/v1/profile/work2/rename", `{"newName":"moved"}`, 200,
		`{"success":true,"profile":"moved","from":"work2","path":"`+dir("moved")+`"}`)
	expect(t, s, "GET", "/api/v1/profile/work2", "", 404, errBody("PROFILE_NOT_FOUND", "Profile 'work2' not found at "+dir("work2")))

	// clear
	expect(t, s, "POST", "/api/v1/profile/work/clear", `{}`, 400,
		errBody("INVALID_ARGUMENT", "Choose what to clear: cookies, cache, storage, history or all"))
	expect(t, s, "POST", "/api/v1/profile/work/clear", `{"cookies":true,"cache":true}`, 200,
		`{"success":true,"profile":"work","cleared":["cookies","cache"],"removed":["Default/Cookies","Default/Cache"]}`)
	expect(t, s, "POST", "/api/v1/profile/work/clear", `{"all":true}`, 200,
		`{"success":true,"profile":"work","cleared":["cookies","cache","storage","history"],"removed":["Default/History"]}`)

	// export and import round trip
	write("work", "Default/Cookies", "c")
	req := httptest.NewRequest("GET", "/api/v1/profile/work/export", nil)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/zip" ||
		w.Header().Get("Content-Disposition") != `attachment; filename=work.zip` {
		t.Fatalf("export: %d %v", w.Code, w.Header())
	}
	archive := w.Body.String()
	imp := func(query, body string) (int, string) {
		req := httptest.NewRequest("POST", "/api/v1/profile/import"+query, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/zip")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	if code, got := imp("?name=restored", archive); code != 200 ||
		got != `{"success":true,"profile":"restored","path":"`+dir("restored")+`"}` {
		t.Errorf("import: %d %s", code, got)
	}
	if b, err := os.ReadFile(filepath.Join(dir("restored"), "Default/Cookies")); err != nil || string(b) != "c" {
		t.Errorf("restored cookies: %q %v", b, err)
	}
	if code, got := imp("?name=restored", archive); code != 409 ||
		got != errBody("PROFILE_EXISTS", "Profile 'restored' already exists, use --force to replace it") {
		t.Errorf("import twice: %d %s", code, got)
	}
	if code, _ := imp("?name=restored&force=true", archive); code != 200 {
		t.Errorf("import force: %d", code)
	}
	// without ?name the archive top directory (work, it exists) is the name
	if code, got := imp("", archive); code != 409 ||
		got != errBody("PROFILE_EXISTS", "Profile 'work' already exists, use --force to replace it") {
		t.Errorf("import default name: %d %s", code, got)
	}
	var flat bytes.Buffer
	zw := zip.NewWriter(&flat)
	fw, _ := zw.Create("Default/Cookies")
	_, _ = fw.Write([]byte("c"))
	_ = zw.Close()
	if code, got := imp("", flat.String()); code != 400 ||
		got != errBody("INVALID_ARGUMENT", "name query parameter is required: the archive has no top directory") {
		t.Errorf("import flat without name: %d %s", code, got)
	}
	if code, _ := imp("?name=flat", flat.String()); code != 200 {
		t.Errorf("import flat: %d", code)
	}
	if code, _ := imp("?name=bad", "not a zip"); code != 400 {
		t.Errorf("import garbage: %d", code)
	}
	if code, _ := imp("?name=x&force=maybe", archive); code != 400 {
		t.Errorf("import bad force: %d", code)
	}
	expect(t, s, "GET", "/api/v1/profile/nope/export", "", 404,
		errBody("PROFILE_NOT_FOUND", "Profile 'nope' not found at "+dir("nope")))

	// a profile used by a live process is locked
	write("work", "profile.lock", strconv.Itoa(os.Getpid()))
	locked := errBody("PROFILE_LOCKED", "")
	for _, c := range [][3]string{
		{"POST", "/api/v1/profile/work/rename", `{"newName":"w3"}`}, {"POST", "/api/v1/profile/work/copy", `{"newName":"w3"}`},
		{"DELETE", "/api/v1/profile/work", ""}, {"POST", "/api/v1/profile/work/clear", `{"all":true}`},
		{"GET", "/api/v1/profile/work/export", ""},
	} {
		code, got := do(t, s, c[0], c[1], c[2])
		if code != 409 || !strings.HasPrefix(got, locked[:len(locked)-3]) {
			t.Errorf("%s %s: %d %s", c[0], c[1], code, got)
		}
	}
	if err := os.Remove(filepath.Join(dir("work"), "profile.lock")); err != nil {
		t.Fatal(err)
	}

	// delete
	expect(t, s, "DELETE", "/api/v1/profile/work", "", 200, `{"success":true,"profile":"work","deleted":"`+dir("work")+`"}`)
	expect(t, s, "DELETE", "/api/v1/profile/work", "", 404, errBody("PROFILE_NOT_FOUND", "Profile 'work' not found at "+dir("work")))
}

func TestFastAPIErrors(t *testing.T) {
	s, _ := newServer(t, nil)
	expect(t, s, "GET", "/nope", "", 404, `{"detail":"Not Found"}`)
	expect(t, s, "POST", "/health", "", 405, `{"detail":"Method Not Allowed"}`)
	expect(t, s, "POST", "/api/v1/profile/create", "", 422,
		`{"detail":[{"type":"missing","loc":["body"],"msg":"Field required","input":null}]}`)
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":5}`, 422,
		`{"detail":[{"type":"string_type","loc":["body","name"],"msg":"Input should be a valid string","input":5}]}`)
	expect(t, s, "POST", "/api/v1/session/x/pages/p/history", `{"direction":"up"}`, 422,
		`{"detail":[{"type":"string_pattern_mismatch","loc":["body","direction"],"msg":"String should match pattern '^(back|forward|reload)$'","input":"up","ctx":{"pattern":"^(back|forward|reload)$"}}]}`)
	expect(t, s, "POST", "/api/v1/session/x/pages/p/elements/click", `{"locator":{},"timeout":"5x"}`, 422,
		`{"detail":[{"type":"missing","loc":["body","locator","value"],"msg":"Field required","input":{}},`+
			`{"type":"int_parsing","loc":["body","timeout"],"msg":"Input should be a valid integer, unable to parse string as an integer","input":"5x"}]}`)
	expect(t, s, "GET", "/api/v1/session/x/pages/p/snapshot?timeout=a", "", 422,
		`{"detail":[{"type":"int_parsing","loc":["query","timeout"],"msg":"Input should be a valid integer, unable to parse string as an integer","input":"a"}]}`)
	expect(t, s, "GET", "/api/v1/session/x/pages/p/logs/bogus", "", 400,
		`{"success":false,"error":{"code":"INVALID_ARGUMENT","message":"kind must be console, network or dialogs"}}`)
	expect(t, s, "POST", "/api/v1/session/x/pages/p/elements/upload", `{"locator":{"value":"#f"},"files":["/nope"]}`, 400,
		`{"success":false,"error":{"code":"INVALID_ARGUMENT","message":"Files not found: /nope"}}`)
}

func TestBadJSON(t *testing.T) {
	s, _ := newServer(t, nil)
	jsonErr := func(pos int, msg string) string {
		return fmt.Sprintf(`{"detail":[{"type":"json_invalid","loc":["body",%d],"msg":"JSON decode error","input":{},"ctx":{"error":%q}}]}`, pos, msg)
	}
	for body, want := range map[string]string{
		`{bad`:          jsonErr(1, "Expecting property name enclosed in double quotes"),
		`{"name":"a" x`: jsonErr(12, "Expecting ',' delimiter"),
		`{"name":"a`:    jsonErr(8, "Unterminated string starting at"),
		`[1,]`:          jsonErr(3, "Expecting value"),
		`{"name":"\q"}`: jsonErr(9, `Invalid \escape`),
		`nul`:           jsonErr(0, "Expecting value"),
	} {
		expect(t, s, "POST", "/api/v1/profile/create", body, 422, want)
	}
	expect(t, s, "POST", "/api/v1/profile/create", "{\"name\":\"\xff\"}", 400, `{"detail":"There was an error parsing the body"}`)
	// FastAPI parses JSON only for a JSON content type, otherwise the body is a string
	for _, ct := range []string{"", "text/plain"} {
		code, got := do(t, s, "POST", "/api/v1/profile/create", `{"name":"a"}`, "Content-Type", ct)
		want := `{"detail":[{"type":"model_attributes_type","loc":["body"],"msg":"Input should be a valid dictionary or object to extract fields from","input":"{\"name\":\"a\"}"}]}`
		if code != 422 || got != want {
			t.Errorf("content type %q: got %d %s", ct, code, got)
		}
	}
	code, got := do(t, s, "POST", "/api/v1/profile/create", "\xef\xbb\xbf{\"name\":\".x\"}", "Content-Type", "application/vnd.x+json; charset=utf-8")
	if code != 400 || got != `{"detail":"Invalid profile name '.x': starts with '.'"}` {
		t.Errorf("BOM body: got %d %s", code, got)
	}
}

func TestProfileProxy(t *testing.T) {
	s, st := newServer(t, nil)
	base := "/api/v1/profile/work/proxy"
	expect(t, s, "POST", "/api/v1/profile/create", `{"name":"work"}`, 200,
		`{"success":true,"profile":"work","path":"`+filepath.Join(st.Profiles.Dir, "work")+`"}`)
	expect(t, s, "GET", base, "", 200, `{"success":true,"profile":"work","proxy":null}`)
	expect(t, s, "PUT", base, `{"proxy":"socks5://user:secret@h:1080"}`, 200,
		`{"success":true,"profile":"work","proxy":"socks5://user:***@h:1080"}`)
	code, got := do(t, s, "GET", base, "")
	if code != 200 || strings.Contains(got, "secret") || !strings.Contains(got, `"proxy":"socks5://user:***@h:1080"`) {
		t.Errorf("get: %d %s", code, got)
	}
	if code, got := do(t, s, "PUT", base, `{"proxy":"ftp://h:1"}`); code != 400 || !strings.Contains(got, `"INVALID_ARGUMENT"`) {
		t.Errorf("invalid url: %d %s", code, got)
	}
	expect(t, s, "PUT", base, `{}`, 422,
		`{"detail":[{"type":"missing","loc":["body","proxy"],"msg":"Field required","input":{}}]}`)

	lock := filepath.Join(st.Profiles.Dir, "work", "profile.lock")
	if err := os.WriteFile(lock, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"PUT", "DELETE"} {
		if code, got := do(t, s, m, base, `{"proxy":"socks5://h:1"}`); code != 409 || !strings.Contains(got, `"PROFILE_LOCKED"`) {
			t.Errorf("%s locked: %d %s", m, code, got)
		}
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}

	expect(t, s, "DELETE", base, "", 200, `{"success":true,"profile":"work","cleared":true}`)
	expect(t, s, "DELETE", base, "", 200, `{"success":true,"profile":"work","cleared":false}`)
	expect(t, s, "GET", base, "", 200, `{"success":true,"profile":"work","proxy":null}`)
	if code, got := do(t, s, "POST", base+"/test", ""); code != 400 || !strings.Contains(got, "has no proxy") {
		t.Errorf("test without proxy: %d %s", code, got)
	}
	for _, c := range [][2]string{{"GET", "/proxy"}, {"PUT", "/proxy"}, {"DELETE", "/proxy"}, {"POST", "/proxy/test"}} {
		if code, got := do(t, s, c[0], "/api/v1/profile/nope"+c[1], `{"proxy":"socks5://h:1"}`); code != 404 || !strings.Contains(got, `"PROFILE_NOT_FOUND"`) {
			t.Errorf("%s %s missing profile: %d %s", c[0], c[1], code, got)
		}
	}
}

func TestDocs(t *testing.T) {
	s, _ := newServer(t, nil)
	code, body := do(t, s, "GET", "/openapi.json", "")
	if code != 200 || strings.Contains(body, "\n") || !strings.HasPrefix(body, `{"openapi":"3.1.0","info":{"title":"autobrowser-client",`) {
		t.Fatalf("openapi.json: %d %.100s", code, body)
	}
	v, err := omap.ParseJSON([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if info, _ := v.(*omap.Map).Get("info"); omap.Marshal(info, -1) !=
		`{"title":"autobrowser-client","description":"HTTP API for stealth browser automation.","version":"1.2.3"}` {
		t.Fatalf("openapi info: %s", omap.Marshal(info, -1))
	}
	paths, _ := v.(*omap.Map).Get("paths")
	if _, ok := paths.(*omap.Map).Get("/health"); !ok {
		t.Fatal("no /health in openapi paths")
	}
	for _, p := range []string{"/docs", "/docs/oauth2-redirect", "/redoc"} {
		if code, body := do(t, s, "GET", p, ""); code != 200 || !strings.Contains(body, "<html") {
			t.Errorf("%s: %d", p, code)
		}
	}
}

func TestTokenAuth(t *testing.T) {
	s, _ := newServer(t, map[string]any{"api": map[string]any{"token": "test-secret"}})
	unauthorized := `{"success":false,"error":{"code":"UNAUTHORIZED","message":"Invalid or missing token"}}`
	for _, p := range []string{"/health", "/ready", "/docs", "/openapi.json"} {
		if code, _ := do(t, s, "GET", p, ""); code != 200 {
			t.Errorf("%s without token: %d", p, code)
		}
	}
	expect(t, s, "GET", "/api/v1/sessions", "", 401, unauthorized)
	expect(t, s, "GET", "/redoc", "", 401, unauthorized)
	if code, _ := do(t, s, "GET", "/api/v1/sessions", "", "Authorization", "Bearer test-secret"); code != 200 {
		t.Errorf("right token: %d", code)
	}
	if code, _ := do(t, s, "GET", "/api/v1/sessions", "", "Authorization", "Bearer wrong"); code != 401 {
		t.Errorf("wrong token: %d", code)
	}
}

// --- with a browser ---

const scriptPage = "data:text/html,<title>T</title><h1>Hello</h1>"

func browserSession(t *testing.T, s *Server) string {
	t.Helper()
	if os.Getenv(cloak.BinaryEnv) == "" {
		if m, _ := filepath.Glob(filepath.Join(cloak.CacheDir(), "chromium-*")); len(m) == 0 {
			t.Skip("cloakbrowser binary not available")
		}
	}
	code, body := do(t, s, "POST", "/api/v1/browser/start", `{"urls":["`+scriptPage+`"],"headless":true}`)
	if code != 200 {
		t.Fatalf("start: %d %s", code, body)
	}
	v, _ := omap.ParseJSON([]byte(body))
	sid, _ := v.(*omap.Map).Get("sessionId")
	return sid.(string)
}

func jsonGet(t *testing.T, body string, path ...any) any {
	t.Helper()
	v, err := omap.ParseJSON([]byte(body))
	if err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	for _, k := range path {
		switch k := k.(type) {
		case string:
			v, _ = v.(*omap.Map).Get(k)
		case int:
			v = v.([]any)[k]
		}
	}
	return v
}

func TestRunScript(t *testing.T) {
	s, _ := newServer(t, nil)
	sid := browserSession(t, s)
	url := "/api/v1/session/" + sid + "/script"
	code, body := do(t, s, "POST", url, `{"script":{"steps":[{"extract":"h1","as":"heading"},{"set":{"n":"${k}"}}]},"vars":{"k":5}}`)
	if code != 200 || jsonGet(t, body, "success") != true || jsonGet(t, body, "sessionId") != sid ||
		omap.Marshal(jsonGet(t, body, "vars"), -1) != `{"k":5,"heading":"Hello","n":5}` ||
		jsonGet(t, body, "steps", 1, "action") != "set" || jsonGet(t, body, "durationMs") == nil {
		t.Fatalf("script: %d %s", code, body)
	}
	if _, body := do(t, s, "POST", url, `{"script":"steps:\n  - assert: {text: Hello}\n"}`); jsonGet(t, body, "success") != true {
		t.Fatalf("yaml script: %s", body)
	}
	code, body = do(t, s, "POST", url, `{"script":{"steps":[{"fail":"boom"}]}}`)
	if code != 200 || jsonGet(t, body, "success") != false || jsonGet(t, body, "steps", 0, "error") != "boom" {
		t.Fatalf("failing script: %d %s", code, body)
	}
	for _, script := range []string{`{"steps":[{"bogus":1}]}`, `"steps: ["`, `"- not a mapping"`} {
		code, body := do(t, s, "POST", url, `{"script":`+script+`}`)
		if code != 400 || jsonGet(t, body, "error", "code") != "SCRIPT_VALIDATION_ERROR" {
			t.Errorf("invalid script %s: %d %s", script, code, body)
		}
	}
}

const chainPage = "data:text/html,<input id=q value=old><select id=s><option value=a>A</option><option value=b>B</option></select>" +
	`<button class=b onclick=\"document.title='clicked'\">1</button><button class=b>2</button>`

func TestActionChain(t *testing.T) {
	s, _ := newServer(t, nil)
	sid := browserSession(t, s)
	_, body := do(t, s, "GET", "/api/v1/session/"+sid+"/pages", "")
	pageID := jsonGet(t, body, "pages").(*omap.Map).Keys()[0]
	base := "/api/v1/session/" + sid + "/pages/" + pageID
	if code, body := do(t, s, "POST", base+"/navigate", `{"url":"`+chainPage+`"}`); code != 200 {
		t.Fatalf("navigate: %s", body)
	}
	steps := `[{"action":"find","locator":{"type":"css","value":"#q"}},
		{"action":"fill","locator":{"type":"css","value":"#q"},"value":"${not_a_var}","clearBefore":true},
		{"action":"select","locator":{"type":"css","value":"#s"},"option":"b"},
		{"action":"click","locator":{"type":"css","value":".b"}},
		{"action":"wait","locator":{"type":"css","value":"#q"},"state":"attached"},
		{"action":"wait","locator":{"type":"css","value":"#q"},"state":"visible"},
		{"action":"wait"},
		{"action":"mouse-move-random","endX":10,"endY":10,"steps":3,"durationMs":10},
		{"action":"bogus","stopOnError":false},
		{"action":"click","locator":{"type":"css","value":"#missing"},"timeout":300},
		{"action":"press","key":"Tab"}]`
	code, body := do(t, s, "POST", base+"/actions/run", `{"steps":`+steps+`}`)
	if code != 200 || jsonGet(t, body, "success") != false {
		t.Fatalf("chain: %d %s", code, body)
	}
	results := jsonGet(t, body, "results").([]any)
	var actions, oks []string
	for _, r := range results {
		a, _ := r.(*omap.Map).Get("action")
		ok, _ := r.(*omap.Map).Get("success")
		actions = append(actions, a.(string))
		oks = append(oks, omap.Marshal(ok, -1))
	}
	if strings.Join(actions, ",") != "find,fill,select,click,wait,wait,wait,mouse-move-random,bogus,click" ||
		strings.Join(oks, ",") != "true,true,true,true,true,true,true,true,false,false" {
		t.Fatalf("chain results: %s", body)
	}
	if omap.Marshal(jsonGet(t, body, "results", 0, "data", "found"), -1) != "1" ||
		omap.Marshal(jsonGet(t, body, "results", 2, "data"), -1) != `{"selected":["b"]}` ||
		omap.Marshal(jsonGet(t, body, "results", 7, "data"), -1) != `{"points":4}` ||
		jsonGet(t, body, "results", 8, "error") != "Unknown action: bogus" ||
		jsonGet(t, body, "results", 9, "error") != "Locator.click: Timeout 300ms exceeded.\nCall log:\n  - waiting for locator(\"#missing\").first\n" ||
		jsonGet(t, body, "results", 0, "durationMs") == nil {
		t.Fatalf("chain data: %s", body)
	}
	_, body = do(t, s, "POST", base+"/evaluate",
		`{"expression":"() => [document.title, document.querySelector('#q').value, document.querySelector('#s').value]"}`)
	if got := omap.Marshal(jsonGet(t, body, "result", "result"), -1); got != `["clicked","${not_a_var}","b"]` {
		t.Fatalf("page state: %s", body)
	}
}

// TestElementRoutes smoke-tests the routes the Python tests do not cover
// (their responses are compared with Python live).
func TestElementRoutes(t *testing.T) {
	s, _ := newServer(t, nil)
	sid := browserSession(t, s)
	_, body := do(t, s, "GET", "/api/v1/session/"+sid+"/pages", "")
	pageID := jsonGet(t, body, "pages").(*omap.Map).Keys()[0]
	base := "/api/v1/session/" + sid + "/pages/" + pageID
	page := "data:text/html,<title>T</title><form id=f><input id=q value=old><input id=cb type=checkbox></form>" +
		`<button id=go onclick=\"document.getElementById('out').textContent='hi'\">Go</button>` + "<p id=out></p><i class=x>1</i><i class=x>2</i>"
	if code, body := do(t, s, "POST", base+"/navigate", `{"url":"`+page+`"}`); code != 200 {
		t.Fatalf("navigate: %s", body)
	}
	loc := func(css string) string { return `{"locator":{"type":"css","value":"` + css + `"}` }
	for _, c := range []struct{ method, path, body, want string }{
		{"POST", "/elements/find", loc("#q") + "}", `"found":1`},
		{"POST", "/elements/find-all", loc(".x") + "}", `"found":2`},
		{"POST", "/elements/fill", loc("#q") + `,"value":"new"}`, `"success":true`},
		{"POST", "/elements/clear", loc("#q") + "}", `"success":true`},
		{"POST", "/elements/focus", loc("#q") + "}", `"success":true`},
		{"POST", "/elements/check", loc("#cb") + "}", `"success":true`},
		{"POST", "/elements/hover", loc("#go") + "}", `"success":true`},
		{"POST", "/elements/click", loc("#go") + "}", `"success":true`},
		{"POST", "/wait-text", `{"text":"hi"}`, `"success":true`},
		{"POST", "/elements/wait", loc("#out") + `,"state":"visible"}`, `"success":true`},
		{"POST", "/keyboard/press", `{"key":"Tab"}`, `"success":true`},
		{"POST", "/mouse/move", `{"x":10,"y":10,"steps":2}`, `"success":true`},
		{"POST", "/mouse/move-to", loc("#go") + "}", `"success":true`},
		{"POST", "/mouse/move-random", `{"startX":1,"startY":1,"endX":5,"endY":5,"steps":2,"durationMs":10}`, `"success":true`},
		{"POST", "/mouse/scroll", `{"deltaY":100}`, `"success":true`},
		{"POST", "/mouse/scroll-to", loc("#out") + "}", `"success":true`},
		{"POST", "/screenshot", loc("#go") + "}", `"success":true`},
		{"POST", "/forms/submit", loc("#f") + "}", `"success":true`},
		{"GET", "/../../content?fmt=text", "", `"success":true`},
		{"GET", "/../../cookies", "", `"success":true`},
		{"GET", "/../../headers", "", `"success":true`},
		{"POST", "/../../dialog-policy", `{"accept":true}`, `"success":true`},
	} {
		path := base + c.path
		if strings.HasPrefix(c.path, "/../../") {
			path = "/api/v1/session/" + sid + strings.TrimPrefix(c.path, "/../..")
		}
		if code, body := do(t, s, c.method, path, c.body); code != 200 || !strings.Contains(body, c.want) {
			t.Errorf("%s %s: %d %.300s", c.method, c.path, code, body)
		}
	}
}

func TestProfileCookies(t *testing.T) {
	s, st := newServer(t, nil)
	dir := func(n string) string { return filepath.Join(st.Profiles.Dir, n) }
	if err := os.MkdirAll(dir("work"), 0o755); err != nil {
		t.Fatal(err)
	}
	const file = "# Netscape HTTP Cookie File\n.example.com\tTRUE\t/\tFALSE\t0\tsid\tabc\n"
	errBody := func(code, msg string) string {
		return `{"success":false,"error":{"code":"` + code + `","message":"` + msg + `"}}`
	}
	const base = "/api/v1/profile/work/cookies"

	// bad arguments are answered before the profile is touched
	for _, c := range [][3]string{
		{"GET", "/api/v1/profile/nope/cookies?format=xml", ""},
		{"POST", "/api/v1/profile/nope/cookies?replace=maybe", file},
	} {
		if code, got := do(t, s, c[0], c[1], c[2]); code != 400 || !strings.Contains(got, `"INVALID_ARGUMENT"`) {
			t.Errorf("%s %s: %d %s", c[0], c[1], code, got)
		}
	}
	// missing profile and invalid name
	for _, c := range [][2]string{{"POST", file}, {"GET", ""}} {
		expect(t, s, c[0], "/api/v1/profile/nope/cookies", c[1], 404,
			errBody("PROFILE_NOT_FOUND", "Profile 'nope' not found at "+dir("nope")))
	}
	expect(t, s, "GET", "/api/v1/profile/nope/cookies/summary", "", 404,
		errBody("PROFILE_NOT_FOUND", "Profile 'nope' not found at "+dir("nope")))
	if code, got := do(t, s, "GET", "/api/v1/profile/.bad/cookies", ""); code != 400 || !strings.Contains(got, `"INVALID_ARGUMENT"`) {
		t.Errorf("invalid name: %d %s", code, got)
	}
	// the body is parsed before the browser starts
	if code, got := do(t, s, "POST", base, `[{"name":`); code != 400 || !strings.Contains(got, `"INVALID_ARGUMENT"`) {
		t.Errorf("unparsable body: %d %s", code, got)
	}
	if code, got := do(t, s, "POST", base, "just some text\n"); code != 400 || !strings.Contains(got, "Unknown cookie file format") {
		t.Errorf("garbage body: %d %s", code, got)
	}
	// a profile used by a live process is locked
	if err := os.WriteFile(filepath.Join(dir("work"), "profile.lock"), []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{
		{"POST", base, file}, {"GET", base, ""}, {"GET", base + "?format=netscape", ""}, {"GET", base + "/summary", ""},
	} {
		if code, got := do(t, s, c[0], c[1], c[2]); code != 409 || !strings.Contains(got, `"PROFILE_LOCKED"`) {
			t.Errorf("%s %s: %d %s", c[0], c[1], code, got)
		}
	}
}
