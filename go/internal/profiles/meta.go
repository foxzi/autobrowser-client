package profiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/proxy"
)

// MetaFile holds the settings of a profile: {"proxy": "socks5://user:pass@host:port"}.
// The password is stored in plain text, so the file is 0600.
const MetaFile = "profile.json"

// readMeta returns the keys of profile.json; a missing file is an empty map.
func readMeta(dir string) (map[string]any, error) {
	data, err := os.ReadFile(filepath.Join(dir, MetaFile))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := map[string]any{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, apperr.Config(fmt.Sprintf("Invalid %s in %s: %s", MetaFile, dir, err))
	}
	return m, nil
}

// writeMeta writes profile.json atomically with mode 0600; no keys remove it.
func writeMeta(dir string, m map[string]any) error {
	path := filepath.Join(dir, MetaFile)
	if len(m) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".profile-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// ReadProxy is the proxy URL of the profile directory; "" when there is none.
func ReadProxy(dir string) (string, error) {
	m, err := readMeta(dir)
	if err != nil {
		return "", err
	}
	u, _ := m["proxy"].(string)
	return u, nil
}

// SetProxy stores the proxy URL (socks5, socks5h or http) in the profile; the
// profile must not be used by a session.
func SetProxy(profilesDir, name, url string) error {
	if _, err := proxy.ParseChecked(url); err != nil {
		return err
	}
	dir, lock, err := lockExisting(profilesDir, name)
	if err != nil {
		return err
	}
	defer lock.Release()
	m, err := readMeta(dir)
	if err != nil {
		return err
	}
	m["proxy"] = url
	return writeMeta(dir, m)
}

// ClearProxy removes the proxy of the profile and reports whether there was
// one; the profile must not be used by a session.
func ClearProxy(profilesDir, name string) (bool, error) {
	dir, lock, err := lockExisting(profilesDir, name)
	if err != nil {
		return false, err
	}
	defer lock.Release()
	m, err := readMeta(dir)
	if err != nil {
		return false, err
	}
	if _, ok := m["proxy"]; !ok {
		return false, nil
	}
	delete(m, "proxy")
	return true, writeMeta(dir, m)
}

// maskedProxy is the profile proxy with the password hidden, nil when none.
func maskedProxy(dir string) any {
	if u, err := ReadProxy(dir); err == nil && u != "" {
		return proxy.Mask(u)
	}
	return nil
}

// publicMeta is profile.json without the proxy user and password, for export.
func publicMeta(dir string) ([]byte, error) {
	m, err := readMeta(dir)
	if err != nil {
		return nil, err
	}
	if u, ok := m["proxy"].(string); ok {
		m["proxy"] = proxy.StripCredentials(u)
	}
	data, err := json.MarshalIndent(m, "", "  ")
	return append(data, '\n'), err
}
