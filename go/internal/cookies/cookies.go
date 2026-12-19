// Package cookies reads and writes the cookie files of normal browsers:
// Netscape cookies.txt, Cookie-Editor / EditThisCookie JSON and Playwright
// storageState. It does not touch a browser.
package cookies

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
)

// Formats: the autodetected input formats and the two output formats
// (FormatJSON, FormatNetscape).
const (
	FormatJSON         = "json"
	FormatNetscape     = "netscape"
	FormatStorageState = "storage-state"
)

// SessionTTL is the lifetime of an imported session cookie: Chromium deletes
// session cookies when a persistent profile starts again.
const SessionTTL = 30 * 24 * time.Hour

// Cookie is one cookie. Domain has a leading dot unless the cookie is
// host-only; Expires is unix seconds, 0 is a session cookie.
type Cookie struct {
	Name, Value, Domain, Path string
	Expires                   float64
	Secure, HTTPOnly          bool
	HostOnly                  bool
	// SameSite is "", "Lax", "Strict" or "None".
	SameSite string
}

// Origin is the localStorage of one origin of a storageState file.
type Origin struct {
	Origin string
	Items  [][2]string
}

// Skip is a cookie that was not imported; Line is the Netscape line, 0 otherwise.
type Skip struct {
	Name, Domain string
	Line         int
	Reason       string
}

// Parse detects the format by the first byte: '[' Cookie-Editor JSON, '{'
// storageState, anything else Netscape cookies.txt. Input without a cookie
// and without a localStorage origin is an error.
func Parse(data []byte) (list []Cookie, origins []Origin, skipped []Skip, format string, err error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	switch {
	case bytes.HasPrefix(trimmed, []byte("[")):
		list, err = parseJSON(trimmed)
		format = FormatJSON
	case bytes.HasPrefix(trimmed, []byte("{")):
		list, origins, err = parseStorageState(trimmed)
		format = FormatStorageState
	default:
		list, skipped = parseNetscape(trimmed)
		format = FormatNetscape
	}
	if err != nil {
		return list, origins, skipped, format, err
	}
	if len(list) == 0 && len(origins) == 0 {
		msg := "Unknown cookie file format: no cookie found (expected Netscape cookies.txt, a Cookie-Editor JSON array or a Playwright storageState)"
		if format == FormatNetscape && len(skipped) > 0 {
			msg += fmt.Sprintf("; %d malformed lines", len(skipped))
		}
		return nil, nil, nil, format, apperr.Invalid(msg)
	}
	return list, origins, skipped, format, nil
}

// build normalizes a parsed cookie: the domain carries the dot of a domain
// cookie, SameSite=None needs Secure.
func build(c Cookie) Cookie {
	c.Domain = strings.TrimSpace(c.Domain)
	if c.Domain != "" {
		c.Domain = strings.TrimPrefix(c.Domain, ".")
		if !c.HostOnly {
			c.Domain = "." + c.Domain
		}
	}
	if c.Expires < 0 {
		c.Expires = 0
	}
	switch strings.ToLower(c.SameSite) {
	case "no_restriction", "none":
		c.SameSite = "None"
		if !c.Secure {
			c.SameSite = ""
		}
	case "lax":
		c.SameSite = "Lax"
	case "strict":
		c.SameSite = "Strict"
	default:
		c.SameSite = ""
	}
	return c
}

func parseJSON(data []byte) ([]Cookie, error) {
	var raw []struct {
		Name           string  `json:"name"`
		Value          string  `json:"value"`
		Domain         string  `json:"domain"`
		Path           string  `json:"path"`
		ExpirationDate float64 `json:"expirationDate"`
		Secure         bool    `json:"secure"`
		HTTPOnly       bool    `json:"httpOnly"`
		SameSite       string  `json:"sameSite"`
		HostOnly       *bool   `json:"hostOnly"`
		Session        bool    `json:"session"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid cookie JSON: %w", err)
	}
	out := make([]Cookie, 0, len(raw))
	for _, r := range raw {
		c := Cookie{Name: r.Name, Value: r.Value, Domain: r.Domain, Path: r.Path, Expires: r.ExpirationDate,
			Secure: r.Secure, HTTPOnly: r.HTTPOnly, SameSite: r.SameSite}
		if r.HostOnly != nil {
			c.HostOnly = *r.HostOnly
		} else {
			c.HostOnly = !strings.HasPrefix(r.Domain, ".")
		}
		if r.Session {
			c.Expires = 0
		}
		out = append(out, build(c))
	}
	return out, nil
}

func parseStorageState(data []byte) ([]Cookie, []Origin, error) {
	var raw struct {
		Cookies []struct {
			Name     string  `json:"name"`
			Value    string  `json:"value"`
			Domain   string  `json:"domain"`
			Path     string  `json:"path"`
			Expires  float64 `json:"expires"`
			HTTPOnly bool    `json:"httpOnly"`
			Secure   bool    `json:"secure"`
			SameSite string  `json:"sameSite"`
		} `json:"cookies"`
		Origins []struct {
			Origin       string `json:"origin"`
			LocalStorage []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"localStorage"`
		} `json:"origins"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("invalid storageState JSON: %w", err)
	}
	var list []Cookie
	for _, r := range raw.Cookies {
		list = append(list, build(Cookie{Name: r.Name, Value: r.Value, Domain: r.Domain, Path: r.Path,
			Expires: r.Expires, HTTPOnly: r.HTTPOnly, Secure: r.Secure, SameSite: r.SameSite,
			HostOnly: !strings.HasPrefix(r.Domain, ".")}))
	}
	var origins []Origin
	for _, r := range raw.Origins {
		o := Origin{Origin: r.Origin}
		for _, kv := range r.LocalStorage {
			o.Items = append(o.Items, [2]string{kv.Name, kv.Value})
		}
		if len(o.Items) > 0 {
			origins = append(origins, o)
		}
	}
	return list, origins, nil
}

const httpOnlyPrefix = "#HttpOnly_"

func parseNetscape(data []byte) ([]Cookie, []Skip) {
	var list []Cookie
	var skipped []Skip
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		httpOnly := strings.HasPrefix(line, httpOnlyPrefix)
		if httpOnly {
			line = strings.TrimPrefix(line, httpOnlyPrefix)
		}
		if strings.TrimSpace(line) == "" || (!httpOnly && strings.HasPrefix(line, "#")) {
			continue
		}
		f := strings.SplitN(line, "\t", 7)
		if len(f) < 7 {
			skipped = append(skipped, Skip{Line: n, Reason: "expected 7 tab-separated fields"})
			continue
		}
		skip := func(reason string) {
			skipped = append(skipped, Skip{Name: f[5], Domain: f[0], Line: n, Reason: reason})
		}
		sub, ok1 := netscapeBool(f[1])
		secure, ok2 := netscapeBool(f[3])
		if !ok1 || !ok2 {
			skip("bad TRUE/FALSE field")
			continue
		}
		expiry, err := strconv.ParseFloat(strings.TrimSpace(f[4]), 64)
		if err != nil {
			skip("bad expiry")
			continue
		}
		list = append(list, build(Cookie{Name: f[5], Value: f[6], Domain: f[0], Path: f[2], Expires: expiry,
			Secure: secure, HTTPOnly: httpOnly, HostOnly: !sub && !strings.HasPrefix(f[0], ".")}))
	}
	return list, skipped
}

func netscapeBool(s string) (v, ok bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "TRUE":
		return true, true
	case "FALSE":
		return false, true
	}
	return false, false
}

// Filter keeps the cookies of domain and its subdomains; an empty domain
// keeps all.
func Filter(list []Cookie, domain string) []Cookie {
	domain = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(domain), "."))
	if domain == "" {
		return list
	}
	var out []Cookie
	for _, c := range list {
		d := strings.ToLower(strings.TrimPrefix(c.Domain, "."))
		if d == domain || strings.HasSuffix(d, "."+domain) {
			out = append(out, c)
		}
	}
	return out
}

// Prepare drops what cannot be imported and gives session cookies the
// expiry now+SessionTTL; converted counts those.
func Prepare(list []Cookie, now time.Time) (ready []Cookie, skipped []Skip, converted int) {
	sec := float64(now.Unix())
	for _, c := range list {
		switch {
		case c.Name == "" || c.Domain == "":
			skipped = append(skipped, Skip{Name: c.Name, Domain: c.Domain, Reason: "missing name or domain"})
			continue
		case c.Expires > 0 && c.Expires < sec:
			skipped = append(skipped, Skip{Name: c.Name, Domain: c.Domain, Reason: "expired"})
			continue
		case c.Expires == 0:
			c.Expires = sec + SessionTTL.Seconds()
			converted++
		}
		ready = append(ready, c)
	}
	return ready, skipped, converted
}
