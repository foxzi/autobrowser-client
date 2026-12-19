package browser

import (
	"strings"

	"github.com/go-rod/rod/lib/proto"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/cookies"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
)

// StoredCookies are all cookies of the browser (the whole profile).
func (s *Session) StoredCookies() ([]cookies.Cookie, error) {
	if s.ctx == nil {
		return nil, apperr.New(apperr.BrowserStartFailed, "Browser context is not initialized")
	}
	stored, err := s.ctx.GetCookies()
	if err != nil {
		return nil, err
	}
	out := make([]cookies.Cookie, 0, len(stored))
	for _, c := range stored {
		c2 := cookies.Cookie{Name: c.Name, Value: c.Value, Domain: c.Domain, Path: c.Path,
			Secure: c.Secure, HTTPOnly: c.HTTPOnly, HostOnly: !strings.HasPrefix(c.Domain, "."),
			SameSite: string(c.SameSite)}
		if !c.Session {
			c2.Expires = float64(c.Expires)
		}
		out = append(out, c2)
	}
	return out, nil
}

// DeleteCookies deletes exactly these cookies (name, domain, path) with
// Network.deleteCookies on the first tab.
func (s *Session) DeleteCookies(list []cookies.Cookie) error {
	t, err := s.tab("")
	if err != nil {
		return err
	}
	for _, c := range list {
		if err := (proto.NetworkDeleteCookies{Name: c.Name, Domain: c.Domain, Path: c.Path}).Call(t.page); err != nil {
			return err
		}
	}
	return nil
}

// cookieParam: a host-only cookie is set by URL, which gives it no Domain
// attribute; a domain cookie by its Domain.
func cookieParam(c cookies.Cookie) *proto.NetworkCookieParam {
	path := c.Path
	if path == "" {
		path = "/"
	}
	p := &proto.NetworkCookieParam{Name: c.Name, Value: c.Value, Path: path, Secure: c.Secure,
		HTTPOnly: c.HTTPOnly, Expires: proto.TimeSinceEpoch(c.Expires), SameSite: proto.NetworkCookieSameSite(c.SameSite)}
	if c.HostOnly {
		scheme := "http"
		if c.Secure {
			scheme = "https"
		}
		p.URL = scheme + "://" + c.Domain + path
	} else {
		p.Domain = c.Domain
	}
	return p
}

// SetCookies stores the cookies in one call; when Chromium rejects it, one
// by one, and the rejected ones come back as skipped.
func (s *Session) SetCookies(list []cookies.Cookie) ([]cookies.Skip, error) {
	if s.ctx == nil {
		return nil, apperr.New(apperr.BrowserStartFailed, "Browser context is not initialized")
	}
	if len(list) == 0 {
		return nil, nil
	}
	params := make([]*proto.NetworkCookieParam, len(list))
	for i, c := range list {
		params[i] = cookieParam(c)
	}
	if err := (proto.StorageSetCookies{Cookies: params, BrowserContextID: s.ctx.BrowserContextID}).Call(s.ctx); err == nil {
		return nil, nil
	}
	var skipped []cookies.Skip
	for i, p := range params {
		if err := (proto.StorageSetCookies{Cookies: []*proto.NetworkCookieParam{p}, BrowserContextID: s.ctx.BrowserContextID}).Call(s.ctx); err != nil {
			skipped = append(skipped, cookies.Skip{Name: list[i].Name, Domain: list[i].Domain, Reason: err.Error()})
		}
	}
	return skipped, nil
}

// SetLocalStorage opens the origin in a new tab (the site is really loaded)
// and sets the items in its localStorage.
func (s *Session) SetLocalStorage(origin string, items [][2]string) error {
	id, err := s.NewTab(origin)
	if id != "" {
		defer s.CloseTab(id)
	}
	if err != nil {
		return err
	}
	pairs := make([]any, len(items))
	for i, kv := range items {
		pairs[i] = []any{kv[0], kv[1]}
	}
	_, err = s.Evaluate(id, "() => { for (const [k, v] of "+omap.Marshal(pairs, 0)+") localStorage.setItem(k, v); }", false)
	return err
}
