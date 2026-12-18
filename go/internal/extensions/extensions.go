// Package extensions manages the unpacked Chrome extensions of a profile:
// <profile>/extensions/<name>/ with a manifest.json, loaded with
// --load-extension when a session starts with the profile.
package extensions

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
)

// Dir is the extensions folder inside a profile directory.
const Dir = "extensions"

// Extension is one installed extension.
type Extension struct {
	Name, Path, Title, Version string
}

type manifest struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	DefaultLocale string `json:"default_locale"`
}

func readManifest(dir string) (manifest, error) {
	var m manifest
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, err
	}
	if err := unmarshal(data, &m); err != nil {
		return m, err
	}
	// a localized name "__MSG_key__" comes from _locales/<default_locale>/messages.json
	if key, ok := strings.CutPrefix(m.Name, "__MSG_"); ok && strings.HasSuffix(key, "__") && m.DefaultLocale != "" {
		var msgs map[string]struct{ Message string }
		if data, err := os.ReadFile(filepath.Join(dir, "_locales", m.DefaultLocale, "messages.json")); err == nil && unmarshal(data, &msgs) == nil {
			key = strings.TrimSuffix(key, "__")
			for k, v := range msgs {
				if strings.EqualFold(k, key) {
					m.Name = v.Message
				}
			}
		}
	}
	return m, nil
}

// unmarshal is json.Unmarshal that skips a UTF-8 BOM.
func unmarshal(data []byte, v any) error {
	return json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), v)
}

// List returns the extensions of the profile directory sorted by name.
// Subdirectories without a readable manifest.json are skipped with a warning.
func List(profileDir string) []Extension {
	entries, err := os.ReadDir(filepath.Join(profileDir, Dir))
	if err != nil {
		return nil
	}
	var out []Extension
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path, err := filepath.Abs(filepath.Join(profileDir, Dir, e.Name()))
		if err != nil {
			continue
		}
		m, err := readManifest(path)
		if err != nil {
			slog.Warn(fmt.Sprintf("Skipping extension %s: no valid manifest.json (%v)", path, err))
			continue
		}
		if strings.Contains(path, ",") {
			slog.Warn(fmt.Sprintf("Skipping extension %s: the path contains a comma", path))
			continue
		}
		out = append(out, Extension{Name: e.Name(), Path: path, Title: m.Name, Version: m.Version})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

const (
	loadFlag   = "--load-extension"
	exceptFlag = "--disable-extensions-except"
)

// MergeArgs adds --load-extension and --disable-extensions-except with the
// paths to the user launch args, merged with the values of those flags the
// user already set.
func MergeArgs(args, paths []string) []string {
	if len(paths) == 0 {
		return args
	}
	var load, except, out []string
	for _, a := range args {
		key, val, _ := strings.Cut(a, "=")
		switch key {
		case loadFlag:
			load = appendNew(load, strings.Split(val, ",")...)
		case exceptFlag:
			except = appendNew(except, strings.Split(val, ",")...)
		default:
			out = append(out, a)
		}
	}
	load = appendNew(load, paths...)
	except = appendNew(except, load...)
	return append(out, loadFlag+"="+strings.Join(load, ","), exceptFlag+"="+strings.Join(except, ","))
}

func appendNew(list []string, items ...string) []string {
	for _, it := range items {
		if it != "" && !contains(list, it) {
			list = append(list, it)
		}
	}
	return list
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

var storeID = regexp.MustCompile(`^[a-p]{32}$`)

// storeIDOf returns the Web Store ID of an ID or a Web Store URL.
func storeIDOf(source string) string {
	if storeID.MatchString(source) {
		return source
	}
	if strings.HasPrefix(source, "https://chromewebstore.google.com/") ||
		strings.HasPrefix(source, "https://chrome.google.com/webstore/") {
		path, _, _ := strings.Cut(source, "?")
		parts := strings.Split(strings.TrimRight(path, "/"), "/")
		if last := parts[len(parts)-1]; storeID.MatchString(last) {
			return last
		}
	}
	return ""
}

// StoreURL is the CRX download URL of a Web Store extension.
var StoreURL = "https://clients2.google.com/service/update2/crx?response=redirect" +
	"&prodversion=140.0&acceptformat=crx2,crx3&x=id%3D{id}%26uc"

// Add installs an extension into the profile directory from an unpacked
// directory, a .crx file, a Web Store ID or a Web Store URL. An extension with
// the same name is replaced.
func Add(profileDir, source string) (Extension, error) {
	root := filepath.Join(profileDir, Dir)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Extension{}, err
	}
	tmp, err := os.MkdirTemp(root, ".add-")
	if err != nil {
		return Extension{}, err
	}
	defer os.RemoveAll(tmp)

	fallback := strings.TrimSuffix(filepath.Base(source), ".crx")
	id := storeIDOf(source)
	switch st, statErr := os.Stat(source); {
	case statErr == nil && st.IsDir():
		err = os.CopyFS(tmp, os.DirFS(source))
	case statErr == nil:
		var data []byte
		if data, err = os.ReadFile(source); err == nil {
			err = UnpackCRX(data, tmp)
		}
	case id != "":
		var data []byte
		if data, err = download(strings.ReplaceAll(StoreURL, "{id}", id)); err == nil {
			err = UnpackCRX(data, tmp)
		}
	default:
		return Extension{}, apperr.Invalid(fmt.Sprintf(
			"Extension source '%s' is not a directory, a .crx file or a Web Store ID/URL", source))
	}
	if err != nil {
		return Extension{}, apperr.Invalid(fmt.Sprintf("Cannot add extension from '%s': %v", source, err))
	}
	m, err := readManifest(tmp)
	if err != nil {
		return Extension{}, apperr.Invalid(fmt.Sprintf("Extension from '%s' has no valid manifest.json: %v", source, err))
	}
	name := id
	if name == "" {
		if name = sanitize(m.Name); name == "" {
			name = sanitize(fallback)
		}
	}
	if name == "" {
		return Extension{}, apperr.Invalid(fmt.Sprintf("Cannot derive an extension name from '%s'", source))
	}
	dst := filepath.Join(root, name)
	if err := os.RemoveAll(dst); err != nil {
		return Extension{}, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return Extension{}, err
	}
	if err := os.Chmod(dst, 0o755); err != nil { // MkdirTemp makes it 0700
		return Extension{}, err
	}
	abs, _ := filepath.Abs(dst)
	return Extension{Name: name, Path: abs, Title: m.Name, Version: m.Version}, nil
}

// Remove deletes the named extension from the profile directory.
func Remove(profileDir, name string) error {
	dir := filepath.Join(profileDir, Dir, name)
	if !filepath.IsLocal(name) || strings.ContainsAny(name, `/\`) {
		return apperr.Invalid(fmt.Sprintf("Invalid extension name '%s'", name))
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return apperr.Invalid(fmt.Sprintf("Extension '%s' not found in %s", name, filepath.Join(profileDir, Dir)))
	}
	return os.RemoveAll(dir)
}

var unsafeChars = regexp.MustCompile(`[^a-z0-9._-]+`)

// sanitize makes a folder name from an extension name.
func sanitize(s string) string {
	return strings.Trim(unsafeChars.ReplaceAllString(strings.ToLower(s), "-"), "-.")
}

func download(url string) ([]byte, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20))
	if err == nil && len(data) == 0 {
		err = fmt.Errorf("download failed: empty response (unknown extension ID?)")
	}
	return data, err
}

// UnpackCRX extracts a CRX2/CRX3 file (or a plain zip) into dst. Entries
// escaping dst are rejected; _metadata/ is dropped because Chrome refuses
// unpacked extensions with names starting with "_".
func UnpackCRX(data []byte, dst string) error {
	if bytes.HasPrefix(data, []byte("Cr24")) {
		if len(data) < 16 {
			return fmt.Errorf("truncated CRX header")
		}
		var start uint64
		switch v := binary.LittleEndian.Uint32(data[4:8]); v {
		case 2:
			start = 16 + uint64(binary.LittleEndian.Uint32(data[8:12])) + uint64(binary.LittleEndian.Uint32(data[12:16]))
		case 3:
			start = 12 + uint64(binary.LittleEndian.Uint32(data[8:12]))
		default:
			return fmt.Errorf("unsupported CRX version %d", v)
		}
		if start > uint64(len(data)) {
			return fmt.Errorf("truncated CRX header")
		}
		data = data[start:]
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("unsafe path in archive: %s", f.Name)
		}
		if name == "_metadata" || strings.HasPrefix(name, "_metadata"+string(filepath.Separator)) {
			continue
		}
		path := filepath.Join(dst, name)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := extract(f, path); err != nil {
			return err
		}
	}
	return nil
}

func extract(f *zip.File, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
