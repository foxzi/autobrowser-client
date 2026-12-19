package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/cookies"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/profilecookies"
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
		res, err = profilecookies.List(s, name, *domain)
	}
	if err != nil {
		return err
	}
	if res != nil {
		fmt.Fprintln(e.stdout, omap.Marshal(res, 2))
	}
	return nil
}

func importCookies(s *config.Settings, name, file, domain string, replace bool) (*omap.Map, error) {
	if _, err := profiles.CheckExists(s.Profiles.Dir, name); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, apperr.Invalid("Cannot read " + file + ": " + err.Error())
	}
	return profilecookies.Import(s, name, data, file, domain, replace)
}

func exportCookies(e *env, s *config.Settings, name, file, format, domain string) (*omap.Map, error) {
	data, count, err := profilecookies.Export(s, name, format, domain)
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
	return omap.New("success", true, "profile", name, "file", file, "format", format, "cookies", count), nil
}
