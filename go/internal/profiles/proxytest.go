package profiles

import (
	"fmt"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/cloak"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/proxy"
)

// MaskedProxy is the proxy of an existing profile with the password hidden,
// nil when there is none.
func MaskedProxy(profilesDir, name string) (any, error) {
	u, err := proxyOf(profilesDir, name)
	if err != nil || u == "" {
		return nil, err
	}
	return proxy.Mask(u), nil
}

// proxyOf is the proxy URL of an existing profile; "" when there is none.
func proxyOf(profilesDir, name string) (string, error) {
	dir, err := CheckExists(profilesDir, name)
	if err != nil {
		return "", err
	}
	return ReadProxy(dir)
}

// TestProxy looks up the exit IP through the profile proxy with the relay and
// the GeoIP code of the browser start; the profile need not be unused.
func TestProxy(profilesDir, socks2httpBin, name string) (*omap.Map, error) {
	u, err := proxyOf(profilesDir, name)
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
	ps.Socks2httpBin = socks2httpBin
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
