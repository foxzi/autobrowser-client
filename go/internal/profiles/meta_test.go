package profiles

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

const secretURL = "socks5://user:s3cret@proxy.example:1080"

func TestProxySetReadClear(t *testing.T) {
	root := t.TempDir()
	dir := makeProfile(t, root, "p")
	if u, err := ReadProxy(dir); u != "" || err != nil {
		t.Fatalf("no file: %q %v", u, err)
	}
	if err := SetProxy(root, "p", secretURL); err != nil {
		t.Fatal(err)
	}
	if u, err := ReadProxy(dir); u != secretURL || err != nil {
		t.Fatalf("read: %q %v", u, err)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(filepath.Join(dir, MetaFile)); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("mode: %v %v", fi, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, LockFilename)); err == nil {
		t.Error("lock left")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".profile-*")); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
	// other keys survive, the proxy is replaced
	write(t, filepath.Join(dir, MetaFile), `{"proxy": "http://old:1", "note": "keep"}`)
	if err := SetProxy(root, "p", "socks5h://h:1"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, MetaFile)); !strings.Contains(string(data), `"note": "keep"`) {
		t.Errorf("other key lost: %s", data)
	}
	cleared, err := ClearProxy(root, "p")
	if err != nil || !cleared {
		t.Fatalf("clear: %v %v", cleared, err)
	}
	if _, err := os.Stat(filepath.Join(dir, MetaFile)); err != nil {
		t.Error("file with other keys removed")
	}
	os.Remove(filepath.Join(dir, MetaFile))
	if err := SetProxy(root, "p", secretURL); err != nil {
		t.Fatal(err)
	}
	if cleared, err := ClearProxy(root, "p"); err != nil || !cleared {
		t.Fatalf("clear: %v %v", cleared, err)
	}
	if _, err := os.Stat(filepath.Join(dir, MetaFile)); err == nil {
		t.Error("empty file left")
	}
	if cleared, err := ClearProxy(root, "p"); err != nil || cleared {
		t.Errorf("second clear: %v %v", cleared, err)
	}
}

func TestProxyInvalidAndLocked(t *testing.T) {
	root := t.TempDir()
	dir := makeProfile(t, root, "p")
	for _, bad := range []string{"", "ftp://h:1", "socks5://", "socks5://h:abc", "not a url", "h:1080"} {
		wantCode(t, SetProxy(root, "p", bad), apperr.InvalidArgument)
	}
	for _, ok := range []string{"socks5://h:1", "socks5h://u:p@h:1", "http://h:3128", "//h:1080"} {
		if err := SetProxy(root, "p", ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	wantCode(t, SetProxy(root, "missing", "socks5://h:1"), apperr.ProfileNotFound)
	lockAlive(t, dir)
	wantCode(t, SetProxy(root, "p", secretURL), apperr.ProfileLocked)
	_, err := ClearProxy(root, "p")
	wantCode(t, err, apperr.ProfileLocked)
	if u, _ := ReadProxy(dir); u != "//h:1080" {
		t.Errorf("changed while locked: %q", u)
	}
	write(t, filepath.Join(dir, MetaFile), "{")
	if _, err := ReadProxy(dir); err == nil {
		t.Error("broken file accepted")
	}
}

func TestListInfoMaskProxy(t *testing.T) {
	root := t.TempDir()
	makeProfile(t, root, "a")
	makeProfile(t, root, "b")
	if err := SetProxy(root, "b", secretURL); err != nil {
		t.Fatal(err)
	}
	list := List(root)
	if v, _ := list[0].(*omap.Map).Get("proxy"); v != nil {
		t.Errorf("a: %v", v)
	}
	if v, _ := list[1].(*omap.Map).Get("proxy"); v != "socks5://user:***@proxy.example:1080" {
		t.Errorf("b: %v", v)
	}
	info, err := Info(root, "b")
	if err != nil {
		t.Fatal(err)
	}
	got := omap.Marshal(info, 0)
	if !strings.Contains(got, `"proxy": "socks5://user:***@proxy.example:1080"`) || strings.Contains(got, "s3cret") {
		t.Errorf("info: %s", got)
	}
}

func exportMeta(t *testing.T, root string, withSecrets bool) (string, os.FileMode) {
	t.Helper()
	var buf bytes.Buffer
	if _, err := Export(root, "p", &buf, withSecrets); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == "p/"+MetaFile {
			rc, _ := f.Open()
			defer rc.Close()
			data, _ := io.ReadAll(rc)
			return string(data), f.Mode().Perm()
		}
	}
	t.Fatal("profile.json not exported")
	return "", 0
}

func TestExportProxySecrets(t *testing.T) {
	root := t.TempDir()
	dir := makeProfile(t, root, "p")
	if err := SetProxy(root, "p", secretURL); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, MetaFile), `{"proxy": "`+secretURL+`", "note": "keep"}`)
	got, _ := exportMeta(t, root, false)
	if strings.Contains(got, "s3cret") || strings.Contains(got, "user") ||
		!strings.Contains(got, `"proxy": "socks5://proxy.example:1080"`) || !strings.Contains(got, `"note": "keep"`) {
		t.Errorf("without secrets: %s", got)
	}
	got, _ = exportMeta(t, root, true)
	if !strings.Contains(got, secretURL) {
		t.Errorf("with secrets: %s", got)
	}
	if u, _ := ReadProxy(dir); u != secretURL {
		t.Errorf("source changed: %q", u)
	}
}

func TestCopyImportKeepProxy(t *testing.T) {
	root := t.TempDir()
	makeProfile(t, root, "p")
	if err := SetProxy(root, "p", secretURL); err != nil {
		t.Fatal(err)
	}
	dst, err := Copy(root, "p", "c")
	if err != nil {
		t.Fatal(err)
	}
	if u, _ := ReadProxy(dst); u != secretURL {
		t.Errorf("copy: %q", u)
	}
	zipPath := filepath.Join(t.TempDir(), "p.zip")
	f, _ := os.Create(zipPath)
	if _, err := Export(root, "p", f, true); err != nil {
		t.Fatal(err)
	}
	f.Close()
	dir, err := Import(root, zipPath, "restored", false)
	if err != nil {
		t.Fatal(err)
	}
	if u, _ := ReadProxy(dir); u != secretURL {
		t.Errorf("import: %q", u)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(filepath.Join(dir, MetaFile)); fi.Mode().Perm() != 0o600 {
			t.Errorf("imported mode %v", fi.Mode())
		}
	}
}
