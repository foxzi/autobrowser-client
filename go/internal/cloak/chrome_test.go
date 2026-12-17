package cloak

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestChromeCandidates(t *testing.T) {
	mac := chromeCandidates("darwin", "/Users/u")
	if mac[0] != "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ||
		mac[3] != "/Users/u/Applications/Chromium.app/Contents/MacOS/Chromium" {
		t.Errorf("darwin: %q", mac)
	}
	if got := chromeCandidates("linux", ""); got[0] != "google-chrome" || len(got) != 4 {
		t.Errorf("linux: %q", got)
	}
}

func TestFindChromeInPath(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("PATH lookup is the Linux branch")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if _, err := FindChrome(); err == nil || !strings.Contains(err.Error(), "browser.executablePath") {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "chromium")
	os.WriteFile(bin, nil, 0o755)
	if got, err := FindChrome(); err != nil || got != bin {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := EnsureEngineBinary("chrome", ""); err != nil || got != bin {
		t.Fatalf("%q %v", got, err)
	}
	other := filepath.Join(t.TempDir(), "my-chrome")
	os.WriteFile(other, nil, 0o755)
	if got, err := EnsureEngineBinary("chrome", other); err != nil || got != other {
		t.Fatalf("executablePath: %q %v", got, err)
	}
}
