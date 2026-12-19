// Package profilecookies imports, exports and lists the cookies of a profile
// through a headless browser session; the CLI and the HTTP API share it.
package profilecookies

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/browser"
	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/cookies"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/profiles"
)

// session starts a headless session with the profile; closing it makes
// Chromium write the cookies to disk.
func session(s *config.Settings, name string) (*browser.Session, error) {
	dir, err := profiles.CheckExists(s.Profiles.Dir, name)
	if err != nil {
		return nil, err
	}
	if pid := profiles.LockedBy(dir); pid != 0 {
		return nil, apperr.New(apperr.ProfileLocked,
			fmt.Sprintf("Profile '%s' is locked by PID %d; stop the session that uses it first", name, pid))
	}
	headless := true
	return browser.Start(s, browser.Options{Profile: name, Headless: &headless})
}

func skipMaps(skipped []cookies.Skip) []any {
	out := []any{}
	for _, k := range skipped {
		out = append(out, omap.New("name", k.Name, "domain", k.Domain, "line", k.Line, "reason", k.Reason))
	}
	return out
}

// Import puts the cookies of data (any supported format) into the profile.
// label names the source in a parse error. The profile is checked and the
// data parsed before the browser starts.
func Import(s *config.Settings, name string, data []byte, label, domain string, replace bool) (*omap.Map, error) {
	if _, err := profiles.CheckExists(s.Profiles.Dir, name); err != nil {
		return nil, err
	}
	list, origins, skipped, format, err := cookies.Parse(data)
	if err != nil {
		return nil, apperr.Invalid(label + ": " + err.Error())
	}
	ready, notReady, converted := cookies.Prepare(cookies.Filter(list, domain), time.Now())
	skipped = append(skipped, notReady...)

	sess, err := session(s, name)
	if err != nil {
		return nil, err
	}
	defer sess.Close(false)
	if replace {
		if domain == "" {
			err = sess.ClearCookies(nil, nil, nil)
		} else {
			var stored []cookies.Cookie
			if stored, err = sess.StoredCookies(); err == nil {
				err = sess.DeleteCookies(cookies.Filter(stored, domain))
			}
		}
		if err != nil {
			return nil, err
		}
	}
	rejected, err := sess.SetCookies(ready)
	if err != nil {
		return nil, err
	}
	skipped = append(skipped, rejected...)
	res := omap.New("success", true, "profile", name, "format", format,
		"imported", len(ready)-len(rejected), "sessionConverted", converted, "skipped", skipMaps(skipped))
	if format == cookies.FormatStorageState {
		res.Set("localStorage", importLocalStorage(sess, origins, domain))
	}
	return res, nil
}

// importLocalStorage fills the localStorage of each origin (of the domain,
// when given); an origin that does not load is reported, not fatal.
func importLocalStorage(sess *browser.Session, origins []cookies.Origin, domain string) *omap.Map {
	count, items := 0, 0
	failed := []any{}
	for _, o := range origins {
		if u, err := url.Parse(o.Origin); err == nil && len(cookies.Filter([]cookies.Cookie{{Domain: u.Hostname()}}, domain)) == 0 {
			continue
		}
		if err := sess.SetLocalStorage(o.Origin, o.Items); err != nil {
			failed = append(failed, omap.New("origin", o.Origin, "error", err.Error()))
			continue
		}
		count++
		items += len(o.Items)
	}
	return omap.New("origins", count, "items", items, "failed", failed)
}

// stored reads the cookies of the profile (those of domain, when given).
func stored(s *config.Settings, name, domain string) ([]cookies.Cookie, error) {
	sess, err := session(s, name)
	if err != nil {
		return nil, err
	}
	defer sess.Close(false)
	list, err := sess.StoredCookies()
	if err != nil {
		return nil, err
	}
	return cookies.Filter(list, domain), nil
}

// Export returns the cookies of the profile as a file in the given format
// (json or netscape) and their number.
func Export(s *config.Settings, name, format, domain string) ([]byte, int, error) {
	list, err := stored(s, name, domain)
	if err != nil {
		return nil, 0, err
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Domain < list[j].Domain })
	data, err := cookies.Format(list, format)
	if err != nil {
		return nil, 0, err
	}
	return data, len(list), nil
}

// List counts the cookies of the profile per domain.
func List(s *config.Settings, name, domain string) (*omap.Map, error) {
	list, err := stored(s, name, domain)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, c := range list {
		counts[strings.TrimPrefix(c.Domain, ".")]++
	}
	names := make([]string, 0, len(counts))
	for d := range counts {
		names = append(names, d)
	}
	sort.Strings(names)
	domains := []any{}
	for _, d := range names {
		domains = append(domains, omap.New("domain", d, "count", counts[d]))
	}
	return omap.New("success", true, "profile", name, "total", len(list), "domains", domains), nil
}
