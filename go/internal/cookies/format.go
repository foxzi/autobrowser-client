package cookies

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Format writes the cookies as Cookie-Editor JSON or Netscape cookies.txt.
func Format(list []Cookie, format string) ([]byte, error) {
	switch format {
	case FormatJSON:
		return formatJSON(list)
	case FormatNetscape:
		return formatNetscape(list), nil
	}
	return nil, fmt.Errorf("unknown cookie format %q", format)
}

var sameSiteOut = map[string]string{"Lax": "lax", "Strict": "strict", "None": "no_restriction"}

func formatJSON(list []Cookie) ([]byte, error) {
	type entry struct {
		Domain         string  `json:"domain"`
		ExpirationDate float64 `json:"expirationDate,omitempty"`
		HostOnly       bool    `json:"hostOnly"`
		HTTPOnly       bool    `json:"httpOnly"`
		Name           string  `json:"name"`
		Path           string  `json:"path"`
		SameSite       string  `json:"sameSite"`
		Secure         bool    `json:"secure"`
		Session        bool    `json:"session"`
		Value          string  `json:"value"`
	}
	out := []entry{}
	for _, c := range list {
		s := sameSiteOut[c.SameSite]
		if s == "" {
			s = "unspecified"
		}
		out = append(out, entry{c.Domain, c.Expires, c.HostOnly, c.HTTPOnly, c.Name, c.Path, s, c.Secure,
			c.Expires == 0, c.Value})
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func formatNetscape(list []Cookie) []byte {
	var b strings.Builder
	b.WriteString("# Netscape HTTP Cookie File\n")
	upper := func(v bool) string {
		if v {
			return "TRUE"
		}
		return "FALSE"
	}
	for _, c := range list {
		if c.HTTPOnly {
			b.WriteString(httpOnlyPrefix)
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%d\t%s\t%s\n", c.Domain, upper(!c.HostOnly), c.Path, upper(c.Secure),
			int64(c.Expires), c.Name, c.Value)
	}
	return []byte(b.String())
}
