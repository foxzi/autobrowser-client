package browser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtensionArgs(t *testing.T) {
	profile := t.TempDir()
	if got := extensionArgs("clearcote", []string{"--a"}, profile); len(got) != 1 {
		t.Errorf("no extensions: %v", got)
	}
	ext := filepath.Join(profile, "extensions", "one")
	os.MkdirAll(ext, 0o755)
	os.WriteFile(filepath.Join(ext, "manifest.json"), []byte(`{"name": "One"}`), 0o644)
	got := strings.Join(extensionArgs("clearcote", []string{"--a"}, profile), " ")
	if got != "--a --load-extension="+ext+" --disable-extensions-except="+ext {
		t.Errorf("clearcote: %s", got)
	}
	if got := extensionArgs("chrome", []string{"--a"}, profile); len(got) != 1 {
		t.Errorf("chrome: %v", got)
	}
}
