package proxy

import (
	"testing"

	"github.com/foxzi/autobrowser-client/go/internal/config"
)

func TestParseChecked(t *testing.T) {
	p, err := ParseChecked("socks5h://us%40er:p:w@Host.Example:1081/x")
	if err != nil || p.Scheme != "socks5h" || *p.Host != "host.example" || *p.Port != 1081 ||
		*p.Username != "us%40er" || *p.Password != "p:w" || !p.Enabled {
		t.Errorf("%+v %v", p, err)
	}
	if p, err = ParseChecked("//h:1080"); err != nil || p.Scheme != "socks5" {
		t.Errorf("%+v %v", p, err)
	}
	for _, bad := range []string{"", "http://", "ftp://h:1", "http://h:abc", "https://h:1"} {
		if _, err := ParseChecked(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSocks5hIsSocks5(t *testing.T) {
	h := "h"
	if r := NewRelay(config.ProxySettings{Scheme: "socks5h", Host: &h}); r.settings.Scheme != "socks5" {
		t.Errorf("scheme %s", r.settings.Scheme)
	}
}

func TestMaskAndStrip(t *testing.T) {
	for raw, want := range map[string][2]string{
		"socks5://user:pass@h:1": {"socks5://user:***@h:1", "socks5://h:1"},
		"socks5://user@h:1":      {"socks5://user@h:1", "socks5://h:1"},
		"http://h:1":             {"http://h:1", "http://h:1"},
		"//u:p@h":                {"//u:***@h", "//h"},
		"http://u:p@[::1]:1/x?a": {"http://u:***@[::1]:1/x?a", "http://[::1]:1/x?a"},
	} {
		if got := Mask(raw); got != want[0] {
			t.Errorf("Mask(%q) = %q", raw, got)
		}
		if got := StripCredentials(raw); got != want[1] {
			t.Errorf("StripCredentials(%q) = %q", raw, got)
		}
	}
}
