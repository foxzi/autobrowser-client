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

func TestProfileProxyUsage(t *testing.T) {
	t.Setenv("AUTOBROWSER_PROFILE_DIR", t.TempDir())
	for _, args := range [][]string{
		{"profile", "proxy"},
		{"profile", "proxy", "bogus", "work"},
		{"profile", "proxy", "set"},
		{"profile", "proxy", "set", "work"},
		{"profile", "proxy", "set", "work", "socks5://h:1", "extra"},
		{"profile", "proxy", "show"},
		{"profile", "proxy", "clear"},
		{"profile", "proxy", "test"},
		{"profile", "proxy", "test", "work", "--bogus"},
	} {
		if code, _, errText := run(args...); code != 2 {
			t.Errorf("%v: %d %s", args, code, errText)
		}
	}
}

func TestProfileProxyCommands(t *testing.T) {
	t.Setenv("AUTOBROWSER_PROFILE_DIR", t.TempDir())
	if code, _, errText := run("profile", "proxy", "show", "work"); code != 1 || !strings.Contains(errText, "PROFILE_NOT_FOUND") {
		t.Errorf("missing profile: %d %s", code, errText)
	}
	run("profile", "create", "work")
	if code, _, errText := run("profile", "proxy", "set", "work", "ftp://h:1"); code != 1 || !strings.Contains(errText, "INVALID_ARGUMENT") {
		t.Errorf("bad url: %d %s", code, errText)
	}
	code, out, errText := run("profile", "proxy", "set", "work", "socks5h://user:s3cret@h:1080")
	if code != 0 || !strings.Contains(out, `"proxy": "socks5h://user:***@h:1080"`) || strings.Contains(out, "s3cret") {
		t.Errorf("set: %d %s %s", code, out, errText)
	}
	code, out, _ = run("profile", "proxy", "show", "work")
	if code != 0 || !strings.Contains(out, `"proxy": "socks5h://user:***@h:1080"`) || !strings.Contains(out, `"source": "profile"`) {
		t.Errorf("show: %d %s", code, out)
	}
	if _, out, _ = run("profile", "list"); !strings.Contains(out, `"proxy": "socks5h://user:***@h:1080"`) {
		t.Errorf("list: %s", out)
	}
	if code, out, _ = run("profile", "proxy", "clear", "work"); code != 0 || !strings.Contains(out, `"cleared": true`) {
		t.Errorf("clear: %d %s", code, out)
	}
	if code, out, _ = run("profile", "proxy", "clear", "work"); code != 0 || !strings.Contains(out, `"cleared": false`) {
		t.Errorf("clear again: %d %s", code, out)
	}
	if code, out, _ = run("profile", "proxy", "show", "work"); code != 0 || !strings.Contains(out, `"proxy": null`) {
		t.Errorf("show none: %d %s", code, out)
	}
	if code, _, errText = run("profile", "proxy", "test", "work"); code != 1 || !strings.Contains(errText, "INVALID_ARGUMENT") {
		t.Errorf("test without proxy: %d %s", code, errText)
	}
}
