package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Main(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestVersion(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}, {"-V"}} {
		if code, out, _ := run(args...); code != 0 || out != Version+"\n" {
			t.Errorf("%v: %d %q", args, code, out)
		}
	}
}

func TestShowConfig(t *testing.T) {
	for _, k := range []string{"ENGINE", "HEADLESS"} {
		t.Setenv("AUTOBROWSER_BROWSER_"+k, "")
		os.Unsetenv("AUTOBROWSER_BROWSER_" + k)
	}
	t.Setenv("AUTOBROWSER_HEADLESS", "")
	os.Unsetenv("AUTOBROWSER_HEADLESS")
	path := filepath.Join(t.TempDir(), "c.yaml")
	os.WriteFile(path, []byte("api: {port: 9999}\n"), 0o644)
	code, out, _ := run("show-config", "--config", path)
	if code != 0 || !strings.HasPrefix(out, "{\n  \"browser\": {") || !strings.Contains(out, `"port": 9999`) {
		t.Fatalf("%d %s", code, out)
	}
	code, _, errText := run("show-config", "-c", filepath.Join(t.TempDir(), "none.yaml"))
	if code != 1 || !strings.HasPrefix(errText, `{"success": false, "error": {"code": "CONFIG_ERROR"`) {
		t.Fatalf("%d %s", code, errText)
	}
}

func TestUsageErrors(t *testing.T) {
	if code, _, _ := run("nope"); code != 2 {
		t.Errorf("unknown command: %d", code)
	}
	if code, _, _ := run("show-config", "--bogus"); code != 2 {
		t.Errorf("bad flag: %d", code)
	}
	if code, _, _ := run("version", "extra"); code != 2 {
		t.Errorf("extra arg: %d", code)
	}
}

func TestExtensionCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AUTOBROWSER_PROFILE_DIR", dir)
	src := filepath.Join(t.TempDir(), "ext")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "manifest.json"), []byte(`{"name": "Test Ext", "version": "1"}`), 0o644)
	if code, out, errText := run("extension", "add", "work", src); code != 0 || !strings.Contains(out, "'test-ext'") {
		t.Fatalf("add: %d %s %s", code, out, errText)
	}
	if code, out, _ := run("extension", "list", "work"); code != 0 || out != "test-ext\t1\tTest Ext\n" {
		t.Fatalf("list: %d %q", code, out)
	}
	if code, _, _ := run("extension", "list", "missing"); code != 1 {
		t.Errorf("missing profile: %d", code)
	}
	if code, _, errText := run("extension", "add", "../escape", src); code != 1 || !strings.Contains(errText, "Invalid profile name") {
		t.Errorf("escaping profile: %d %s", code, errText)
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "escape")); err == nil {
		t.Error("profile created outside profiles.dir")
	}
	if code, _, _ := run("extension", "remove", "work"); code != 2 {
		t.Errorf("missing NAME: %d", code)
	}
	if code, _, _ := run("extension", "bogus", "work"); code != 2 {
		t.Errorf("bad subcommand: %d", code)
	}
	if code, _, _ := run("extension", "remove", "work", "test-ext"); code != 0 {
		t.Errorf("remove: %d", code)
	}
}

func TestProfileCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AUTOBROWSER_PROFILE_DIR", dir)
	if code, out, errText := run("profile", "create", "work"); code != 0 || !strings.Contains(out, `"profile": "work"`) {
		t.Fatalf("create: %d %s %s", code, out, errText)
	}
	os.WriteFile(filepath.Join(dir, "work", "Local State"), []byte("{}"), 0o644)
	os.MkdirAll(filepath.Join(dir, "work", "Default", "Cache"), 0o755)
	os.WriteFile(filepath.Join(dir, "work", "Default", "Cookies"), []byte("c"), 0o644)
	if code, _, errText := run("profile", "create", "work"); code != 1 || !strings.Contains(errText, "PROFILE_EXISTS") {
		t.Errorf("create twice: %d %s", code, errText)
	}
	if code, out, _ := run("profile", "list"); code != 0 || !strings.Contains(out, `"name": "work"`) {
		t.Errorf("list: %d %s", code, out)
	}
	if code, out, _ := run("profile", "info", "work"); code != 0 || !strings.Contains(out, `"fingerprint": null`) {
		t.Errorf("info: %d %s", code, out)
	}
	if code, out, _ := run("profile", "copy", "work", "copy"); code != 0 || !strings.Contains(out, "new fingerprint") {
		t.Errorf("copy: %d %s", code, out)
	}
	if code, out, _ := run("profile", "clear", "copy", "--cookies"); code != 0 || !strings.Contains(out, `"Default/Cookies"`) {
		t.Errorf("clear: %d %s", code, out)
	}
	if code, _, _ := run("profile", "clear", "copy"); code != 2 {
		t.Errorf("clear without kind: %d", code)
	}
	zipPath := filepath.Join(t.TempDir(), "w.zip")
	if code, out, errText := run("profile", "export", "work", zipPath); code != 0 || !strings.Contains(out, `"files": 2`) {
		t.Errorf("export: %d %s %s", code, out, errText)
	}
	if code, out, errText := run("profile", "import", zipPath, "restored"); code != 0 || !strings.Contains(out, `"profile": "restored"`) {
		t.Errorf("import: %d %s %s", code, out, errText)
	}
	if code, _, _ := run("profile", "rename", "restored", "renamed"); code != 0 {
		t.Errorf("rename: %d", code)
	}
	defer func(tty func() bool, in io.Reader) { stdinIsTTY, stdin = tty, in }(stdinIsTTY, stdin)
	stdinIsTTY = func() bool { return false }
	if code, _, errText := run("profile", "delete", "renamed"); code != 2 || !strings.Contains(errText, "--yes") {
		t.Errorf("delete without --yes: %d %s", code, errText)
	}
	stdinIsTTY, stdin = func() bool { return true }, strings.NewReader("n\n")
	if code, _, _ := run("profile", "delete", "renamed"); code != 1 {
		t.Errorf("delete answered no: %d", code)
	}
	stdin = strings.NewReader("y\n")
	if code, _, _ := run("profile", "delete", "renamed"); code != 0 {
		t.Errorf("delete answered yes: %d", code)
	}
	if code, _, _ := run("profile", "delete", "copy", "--yes"); code != 0 {
		t.Errorf("delete --yes: %d", code)
	}
	if code, _, _ := run("profile", "bogus"); code != 2 {
		t.Errorf("bad subcommand: %d", code)
	}
	if code, _, _ := run("profile", "rename", "work"); code != 2 {
		t.Errorf("missing NEW: %d", code)
	}
}
