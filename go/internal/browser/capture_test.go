package browser

import (
	"os"
	"testing"

	"github.com/go-rod/rod/lib/proto"

	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/scenario"
)

func TestBodyValue(t *testing.T) {
	cases := []struct {
		it     captured
		want   string
		base64 bool
	}{
		{captured{mimeType: "application/json", body: []byte(`{"b":1,"a":[2]}`)}, `{"b": 1, "a": [2]}`, false},
		{captured{mimeType: "application/json", body: []byte(`{"b":`), truncated: true}, `"{\"b\":"`, false},
		{captured{mimeType: "text/html", body: []byte("<p>")}, `"<p>"`, false},
		{captured{mimeType: "image/png", body: []byte("\x89PNG")}, `"iVBORw=="`, true},
	}
	for _, c := range cases {
		v, b := bodyValue(&c.it)
		if got := omap.Marshal(v, 0); got != c.want || b != c.base64 {
			t.Errorf("%s: %s %v", c.it.mimeType, got, b)
		}
	}
}

func TestCaptureFilterAndGet(t *testing.T) {
	chdirTemp(t)
	tb := &tab{}
	one := 1
	tb.captureStart(&scenario.Step{Pattern: `/api/`, Types: []string{"XHR"}, Limit: &one})
	req := func(id, u string, typ proto.NetworkResourceType) *proto.NetworkRequestWillBeSent {
		return &proto.NetworkRequestWillBeSent{RequestID: proto.NetworkRequestID(id), Type: typ,
			Request: &proto.NetworkRequest{URL: u, Method: "GET"}}
	}
	resp := &proto.NetworkResponse{Status: 200, MIMEType: "application/json"}
	tb.captureResponse(req("1", "http://x/api/a", proto.NetworkResourceTypeXHR), resp)
	tb.captureResponse(req("2", "http://x/page", proto.NetworkResourceTypeXHR), resp)
	tb.captureResponse(req("3", "http://x/api/b", proto.NetworkResourceTypeScript), resp)
	c := tb.net.capture
	if len(c.pending) != 1 || c.pending["1"] == nil {
		t.Fatalf("pending: %v", c.pending)
	}
	c.items = []*captured{{url: "http://x/api/a", method: "GET", typ: "xhr", mimeType: "application/json",
		status: 200, body: []byte(`{"ok":true}`)}}
	got, err := tb.captureGet(&scenario.Step{Dir: "bodies", Clear: true}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"url": "http://x/api/a", "method": "GET", "status": 200, "resourceType": "xhr", "mimeType": "application/json", "body": {"ok": true}, "base64": false, "truncated": false, "file": "bodies/a.json"}]`
	if s := omap.Marshal(got, 0); s != want {
		t.Errorf("got %s", s)
	}
	if b, _ := os.ReadFile("bodies/a.json"); string(b) != `{"ok":true}` {
		t.Errorf("file %q", b)
	}
	if got, _ := tb.captureGet(&scenario.Step{}, 1000); len(got) != 0 {
		t.Errorf("not cleared: %v", got)
	}
	tb.captureStop()
	if _, err := tb.captureGet(&scenario.Step{}, 1000); err == nil {
		t.Error("get without capture accepted")
	}
}
