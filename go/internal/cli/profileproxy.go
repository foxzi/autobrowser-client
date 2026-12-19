package cli

import (
	"fmt"
	"strings"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/cloak"
	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/profiles"
	"github.com/foxzi/autobrowser-client/go/internal/proxy"
)

// proxyArgs are the positional arguments of each `profile proxy` action.
var proxyArgs = map[string][]string{
	"set": {"NAME", "URL"}, "show": {"NAME"}, "clear": {"NAME"}, "test": {"NAME"},
}

// proxyCmd is `profile proxy ACTION NAME ...`; args follow "proxy".
func proxyCmd(e *env, configPath string, args []string) error {
	if len(args) == 0 {
		return &usageError{"Missing argument 'ACTION'."}
	}
	action := args[0]
	req, ok := proxyArgs[action]
	if !ok {
		return &usageError{"No such action '" + action + "'. Use set, show, clear or test."}
	}
	sf := newFlags(e, "profile proxy "+action)
	if err := sf.Parse(args[1:]); err != nil {
		return flagError(err)
	}
	pos := sf.Args()
	if len(pos) < len(req) {
		return &usageError{"Missing argument '" + req[len(pos)] + "'."}
	}
	if len(pos) > len(req) {
		return &usageError{"Got unexpected extra argument(s) (" + strings.Join(pos[len(req):], " ") + ")"}
	}
	s, err := settingsFromOptions(configPath, nil)
	if err != nil {
		return err
	}
	var res *omap.Map
	switch action {
	case "set":
		if err = profiles.SetProxy(s.Profiles.Dir, pos[0], pos[1]); err == nil {
			res = omap.New("success", true, "profile", pos[0], "proxy", proxy.Mask(pos[1]))
		}
	case "show":
		res, err = showProxy(s, pos[0])
	case "clear":
		var cleared bool
		if cleared, err = profiles.ClearProxy(s.Profiles.Dir, pos[0]); err == nil {
			res = omap.New("success", true, "profile", pos[0], "cleared", cleared)
		}
	case "test":
		res, err = testProxy(s, pos[0])
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout, omap.Marshal(res, 2))
	return nil
}

func profileProxy(s *config.Settings, name string) (string, error) {
	dir, err := profiles.CheckExists(s.Profiles.Dir, name)
	if err != nil {
		return "", err
	}
	return profiles.ReadProxy(dir)
}

func showProxy(s *config.Settings, name string) (*omap.Map, error) {
	u, err := profileProxy(s, name)
	if err != nil {
		return nil, err
	}
	var masked any
	if u != "" {
		masked = proxy.Mask(u)
	}
	return omap.New("success", true, "profile", name, "proxy", masked, "source", "profile"), nil
}

// testProxy looks up the exit IP through the profile proxy with the relay and
// the GeoIP code of the browser start; the profile need not be unused.
func testProxy(s *config.Settings, name string) (*omap.Map, error) {
	u, err := profileProxy(s, name)
	if err != nil {
		return nil, err
	}
	if u == "" {
		return nil, apperr.Invalid(fmt.Sprintf("Profile '%s' has no proxy; set one with: profile proxy set %s URL", name, name))
	}
	ps, err := proxy.ParseChecked(u)
	if err != nil {
		return nil, err
	}
	ps.Socks2httpBin = s.Proxy.Socks2httpBin
	relay := proxy.NewRelay(ps)
	if err := relay.Start(); err != nil {
		return nil, err
	}
	defer relay.Stop()
	g, err := cloak.LookupProxyGeo(relay.HTTPProxyURL())
	if err != nil {
		return nil, apperr.New(apperr.ActionFailed, "Proxy test failed: "+err.Error())
	}
	return omap.New("success", true, "profile", name, "proxy", proxy.Mask(u), "ip", g.IP,
		"country", g.Country, "timezone", g.Timezone, "latencyMs", g.Latency.Milliseconds()), nil
}
