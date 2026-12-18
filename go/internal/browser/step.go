package browser

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/engine"
	"github.com/foxzi/autobrowser-client/go/internal/omap"
	"github.com/foxzi/autobrowser-client/go/internal/scenario"
)

// ActionTimeout is the default action timeout in milliseconds.
func (s *Session) ActionTimeout() int { return s.settingsT.ActionMs }

// ExecuteStep is executor.execute_step for the actions the Go version supports.
func (s *Session) ExecuteStep(step *scenario.Step, pageID string) *engine.StepResult {
	res := &engine.StepResult{Action: step.Action, Success: true}
	t0 := time.Now()
	data, err := s.run(step, pageID)
	if err != nil {
		res.Success = false
		res.Error = strings.TrimPrefix(err.Error(), ": ")
		slog.Warn(fmt.Sprintf("Step '%s' failed: %s", step.Action, err))
	} else {
		res.Data = data
	}
	res.DurationMs = float64(time.Since(t0).Microseconds()) / 1000
	return res
}

func need(step *scenario.Step, what string) error {
	return apperr.Invalid(fmt.Sprintf("%s action requires '%s'", step.Action, what))
}

func (s *Session) run(step *scenario.Step, pageID string) (any, error) {
	eff := pageID
	if step.Page != "" {
		eff = step.Page
	}
	t, err := s.tab(eff)
	if err != nil {
		return nil, err
	}
	timeout := s.settingsT.ActionMs
	if step.Timeout != nil && *step.Timeout != 0 {
		timeout = *step.Timeout
	}
	locate := func() (*loc, error) {
		if step.Locator == nil {
			return nil, need(step, "locator")
		}
		return t.locator(*step.Locator, step.Index)
	}

	switch step.Action {
	case "open":
		if step.URL == "" {
			return nil, apperr.Invalid("open action requires 'url'")
		}
		ms, state := s.settingsT.NavigationMs, "load"
		if step.Timeout != nil && *step.Timeout != 0 {
			ms = *step.Timeout
		}
		if step.WaitUntil == "domcontentloaded" {
			state = step.WaitUntil
		}
		if err := t.gotoState(step.URL, state, ms); err != nil {
			return nil, err
		}
		u, _ := t.url()
		return omap.New("url", u), nil

	case "wait":
		switch {
		case step.WaitUntil == "networkidle":
			return nil, t.waitNetworkIdle(timeout)
		case step.WaitUntil == "load" || step.WaitUntil == "domcontentloaded":
			return nil, t.waitState(step.WaitUntil, timeout)
		case step.WaitUntil == "visible" || step.WaitUntil == "hidden":
			l, err := locate()
			if err != nil {
				return nil, err
			}
			_, err = l.waitFor("wait_for", step.WaitUntil, timeout)
			return nil, err
		case step.Timeout != nil && *step.Timeout != 0:
			time.Sleep(time.Duration(*step.Timeout) * time.Millisecond)
			return nil, nil
		}
		return nil, t.waitState("load", timeout)

	case "find":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		if _, err := l.waitFor("wait_for", "attached", timeout); err != nil {
			return nil, err
		}
		n, err := l.count()
		if err != nil {
			return nil, err
		}
		return omap.New("found", n), nil

	case "click", "dblclick", "hover":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		api := map[string]string{"click": "click", "dblclick": "dblclick", "hover": "hover"}[step.Action]
		return nil, l.pointer(api, timeout)

	case "focus":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		el, err := l.waitFor("focus", "attached", timeout)
		if err != nil {
			return nil, err
		}
		return nil, el.Focus()

	case "fill", "clear":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		value := ""
		if step.Action == "fill" {
			if step.Value == nil {
				return nil, need(step, "value")
			}
			value = *step.Value
		}
		return nil, l.fill(step.Action, value, timeout)

	case "check", "uncheck":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		return nil, l.setChecked(step.Action, step.Action == "check", timeout)

	case "type":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		if step.Value == nil {
			return nil, need(step, "value")
		}
		if err := l.pointer("click", timeout); err != nil {
			return nil, err
		}
		delay := 50
		if step.Delay != nil {
			delay = *step.Delay
		}
		for _, ch := range *step.Value {
			if err := t.typeRune(ch); err != nil {
				return nil, err
			}
			d := float64(delay) * (0.5 + rand.Float64())
			time.Sleep(time.Duration(d * float64(time.Millisecond)))
		}
		return nil, nil

	case "press":
		if step.Key == "" {
			return nil, need(step, "key")
		}
		if step.Locator != nil {
			l, err := locate()
			if err != nil {
				return nil, err
			}
			el, err := l.waitFor("press", "attached", timeout)
			if err != nil {
				return nil, err
			}
			if err := el.Focus(); err != nil {
				return nil, err
			}
			return nil, l.navWait("press", timeout, time.Now(), func() error { return t.press(step.Key) })
		}
		return nil, t.press(step.Key)

	case "scroll":
		dx, dy := 0, 0
		if step.DeltaX != nil {
			dx = *step.DeltaX
		}
		if step.DeltaY != nil {
			dy = *step.DeltaY
		}
		return nil, t.page.Mouse.Scroll(float64(dx), float64(dy), 1)

	case "screenshot":
		if step.File == "" {
			return nil, need(step, "file")
		}
		out, err := engine.ValidateOutputPath(step.File)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return nil, err
		}
		if err := t.screenshot(out, step.FullPage); err != nil {
			return nil, err
		}
		st, err := os.Stat(out)
		if err != nil {
			return nil, err
		}
		return omap.New("file", step.File, "fullPage", step.FullPage, "bytes", int(st.Size())), nil

	case "get-content":
		format := step.Format
		if format == "" {
			format = "html"
		}
		content, err := s.content(t, format)
		if err != nil {
			return nil, err
		}
		return omap.New("format", format, "length", utf8.RuneCountInString(content), "content", content), nil

	case "get-cookies":
		cookies, err := s.Cookies()
		if err != nil {
			return nil, err
		}
		return omap.New("cookies", cookies), nil

	case "get-headers":
		return omap.New("headers", s.Headers(eff)), nil

	case "save":
		if step.File == "" {
			return nil, need(step, "file")
		}
		out, err := engine.ValidateOutputPath(step.File)
		if err != nil {
			return nil, err
		}
		var content string
		if step.Value != nil {
			content = *step.Value
		} else {
			format := step.Format
			if format == "" {
				format = "html"
			}
			if content, err = s.content(t, format); err != nil {
				return nil, err
			}
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(out, []byte(content), 0o644); err != nil {
			return nil, err
		}
		return omap.New("file", step.File, "bytes", len(content)), nil

	case "solve-challenge":
		ms := 60000
		if step.Timeout != nil && *step.Timeout != 0 {
			ms = *step.Timeout
		}
		return s.SolveChallenge(eff, ms)

	case "browse-tabs":
		dy := 400
		if step.DeltaY != nil && *step.DeltaY != 0 {
			dy = *step.DeltaY
		}
		return s.browseTabs(dy, timeout), nil

	case "submit", "select", "upload", "read", "mouse-scroll-to":
		l, err := t.firstLoc(step)
		if err != nil {
			return nil, err
		}
		switch step.Action {
		case "submit":
			return nil, l.submit(timeout)
		case "select":
			options := step.Options
			if len(options) == 0 && step.Value != nil {
				options = []string{*step.Value}
			}
			selected, err := l.selectOption(options, timeout)
			if err != nil {
				return nil, err
			}
			return omap.New("selected", selected), nil
		case "upload":
			return l.upload(step.Files, timeout)
		case "read":
			return l.read(timeout)
		}
		_, err = l.actionable("scroll_into_view_if_needed", timeout)
		return nil, err

	case "mouse-move":
		if step.X == nil || step.Y == nil {
			return nil, need(step, "x' and 'y")
		}
		steps := 1
		if step.MoveSteps != nil && *step.MoveSteps != 0 {
			steps = *step.MoveSteps
		}
		return nil, t.page.Mouse.MoveLinear(proto.Point{X: *step.X, Y: *step.Y}, steps)

	case "mouse-random":
		if step.EndX == nil || step.EndY == nil {
			return nil, need(step, "endX' and 'endY")
		}
		steps, duration, jitter := 25, 300, 3.0
		if step.MoveSteps != nil && *step.MoveSteps != 0 {
			steps = *step.MoveSteps
		}
		if step.DurationMs != nil {
			duration = *step.DurationMs
		}
		if step.Jitter != nil {
			jitter = *step.Jitter
		}
		n, err := t.mouseRandom(step.StartX, step.StartY, *step.EndX, *step.EndY, steps, duration, jitter, step.Seed)
		if err != nil {
			return nil, err
		}
		return omap.New("points", n), nil

	case "evaluate":
		v, err := t.evaluate(step.Script, step.Args)
		if err != nil {
			return nil, err
		}
		return omap.New("result", v), nil

	case "history":
		ms := s.settingsT.NavigationMs
		if step.Timeout != nil && *step.Timeout != 0 {
			ms = *step.Timeout
		}
		if err := t.history(step.Direction, ms); err != nil {
			return nil, err
		}
		u, _ := t.url()
		return omap.New("url", u), nil

	case "wait-text":
		l, err := t.locator(scenario.Locator{Type: "text", Value: step.Text}, nil)
		if err != nil {
			return nil, err
		}
		state := "visible"
		if step.Gone {
			state = "hidden"
		}
		_, err = l.waitFor("wait_for", state, timeout)
		return nil, err

	case "extract":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		var v any
		if step.Fields != nil {
			v, err = l.extractFields(step.Fields, step.All, timeout)
		} else {
			v, err = l.extract(step.All, step.Attribute, timeout)
		}
		if err != nil {
			return nil, err
		}
		return omap.New("value", v), nil

	case "download":
		dir := step.Dir
		if dir == "" {
			dir = defaultDownloadDir
		}
		var maxBytes int64
		if step.MaxBytes != nil {
			maxBytes = int64(*step.MaxBytes)
		}
		if step.URL != "" {
			return t.downloadURL(step.URL, dir, step.File, maxBytes, timeout)
		}
		l, err := t.firstLoc(step)
		if err != nil {
			return nil, err
		}
		return t.downloadClick(l, dir, step.File, maxBytes, timeout)

	case "save-media":
		return t.saveMedia(step, timeout)

	case "capture-start":
		t.captureStart(step)
		return nil, nil

	case "capture-get":
		return t.captureGet(step, timeout)

	case "capture-stop":
		t.captureStop()
		return nil, nil

	case "find-all":
		l, err := locate()
		if err != nil {
			return nil, err
		}
		return l.findAll(timeout)
	}
	return nil, fmt.Errorf("Unknown action: %s", step.Action)
}

// content is BrowserSession.get_content.
func (s *Session) content(t *tab, format string) (string, error) {
	var c string
	var err error
	if format == "text" {
		c, err = t.InnerText()
	} else {
		c, err = t.Content()
	}
	if err != nil {
		return "", err
	}
	if max := s.output.MaxContentBytes; max > 0 && len(c) > max {
		c = strings.ToValidUTF8(c[:max], "")
	}
	return c, nil
}

// withTimeout bounds the element operations; an expired bound is reported in
// the Playwright form.
func (l *loc) withTimeout(api string, ms int, el *rod.Element, fn func(*rod.Element) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ms)*time.Millisecond)
	defer cancel()
	err := fn(el.Context(ctx))
	if err != nil && (errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil) {
		return l.timeoutErr(api, ms, "")
	}
	return err
}

// pointer is click, dblclick and hover: wait until visible, scroll, then use the mouse.
func (l *loc) pointer(api string, ms int) error {
	start := time.Now()
	el, err := l.actionable(api, ms)
	if err != nil {
		return err
	}
	left := max(ms-int(time.Since(start).Milliseconds()), 1)
	switch api {
	case "hover":
		return l.withTimeout(api, left, el, func(e *rod.Element) error { return e.Hover() })
	case "dblclick":
		return l.withTimeout(api, left, el, func(e *rod.Element) error {
			return e.Click(proto.InputMouseButtonLeft, 2)
		})
	}
	return l.navWait(api, ms, start, func() error {
		return l.withTimeout(api, left, el, func(e *rod.Element) error {
			return e.Click(proto.InputMouseButtonLeft, 1)
		})
	})
}

// navWait runs a click or an element press like Playwright's
// waitForSignalsCreatedBy: a main frame navigation the action requested is
// waited for until it commits (or stops loading), within the step timeout.
func (l *loc) navWait(api string, ms int, start time.Time, action func() error) error {
	t := l.t
	main := proto.PageFrameID(t.target)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requested := make(chan struct{})
	done := make(chan struct{})
	isRequested := false
	settle := func(id proto.PageFrameID) bool {
		if id == main && isRequested {
			close(done)
			return true
		}
		return false
	}
	// the handlers run one at a time on the wait goroutine
	wait := t.page.Context(ctx).EachEvent(func(e *proto.PageFrameRequestedNavigation) {
		if !isRequested && e.FrameID == main && e.Disposition == proto.PageClientNavigationDispositionCurrentTab {
			isRequested = true
			close(requested)
		}
	}, func(e *proto.PageFrameNavigated) bool {
		return settle(e.Frame.ID)
	}, func(e *proto.PageNavigatedWithinDocument) bool {
		return settle(e.FrameID)
	}, func(e *proto.PageFrameStoppedLoading) bool {
		return settle(e.FrameID)
	})
	go wait()
	if err := action(); err != nil {
		return err
	}
	// a round trip, so that the events of the action have arrived; the short
	// grace covers their hand-over to the wait goroutine
	_ = proto.PageEnable{}.Call(t.page)
	select {
	case <-requested:
	case <-time.After(20 * time.Millisecond):
		return nil
	}
	left := time.Duration(ms)*time.Millisecond - time.Since(start)
	select {
	case <-done:
		return nil
	case <-time.After(left):
		return l.timeoutErr(api, ms, "")
	}
}

// fill selects the field content and replaces it.
func (l *loc) fill(api, value string, ms int) error {
	el, err := l.actionable(api, ms)
	if err != nil {
		return err
	}
	if err := el.Focus(); err != nil {
		return err
	}
	_, err = el.Eval(`function() {
		if (this.select) this.select();
		else if (this.isContentEditable) document.execCommand('selectAll', false);
	}`)
	if err != nil {
		return err
	}
	if value == "" {
		_, err = el.Eval(`function() {
			if ('value' in this) this.value = ''; else this.textContent = '';
			this.dispatchEvent(new Event('input', {bubbles: true}));
			this.dispatchEvent(new Event('change', {bubbles: true}));
		}`)
		return err
	}
	return l.t.page.InsertText(value)
}

func (l *loc) setChecked(api string, want bool, ms int) error {
	el, err := l.actionable(api, ms)
	if err != nil {
		return err
	}
	// Playwright's checked state: a checkbox or radio input, or an ARIA checkable role
	state := func() (bool, error) {
		r, err := el.Eval(`function() {
			if (this.nodeName === 'INPUT' && ['checkbox', 'radio'].includes(this.type)) return this.checked;
			const roles = ['checkbox', 'menuitemcheckbox', 'option', 'radio', 'switch', 'menuitemradio', 'treeitem'];
			if (roles.includes(this.getAttribute('role') || '')) {
				const a = this.getAttribute('aria-checked');
				return a === 'true' || a === 'mixed';
			}
			return 'error';
		}`)
		if err != nil {
			return false, err
		}
		if r.Value.Str() == "error" {
			return false, fmt.Errorf("Locator.%s: Error: Not a checkbox or radio button\nCall log:\n  - waiting for %s\n", api, l.repr)
		}
		return r.Value.Bool(), nil
	}
	if cur, err := state(); err != nil || cur == want {
		return err
	}
	if err := l.withTimeout(api, ms, el, func(e *rod.Element) error {
		return e.Click(proto.InputMouseButtonLeft, 1)
	}); err != nil {
		return err
	}
	if cur, err := state(); err != nil {
		return err
	} else if cur != want {
		return fmt.Errorf("Locator.%s: Clicking the checkbox did not change its state", api)
	}
	return nil
}

func (t *tab) typeRune(r rune) error {
	if r == '\n' {
		r = '\r'
	}
	if k := rodKey(r); k != 0 {
		return t.page.Keyboard.Type(k)
	}
	return t.page.InsertText(string(r))
}

// press holds the modifiers of "Control+a" while the last key goes down and up.
func (t *tab) press(spec string) error {
	keys, err := parseKey(spec)
	if err != nil {
		return err
	}
	for _, k := range keys {
		if err := t.page.Keyboard.Press(k); err != nil {
			return err
		}
	}
	for i := len(keys) - 1; i >= 0; i-- {
		if err := t.page.Keyboard.Release(keys[i]); err != nil {
			return err
		}
	}
	return nil
}

// history is go_back / go_forward / reload.
func (t *tab) history(direction string, ms int) error {
	if direction == "reload" {
		if err := (proto.PageReload{}).Call(t.page); err != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond)
		return t.waitState("load", ms)
	}
	h, err := proto.PageGetNavigationHistory{}.Call(t.page)
	if err != nil {
		return err
	}
	i := h.CurrentIndex - 1
	if direction == "forward" {
		i = h.CurrentIndex + 1
	}
	if i < 0 || i >= len(h.Entries) {
		return nil // Playwright returns null: nothing to go to
	}
	if err := (proto.PageNavigateToHistoryEntry{EntryID: h.Entries[i].ID}).Call(t.page); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	return nil
}

func (l *loc) extract(all bool, attr string, ms int) (any, error) {
	if _, err := l.waitFor("wait_for", "attached", ms); err != nil {
		return nil, err
	}
	els, err := l.all()
	if err != nil {
		return nil, err
	}
	if all {
		out := []any{}
		for _, el := range els {
			v, err := elementValue(el, attr)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	if len(els) == 0 {
		return nil, l.timeoutErr("inner_text", ms, "")
	}
	return elementValue(els[0], attr)
}

// fieldValues is run on each container element: the fields as an object
// in JSON text; a field is the innerText, an attribute or a property of
// the first matching element (all of them with all), null when missing.
const fieldValues = `function(fields) {
	const value = (el, f) => {
		if (typeof f === 'string') f = {selector: f};
		const one = e => {
			if (f.fields) return object(e, f.fields);
			if (f.attr) return e.getAttribute(f.attr);
			if (f.prop) { const v = e[f.prop]; return v === undefined ? null : v }
			return e.innerText;
		};
		if (f.all) return f.selector ? [...el.querySelectorAll(f.selector)].map(one) : [one(el)];
		const e = f.selector ? el.querySelector(f.selector) : el;
		return e ? one(e) : null;
	};
	const object = (el, fields) => {
		const out = {};
		for (const k of Object.keys(fields)) out[k] = value(el, fields[k]);
		return out;
	};
	return JSON.stringify(object(this, JSON.parse(fields)));
}`

// extractFields is extract with fields: an object of the first container,
// a list of objects of all containers with all.
func (l *loc) extractFields(fields *omap.Map, all bool, ms int) (any, error) {
	if _, err := l.waitFor("wait_for", "attached", ms); err != nil {
		return nil, err
	}
	els, err := l.all()
	if err != nil {
		return nil, err
	}
	if !all && len(els) == 0 {
		return nil, l.timeoutErr("inner_text", ms, "")
	}
	if !all {
		els = els[:1]
	}
	out := []any{}
	for _, el := range els {
		r, err := el.Eval(fieldValues, omap.Marshal(fields, 0))
		if err != nil {
			return nil, err
		}
		v, err := toValue([]byte(r.Value.Str()))
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if !all {
		return out[0], nil
	}
	return out, nil
}

func elementValue(el *rod.Element, attr string) (any, error) {
	if attr != "" {
		r, err := el.Eval(`function(a) { return this.getAttribute(a) }`, attr)
		if err != nil {
			return nil, err
		}
		if r.Value.Nil() {
			return nil, nil
		}
		return r.Value.Str(), nil
	}
	r, err := el.Eval(`function() { return this.innerText }`)
	if err != nil {
		return nil, err
	}
	return r.Value.Str(), nil
}

func (l *loc) findAll(ms int) (any, error) {
	if _, err := l.waitFor("wait_for", "attached", ms); err != nil {
		return nil, err
	}
	els, err := l.all()
	if err != nil {
		return nil, err
	}
	list := []any{}
	for i, el := range els {
		text, err := elementValue(el, "")
		if err != nil {
			return nil, err
		}
		list = append(list, omap.New("index", i, "text", text, "visible", l.visible(el)))
	}
	return omap.New("found", len(els), "elements", list), nil
}
