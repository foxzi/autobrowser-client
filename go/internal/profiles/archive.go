package profiles

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
)

// Import limits: the total uncompressed size and the number of entries of an
// archive (vars so tests can lower them).
var (
	MaxImportBytes   int64 = 2 << 30
	MaxImportEntries       = 100000
)

// Export writes the profile as a zip with the top directory <name>/, without
// runtime files and caches (fingerprint.json and extensions are kept). The
// proxy user and password of profile.json are left out unless withSecrets. The
// profile is locked while it is read. It returns the number of files.
func Export(profilesDir, name string, w io.Writer, withSecrets bool) (int, error) {
	dir, lock, err := lockExisting(profilesDir, name)
	if err != nil {
		return 0, err
	}
	defer lock.Release()
	zw := zip.NewWriter(w)
	files := 0
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if skipOnCopy(rel, d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(fi)
		if err != nil {
			return err
		}
		h.Name = name + "/" + rel
		if d.IsDir() {
			h.Name += "/"
			_, err = zw.CreateHeader(h)
			return err
		}
		h.Method = zip.Deflate
		out, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		files++
		if rel == MetaFile && !withSecrets {
			data, err := publicMeta(dir)
			if err != nil {
				return err
			}
			_, err = out.Write(data)
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		return 0, err
	}
	return files, zw.Close()
}

func importError(msg string) error {
	return apperr.Invalid("Invalid profile archive: " + msg)
}

// archiveRoot returns the single top directory shared by all entries, or ""
// when the profile files lie at the archive root.
func archiveRoot(files []*zip.File) string {
	root := ""
	for _, f := range files {
		top, rest, _ := strings.Cut(f.Name, "/")
		if root != "" && top != root {
			return ""
		}
		if rest == "" && !f.FileInfo().IsDir() {
			return ""
		}
		root = top
	}
	if root == "Default" || root == "extensions" {
		return ""
	}
	return root
}

// TopDir returns the single top directory of the archive, or "" when it has
// none or cannot be read.
func TopDir(zipPath string) string {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return ""
	}
	defer zr.Close()
	return archiveRoot(zr.File)
}

// looksLikeProfile reports whether a directory holds anything a profile has.
func looksLikeProfile(dir string) bool {
	for _, n := range []string{"Default", "Local State", fingerprintFile, "extensions"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			return true
		}
	}
	return false
}

// Import unpacks a profile zip made by Export (or any zip of a user-data dir)
// as the profile name; an empty name is the archive's top directory or its
// file name. Absolute paths, '..', symlinks and archives over MaxImportBytes
// or MaxImportEntries are rejected. An existing profile is replaced only with
// force, and only when no session uses it.
func Import(profilesDir, zipPath, name string, force bool) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", importError(err.Error())
	}
	defer zr.Close()
	if len(zr.File) > MaxImportEntries {
		return "", importError(fmt.Sprintf("more than %d entries", MaxImportEntries))
	}
	root := archiveRoot(zr.File)
	if name == "" {
		name = root
		if name == "" {
			name = strings.TrimSuffix(filepath.Base(zipPath), filepath.Ext(zipPath))
		}
	}
	dst, err := Path(profilesDir, name)
	if err != nil {
		return "", err
	}
	_, statErr := os.Lstat(dst)
	exists := statErr == nil
	if exists && !force {
		return "", apperr.New(apperr.ProfileExists, fmt.Sprintf("Profile '%s' already exists, use --force to replace it", name))
	}
	if err := os.MkdirAll(profilesDir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(profilesDir, ".import-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if err := extract(zr.File, root, tmp); err != nil {
		return "", err
	}
	if !looksLikeProfile(tmp) {
		return "", importError("no Default, Local State, fingerprint.json or extensions inside")
	}
	if exists {
		_, lock, err := lockExisting(profilesDir, name)
		if err != nil {
			return "", err
		}
		err = os.RemoveAll(dst)
		lock.Release()
		if err != nil {
			return "", err
		}
	}
	return dst, os.Rename(tmp, dst)
}

func extract(files []*zip.File, root, dir string) error {
	budget := MaxImportBytes
	for _, f := range files {
		rel := f.Name
		if root != "" {
			if f.Name == root || f.Name == root+"/" {
				continue
			}
			rel = strings.TrimPrefix(rel, root+"/")
		}
		rel = strings.TrimSuffix(rel, "/")
		if strings.Contains(f.Name, `\`) || path.IsAbs(f.Name) || !filepath.IsLocal(filepath.FromSlash(rel)) {
			return importError(fmt.Sprintf("unsafe path %q", f.Name))
		}
		mode := f.Mode()
		if mode&fs.ModeType&^fs.ModeDir != 0 {
			return importError(fmt.Sprintf("%q is not a regular file or a directory", f.Name))
		}
		if runtimeFiles[rel] {
			continue
		}
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if mode.IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		perm := fs.FileMode(0o644)
		if rel == MetaFile {
			perm = 0o600
		}
		n, err := extractFile(f, target, perm, budget)
		if err != nil {
			return err
		}
		budget -= n
	}
	return nil
}

// extractFile writes one entry, reading at most budget bytes whatever the
// header claims.
func extractFile(f *zip.File, target string, perm fs.FileMode, budget int64) (int64, error) {
	in, err := f.Open()
	if err != nil {
		return 0, importError(err.Error())
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, io.LimitReader(in, budget+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return n, importError(err.Error())
	}
	if n > budget {
		return n, importError(fmt.Sprintf("uncompressed size over %d bytes", MaxImportBytes))
	}
	_ = os.Chtimes(target, f.Modified, f.Modified)
	return n, nil
}
