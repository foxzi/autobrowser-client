package proxy

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/config"
)

var schemeRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]*):(.*)$`)

// splitURL cuts a proxy URL into the scheme, the userinfo, the host info and
// the tail after the authority; like urllib.parse.urlparse, userinfo is not
// percent-decoded.
func splitURL(raw string) (scheme, userinfo, hostinfo, tail string) {
	rest := raw
	if m := schemeRe.FindStringSubmatch(raw); m != nil {
		if _, err := strconv.Atoi(m[2]); err != nil { // "host:1080" is not a scheme
			scheme, rest = strings.ToLower(m[1]), m[2]
		}
	}
	netloc := ""
	if strings.HasPrefix(rest, "//") {
		netloc = rest[2:]
		if i := strings.IndexAny(netloc, "/?#"); i >= 0 {
			netloc, tail = netloc[:i], netloc[i:]
		}
	}
	userinfo, hostinfo = "", netloc
	if i := strings.LastIndex(netloc, "@"); i >= 0 {
		userinfo, hostinfo = netloc[:i], netloc[i+1:]
	}
	return scheme, userinfo, hostinfo, tail
}

// ParseURL is _apply_proxy_url: a proxy URL as enabled ProxySettings. A
// missing scheme is socks5.
func ParseURL(raw string) (config.ProxySettings, error) {
	scheme, userinfo, hostinfo, _ := splitURL(raw)
	p := config.ProxySettings{Enabled: true, Scheme: scheme}
	if scheme == "" {
		p.Scheme = "socks5"
	}
	host, port := hostinfo, ""
	if strings.HasPrefix(hostinfo, "[") {
		if i := strings.Index(hostinfo, "]"); i >= 0 {
			host = hostinfo[1:i]
			port = strings.TrimPrefix(hostinfo[i+1:], ":")
		}
	} else if i := strings.Index(hostinfo, ":"); i >= 0 {
		host, port = hostinfo[:i], hostinfo[i+1:]
	}
	if host != "" {
		h := strings.ToLower(host)
		p.Host = &h
	}
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 0 || n > 65535 {
			return p, fmt.Errorf("Port could not be cast to integer value as %q", port)
		}
		if n != 0 {
			p.Port = &n
		}
	}
	if userinfo != "" {
		user, pass, _ := strings.Cut(userinfo, ":")
		if user != "" {
			p.Username = &user
		}
		if pass != "" {
			p.Password = &pass
		}
	}
	return p, nil
}

// ParseChecked is ParseURL for URLs a user stored: it also requires a host and
// a scheme the relay supports (socks5, socks5h, http).
func ParseChecked(raw string) (config.ProxySettings, error) {
	p, err := ParseURL(raw)
	if err != nil {
		return p, apperr.Invalid("Invalid proxy URL: " + err.Error())
	}
	if p.Host == nil {
		return p, apperr.Invalid("Invalid proxy URL: no host, expected socks5://user:pass@host:port")
	}
	if p.Scheme != "socks5" && p.Scheme != "socks5h" && p.Scheme != "http" {
		return p, apperr.Invalid("Invalid proxy URL: unsupported scheme, use socks5, socks5h or http")
	}
	return p, nil
}

// Mask hides the password of a proxy URL: user:pass@ becomes user:***@.
func Mask(raw string) string {
	scheme, userinfo, hostinfo, tail := splitURL(raw)
	user, pass, _ := strings.Cut(userinfo, ":")
	if pass == "" {
		return raw
	}
	return rebuild(raw, scheme, user+":***", hostinfo, tail)
}

// StripCredentials removes the user and the password of a proxy URL.
func StripCredentials(raw string) string {
	scheme, userinfo, hostinfo, tail := splitURL(raw)
	if userinfo == "" {
		return raw
	}
	return rebuild(raw, scheme, "", hostinfo, tail)
}

func rebuild(raw, scheme, userinfo, hostinfo, tail string) string {
	out := ""
	if scheme != "" {
		out = scheme + ":"
	}
	if strings.HasPrefix(raw[len(out):], "//") {
		out += "//"
	}
	if userinfo != "" {
		out += userinfo + "@"
	}
	return out + hostinfo + tail
}
