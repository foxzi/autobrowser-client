package cli

import (
	"fmt"
	"net/url"
	"os"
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

// cookieArgs are the positional arguments of each `profile cookies` action:
// required, then optional.
var cookieArgs = map[string][2][]string{
	"import": {{"NAME", "FILE"}}, "export": {{"NAME"}, {"FILE"}}, "list": {{"NAME"}},
}

// cookiesCmd is `profile cookies ACTION NAME ...`; args follow "cookies".
// --domain and --format take a value, so the options are parsed one
// positional at a time instead of the switch reordering of profileCmd.
func cookiesCmd(e *env, configPath string, args []string) error {
	if len(args) == 0 {
		return &usageError{"Missing argument 'ACTION'."}
	}
	action := args[0]
	spec, ok := cookieArgs[action]
	if !ok {
		return &usageError{"No such action '" + action + "'. Use import, export or list."}
	}
	sf := newFlags(e, "profile cookies "+action)
	domain := sf.String("domain", "", "")
	replace := sf.Bool("replace", false, "")
	format := sf.String("format", cookies.FormatJSON, "")
	var pos []string
	rest := args[1:]
	for {
		if err := sf.Parse(rest); err != nil {
			return flagError(err)
		}
		if sf.NArg() == 0 {
			break
		}
		pos = append(pos, sf.Arg(0))
		rest = sf.Args()[1:]
	}
	req, opt := spec[0], spec[1]
	if len(pos) < len(req) {
		return &usageError{"Missing argument '" + req[len(pos)] + "'."}
	}
	if len(pos) > len(req)+len(opt) {
		return &usageError{"Got unexpected extra argument(s) (" + strings.Join(pos[len(req)+len(opt):], " ") + ")"}
	}
	if action == "export" && *format != cookies.FormatJSON && *format != cookies.FormatNetscape {
		return &usageError{"Invalid value for '--format': '" + *format + "' is not json or netscape."}
	}
	s, err := settingsFromOptions(configPath, nil)
	if err != nil {
		return err
	}
	name := pos[0]
	var res *omap.Map
	switch action {
	case "import":
		res, err = importCookies(s, name, pos[1], *domain, *replace)
	case "export":
		file := ""
		if len(pos) > 1 {
			file = pos[1]
		}
		res, err = exportCookies(e, s, name, file, *format, *domain)
	case "list":
		res, err = listCookies(s, name, *domain)
	}
	if err != nil {
		return err
	}
	if res != nil {
		fmt.Fprintln(e.stdout, omap.Marshal(res, 2))
	}
	return nil
}

// cookieSession starts a headless session with the profile; closing it
// makes Chromium write the cookies to disk.
func cookieSession(s *config.Settings, name string) (*browser.Session, error) {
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

func importCookies(s *config.Settings, name, file, domain string, replace bool) (*omap.Map, error) {
	if _, err := profiles.CheckExists(s.Profiles.Dir, name); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, apperr.Invalid("Cannot read " + file + ": " + err.Error())
	}
	list, origins, skipped, format, err := cookies.Parse(data)
	if err != nil {
		return nil, apperr.Invalid(file + ": " + err.Error())
	}
	ready, notReady, converted := cookies.Prepare(cookies.Filter(list, domain), time.Now())
	skipped = append(skipped, notReady...)

	session, err := cookieSession(s, name)
	if err != nil {
		return nil, err
	}
	defer session.Close(false)
	if replace {
		if domain == "" {
			err = session.ClearCookies(nil, nil, nil)
		} else {
			var stored []cookies.Cookie
			if stored, err = session.StoredCookies(); err == nil {
				err = session.DeleteCookies(cookies.Filter(stored, domain))
			}
		}
		if err != nil {
			return nil, err
		}
	}
	rejected, err := session.SetCookies(ready)
	if err != nil {
		return nil, err
	}
	skipped = append(skipped, rejected...)
	res := omap.New("success", true, "profile", name, "format", format,
		"imported", len(ready)-len(rejected), "sessionConverted", converted, "skipped", skipMaps(skipped))
	if format == cookies.FormatStorageState {
		res.Set("localStorage", importLocalStorage(session, origins, domain))
	}
	return res, nil
}

// importLocalStorage fills the localStorage of each origin (of the domain,
// when given); an origin that does not load is reported, not fatal.
func importLocalStorage(session *browser.Session, origins []cookies.Origin, domain string) *omap.Map {
	count, items := 0, 0
	failed := []any{}
	for _, o := range origins {
		if u, err := url.Parse(o.Origin); err == nil && len(cookies.Filter([]cookies.Cookie{{Domain: u.Hostname()}}, domain)) == 0 {
			continue
		}
		if err := session.SetLocalStorage(o.Origin, o.Items); err != nil {
			failed = append(failed, omap.New("origin", o.Origin, "error", err.Error()))
			continue
		}
		count++
		items += len(o.Items)
	}
	return omap.New("origins", count, "items", items, "failed", failed)
}

// storedCookies reads the cookies of the profile (those of domain, when given).
func storedCookies(s *config.Settings, name, domain string) ([]cookies.Cookie, error) {
	session, err := cookieSession(s, name)
	if err != nil {
		return nil, err
	}
	defer session.Close(false)
	list, err := session.StoredCookies()
	if err != nil {
		return nil, err
	}
	return cookies.Filter(list, domain), nil
}

func exportCookies(e *env, s *config.Settings, name, file, format, domain string) (*omap.Map, error) {
	list, err := storedCookies(s, name, domain)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Domain < list[j].Domain })
	data, err := cookies.Format(list, format)
	if err != nil {
		return nil, err
	}
	if file == "" {
		_, err = e.stdout.Write(data)
		return nil, err
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return nil, err
	}
	return omap.New("success", true, "profile", name, "file", file, "format", format, "cookies", len(list)), nil
}

func listCookies(s *config.Settings, name, domain string) (*omap.Map, error) {
	list, err := storedCookies(s, name, domain)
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
