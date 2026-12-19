package profiles

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

func wantCode(t *testing.T, err error, code apperr.Code) {
	t.Helper()
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != code {
		t.Fatalf("expected %s, got %v", code, err)
	}
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// makeProfile builds a profile with cookies, storage, a cache, a fingerprint
// and an extension.
func makeProfile(t *testing.T, root, name string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	for _, f := range []string{"Default/Cookies", "Default/Local Storage/leveldb/000003.log",
		"Default/History", "Default/Cache/Cache_Data/data_0", "Default/Code Cache/js/index",
		"GrShaderCache/data_0", "Default/Shared Dictionary/cache/index", "Local State", "tabs.json"} {
		write(t, filepath.Join(dir, f), f)
	}
	write(t, filepath.Join(dir, fingerprintFile), `{"seed": 42, "webglVendor": "V", "webglRenderer": "R"}`)
	write(t, filepath.Join(dir, "extensions/ext/manifest.json"), `{"name": "Ext", "version": "2"}`)
	return dir
}

func lockAlive(t *testing.T, dir string) {
	t.Helper()
	write(t, filepath.Join(dir, LockFilename), strconv.Itoa(os.Getpid()))
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func TestCreateListInfo(t *testing.T) {
	root := t.TempDir()
	if _, err := Create(root, "a"); err != nil {
		t.Fatal(err)
	}
	_, err := Create(root, "a")
	wantCode(t, err, apperr.ProfileExists)
	_, err = Create(root, "../a")
	wantCode(t, err, apperr.InvalidArgument)
	dir := makeProfile(t, root, "b")
	os.MkdirAll(filepath.Join(root, ".import-x"), 0o755)
	list := List(root)
	if len(list) != 2 {
		t.Fatalf("list: %s", omap.Marshal(list, 0))
	}
	b := list[1].(*omap.Map)
	if v, _ := b.Get("extensions"); v != 1 {
		t.Errorf("extensions: %v", v)
	}
	if v, _ := b.Get("lockedBy"); v != nil {
		t.Errorf("lockedBy: %v", v)
	}
	lockAlive(t, dir)
	info, err := Info(root, "b")
	if err != nil {
		t.Fatal(err)
	}
	got := omap.Marshal(info, 0)
	for _, want := range []string{`"lockedBy": ` + strconv.Itoa(os.Getpid()), `"seed": 42`, `"webglRenderer": "R"`, `"name": "ext"`} {
		if !strings.Contains(got, want) {
			t.Errorf("info %s lacks %s", got, want)
		}
	}
	_, err = Info(root, "missing")
	wantCode(t, err, apperr.ProfileNotFound)
}

func TestLockedRefused(t *testing.T) {
	root := t.TempDir()
	dir := makeProfile(t, root, "p")
	lockAlive(t, dir)
	_, err := Rename(root, "p", "q")
	wantCode(t, err, apperr.ProfileLocked)
	_, err = Copy(root, "p", "q")
	wantCode(t, err, apperr.ProfileLocked)
	_, err = Delete(root, "p")
	wantCode(t, err, apperr.ProfileLocked)
	_, err = Clear(root, "p", []string{"cookies"})
	wantCode(t, err, apperr.ProfileLocked)
	_, err = Export(root, "p", &bytes.Buffer{}, false)
	wantCode(t, err, apperr.ProfileLocked)
	if _, err := os.Stat(filepath.Join(dir, "Default/Cookies")); err != nil {
		t.Error("locked profile changed")
	}
	if _, err := os.Stat(filepath.Join(root, "q")); err == nil {
		t.Error("copy created while locked")
	}
}

func TestRenameCopyDelete(t *testing.T) {
	root := t.TempDir()
	makeProfile(t, root, "p")
	write(t, filepath.Join(root, "p", LockFilename), strconv.Itoa(deadPID(t)))
	if _, err := Rename(root, "p", "q"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "q", LockFilename)); err == nil {
		t.Error("lock file left after rename")
	}
	makeProfile(t, root, "taken")
	_, err := Rename(root, "q", "taken")
	wantCode(t, err, apperr.ProfileExists)
	if _, err := Copy(root, "q", "c"); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(files(t, filepath.Join(root, "c")), ",")
	want := "Default/Cookies,Default/History,Default/Local Storage/leveldb/000003.log,Local State,extensions/ext/manifest.json,tabs.json"
	if got != want {
		t.Errorf("copy files:\n%s\nwant\n%s", got, want)
	}
	if _, err := os.Stat(filepath.Join(root, "q", LockFilename)); err == nil {
		t.Error("source lock left after copy")
	}
	if _, err := Delete(root, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "c")); err == nil {
		t.Error("not deleted")
	}
	_, err = Delete(root, "c")
	wantCode(t, err, apperr.ProfileNotFound)
}

func TestClear(t *testing.T) {
	root := t.TempDir()
	dir := makeProfile(t, root, "p")
	removed, err := Clear(root, "p", []string{"cookies"})
	if err != nil || strings.Join(removed, ",") != "Default/Cookies" {
		t.Fatalf("cookies: %v %v", removed, err)
	}
	if _, err := Clear(root, "p", ClearKinds); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(files(t, dir), ",")
	if got != "Local State,extensions/ext/manifest.json,fingerprint.json,tabs.json" {
		t.Errorf("after clear all: %s", got)
	}
	_, err = Clear(root, "p", []string{"bogus"})
	wantCode(t, err, apperr.InvalidArgument)
}

func TestExportImport(t *testing.T) {
	root := t.TempDir()
	makeProfile(t, root, "p")
	zipPath := filepath.Join(t.TempDir(), "backup.zip")
	f, _ := os.Create(zipPath)
	n, err := Export(root, "p", f, false)
	f.Close()
	if err != nil || n != 7 {
		t.Fatalf("export: %d %v", n, err)
	}
	zr, _ := zip.OpenReader(zipPath)
	for _, e := range zr.File {
		if strings.Contains(e.Name, "Cache") || strings.Contains(e.Name, LockFilename) || !strings.HasPrefix(e.Name, "p/") {
			t.Errorf("unexpected entry %s", e.Name)
		}
	}
	zr.Close()
	_, err = Import(root, zipPath, "", false)
	wantCode(t, err, apperr.ProfileExists)
	dir, err := Import(root, zipPath, "restored", false)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(files(t, dir), ",")
	want := "Default/Cookies,Default/History,Default/Local Storage/leveldb/000003.log,Local State,extensions/ext/manifest.json,fingerprint.json,tabs.json"
	if got != want {
		t.Errorf("imported:\n%s\nwant\n%s", got, want)
	}
	lockAlive(t, dir)
	_, err = Import(root, zipPath, "restored", true)
	wantCode(t, err, apperr.ProfileLocked)
	os.Remove(filepath.Join(dir, LockFilename))
	if _, err := Import(root, zipPath, "restored", true); err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(root, ".import-*")); len(left) != 0 {
		t.Errorf("temp dirs left: %v", left)
	}
}

type entry struct {
	name, data string
	mode       os.FileMode
}

func makeZip(t *testing.T, entries ...entry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "in.zip")
	f, _ := os.Create(path)
	zw := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		h.SetMode(e.mode | 0o644)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(e.data))
	}
	zw.Close()
	f.Close()
	return path
}

func TestImportRejects(t *testing.T) {
	root := t.TempDir()
	ok := entry{"x/Local State", "{}", 0}
	for name, z := range map[string]string{
		"zip slip":      makeZip(t, ok, entry{"x/../../evil", "e", 0}),
		"absolute":      makeZip(t, entry{"/etc/evil", "e", 0}, ok),
		"backslash":     makeZip(t, ok, entry{`x/..\..\evil`, "e", 0}),
		"symlink":       makeZip(t, ok, entry{"x/link", "/etc/passwd", os.ModeSymlink}),
		"not a profile": makeZip(t, entry{"x/readme.txt", "hi", 0}),
	} {
		_, err := Import(root, z, "", false)
		wantCode(t, err, apperr.InvalidArgument)
		if _, err := os.Stat(filepath.Join(root, "x")); err == nil {
			t.Errorf("%s: profile created", name)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "evil")); err == nil {
		t.Error("file written outside")
	}

	big := makeZip(t, ok, entry{"x/Default/big", strings.Repeat("a", 1000), 0})
	defer func(b int64, n int) { MaxImportBytes, MaxImportEntries = b, n }(MaxImportBytes, MaxImportEntries)
	MaxImportBytes = 500
	_, err := Import(root, big, "", false)
	wantCode(t, err, apperr.InvalidArgument)
	MaxImportBytes, MaxImportEntries = 1<<20, 1
	_, err = Import(root, big, "", false)
	wantCode(t, err, apperr.InvalidArgument)
	MaxImportEntries = 10
	if dir, err := Import(root, big, "", false); err != nil || filepath.Base(dir) != "x" {
		t.Fatalf("import: %s %v", dir, err)
	}
	// files at the archive root: the name comes from the file name
	flat := makeZip(t, entry{"Local State", "{}", 0}, entry{"profile.lock", "1", 0})
	dir, err := Import(root, flat, "", false)
	if err != nil || filepath.Base(dir) != "in" {
		t.Fatalf("flat: %s %v", dir, err)
	}
	if _, err := os.Stat(filepath.Join(dir, LockFilename)); err == nil {
		t.Error("profile.lock imported")
	}
}
