package cli

import (
	"fmt"
	"strings"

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
		res, err = profiles.TestProxy(s.Profiles.Dir, s.Proxy.Socks2httpBin, pos[0])
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout, omap.Marshal(res, 2))
	return nil
}

func showProxy(s *config.Settings, name string) (*omap.Map, error) {
	masked, err := profiles.MaskedProxy(s.Profiles.Dir, name)
	if err != nil {
		return nil, err
	}
	return omap.New("success", true, "profile", name, "proxy", masked, "source", "profile"), nil
}
