package extensions

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func le32(n int) []byte { return binary.LittleEndian.AppendUint32(nil, uint32(n)) }

const testManifest = `{"manifest_version": 3, "name": "My Ext!", "version": "1.2"}`

func TestUnpackCRX(t *testing.T) {
	z := zipOf(t, map[string]string{"manifest.json": testManifest, "js/a.js": "x", "_metadata/verified_contents.json": "{}"})
	crx3 := append(append(append([]byte("Cr24"), le32(3)...), le32(5)...), append([]byte("hdr!!"), z...)...)
	crx2 := append(append(append(append([]byte("Cr24"), le32(2)...), le32(2)...), le32(3)...), append([]byte("kkSSS"), z...)...)
	for name, data := range map[string][]byte{"crx3": crx3, "crx2": crx2, "zip": z} {
		dst := t.TempDir()
		if err := UnpackCRX(data, dst); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if b, _ := os.ReadFile(filepath.Join(dst, "js", "a.js")); string(b) != "x" {
			t.Errorf("%s: js/a.js = %q", name, b)
		}
		if _, err := os.Stat(filepath.Join(dst, "_metadata")); err == nil {
			t.Errorf("%s: _metadata kept", name)
		}
	}
	if err := UnpackCRX(append(append([]byte("Cr24"), le32(3)...), le32(1000)...), t.TempDir()); err == nil {
		t.Error("truncated header accepted")
	}
	if err := UnpackCRX(append(append([]byte("Cr24"), le32(4)...), le32(0)...), t.TempDir()); err == nil {
		t.Error("CRX4 accepted")
	}
}

func TestUnpackCRXRejectsTraversal(t *testing.T) {
	for _, bad := range []string{"../evil.js", "a/../../evil.js", "/abs.js"} {
		parent := t.TempDir()
		dst := filepath.Join(parent, "out")
		err := UnpackCRX(zipOf(t, map[string]string{"manifest.json": testManifest, bad: "x"}), dst)
		if err == nil || !strings.Contains(err.Error(), "unsafe path") {
			t.Errorf("%s: %v", bad, err)
		}
		if _, err := os.Stat(filepath.Join(parent, "evil.js")); err == nil {
			t.Errorf("%s: written outside", bad)
		}
	}
}

func TestMergeArgs(t *testing.T) {
	if got := MergeArgs([]string{"--a"}, nil); !reflect.DeepEqual(got, []string{"--a"}) {
		t.Errorf("no paths: %v", got)
	}
	got := MergeArgs([]string{"--load-extension=/u", "--a", "--disable-extensions-except=/v,/u"}, []string{"/p", "/u"})
	want := []string{"--a", "--load-extension=/u,/p", "--disable-extensions-except=/v,/u,/p"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestListAddRemove(t *testing.T) {
	profile := t.TempDir()
	src := filepath.Join(t.TempDir(), "src")
	os.MkdirAll(filepath.Join(src, "js"), 0o755)
	os.WriteFile(filepath.Join(src, "manifest.json"), []byte(testManifest), 0o644)
	os.WriteFile(filepath.Join(src, "js", "a.js"), []byte("x"), 0o644)
	x, err := Add(profile, src)
	if err != nil || x.Name != "my-ext" || x.Version != "1.2" {
		t.Fatalf("%+v %v", x, err)
	}
	os.MkdirAll(filepath.Join(profile, Dir, "broken"), 0o755) // no manifest: skipped
	loc := filepath.Join(profile, Dir, "loc")
	os.MkdirAll(filepath.Join(loc, "_locales", "en"), 0o755)
	os.WriteFile(filepath.Join(loc, "manifest.json"), []byte(`{"name": "__MSG_extName__", "default_locale": "en", "version": "2"}`), 0o644)
	os.WriteFile(filepath.Join(loc, "_locales", "en", "messages.json"), []byte(`{"extname": {"message": "Localized"}}`), 0o644)
	list := List(profile)
	if len(list) != 2 || list[0].Name != "loc" || list[0].Title != "Localized" || list[1].Name != "my-ext" ||
		!filepath.IsAbs(list[1].Path) {
		t.Fatalf("%+v", list)
	}
	if b, _ := os.ReadFile(filepath.Join(list[1].Path, "js", "a.js")); string(b) != "x" {
		t.Errorf("not copied: %q", b)
	}
	if err := Remove(profile, "../x"); err == nil {
		t.Error("traversal name accepted")
	}
	if err := Remove(profile, "my-ext"); err != nil || len(List(profile)) != 1 {
		t.Errorf("remove: %v %+v", err, List(profile))
	}
	if _, err := Add(profile, "not-a-source"); err == nil {
		t.Error("bad source accepted")
	}
}

func TestStoreIDOf(t *testing.T) {
	id := "ddkjiahejlhfcafbddmgiahcphecmpfh"
	for in, want := range map[string]string{
		id: id,
		"https://chromewebstore.google.com/detail/ublock-origin-lite/" + id: id,
		"https://chrome.google.com/webstore/detail/x/" + id + "?hl=en":      id,
		"https://example.com/" + id:                                         "",
		"ddkjiahejlhfcafbddmgiahcphecmpfz":                                  "",
	} {
		if got := storeIDOf(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}
