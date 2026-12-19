package cookies

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
)

func TestParseNetscape(t *testing.T) {
	data := "# Netscape HTTP Cookie File\r\n\r\n" +
		".example.test\tTRUE\t/\tTRUE\t2000000000\tdom\ta\r\n" +
		"host.example.test\tFALSE\t/p\tFALSE\t0\thost\tb\n" +
		"#HttpOnly_.example.test\tTRUE\t/\tFALSE\t2000000000\thttp\tc\n" +
		"short line\n" +
		".example.test\tMAYBE\t/\tTRUE\t1\tbad\tx\n" +
		".example.test\tTRUE\t/\tTRUE\tsoon\tbad2\tx\n"
	list, origins, skipped, format, err := Parse([]byte(data))
	if err != nil || format != FormatNetscape || origins != nil {
		t.Fatalf("%v %q %v", err, format, origins)
	}
	want := []Cookie{
		{Name: "dom", Value: "a", Domain: ".example.test", Path: "/", Expires: 2000000000, Secure: true},
		{Name: "host", Value: "b", Domain: "host.example.test", Path: "/p", HostOnly: true},
		{Name: "http", Value: "c", Domain: ".example.test", Path: "/", Expires: 2000000000, HTTPOnly: true},
	}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("%+v", list)
	}
	if len(skipped) != 3 || skipped[0].Line != 6 || skipped[1].Line != 7 || skipped[1].Name != "bad" || skipped[2].Line != 8 {
		t.Errorf("%+v", skipped)
	}
}

func TestParseNoCookies(t *testing.T) {
	for _, data := range []string{"", "just some text\nmore text\n", "[]", `{"cookies":[],"origins":[]}`} {
		_, _, _, _, err := Parse([]byte(data))
		var ae *apperr.Error
		if !errors.As(err, &ae) || ae.Code != apperr.InvalidArgument || !strings.HasPrefix(ae.Message, "Unknown cookie file format: no cookie found") {
			t.Errorf("%q: %v", data, err)
		}
	}
	_, _, _, _, err := Parse([]byte("garbage\nmore\n# comment\n"))
	if err == nil || !strings.HasSuffix(err.Error(), "; 2 malformed lines") {
		t.Errorf("malformed count: %v", err)
	}
	// localStorage alone is enough
	if _, origins, _, _, err := Parse([]byte(`{"origins":[{"origin":"https://a.test","localStorage":[{"name":"k","value":"v"}]}]}`)); err != nil || len(origins) != 1 {
		t.Errorf("%v %+v", err, origins)
	}
}

func TestParseJSON(t *testing.T) {
	data := `[
	{"name":"a","value":"1","domain":".example.test","path":"/","expirationDate":2000000000.5,"secure":true,"httpOnly":true,"sameSite":"no_restriction","hostOnly":false,"session":false},
	{"name":"b","value":"2","domain":"example.test","path":"/","hostOnly":true,"session":true,"expirationDate":5,"sameSite":"unspecified"},
	{"name":"c","value":"3","domain":"x.test","path":"/","sameSite":"None"},
	{"name":"d","value":"4","domain":".x.test","path":"/","sameSite":"Strict","hostOnly":true}]`
	list, _, _, format, err := Parse([]byte("\n " + data))
	if err != nil || format != FormatJSON {
		t.Fatalf("%v %q", err, format)
	}
	want := []Cookie{
		{Name: "a", Value: "1", Domain: ".example.test", Path: "/", Expires: 2000000000.5, Secure: true, HTTPOnly: true, SameSite: "None"},
		{Name: "b", Value: "2", Domain: "example.test", Path: "/", HostOnly: true},
		{Name: "c", Value: "3", Domain: "x.test", Path: "/", HostOnly: true},
		{Name: "d", Value: "4", Domain: "x.test", Path: "/", HostOnly: true, SameSite: "Strict"},
	}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("%+v", list)
	}
	if _, _, _, _, err := Parse([]byte("[{")); err == nil {
		t.Error("broken JSON accepted")
	}
}

func TestParseStorageState(t *testing.T) {
	data := `{"cookies":[
	{"name":"a","value":"1","domain":".example.test","path":"/","expires":-1,"httpOnly":false,"secure":true,"sameSite":"Lax"},
	{"name":"b","value":"2","domain":"example.test","path":"/","expires":1900000000,"sameSite":"None"}],
	"origins":[{"origin":"https://example.test","localStorage":[{"name":"k","value":"v"},{"name":"k2","value":"v2"}]},
	{"origin":"https://empty.test","localStorage":[]}]}`
	list, origins, _, format, err := Parse([]byte(data))
	if err != nil || format != FormatStorageState {
		t.Fatalf("%v %q", err, format)
	}
	want := []Cookie{
		{Name: "a", Value: "1", Domain: ".example.test", Path: "/", Secure: true, SameSite: "Lax"},
		{Name: "b", Value: "2", Domain: "example.test", Path: "/", Expires: 1900000000, HostOnly: true},
	}
	if !reflect.DeepEqual(list, want) {
		t.Errorf("%+v", list)
	}
	if !reflect.DeepEqual(origins, []Origin{{"https://example.test", [][2]string{{"k", "v"}, {"k2", "v2"}}}}) {
		t.Errorf("%+v", origins)
	}
}

func TestFilter(t *testing.T) {
	list := []Cookie{{Domain: ".Example.test"}, {Domain: "www.example.test"}, {Domain: "notexample.test"}, {Domain: "other.test"}}
	if got := Filter(list, ".example.TEST"); len(got) != 2 || got[0].Domain != ".Example.test" || got[1].Domain != "www.example.test" {
		t.Errorf("%+v", got)
	}
	if got := Filter(list, ""); len(got) != 4 {
		t.Errorf("%+v", got)
	}
}

func TestPrepare(t *testing.T) {
	now := time.Unix(1000000, 0)
	list := []Cookie{
		{Name: "ok", Domain: "a.test", Expires: 2000000},
		{Name: "old", Domain: "a.test", Expires: 999999},
		{Name: "", Domain: "a.test"},
		{Name: "nodom"},
		{Name: "sess", Domain: "a.test"},
	}
	ready, skipped, converted := Prepare(list, now)
	if converted != 1 || len(ready) != 2 || ready[1].Name != "sess" || ready[1].Expires != 1000000+SessionTTL.Seconds() {
		t.Errorf("%d %+v", converted, ready)
	}
	if len(skipped) != 3 || skipped[0].Reason != "expired" || skipped[1].Reason != "missing name or domain" {
		t.Errorf("%+v", skipped)
	}
}

func TestFormatRoundTrip(t *testing.T) {
	list := []Cookie{
		{Name: "a", Value: "1", Domain: ".example.test", Path: "/", Expires: 2000000000, Secure: true, SameSite: "None"},
		{Name: "b", Value: "x y", Domain: "example.test", Path: "/p", HostOnly: true, HTTPOnly: true, SameSite: "Lax"},
		{Name: "c", Value: "<&>", Domain: ".example.test", Path: "/", SameSite: "Strict"},
	}
	for _, f := range []string{FormatJSON, FormatNetscape} {
		data, err := Format(list, f)
		if err != nil {
			t.Fatal(err)
		}
		got, _, skipped, format, err := Parse(data)
		if err != nil || format != f || len(skipped) != 0 {
			t.Fatalf("%s: %v %q %v", f, err, format, skipped)
		}
		if f == FormatNetscape { // no SameSite in cookies.txt
			for i := range list {
				list[i].SameSite = ""
			}
		}
		if !reflect.DeepEqual(got, list) {
			t.Errorf("%s: %+v", f, got)
		}
	}
	data, _ := Format(nil, FormatJSON)
	if strings.TrimSpace(string(data)) != "[]" {
		t.Errorf("%q", data)
	}
	if _, err := Format(list, "xml"); err == nil {
		t.Error("unknown format accepted")
	}
}
