package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileCookiesUsage(t *testing.T) {
	t.Setenv("AUTOBROWSER_PROFILE_DIR", t.TempDir())
	for _, args := range [][]string{
		{"profile", "cookies"},
		{"profile", "cookies", "bogus", "work"},
		{"profile", "cookies", "import"},
		{"profile", "cookies", "import", "work"},
		{"profile", "cookies", "import", "work", "f", "extra"},
		{"profile", "cookies", "list"},
		{"profile", "cookies", "list", "work", "--domain"},
		{"profile", "cookies", "list", "work", "--bogus"},
		{"profile", "cookies", "export", "work", "--format", "xml"},
		{"profile", "cookies", "export", "--format=xml", "work"},
		{"profile", "cookies", "export", "work", "a", "b"},
	} {
		if code, _, errText := run(args...); code != 2 {
			t.Errorf("%v: %d %s", args, code, errText)
		}
	}
}

func TestProfileCookiesImportErrors(t *testing.T) {
	t.Setenv("AUTOBROWSER_PROFILE_DIR", t.TempDir())
	file := filepath.Join(t.TempDir(), "c.json")
	os.WriteFile(file, []byte("[{"), 0o644)
	if code, _, errText := run("profile", "cookies", "import", "work", file); code != 1 || !strings.Contains(errText, "PROFILE_NOT_FOUND") {
		t.Errorf("missing profile: %d %s", code, errText)
	}
	run("profile", "create", "work")
	if code, _, errText := run("profile", "cookies", "import", "work", "--domain", "x.test", file); code != 1 || !strings.Contains(errText, "INVALID_ARGUMENT") {
		t.Errorf("broken file: %d %s", code, errText)
	}
	if code, _, errText := run("profile", "cookies", "import", "work", file+".none"); code != 1 || !strings.Contains(errText, "Cannot read") {
		t.Errorf("missing file: %d %s", code, errText)
	}
}
