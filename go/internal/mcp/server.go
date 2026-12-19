// Package mcp is the MCP stdio server (port of mcp_server.py): one browser
// session per server process, started lazily.
package mcp

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/browser"
	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/engine"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/profiles"
	"github.com/foxzi/autobrowser-client/go/internal/proxy"
	"github.com/foxzi/autobrowser-client/go/internal/scenario"
)

const instructions = `Stealth browser (clearcote / chrome / cloakbrowser) for sites with anti-bot protection.
Workflow: browser_navigate -> browser_snapshot -> act on elements by their ref
(e.g. target="e12") -> browser_snapshot again to see the result.
Refs come from the latest snapshot and go stale after the page changes.
Use other locators with by="css" | "xpath" | "text" | ... when needed.
On a Cloudflare "Just a moment" page call browser_solve_challenge.
page_id is optional everywhere: the first tab is used by default.
browser_profile_list shows the profiles, browser_profile_switch restarts the browser on another one,
browser_profile_proxy gets, sets, clears or tests the proxy of a profile.
`

// toolsJSON is the tool list exactly as the Python server lists it
// (names, descriptions, pydantic input and output schemas).
//
//go:embed tools.json
var toolsJSON []byte

// toolError is a failure reported to the model as is (ToolError).
type toolError string

func (e toolError) Error() string { return string(e) }

// result is a tool's output: text, or a PNG for the screenshot tool.
type result struct {
	text string
	png  []byte
}

type toolFunc func(args *omap.Map) (result, error)

// Server is the MCP server with its browser session.
type Server struct {
	settings *config.Settings
	profile  string
	proxy    string // mcp --proxy: beats the profile proxy, "none" disables any
	mu       sync.Mutex
	sess     *browser.Session
	sdk      *sdk.Server
}

// New builds the server (create_server); the browser starts on the first tool call.
func New(settings *config.Settings, profile, proxy string) *Server {
	s := &Server{settings: settings, profile: profile, proxy: proxy}
	s.sdk = sdk.NewServer(&sdk.Implementation{Name: "autobrowser"}, &sdk.ServerOptions{
		Instructions: instructions,
		Capabilities: &sdk.ServerCapabilities{
			Prompts:   &sdk.PromptCapabilities{},
			Resources: &sdk.ResourceCapabilities{},
			Tools:     &sdk.ToolCapabilities{},
		},
	})
	var defs []struct {
		Name         string          `json:"name"`
		Description  string          `json:"description"`
		InputSchema  json.RawMessage `json:"inputSchema"`
		OutputSchema json.RawMessage `json:"outputSchema"`
	}
	if err := json.Unmarshal(toolsJSON, &defs); err != nil {
		panic(err)
	}
	funcs := s.tools()
	for _, d := range defs {
		schema, err := omap.ParseJSON(d.InputSchema)
		if err != nil {
			panic(err)
		}
		tool := &sdk.Tool{Name: d.Name, Description: d.Description, InputSchema: d.InputSchema}
		if d.OutputSchema != nil {
			tool.OutputSchema = d.OutputSchema
		}
		s.sdk.AddTool(tool, handler(d.Name, schema.(*omap.Map), funcs[d.Name]))
	}
	s.sdk.AddReceivingMiddleware(unknownTool(funcs))
	return s
}

// Run serves the transport until the client goes away or ctx ends, then
// closes the browser (run_server).
func (s *Server) Run(ctx context.Context, t sdk.Transport) error {
	defer s.closeBrowser()
	return s.sdk.Run(ctx, t)
}

func handler(name string, schema *omap.Map, fn toolFunc) sdk.ToolHandler {
	return func(_ context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		args := omap.New()
		if raw := req.Params.Arguments; len(raw) > 0 {
			v, err := omap.ParseJSON(raw)
			if err != nil {
				return nil, err
			}
			if m, ok := v.(*omap.Map); ok {
				args = m
			}
		}
		err := validateArgs(name, schema, args)
		var out result
		if err == nil {
			out, err = fn(args)
		}
		if err != nil {
			return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{
				&sdk.TextContent{Text: fmt.Sprintf("Error executing tool %s: %s", name, err)}}}, nil
		}
		if out.png != nil {
			return &sdk.CallToolResult{Content: []sdk.Content{&sdk.ImageContent{Data: out.png, MIMEType: "image/png"}}}, nil
		}
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: out.text}},
			StructuredContent: map[string]string{"result": out.text}}, nil
	}
}

// unknownTool answers a call of a missing tool with an error result like
// Python, not with a protocol error.
func unknownTool(funcs map[string]toolFunc) sdk.Middleware {
	return func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
			if p, ok := req.GetParams().(*sdk.CallToolParamsRaw); ok && method == "tools/call" && funcs[p.Name] == nil {
				return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{
					&sdk.TextContent{Text: "Unknown tool: " + p.Name}}}, nil
			}
			return next(ctx, method, req)
		}
	}
}

// session is the running browser, started (or restarted when it died or
// has no tabs left) on demand.
func (s *Server) session() (*browser.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sess != nil && s.sess.State() == browser.StateRunning && s.sess.ListPages().Len() > 0 {
		return s.sess, nil
	}
	if s.sess != nil {
		s.sess.Close(false)
		s.sess = nil
	}
	sess, err := browser.Start(s.settings, browser.Options{Profile: s.profile, Proxy: s.proxy})
	if err != nil {
		return nil, toolError("Browser start failed: " + err.Error())
	}
	s.sess = sess
	return sess, nil
}

// nullable is v, or nil (JSON null) for an empty profile name.
func nullable(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func (s *Server) profileList() (result, error) {
	s.mu.Lock()
	current := s.profile
	s.mu.Unlock()
	return result{text: dumpsASCII(omap.New("current", nullable(current),
		"profiles", profiles.List(s.settings.Profiles.Dir)))}, nil
}

// switchProfile closes the browser and starts a new one on the profile, so
// a lock held by another process fails the call and not the next tool. On a
// failed start the previous profile is back and the browser stays closed.
func (s *Server) switchProfile(name string, create bool) (result, error) {
	root := s.settings.Profiles.Dir
	if err := profiles.ValidateName(name); err != nil {
		return result{}, toolErr(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	created := false
	if _, err := profiles.CheckExists(root, name); err != nil {
		if !create {
			return result{}, toolErr(apperr.New(apperr.ProfileNotFound,
				err.Error()+"; pass create=true to create it"))
		}
		if _, err := profiles.Create(root, name); err != nil {
			return result{}, toolErr(err)
		}
		created = true
	}
	previous := s.profile
	info := omap.New("profile", name, "previous", nullable(previous), "created", created)
	if s.sess != nil && s.sess.State() == browser.StateRunning && s.sess.ListPages().Len() > 0 && previous == name {
		info.Set("note", "already the current profile; the browser was not restarted")
		return result{text: dumpsASCII(info)}, nil
	}
	if s.sess != nil {
		s.sess.Close(false)
		s.sess = nil
	}
	s.profile = name
	sess, err := browser.Start(s.settings, browser.Options{Profile: name, Proxy: s.proxy})
	if err != nil {
		s.profile = previous
		return result{}, toolErr(err)
	}
	s.sess = sess
	var pages *omap.Map
	_ = sess.Call(func() error { pages = sess.ListPages(); return nil })
	info.Set("pages", pages)
	return result{text: dumpsASCII(info)}, nil
}

// profileProxy manages the proxy of a profile (the current one by default); a
// running session locks its profile, so set and clear need browser_close first.
func (s *Server) profileProxy(a *omap.Map) (result, error) {
	name := str(a, "profile")
	if name == "" {
		s.mu.Lock()
		name = s.profile
		s.mu.Unlock()
	}
	if name == "" {
		return result{}, toolError("profile is required: no profile is current")
	}
	root := s.settings.Profiles.Dir
	var res *omap.Map
	var err error
	switch str(a, "action") {
	case "get":
		var masked any
		if masked, err = profiles.MaskedProxy(root, name); err == nil {
			res = omap.New("success", true, "profile", name, "proxy", masked)
		}
	case "set":
		u := str(a, "proxy")
		if err = profiles.SetProxy(root, name, u); err == nil {
			res = omap.New("success", true, "profile", name, "proxy", proxy.Mask(u))
		}
	case "clear":
		var cleared bool
		if cleared, err = profiles.ClearProxy(root, name); err == nil {
			res = omap.New("success", true, "profile", name, "cleared", cleared)
		}
	case "test":
		res, err = profiles.TestProxy(root, s.settings.Proxy.Socks2httpBin, name)
	}
	if err != nil {
		return result{}, toolErr(err)
	}
	return result{text: dumpsASCII(res)}, nil
}

func (s *Server) closeBrowser() {
	s.mu.Lock()
	sess := s.sess
	s.sess = nil
	s.mu.Unlock()
	if sess != nil {
		sess.Close(false)
	}
}

// run runs fn on the session and words its failure for the model.
func (s *Server) run(fn func(*browser.Session) (string, error)) (result, error) {
	sess, err := s.session()
	if err != nil {
		return result{}, err
	}
	var text string
	err = sess.Call(func() error {
		var err error
		text, err = fn(sess)
		return err
	})
	return result{text: text}, toolErr(err)
}

func toolErr(err error) error {
	var te toolError
	var ae *apperr.Error
	switch {
	case err == nil:
		return nil
	case errors.As(err, &te):
		return te
	case errors.As(err, &ae):
		return toolError(fmt.Sprintf("%s: %s", ae.Code, ae.Message))
	}
	// patchright prefixes messages with an empty API name: ": Timeout ..."
	msg := []rune(strings.TrimPrefix(err.Error(), ": "))
	if len(msg) > 2000 {
		msg = msg[:2000]
	}
	return toolError(string(msg))
}

// pageIDOf is the given tab or the first one.
func pageIDOf(sess *browser.Session, pageID string) string {
	if pageID != "" {
		return pageID
	}
	if keys := sess.ListPages().Keys(); len(keys) > 0 {
		return keys[0]
	}
	return ""
}

// pageInfo is the {pageId, url, title} JSON the element actions return.
func pageInfo(sess *browser.Session, pageID string) (string, error) {
	p, err := sess.Page(pageID)
	if err != nil {
		return "", err
	}
	u, err := p.URL()
	if err != nil {
		return "", err
	}
	title, err := p.Title()
	if err != nil {
		return "", err
	}
	return dumpsASCII(omap.New("pageId", pageID, "url", u, "title", title)), nil
}

// dumpsASCII is json.dumps(v) with the default ensure_ascii=True.
func dumpsASCII(v any) string {
	var sb strings.Builder
	for _, r := range omap.Marshal(v, 0) {
		switch {
		case r < 0x80:
			sb.WriteRune(r)
		case r > 0xffff:
			r -= 0x10000
			fmt.Fprintf(&sb, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
		default:
			fmt.Fprintf(&sb, `\u%04x`, r)
		}
	}
	return sb.String()
}

func str(args *omap.Map, key string) string {
	v, _ := args.Get(key)
	s, _ := v.(string)
	return s
}

func strPtr(args *omap.Map, key string) *string {
	if v, _ := args.Get(key); v != nil {
		s := v.(string)
		return &s
	}
	return nil
}

func boolean(args *omap.Map, key string) bool {
	v, _ := args.Get(key)
	b, _ := v.(bool)
	return b
}

func integer(args *omap.Map, key string) int {
	v, _ := args.Get(key)
	n, _ := v.(int)
	return n
}

func stringList(args *omap.Map, key string) []string {
	v, _ := args.Get(key)
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

// cut is cut of mcp_server.py: at most maxChars characters, with a marker
// of what was left out.
func cut(text string, maxChars int) string {
	r := []rune(text)
	if maxChars > 0 && len(r) > maxChars {
		return string(r[:maxChars]) + fmt.Sprintf("\n... [truncated, %d more chars]", len(r)-maxChars)
	}
	return text
}

func target(args *omap.Map) *scenario.Locator {
	return &scenario.Locator{Type: str(args, "by"), Value: str(args, "target")}
}

// act runs element steps on the tab and returns its pageInfo.
func (s *Server) act(args *omap.Map, steps ...*scenario.Step) (result, error) {
	return s.run(func(sess *browser.Session) (string, error) {
		pid := pageIDOf(sess, str(args, "page_id"))
		for _, step := range steps {
			if _, err := sess.Do(step, pid); err != nil {
				return "", err
			}
		}
		return pageInfo(sess, pid)
	})
}

// step runs one scenario step (timeout_ms becomes its timeout) on the tab
// and returns the step data as JSON.
func (s *Server) step(args *omap.Map, raw *omap.Map) (result, error) {
	if ms := integer(args, "timeout_ms"); ms > 0 {
		raw.Set("timeout", ms)
	}
	st, err := scenario.ParseStep(raw)
	if err != nil {
		return result{}, toolError(err.Error())
	}
	return s.run(func(sess *browser.Session) (string, error) {
		data, err := sess.Do(st, pageIDOf(sess, str(args, "page_id")))
		if err != nil {
			return "", err
		}
		return dumpsASCII(data), nil
	})
}

// first makes the engine act on the first match, as Python's .first does.
var first = new(int)

func (s *Server) tools() map[string]toolFunc {
	actionMs := s.settings.Timeouts.ActionMs
	navMs := s.settings.Timeouts.NavigationMs
	return map[string]toolFunc{
		"browser_navigate": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				m, err := sess.Navigate(pageIDOf(sess, str(a, "page_id")), str(a, "url"), navMs)
				if err != nil {
					return "", err
				}
				return dumpsASCII(m), nil
			})
		},
		"browser_history": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				m, err := sess.History(pageIDOf(sess, str(a, "page_id")), str(a, "direction"), navMs)
				if err != nil {
					return "", err
				}
				return dumpsASCII(m), nil
			})
		},
		"browser_snapshot": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				pid := pageIDOf(sess, str(a, "page_id"))
				var snap *browser.Snapshot
				var err error
				if str(a, "target") != "" {
					snap, err = sess.ElementSnapshot(pid, *target(a), actionMs)
				} else {
					snap, err = sess.Snapshot(pid, actionMs)
				}
				if err != nil {
					return "", err
				}
				text := fmt.Sprintf("URL: %s\nTitle: %s\n%s", snap.URL, snap.Title, snap.Snapshot)
				if snap.Truncated {
					text += "\n[truncated]"
				}
				return cut(text, integer(a, "max_chars")), nil
			})
		},
		"browser_screenshot": func(a *omap.Map) (result, error) {
			var png []byte
			_, err := s.run(func(sess *browser.Session) (string, error) {
				var loc *scenario.Locator
				if str(a, "target") != "" {
					loc = target(a)
				}
				var err error
				png, err = sess.Screenshot(pageIDOf(sess, str(a, "page_id")), boolean(a, "full_page"), loc, actionMs)
				return "", err
			})
			return result{png: png}, err
		},
		"browser_click": func(a *omap.Map) (result, error) {
			action := "click"
			if boolean(a, "double") {
				action = "dblclick"
			}
			return s.act(a, &scenario.Step{Action: action, Locator: target(a), Index: first, Timeout: &actionMs})
		},
		"browser_hover": func(a *omap.Map) (result, error) {
			return s.act(a, &scenario.Step{Action: "hover", Locator: target(a), Index: first, Timeout: &actionMs})
		},
		"browser_type": func(a *omap.Map) (result, error) {
			text := str(a, "text")
			steps := []*scenario.Step{{Action: "fill", Locator: target(a), Index: first, Value: &text, Timeout: &actionMs}}
			if boolean(a, "submit") {
				steps = append(steps, &scenario.Step{Action: "press", Locator: target(a), Key: "Enter", Timeout: &actionMs})
			}
			return s.act(a, steps...)
		},
		"browser_press_key": func(a *omap.Map) (result, error) {
			return s.act(a, &scenario.Step{Action: "press", Key: str(a, "key")})
		},
		"browser_select_option": func(a *omap.Map) (result, error) {
			return s.act(a, &scenario.Step{Action: "select", Locator: target(a),
				Options: stringList(a, "values"), Timeout: &actionMs})
		},
		"browser_file_upload": func(a *omap.Map) (result, error) {
			return s.act(a, &scenario.Step{Action: "upload", Locator: target(a),
				Files: stringList(a, "paths"), Timeout: &actionMs})
		},
		"browser_evaluate": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				data, err := sess.Do(&scenario.Step{Action: "evaluate", Script: str(a, "expression")},
					pageIDOf(sess, str(a, "page_id")))
				if err != nil {
					return "", err
				}
				v, _ := data.(*omap.Map).Get("result")
				return omap.Marshal(v, 0), nil
			})
		},
		"browser_wait_for": func(a *omap.Map) (result, error) {
			ms := integer(a, "timeout_ms")
			return s.act(a, &scenario.Step{Action: "wait-text", Text: str(a, "text"),
				Gone: boolean(a, "gone"), Timeout: &ms})
		},
		"browser_get_text": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				pid := pageIDOf(sess, str(a, "page_id"))
				var text string
				var err error
				if str(a, "target") != "" {
					text, err = sess.ElementText(pid, *target(a), actionMs)
				} else {
					text, err = sess.Content(pid, "text")
				}
				return cut(text, integer(a, "max_chars")), err
			})
		},
		"browser_scroll": func(a *omap.Map) (result, error) {
			if str(a, "target") != "" {
				return s.act(a, &scenario.Step{Action: "mouse-scroll-to", Locator: target(a), Timeout: &actionMs})
			}
			dx, dy := integer(a, "delta_x"), integer(a, "delta_y")
			return s.act(a, &scenario.Step{Action: "scroll", DeltaX: &dx, DeltaY: &dy})
		},
		"browser_cookies": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				var err error
				switch str(a, "action") {
				case "set":
					v, _ := a.Get("cookies")
					list, _ := v.([]any)
					if len(list) == 0 {
						return "", toolError("cookies is required to set cookies")
					}
					var cookies []*omap.Map
					for _, c := range list {
						cookies = append(cookies, c.(*omap.Map))
					}
					err = sess.AddCookies(cookies)
				case "clear":
					err = sess.ClearCookies(strPtr(a, "name"), strPtr(a, "domain"), strPtr(a, "path"))
				}
				if err != nil {
					return "", err
				}
				var urls []string
				if v, _ := a.Get("urls"); v != nil {
					urls = stringList(a, "urls")
				}
				cookies, err := sess.CookiesFor(urls)
				return dumpsASCII(cookies), err
			})
		},
		"browser_tabs": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				switch str(a, "action") {
				case "new":
					if _, err := sess.NewTab(str(a, "url")); err != nil {
						return "", err
					}
				case "close":
					if str(a, "page_id") == "" {
						return "", toolError("page_id is required to close a tab")
					}
					if err := sess.CloseTab(str(a, "page_id")); err != nil {
						return "", err
					}
				}
				return dumpsASCII(sess.ListPages()), nil
			})
		},
		"browser_logs": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				items, err := sess.Log(pageIDOf(sess, str(a, "page_id")), str(a, "kind"), boolean(a, "clear"))
				return omap.Marshal(items, 0), err
			})
		},
		"browser_handle_dialogs": func(a *omap.Map) (result, error) {
			sess, err := s.session()
			if err != nil {
				return result{}, err
			}
			sess.SetDialogPolicy(boolean(a, "accept"), strPtr(a, "prompt_text"))
			return result{text: dumpsASCII(sess.DialogPolicy())}, nil
		},
		"browser_solve_challenge": func(a *omap.Map) (result, error) {
			return s.run(func(sess *browser.Session) (string, error) {
				m, err := sess.SolveChallenge(str(a, "page_id"), integer(a, "timeout_ms"))
				if err != nil {
					return "", err
				}
				return dumpsASCII(m), nil
			})
		},
		"browser_download": func(a *omap.Map) (result, error) {
			step := omap.New("action", "download", "dir", str(a, "dir"))
			if u := strPtr(a, "url"); u != nil {
				step.Set("url", *u)
			}
			if str(a, "target") != "" {
				step.Set("locator", target(a).Dump())
			}
			if f := strPtr(a, "file"); f != nil {
				step.Set("file", *f)
			}
			if n, _ := a.Get("max_bytes"); n != nil {
				step.Set("maxBytes", n)
			}
			return s.step(a, step)
		},
		"browser_capture_start": func(a *omap.Map) (result, error) {
			step := omap.New("action", "capture-start", "limit", integer(a, "limit"), "maxBytes", integer(a, "max_bytes"))
			if p := strPtr(a, "pattern"); p != nil {
				step.Set("pattern", *p)
			}
			if v, _ := a.Get("types"); v != nil {
				step.Set("types", v)
			}
			return s.step(a, step)
		},
		"browser_capture_get": func(a *omap.Map) (result, error) {
			step := omap.New("action", "capture-get", "clear", boolean(a, "clear"))
			if d := strPtr(a, "dir"); d != nil {
				step.Set("dir", *d)
			}
			return s.step(a, step)
		},
		"browser_capture_stop": func(a *omap.Map) (result, error) {
			return s.step(a, omap.New("action", "capture-stop"))
		},
		"browser_save_media": func(a *omap.Map) (result, error) {
			step := omap.New("action", "save-media", "dir", str(a, "dir"), "limit", integer(a, "limit"))
			if sel := strPtr(a, "selector"); sel != nil {
				step.Set("locator", omap.New("type", "css", "value", *sel))
			}
			if v, _ := a.Get("types"); v != nil {
				step.Set("types", v)
			}
			if p := strPtr(a, "pattern"); p != nil {
				step.Set("pattern", *p)
			}
			if n, _ := a.Get("max_bytes"); n != nil {
				step.Set("maxBytes", n)
			}
			return s.step(a, step)
		},
		"browser_run_script":   s.runScript,
		"browser_profile_list": func(*omap.Map) (result, error) { return s.profileList() },
		"browser_profile_switch": func(a *omap.Map) (result, error) {
			return s.switchProfile(str(a, "profile"), boolean(a, "create"))
		},
		"browser_profile_proxy": s.profileProxy,
		"browser_close": func(*omap.Map) (result, error) {
			s.closeBrowser()
			return result{text: "closed"}, nil
		},
	}
}

func (s *Server) runScript(a *omap.Map) (result, error) {
	script, file := strPtr(a, "script"), strPtr(a, "file")
	if (script == nil) == (file == nil) {
		return result{}, toolError("Pass exactly one of script or file")
	}
	var def *scenario.Script
	var err error
	if file != nil {
		def, err = scenario.Load(*file)
	} else {
		cwd, _ := os.Getwd()
		def, err = scenario.Parse(*script, cwd)
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return result{}, toolErr(err)
	} else if err != nil {
		msg := []rune("Invalid script: " + err.Error())
		if len(msg) > 2000 {
			msg = msg[:2000]
		}
		return result{}, toolError(string(msg))
	}
	var vars *omap.Map
	if v, _ := a.Get("vars"); v != nil {
		vars = v.(*omap.Map)
	}
	return s.run(func(sess *browser.Session) (string, error) {
		res, err := engine.Run(sess, def, engine.Options{PageID: str(a, "page_id"), Vars: vars})
		if err != nil {
			return "", err
		}
		return omap.Marshal(res.Map(), 0), nil
	})
}
