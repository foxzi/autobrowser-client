package profiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/extensions"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

// fingerprintFile is fingerprint.File (the fingerprint package imports
// scenario, which imports this package).
const fingerprintFile = "fingerprint.json"

// runtimeFiles exist only while Chromium or autobrowser runs with the
// profile; they are never copied or exported.
var runtimeFiles = map[string]bool{
	LockFilename: true, "DevToolsActivePort": true,
	"SingletonLock": true, "SingletonSocket": true, "SingletonCookie": true,
}

// Chromium files of the user-data dir, relative to the profile directory
// (checked against Chromium 151 / clearcote; older builds keep cookies in
// Default/Network).
var (
	cookieFiles = []string{"Default/Cookies", "Default/Cookies-journal",
		"Default/Network/Cookies", "Default/Network/Cookies-journal"}
	cacheFiles = []string{"Default/Cache", "Default/Code Cache", "Default/GPUCache",
		"Default/DawnCache", "Default/DawnGraphiteCache", "Default/DawnWebGPUCache",
		"Default/Service Worker/CacheStorage", "Default/Service Worker/ScriptCache", "Default/Shared Dictionary/cache",
		"GPUCache", "GPUPersistentCache", "ShaderCache", "GrShaderCache", "GraphiteDawnCache",
		"Crashpad", "BrowserMetrics", "component_crx_cache", "extensions_crx_cache"}
	storageFiles = []string{"Default/Local Storage", "Default/Session Storage", "Default/IndexedDB",
		"Default/Service Worker", "Default/File System", "Default/WebStorage", "Default/SharedStorage",
		"Default/databases", "Default/blob_storage"}
	historyFiles = []string{"Default/History", "Default/History-journal", "Default/Visited Links",
		"Default/Top Sites", "Default/Top Sites-journal", "Default/Favicons", "Default/Favicons-journal",
		"Default/Shortcuts", "Default/Shortcuts-journal", "Default/Network Action Predictor",
		"Default/Network Action Predictor-journal", "Default/Sessions"}
)

// ClearKinds are the groups `profile clear` accepts, in order.
var ClearKinds = []string{"cookies", "cache", "storage", "history"}

var clearFiles = map[string][]string{"cookies": cookieFiles, "cache": cacheFiles,
	"storage": storageFiles, "history": historyFiles}

func isCache(rel string) bool {
	for _, c := range cacheFiles {
		if rel == c || strings.HasPrefix(rel, c+"/") {
			return true
		}
	}
	return false
}

// skipOnCopy reports whether a file is left out of a copy or an export:
// runtime files, caches and anything that is not a regular file or a directory
// (Chromium's Singleton* symlinks).
func skipOnCopy(rel string, d fs.DirEntry) bool {
	if runtimeFiles[rel] || isCache(rel) {
		return true
	}
	return !d.IsDir() && !d.Type().IsRegular()
}

// Path validates the name and returns <profilesDir>/<name>.
func Path(profilesDir, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return filepath.Join(profilesDir, name), nil
}

func existsError(name string) error {
	return apperr.New(apperr.ProfileExists, fmt.Sprintf("Profile '%s' already exists", name))
}

// newDir validates a name for a new profile and returns its path; the
// profile must not exist.
func newDir(profilesDir, name string) (string, error) {
	dir, err := Path(profilesDir, name)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(dir); err == nil {
		return "", existsError(name)
	}
	return dir, nil
}

// LockedBy returns the PID of the live process holding the profile lock, or 0.
func LockedBy(dir string) int {
	l := NewLock(dir)
	if pid, ok := l.readHolderPID(); ok && pidAlive(pid) {
		return pid
	}
	return 0
}

// lockExisting checks the profile exists and takes its lock so that no
// session starts while it changes; a lock of a live process is PROFILE_LOCKED.
func lockExisting(profilesDir, name string) (string, *Lock, error) {
	dir, err := CheckExists(profilesDir, name)
	if err != nil {
		return "", nil, err
	}
	l := NewLock(dir)
	if err := l.Acquire(); err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) && ae.Code == apperr.BrowserStartFailed {
			return "", nil, apperr.New(apperr.ProfileLocked, ae.Message+"; stop the session that uses it first")
		}
		return "", nil, err
	}
	return dir, l, nil
}

// Create makes an empty profile directory.
func Create(profilesDir, name string) (string, error) {
	dir, err := newDir(profilesDir, name)
	if err != nil {
		return "", err
	}
	return dir, os.MkdirAll(dir, 0o755)
}

// summary is the list entry of a profile: size and last change of its files.
func summary(dir, name string) *omap.Map {
	var size int64
	var mod time.Time
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			if d.Type().IsRegular() {
				size += fi.Size()
			}
			if fi.ModTime().After(mod) {
				mod = fi.ModTime()
			}
		}
		return nil
	})
	var locked any
	if pid := LockedBy(dir); pid != 0 {
		locked = pid
	}
	return omap.New("name", name, "path", dir, "sizeBytes", size, "lockedBy", locked,
		"extensions", len(extensions.List(dir)), "proxy", maskedProxy(dir), "modified", mod.UTC().Format(time.RFC3339))
}

// List returns the summaries of all profiles sorted by name; directories
// with names that are not valid profile names are skipped.
func List(profilesDir string) []any {
	entries, _ := os.ReadDir(profilesDir)
	var names []string
	for _, e := range entries {
		if st, err := os.Stat(filepath.Join(profilesDir, e.Name())); err == nil && st.IsDir() && ValidateName(e.Name()) == nil {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := []any{}
	for _, n := range names {
		out = append(out, summary(filepath.Join(profilesDir, n), n))
	}
	return out
}

// Info is the summary plus the fingerprint (seed and WebGL GPU) and the
// extension list.
func Info(profilesDir, name string) (*omap.Map, error) {
	dir, err := CheckExists(profilesDir, name)
	if err != nil {
		return nil, err
	}
	m := summary(dir, name)
	var fp any
	if data, err := os.ReadFile(filepath.Join(dir, fingerprintFile)); err == nil {
		var f struct {
			Seed                       int
			WebglVendor, WebglRenderer string
		}
		if json.Unmarshal(data, &f) == nil {
			fp = omap.New("seed", f.Seed, "webglVendor", f.WebglVendor, "webglRenderer", f.WebglRenderer)
		}
	}
	m.Set("fingerprint", fp)
	exts := []any{}
	for _, x := range extensions.List(dir) {
		exts = append(exts, omap.New("name", x.Name, "title", x.Title, "version", x.Version))
	}
	m.Set("extensions", exts)
	return m, nil
}

// Rename renames a profile that no session uses.
func Rename(profilesDir, oldName, newName string) (string, error) {
	dst, err := newDir(profilesDir, newName)
	if err != nil {
		return "", err
	}
	src, lock, err := lockExisting(profilesDir, oldName)
	if err != nil {
		return "", err
	}
	defer lock.Release()
	if err := os.Rename(src, dst); err != nil {
		return "", err
	}
	// the lock file moved with the directory
	_ = os.Remove(filepath.Join(dst, LockFilename))
	return dst, nil
}

// Copy copies a profile without its runtime files, caches and
// fingerprint.json: the copy gets a new fingerprint at its first start, so two
// profiles never share one.
func Copy(profilesDir, srcName, dstName string) (string, error) {
	dst, err := newDir(profilesDir, dstName)
	if err != nil {
		return "", err
	}
	src, lock, err := lockExisting(profilesDir, srcName)
	if err != nil {
		return "", err
	}
	defer lock.Release()
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		rel = filepath.ToSlash(rel)
		if rel != "." && (skipOnCopy(rel, d) || rel == fingerprintFile) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chtimes(dst, fi.ModTime(), fi.ModTime())
}

// Delete removes a profile that no session uses.
func Delete(profilesDir, name string) (string, error) {
	dir, lock, err := lockExisting(profilesDir, name)
	if err != nil {
		return "", err
	}
	defer lock.Release()
	return dir, os.RemoveAll(dir)
}

// Clear removes the Chromium files of the given kinds (ClearKinds) and returns
// the removed paths relative to the profile directory. fingerprint.json,
// extensions and tabs.json stay.
func Clear(profilesDir, name string, kinds []string) ([]string, error) {
	dir, lock, err := lockExisting(profilesDir, name)
	if err != nil {
		return nil, err
	}
	defer lock.Release()
	removed := []string{}
	for _, k := range kinds {
		files, ok := clearFiles[k]
		if !ok {
			return nil, apperr.Invalid(fmt.Sprintf("Unknown kind '%s', use %s", k, strings.Join(ClearKinds, ", ")))
		}
		for _, f := range files {
			p := filepath.Join(dir, filepath.FromSlash(f))
			if _, err := os.Lstat(p); err != nil {
				continue
			}
			if err := os.RemoveAll(p); err != nil {
				return removed, err
			}
			removed = append(removed, f)
		}
	}
	return removed, nil
}
