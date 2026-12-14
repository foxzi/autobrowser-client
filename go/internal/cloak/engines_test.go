package cloak

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ulikunitz/xz"
)

const engineArchiveName = "fake-1.0-linux-x64.tar.xz"

func engineExe() string {
	if runtime.GOOS == "windows" {
		return "chrome.exe"
	}
	return "chrome"
}

// tarXz builds a .tar.xz with one top directory holding the browser binary.
func tarXz(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	xw, err := xz.NewWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(xw)
	tw.WriteHeader(&tar.Header{Name: "fake/", Mode: 0o755, Typeflag: tar.TypeDir})
	tw.WriteHeader(&tar.Header{Name: "fake/" + engineExe(), Mode: 0o644, Typeflag: tar.TypeReg, Size: 3})
	tw.Write([]byte("bin"))
	tw.Close()
	xw.Close()
	return buf.Bytes()
}

// fakeEngine pins a "clearcote" release served by httptest. sums is the
// checksum file body as a function of the archive sha256 (nil: no checksum file).
func fakeEngine(t *testing.T, pinned string, sums func(sha string) string) (cache string, hits *atomic.Int32) {
	t.Helper()
	data := tarXz(t)
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	if pinned == "" {
		pinned = sha
	}
	hits = new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + engineArchiveName:
			hits.Add(1)
			w.Write(data)
		case "/SHA256SUMS.txt":
			if sums == nil {
				http.NotFound(w, r)
				return
			}
			fmt.Fprint(w, sums(sha))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cache = t.TempDir()
	oldSpec, oldDir, oldTag := engineSpecs["clearcote"], enginesCacheDir, engineTag
	t.Cleanup(func() { engineSpecs["clearcote"], enginesCacheDir, engineTag = oldSpec, oldDir, oldTag })
	spec := &engineSpec{
		version: "1.0",
		base:    srv.URL,
		assets:  map[string]engineAsset{"linux-x64": {engineArchiveName, pinned}},
	}
	if sums != nil {
		spec.checksums = "SHA256SUMS.txt"
	}
	engineSpecs["clearcote"] = spec
	enginesCacheDir = func() string { return cache }
	engineTag = func() string { return "linux-x64" }
	return cache, hits
}

func TestEnsureEngineBinaryDownloadsAndCaches(t *testing.T) {
	cache, hits := fakeEngine(t, "", func(sha string) string { return sha + "  " + engineArchiveName + "\n" })
	want := filepath.Join(cache, "clearcote-1.0", engineExe())
	for i := 0; i < 2; i++ {
		got, err := EnsureEngineBinary("clearcote", "")
		if err != nil || got != want {
			t.Fatalf("call %d: %q %v", i, got, err)
		}
	}
	if b, _ := os.ReadFile(want); string(b) != "bin" {
		t.Errorf("binary content %q", b)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(want); st.Mode()&0o111 == 0 {
			t.Errorf("binary is not executable: %v", st.Mode())
		}
	}
	if hits.Load() != 1 {
		t.Errorf("archive downloaded %d times", hits.Load())
	}
	if m, _ := filepath.Glob(filepath.Join(cache, "download-*")); len(m) != 0 {
		t.Errorf("temp dirs left: %v", m)
	}
}

func TestEnsureEngineBinaryWithoutChecksumsFile(t *testing.T) {
	fakeEngine(t, "", nil)
	if _, err := EnsureEngineBinary("clearcote", ""); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureEngineBinaryWrongPinnedSha(t *testing.T) {
	cache, _ := fakeEngine(t, strings.Repeat("0", 64), nil)
	if _, err := EnsureEngineBinary("clearcote", ""); err == nil || !strings.Contains(err.Error(), "Checksum verification failed") {
		t.Fatal(err)
	}
	if exists(filepath.Join(cache, "clearcote-1.0")) {
		t.Error("nothing must be installed after a failed check")
	}
}

func TestEnsureEngineBinaryUpstreamChecksums(t *testing.T) {
	other := strings.Repeat("a", 64)
	fakeEngine(t, "", func(string) string { return other + "  " + engineArchiveName + "\n" })
	_, err := EnsureEngineBinary("clearcote", "")
	if err == nil || !strings.Contains(err.Error(), "differs from pinned") {
		t.Fatalf("mismatch: %v", err)
	}

	fakeEngine(t, "", func(sha string) string { return sha + "  other.tar.xz\n" })
	_, err = EnsureEngineBinary("clearcote", "")
	if err == nil || !strings.Contains(err.Error(), "is not listed in the upstream checksums") {
		t.Fatalf("not listed: %v", err)
	}
}

func TestEnsureEngineBinaryExecutablePath(t *testing.T) {
	_, hits := fakeEngine(t, "", nil)
	bin := filepath.Join(t.TempDir(), "mybrowser")
	os.WriteFile(bin, nil, 0o755)
	if got, err := EnsureEngineBinary("clearcote", bin); err != nil || got != bin {
		t.Fatalf("%q %v", got, err)
	}
	_, err := EnsureEngineBinary("clearcote", bin+"-missing")
	if err == nil || !strings.Contains(err.Error(), "browser.executablePath does not exist: "+bin+"-missing") {
		t.Fatal(err)
	}
	if hits.Load() != 0 {
		t.Error("nothing must be downloaded")
	}
}

func TestEnsureEngineBinaryUnavailablePlatform(t *testing.T) {
	fakeEngine(t, "", nil)
	engineTag = func() string { return "darwin-arm64" }
	_, err := EnsureEngineBinary("clearcote", "")
	want := "clearcote is not available for darwin-arm64; set browser.executablePath to a local build"
	if err == nil || err.Error() != want {
		t.Fatal(err)
	}
}

func TestEngineSpecsPinned(t *testing.T) {
	for name, spec := range engineSpecs {
		for tag, a := range spec.assets {
			if len(a.sha) != 64 || !strings.HasPrefix(spec.base, "https://") {
				t.Errorf("%s %s: %+v", name, tag, a)
			}
		}
	}
	if len(engineSpecs["clearcote"].assets) != 3 || len(engineSpecs["fingerprint-chromium"].assets) != 2 {
		t.Error("unexpected asset tables")
	}
}
