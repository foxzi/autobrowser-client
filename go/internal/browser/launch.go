package browser

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/cdp"
	"github.com/go-rod/rod/lib/proto"

	"github.com/foxzi/autobrowser-client/go/internal/apperr"
	"github.com/foxzi/autobrowser-client/go/internal/cloak"
	"github.com/foxzi/autobrowser-client/go/internal/config"
	"github.com/foxzi/autobrowser-client/go/internal/engine"
	"github.com/foxzi/autobrowser-client/go/internal/extensions"
	"github.com/foxzi/autobrowser-client/go/internal/fingerprint"
	"github.com/foxzi/autobrowser-client/go/internal/profiles"
	"github.com/foxzi/autobrowser-client/go/internal/proxy"
)

// Options of Start (the arguments of BrowserSession._start).
type Options struct {
	// URLs are opened as the first tabs instead of saved or blank ones.
	URLs      []string
	Profile   string
	UserAgent string
	// Proxy is a proxy URL that wins over the profile proxy and
	// settings.proxy; "none" (any case) disables every proxy.
	Proxy string
	// Headless overrides settings.browser.headless when not nil.
	Headless *bool
	// Viewport overrides settings.browser.viewport when not nil.
	Viewport        *config.ViewportSettings
	PreserveSession bool
	// Fingerprint is nil, a bool, a *fingerprint.Config or a
	// *scenario.FingerprintOverrides (see fingerprint.Resolve).
	Fingerprint any
}

// Session is a running browser: the Go BrowserSession for the cloakbrowser engine.
type Session struct {
	id string
	// stMu guards the state fields: state, err, stoppedAt, lastActivity, dialog.
	stMu         sync.Mutex
	state        State
	err          string
	startedAt    time.Time
	stoppedAt    time.Time
	lastActivity time.Time
	dialog       dialogPolicy
	// callMu runs the calls of the session one at a time (the session thread of Python).
	callMu sync.Mutex

	settings *config.Settings
	cmd      *exec.Cmd
	exited   chan struct{}
	root     *rod.Browser // the CDP connection
	ctx      *rod.Browser // where pages live: root for profiles, an incognito context otherwise
	tmpDir   string       // temporary user-data-dir, removed on Close

	lock       *profiles.Lock
	profileDir string
	relay      *proxy.Relay
	initScript string // fingerprint script added to every new document
	ws         *cdp.WebSocket

	ua        string
	timezone  string // chrome engine: Emulation.setTimezoneOverride of every page
	spoof     *platformSpoof
	viewport  config.ViewportSettings
	mobile    bool
	mu        sync.Mutex
	pages     []*tab
	known     map[proto.TargetTargetID]bool // targets seen by sync, registered or deliberately not
	nextPage  int
	settingsT config.TimeoutsSettings
	output    config.OutputSettings
}

// playwrightSwitches mirrors chromiumSwitches() of the Playwright (patchright)
// bundled with the Python client, minus IGNORE_DEFAULT_ARGS.
func playwrightSwitches() []string {
	disabled := []string{
		"AvoidUnnecessaryBeforeUnloadCheckSync", "DestroyProfileOnBrowserClose", "DialMediaRouteProvider",
		"GlobalMediaControls", "HttpsUpgrades", "LensOverlay", "PaintHolding", "ThirdPartyStoragePartitioning",
		"BlockOriginHeaderModificationOnRedirect", "AvoidCorsURLLoaderRestartOnRedirect", "Translate",
		"AutoDeElevate", "OptimizationHints", "NetworkTimeServiceQuerying", "AimEnabled", "msForceBrowserSignIn",
		"msEdgeUpdateLaunchServicesPreferredVersion",
	}
	return []string{
		"--disable-field-trial-config",
		"--disable-background-networking",
		"--disable-background-timer-throttling",
		"--disable-backgrounding-occluded-windows",
		"--disable-breakpad",
		"--no-default-browser-check",
		"--disable-dev-shm-usage",
		"--disable-edgeupdater",
		"--disable-features=" + strings.Join(disabled, ","),
		"--enable-features=CDPScreenshotNewSurface",
		"--disable-hang-monitor",
		"--disable-prompt-on-repost",
		"--disable-renderer-backgrounding",
		"--disable-updater-scheduler",
		"--force-color-profile=srgb",
		"--no-first-run",
		"--password-store=basic",
		"--use-mock-keychain",
		"--no-service-autorun",
		"--export-tagged-pdf",
		"--disable-search-engine-choice-screen",
		"--edge-skip-compat-layer-relaunch",
		"--disable-infobars",
		"--disable-search-engine-choice-screen",
		"--disable-sync",
		"--disable-blink-features=AutomationControlled",
	}
}

// chromeCommandLine is the whole argument list Playwright would pass:
// switches, headless flags, --no-sandbox when noSandbox, proxy, the
// cloakbrowser args, then the profile and the debugging port.
func chromeCommandLine(userArgs []string, headless, noSandbox bool, proxyServer, userDataDir string, persistent bool) []string {
	args := playwrightSwitches()
	if headless {
		args = append(args, "--headless", "--hide-scrollbars", "--mute-audio",
			"--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4")
	}
	if noSandbox {
		args = append(args, "--no-sandbox")
	}
	if proxyServer != "" {
		args = append(args, "--proxy-server="+proxyServer, "--proxy-bypass-list=<-loopback>")
	}
	args = append(args, userArgs...)
	args = append(args, "--user-data-dir="+userDataDir, "--remote-debugging-port=0")
	if persistent {
		return append(args, "about:blank")
	}
	return append(args, "--no-startup-window")
}

var rootWarning sync.Once

// noSandbox tells whether Chromium gets --no-sandbox: when browser.sandbox
// is off, and always as root, where Chromium refuses to start sandboxed.
func noSandbox(sandbox bool, euid int) bool {
	if !sandbox {
		return true
	}
	if euid == 0 {
		rootWarning.Do(func() {
			slog.Warn("Running as root: Chromium cannot use its sandbox, adding --no-sandbox")
		})
		return true
	}
	return false
}

// SandboxHint is added to a launch error caused by a missing sandbox.
const SandboxHint = "Chromium has no usable sandbox: set browser.sandbox: false " +
	"(AUTOBROWSER_BROWSER_SANDBOX=false) or run Docker with --security-opt seccomp=unconfined"

// withSandboxHint appends SandboxHint when the browser output reports no
// sandbox, or a SUID sandbox helper it cannot use (clearcote ships one).
func withSandboxHint(msg string) string {
	if strings.Contains(msg, "No usable sandbox") || strings.Contains(msg, "SUID sandbox helper binary") {
		return msg + "\n" + SandboxHint
	}
	return msg
}

func startFailed(format string, a ...any) error {
	return apperr.New(apperr.BrowserStartFailed, fmt.Sprintf(format, a...))
}

// Start launches the browser (BrowserSession._start, non-patchright engines).
func Start(settings *config.Settings, opts Options) (*Session, error) {
	s := newSession("", settings)
	if err := s.start(opts); err != nil {
		return nil, err
	}
	return s, nil
}

func newSession(id string, settings *config.Settings) *Session {
	now := time.Now()
	return &Session{id: id, state: StateStarting, startedAt: now, lastActivity: now,
		settings: settings, known: map[proto.TargetTargetID]bool{},
		settingsT: settings.Timeouts, output: settings.Output}
}

func (s *Session) start(opts Options) (err error) {
	settings := s.settings
	if err := settings.Validate(); err != nil {
		return err
	}
	if opts.Profile != "" {
		if err := profiles.ValidateName(opts.Profile); err != nil {
			return err
		}
	}
	defer func() {
		s.stMu.Lock()
		defer s.stMu.Unlock()
		if err == nil {
			s.state = StateRunning
			return
		}
		s.state, s.err, s.stoppedAt = StateFailed, err.Error(), time.Now()
		slog.Error(fmt.Sprintf("Session failed to start: %s", err))
		s.cleanup()
		var ae *apperr.Error
		if !errors.As(err, &ae) || ae.Code != apperr.BrowserStartFailed {
			err = apperr.New(apperr.BrowserStartFailed, err.Error())
		}
	}()

	profileProxy := ""
	if opts.Profile != "" {
		if profileProxy, err = profiles.ReadProxy(filepath.Join(settings.Profiles.Dir, opts.Profile)); err != nil {
			return err
		}
	}
	px, source, err := effectiveProxy(opts.Proxy, profileProxy, settings.Proxy)
	if err != nil {
		return err
	}
	proxyURL := ""
	if px.Enabled {
		switch source {
		case sourceOption:
			slog.Info("Using proxy from the start options: " + proxy.Mask(opts.Proxy))
		case sourceProfile:
			slog.Info(fmt.Sprintf("Using proxy from profile '%s': %s", opts.Profile, proxy.Mask(profileProxy)))
		}
		s.relay = proxy.NewRelay(px)
		if err := s.relay.Start(); err != nil {
			return err
		}
		proxyURL = s.relay.HTTPProxyURL()
		slog.Info("Using proxy relay: " + proxyURL)
	}
	headless := settings.Browser.Headless
	if opts.Headless != nil {
		headless = *opts.Headless
	}
	s.viewport = settings.Browser.Viewport
	if opts.Viewport != nil {
		s.viewport = *opts.Viewport
	}
	s.ua = opts.UserAgent
	if s.ua == "" && settings.Browser.UserAgent != nil {
		s.ua = *settings.Browser.UserAgent
	}
	launchArgs := append([]string(nil), settings.Browser.LaunchArgs...)
	var geoTZ, geoLocale string
	if settings.Browser.Geoip {
		if geoTZ, geoLocale, err = cloak.ResolveGeoIP(proxyURL); err != nil {
			return err
		}
		if settings.Browser.Engine == "chrome" {
			s.timezone = geoTZ
		}
	}
	s.spoof = detectPlatformFromUA(s.ua)
	s.mobile = s.spoof != nil && s.spoof.mobile

	execPath := ""
	if settings.Browser.ExecutablePath != nil {
		execPath = *settings.Browser.ExecutablePath
	}
	bin, err := findBinary(settings.Browser.Engine, execPath)
	if err != nil {
		return err
	}
	if fp := settings.Browser.FingerprintPlatform; fp != nil && *fp != "" {
		if settings.Browser.Engine == "chrome" {
			warnUnsupported("chrome", "fingerprintPlatform", "browser.fingerprintPlatform is not supported by chrome, ignored")
		} else {
			launchArgs = append(launchArgs, "--fingerprint-platform="+*fp)
		}
	}
	launchArgs = append(launchArgs, fingerprintOptionArgs(settings.Browser.Engine, settings.Browser.FingerprintOptions)...)
	if opts.Profile != "" {
		launchArgs = extensionArgs(settings.Browser.Engine, launchArgs, filepath.Join(settings.Profiles.Dir, opts.Profile))
	}
	chromeArgs := BuildArgs(settings.Browser.Engine, launchArgs, headless, geoTZ, geoLocale)

	userDataDir := ""
	if opts.Profile != "" {
		s.profileDir = filepath.Join(settings.Profiles.Dir, opts.Profile)
		if err := os.MkdirAll(s.profileDir, 0o755); err != nil {
			return err
		}
		s.lock = profiles.NewLock(s.profileDir)
		if err := s.lock.Acquire(); err != nil {
			return err
		}
		// Python appends --restore-last-session to launch_args after the
		// cloakbrowser args were built, so Chromium never gets it; same here.
		slog.Info("Using profile directory: " + s.profileDir)
		userDataDir = s.profileDir
	} else {
		if s.tmpDir, err = os.MkdirTemp("", "autobrowser_chromium_profile-"); err != nil {
			return err
		}
		userDataDir = s.tmpDir
	}
	if policy := webrtcPolicy(settings, px.Enabled); policy != "" {
		if err := writeWebrtcPolicy(userDataDir, policy); err != nil {
			return err
		}
	}

	args := chromeCommandLine(chromeArgs, headless, noSandbox(settings.Browser.Sandbox, os.Geteuid()), proxyURL, userDataDir, opts.Profile != "")
	wsURL, err := s.launch(bin, args)
	if err != nil {
		return err
	}
	s.ws = &cdp.WebSocket{}
	if err := s.ws.Connect(context.Background(), wsURL, nil); err != nil {
		return err
	}
	s.root = rod.New().Client(cdp.New().Start(s.ws)).NoDefaultDevice()
	if err := s.root.Connect(); err != nil {
		return err
	}
	if opts.Profile != "" {
		s.ctx = s.root
	} else if s.ctx, err = s.root.Incognito(); err != nil {
		return err
	}
	if settings.Browser.Engine == "chrome" && headless && s.ua == "" {
		if err := s.hideHeadless(); err != nil {
			return err
		}
	}

	fp, err := fingerprint.Resolve(s.profileDir, opts.Fingerprint, fingerprintPlatform(s.ua, s.mobile))
	if err != nil {
		return err
	}
	if fp != nil {
		applyGPUOptions(fp, s.settings.Browser.Engine, s.settings.Browser.FingerprintOptions)
		s.initScript = fingerprint.InitScript(fp)
		slog.Info(fmt.Sprintf("Fingerprint spoofing enabled (seed=%d)", fp.Seed))
	}
	if err := s.autoAttach(); err != nil {
		return err
	}

	if err := s.openPages(opts); err != nil {
		return err
	}
	slog.Info("Session is running")
	return nil
}

// extensionArgs adds the extensions of the profile directory to the launch
// args (merged with --load-extension the user already passed).
func extensionArgs(engine string, args []string, profileDir string) []string {
	exts := extensions.List(profileDir)
	if len(exts) == 0 {
		return args
	}
	if engine == "chrome" { // --disable-features=DisableLoadExtensionCommandLineSwitch no longer helps
		warnUnsupported("chrome", "extensions", "Google Chrome ignores --load-extension: the profile extensions "+
			"are not loaded, use clearcote, fingerprint-chromium or cloakbrowser")
		return args
	}
	paths := make([]string, len(exts))
	names := make([]string, len(exts))
	for i, e := range exts {
		paths[i], names[i] = e.Path, e.Name
	}
	slog.Info("Loading extensions: " + strings.Join(names, ", "))
	return extensions.MergeArgs(args, paths)
}

// hideHeadless makes the user agent of headless Chrome say Chrome instead of
// HeadlessChrome. The UA and the client hints metadata are read from chrome://version in
// a throwaway context; the emulation applies them to every page.
func (s *Session) hideHeadless() error {
	ctx, err := s.root.Incognito()
	if err != nil {
		return err
	}
	defer func() { _ = proto.TargetDisposeBrowserContext{BrowserContextID: ctx.BrowserContextID}.Call(s.root) }()
	page, err := ctx.Page(proto.TargetCreateTarget{URL: "chrome://version"})
	if err != nil {
		return err
	}
	res, err := page.Eval(`async () => JSON.stringify({ua: navigator.userAgent,
		meta: await navigator.userAgentData.getHighEntropyValues(
			["architecture", "bitness", "fullVersionList", "model", "platformVersion", "wow64"])})`)
	if err != nil {
		return err
	}
	var v struct {
		UA   string                            `json:"ua"`
		Meta *proto.EmulationUserAgentMetadata `json:"meta"`
	}
	if err := json.Unmarshal([]byte(res.Value.Str()), &v); err != nil {
		return err
	}
	if strings.Contains(v.UA, "HeadlessChrome/") {
		s.ua = strings.Replace(v.UA, "HeadlessChrome/", "Chrome/", 1)
		s.spoof = &platformSpoof{meta: v.Meta}
	}
	return nil
}

// Where the effective proxy comes from.
const (
	sourceOption   = "option"
	sourceProfile  = "profile"
	sourceSettings = "settings"
)

// effectiveProxy picks the proxy of a start: the explicit URL, else the proxy
// of the profile, else the global one. "none" (any case) as the explicit URL
// disables all of them. The proxy is not Enabled when none applies; the
// relay settings (socks2httpBin, localPort) always come from the global proxy.
func effectiveProxy(optsProxy, profileProxy string, global config.ProxySettings) (config.ProxySettings, string, error) {
	url, source := optsProxy, sourceOption
	if url == "" {
		url, source = profileProxy, sourceProfile
	}
	if url == "" {
		return global, sourceSettings, nil
	}
	if strings.EqualFold(url, "none") {
		global.Enabled = false
		return global, "", nil
	}
	p, err := proxy.ParseChecked(url)
	if err != nil {
		return p, source, err
	}
	p.Socks2httpBin, p.LocalPort = global.Socks2httpBin, global.LocalPort
	return p, source, nil
}

// webrtcPolicy is the explicit browser.webrtcPolicy; with a proxy,
// disable_non_proxied_udp (WebRTC UDP would leak the real IP); otherwise "".
func webrtcPolicy(settings *config.Settings, proxied bool) string {
	if p := settings.Browser.WebrtcPolicy; p != nil && *p != "" {
		return *p
	}
	if proxied {
		return "disable_non_proxied_udp"
	}
	return ""
}

// writeWebrtcPolicy sets webrtc.ip_handling_policy in <dir>/Default/Preferences.
// Chromium has no working command-line switch for it; the profile pref also
// applies to incognito contexts.
func writeWebrtcPolicy(userDataDir, policy string) error {
	dir := filepath.Join(userDataDir, "Default")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "Preferences")
	prefs := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		var loaded map[string]any
		if json.Unmarshal(data, &loaded) == nil && loaded != nil {
			prefs = loaded
		}
	}
	webrtc, ok := prefs["webrtc"].(map[string]any)
	if !ok {
		webrtc = map[string]any{}
		prefs["webrtc"] = webrtc
	}
	webrtc["ip_handling_policy"] = policy
	data, err := json.Marshal(prefs)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	slog.Info("WebRTC IP handling policy: " + policy)
	return nil
}

var warnedOptions sync.Map // "engine/key" already warned about

// warnUnsupported logs msg once per process for the engine and setting key.
func warnUnsupported(engine, key, msg string) {
	if _, seen := warnedOptions.LoadOrStore(engine+"/"+key, true); !seen {
		slog.Warn(msg)
	}
}

// fingerprintOptionArgs returns --switch=value for each set
// browser.fingerprintOptions entry the engine supports. An unsupported entry is
// skipped with a warning, once per process.
func fingerprintOptionArgs(engine string, o config.FingerprintOptions) []string {
	type opt struct {
		key, switchName, fpcSwitch string // fpcSwitch "" = unsupported by fingerprint-chromium
		value                      any
	}
	var opts []opt
	add := func(key, sw, fpc string, v any) { opts = append(opts, opt{key, sw, fpc, v}) }
	if o.HardwareConcurrency != nil {
		add("hardwareConcurrency", "--fingerprint-hardware-concurrency", "--fingerprint-hardware-concurrency", *o.HardwareConcurrency)
	}
	if o.DeviceMemory != nil {
		add("deviceMemory", "--fingerprint-device-memory", "--fingerprint-memory", *o.DeviceMemory)
	}
	if o.Brand != nil {
		add("brand", "--fingerprint-brand", "--fingerprint-brand", *o.Brand)
	}
	if o.BrandVersion != nil {
		add("brandVersion", "--fingerprint-brand-version", "--fingerprint-brand-version", *o.BrandVersion)
	}
	if o.PlatformVersion != nil {
		add("platformVersion", "--fingerprint-platform-version", "--fingerprint-platform-version", *o.PlatformVersion)
	}
	if o.ScreenWidth != nil {
		add("screenWidth", "--fingerprint-screen-width", "", *o.ScreenWidth)
	}
	if o.ScreenHeight != nil {
		add("screenHeight", "--fingerprint-screen-height", "", *o.ScreenHeight)
	}
	if o.GpuVendor != nil {
		add("gpuVendor", "--fingerprint-gpu-vendor", "", *o.GpuVendor)
	}
	if o.GpuRenderer != nil {
		add("gpuRenderer", "--fingerprint-gpu-renderer", "", *o.GpuRenderer)
	}
	var args []string
	for _, p := range opts {
		name := ""
		switch engine {
		case "clearcote", "cloakbrowser":
			name = p.switchName
		case "fingerprint-chromium":
			name = p.fpcSwitch
		}
		if name == "" {
			warnUnsupported(engine, p.key, "browser.fingerprintOptions."+p.key+" is not supported by "+engine+", ignored")
			continue
		}
		args = append(args, fmt.Sprintf("%s=%v", name, p.value))
	}
	return args
}

// applyGPUOptions sets the WebGL vendor/renderer of fp to gpuVendor/gpuRenderer.
// The JS fingerprint (a profile's fingerprint.json) overrides WebGL, so it would
// hide the engine's --fingerprint-gpu-* switches. Only for engines that got those
// switches; the saved fingerprint.json is not changed.
func applyGPUOptions(fp *fingerprint.Config, engine string, o config.FingerprintOptions) {
	if o.GpuVendor != nil && len(fingerprintOptionArgs(engine, config.FingerprintOptions{GpuVendor: o.GpuVendor})) > 0 {
		fp.WebglVendor = *o.GpuVendor
	}
	if o.GpuRenderer != nil && len(fingerprintOptionArgs(engine, config.FingerprintOptions{GpuRenderer: o.GpuRenderer})) > 0 {
		fp.WebglRenderer = *o.GpuRenderer
	}
}

// fingerprintPlatform picks the GPU pool for the user agent like _start.
func fingerprintPlatform(ua string, mobile bool) fingerprint.Platform {
	if mobile {
		return "android"
	}
	if strings.Contains(ua, "Linux") && !strings.Contains(ua, "Android") {
		return "linux"
	}
	return "windows"
}

var devtoolsRe = regexp.MustCompile(`DevTools listening on (ws://\S+)`)

// launch starts Chromium and returns its DevTools WebSocket URL.
func (s *Session) launch(bin string, args []string) (string, error) {
	cmd := exec.Command(bin, args...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", startFailed("failed to start %s: %v", bin, err)
	}
	s.cmd = cmd
	s.exited = make(chan struct{})
	urls := make(chan string, 1)
	var tail strings.Builder
	go func() {
		sc := bufio.NewScanner(stderr)
		sent := false
		for sc.Scan() {
			if m := devtoolsRe.FindStringSubmatch(sc.Text()); m != nil && !sent {
				urls <- m[1]
				sent = true
			} else if !sent && tail.Len() < 2000 {
				tail.WriteString(sc.Text() + "\n")
			}
		}
		_ = cmd.Wait()
		close(s.exited)
	}()
	select {
	case u := <-urls:
		return u, nil
	case <-s.exited:
		return "", startFailed("%s", withSandboxHint("browser exited during startup: "+strings.TrimSpace(tail.String())))
	case <-time.After(30 * time.Second):
		return "", startFailed("browser did not report a DevTools URL in 30000 ms")
	}
}

// openPages registers the first tabs: saved ones, existing ones, or a new blank tab.
func (s *Session) openPages(opts Options) error {
	urls := opts.URLs
	if len(urls) == 0 && opts.PreserveSession && s.profileDir != "" {
		urls = loadSavedTabs(s.profileDir)
	}
	existing, err := s.targets()
	if err != nil {
		return err
	}
	switch {
	case len(urls) > 0:
		for _, id := range existing { // Python leaves the initial blank tab unregistered
			s.known[id] = true
		}
		for _, u := range urls {
			t, err := s.newTab()
			if err != nil {
				return err
			}
			if err := t.goto_(u, s.settingsT.NavigationMs); err != nil {
				slog.Warn(fmt.Sprintf("Failed to restore tab %s: %s", t.id, u))
			}
			slog.Info(fmt.Sprintf("Opened %s as %s", u, t.id))
		}
	case len(existing) > 0:
		for _, id := range existing {
			t, err := s.register(id)
			if err != nil {
				return err
			}
			// pages from before autoAttach were not paused for setupTarget
			if s.initScript != "" {
				if _, err := (proto.PageAddScriptToEvaluateOnNewDocument{Source: s.initScript}).Call(t.page); err != nil {
					return err
				}
			}
		}
		slog.Info(fmt.Sprintf("Registered %d existing page(s)", len(existing)))
	default:
		if _, err := s.newTab(); err != nil {
			return err
		}
	}
	return nil
}

// Close stops the session (BrowserSession.stop); preserve saves the open
// tabs of a profile first. A stopped or failed session is left as is.
func (s *Session) Close(preserve bool) {
	s.callMu.Lock()
	defer s.callMu.Unlock()
	s.stMu.Lock()
	if s.state == StateStopped || s.state == StateStopping || s.state == StateFailed {
		s.stMu.Unlock()
		return
	}
	s.state = StateStopping
	s.stMu.Unlock()
	slog.Info("Stopping session")
	if preserve {
		s.saveTabs()
	}
	s.cleanup()
	s.stMu.Lock()
	s.state, s.stoppedAt = StateStopped, time.Now()
	s.stMu.Unlock()
	slog.Info("Session stopped")
}

func (s *Session) cleanup() {
	if s.root != nil {
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() { _ = recover() }()
			_ = s.root.Close()
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	}
	if s.cmd != nil && s.cmd.Process != nil {
		select {
		case <-s.exited:
		case <-time.After(5 * time.Second):
			_ = s.cmd.Process.Kill()
			<-s.exited
		}
	}
	if s.tmpDir != "" {
		_ = os.RemoveAll(s.tmpDir)
	}
	if s.relay != nil {
		s.relay.Stop()
	}
	if s.lock != nil {
		s.lock.Release()
	}
	s.root, s.ctx, s.cmd, s.lock, s.relay = nil, nil, nil, nil, nil
	s.pages = nil
}

var _ engine.Browser = (*Session)(nil)

var _ = context.Background
