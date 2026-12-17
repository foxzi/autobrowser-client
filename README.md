# autobrowser-client

English | [Русский](README.ru.md)

A stealth browser for scripts and AI agents. It runs Chromium through Playwright-compatible stealth engines (`clearcote` by default on Linux and Windows, the system Google Chrome (`chrome`) on macOS; also `fingerprint-chromium`, `cloakbrowser`) and adds what plain Playwright lacks: persistent profiles, consistent fingerprints, authenticated SOCKS5 proxies, Cloudflare challenge handling, YAML scenarios, an HTTP API and an MCP server. Ships as a single binary that updates itself.

## Quick install for AI agents

Give your agent this link:

```
Install autobrowser by following https://github.com/foxzi/autobrowser-client/blob/main/docs/install-agent.md
```

## Where what is, how and why

### Repository layout

- `go/` - the main version (go-rod over CDP) and the source of the Docker image (`go/Dockerfile`, `go/compose.yaml`): CLI, HTTP API and MCP server, with a few [known differences](go/README.md#known-differences) from Python; see [go/README.md](go/README.md).
- `python/` - legacy, deprecated: the last full Python release is 0.9.0, removal is planned in 1.0.0.
- Why Go: one codebase instead of two, no Playwright or Python runtime, a single static binary, a Docker image of 871 MB (Go) vs 2.11 GB (Python with engines).
- Shared: `docs/`, `examples/`, `scenario.schema.json`. CI builds both versions until 1.0.0.

### Engines

| Engine | Platforms | License | Default | Why |
|---|---|---|---|---|
| `clearcote` | Linux x64/arm64, Windows x64 | BSD-3 | Linux, Windows | Open license, fresh Chromium 151, full fingerprint control, no license key |
| `chrome` | macOS, Linux, Windows (installed Google Chrome or Chromium) | Google Chrome (freeware) / Chromium (BSD) | macOS | No open antidetect engine has a working macOS build; the system Chrome is signed and updated by Google; no fingerprint control |
| `fingerprint-chromium` | Linux x64, Windows x64 | BSD-3 | - | Fallback, Chromium 150, no screen/GPU `fingerprintOptions` |
| `cloakbrowser` | Linux, macOS, Windows | commercial | - | Kept for existing users; Python 0.8.1+ needs a license key, Go downloads the free build 146 |
| `patchright` | Where Google Chrome is installed | Apache-2.0 | Python only | Legacy, drives the system Chrome through Playwright; not in Go |

Details: [docs/configuration.md](docs/configuration.md#browser-engines).

### Install and run

- Binary: download `autobrowser-go-<os>-<arch>[.exe]` (linux-amd64, linux-arm64, darwin-arm64, windows-amd64, each with `.sha256`) from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), then `autobrowser install`.
- Docker: `docker compose -f go/compose.yaml ...`, see [Quick start](#quick-start) below.
- MCP: `autobrowser mcp`, see [docs/mcp.md](docs/mcp.md); agents install it by [docs/install-agent.md](docs/install-agent.md).

### Where things live

- Downloaded engines: `~/.autobrowser/browsers`; cloakbrowser builds and the GeoIP database: `~/.cloakbrowser`.
- Profiles: `profiles.dir` (default `.profiles`, `AUTOBROWSER_PROFILE_DIR`; `/data/profiles` in Docker).
- Config: a YAML/JSON file via `-c` / `--config` plus `AUTOBROWSER_*` environment variables.
- `chrome` finds the system browser itself (macOS `/Applications` or `~/Applications` Google Chrome.app / Chromium.app; Linux `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` in `PATH`; Windows Program Files / LocalAppData); `browser.executablePath` overrides.

## Why not just Playwright

| | Playwright / Playwright MCP | autobrowser |
|---|---|---|
| Automation detection | Default build is visible to bot checks (`navigator.webdriver`, CDP traces) | Stealth engines: `clearcote`, `chrome` (system Chrome, automation flags off), `fingerprint-chromium`, `cloakbrowser` (patched Chromium builds), `patchright` (legacy Python) |
| Cloudflare / Turnstile | Not handled | `solve-challenge` step and `browser_solve_challenge` tool wait for the challenge and click Turnstile |
| Fingerprint | Same as the host | Per-profile Canvas, WebGL, Audio, ClientRects and font noise, deterministic by seed; platform properties and Client Hints follow the User-Agent |
| Profiles | You manage `user_data_dir` yourself | Named persistent profiles with cookies, storage, fingerprint and optional restore of open tabs |
| Proxy | Chromium cannot use SOCKS5 with a login and password | SOCKS5/HTTP with auth through a built-in local relay; credentials masked in logs |
| No-code automation | Write code | YAML/JSON scenarios with shorthand steps, validation without a browser |
| Remote control | Library only | HTTP API with sessions, tokens, limits and idle timeout |
| AI agents | Playwright MCP | MCP server with `browser_*` tools on top of the stealth engine, plus a ready skill for the agent |
| Human-like input | Manual | Typing with delays, random mouse movement, tab browsing with scrolling |
| Delivery | Python/Node package and browsers | Single binary for Linux, macOS and Windows with self-update; Docker images |

## Features

### Stealth engines
- `chrome` (Go default on macOS): the system Google Chrome; `AutomationControlled` is off and the headless User-Agent is fixed.
- `patchright`: legacy, Python version only (its default): patched Playwright driver running the system Google Chrome.
- `clearcote` (default on Linux and Windows; Clearcote open build, a prerelease) and `fingerprint-chromium` (fallback): open Chromium builds downloaded and sha256-verified by `autobrowser install`. Details: [docs/configuration.md](docs/configuration.md#browser-engines).
- `cloakbrowser`: its own Chromium build with source-level patches; since cloakbrowser 0.8.1 its download needs a license key (commercial), kept for existing users.
- All engines support every CLI command, API endpoint and MCP tool; switch with `AUTOBROWSER_BROWSER_ENGINE` or `browser.engine` in the config.
- `fingerprintPlatform` / `AUTOBROWSER_FINGERPRINT_PLATFORM` picks the platform the cloakbrowser-family engines present.
- `webrtcPolicy` / `AUTOBROWSER_BROWSER_WEBRTC_POLICY` sets the WebRTC IP handling policy for all engines; with a proxy it defaults to `disable_non_proxied_udp` ([details](docs/configuration.md)).
- `fingerprintOptions` / `AUTOBROWSER_FINGERPRINT_*` sets hardware concurrency, device memory, brand, screen size and GPU explicitly for cloakbrowser, clearcote and fingerprint-chromium ([details](docs/configuration.md)).
- `sandbox` / `AUTOBROWSER_BROWSER_SANDBOX` (default `true`) keeps the Chromium sandbox on; the Docker image sets it to `false`, and as root the sandbox is always off.

### Profiles and sessions
- Named profiles keep cookies, localStorage and session data between runs.
- `--preserve-session` saves open tabs to `tabs.json` and restores them on the next start.
- Sessions close themselves after `timeouts.idleSessionMs` of inactivity (5 minutes by default).

### Fingerprints
- `fingerprint: true` creates `fingerprint.json` in the profile: Canvas, WebGL vendor/renderer, AudioContext, ClientRects and font metrics get seeded noise, so a profile looks the same on every run and different from other profiles.
- GPU strings are chosen to match the User-Agent (Windows, Linux, Android).
- A non-Linux User-Agent also changes `navigator.platform`, `userAgentData` and `Sec-CH-UA-Platform`; Android UAs turn on mobile and touch mode.
- `autobrowser generate-fingerprint` creates a fingerprint ahead of time; scenarios can override single fields.

### Proxy
- `socks5://user:pass@host:port` or HTTP proxies, per run (`--proxy`), per scenario or in the config.
- A local relay is started for the session and stopped with it, which makes authenticated SOCKS5 work in Chromium: `socks2http` if it is installed, otherwise a built-in Python relay (nothing to install).
- `geoip` / `AUTOBROWSER_GEOIP` sets the browser timezone and language from the exit IP, so they match the proxy country.
- Proxy passwords and sensitive headers (`authorization`, `cookie`, `set-cookie`, `proxy-authorization`) are masked in output and logs.

### YAML scenarios
- Steps: `open`, `wait`, `click`, `fill`, `type`, `press`, `scroll`, `find`, `screenshot`, `get-content`, `get-cookies`, `get-headers`, `browse-tabs`, `solve-challenge`.
- Short form: `- open: https://example.com`, `- click: "text=Sign in"`; locators by CSS, XPath, text, id, name, class or attribute.
- More actions: `hover`, `select`, `upload`, `evaluate`, `extract`, `wait-text`, `history`, `set`, `assert`, `fail` and others.
- Variables `${name}` / `${env.NAME}` (`vars:` in the file, `--var NAME=VALUE`), conditions, and blocks `if`, `try`/`catch`/`finally`, `forEach`, `repeat`, `while`, `include`; step options `retry`, `optional`; `--artifacts DIR` saves a screenshot and HTML of failed steps.
- `autobrowser validate-script` checks a scenario without a browser; the result is JSON with per-step status, exit code 1 on failure.
- The same scenarios run over MCP (`browser_run_script`) and HTTP (`POST /api/v1/session/{id}/script`).

### HTTP API
- `autobrowser serve`: sessions, tabs, navigation, history, snapshots, screenshots, element actions (find, read, click, hover, fill, select, check, upload, submit), mouse and keyboard, JavaScript evaluation, console/network logs, dialog policy, profiles.
- Bearer token (`AUTOBROWSER_API_TOKEN`), session limit, health and readiness checks.

### MCP server for AI agents
- `autobrowser mcp` (stdio) gives the agent 21 tools: navigate, history, snapshot, screenshot, click, hover, type, press key, select, file upload, evaluate, wait for text, get text, scroll, cookies, tabs, logs, dialogs, solve challenge, run script, close.
- The snapshot returns `ref` ids for elements, so the agent clicks by reference instead of guessing selectors.
- `autobrowser install-skill` installs a skill that teaches the agent the snapshot/ref loop, waits, Cloudflare handling and safety rules.

### Delivery
- Single binary with no Python required; releases for Linux amd64/arm64, macOS arm64 and Windows amd64 with sha256 checksums.
- Self-update: `mcp` and `serve` check for a new release once a day; `autobrowser update` updates right away, `AUTOBROWSER_NO_AUTO_UPDATE=1` turns it off.
- The Go binary `autobrowser-go-<os>-<arch>[.exe]` (Linux amd64/arm64, macOS arm64 as `darwin`, Windows amd64, with `.sha256`) is now the main build: engines clearcote, chrome, fingerprint-chromium, cloakbrowser. `autobrowser update` of a Go binary picks the Go assets. The Python binaries `autobrowser-<os>-<arch>` are deprecated. See [go/README.md](go/README.md).
- Docker image (Go build) for the CLI and the API; the Python client is also installable as a Python package.

## Documentation

- MCP server for AI agents: [`docs/mcp.md`](docs/mcp.md)
- Agent skill: [`python/skills/autobrowser/SKILL.md`](python/skills/autobrowser/SKILL.md)
- Install via an AI agent: [`docs/install-agent.md`](docs/install-agent.md)
- HTTP API: [`docs/api.md`](docs/api.md)
- Configuration: [`docs/configuration.md`](docs/configuration.md)
- CLI scripts: [`docs/scripts.md`](docs/scripts.md)
- Scenario guide: variables, templates, JS, files: [`docs/scenario-guide.md`](docs/scenario-guide.md)
- Runtime (profiles, proxy, fingerprints, storage): [`docs/runtime.md`](docs/runtime.md)
- Troubleshooting (Cloudflare, proxy, engines): [`docs/troubleshooting.md`](docs/troubleshooting.md)
- Releases and versions: [`docs/releases.md`](docs/releases.md)
- Examples: [`examples/README.md`](examples/README.md)

## CLI commands

| Command | Description |
|---------|-------------|
| `autobrowser version` | Show version |
| `autobrowser show-config` | Show effective configuration |
| `autobrowser validate-script --file scenario.yaml` | Validate scenario without running |
| `autobrowser run-script --file scenario.yaml` | Run YAML/JSON scenario |
| `autobrowser run --url https://example.com` | Open URL and collect data |
| `autobrowser serve` | Start HTTP API server |
| `autobrowser mcp` | Start MCP server (stdio) for AI agents |
| `autobrowser install` | Download the browser for the configured engine |
| `autobrowser install-skill [--dir DIR]` | Install the agent skill |
| `autobrowser update [--check]` | Update the binary to the latest release |
| `autobrowser generate-fingerprint --profile DIR` | Generate fingerprint.json for a profile |

Main flags: `run` and `run-script` take `--config`, `--profile`, `--proxy`, `--viewport`, `--output`; `run` also `--url`, `--headless/--headful`, `--timeout`, `--format`; `run-script` also `--var`, `--artifacts`, `--preserve-session`; `mcp` takes `--config`, `--profile`, `--proxy`, `--headless/--headed`; `serve` takes `--config`, `--host`, `--port`.

Help: `autobrowser -h`, `autobrowser help <command>` or `autobrowser <command> -h` (examples and environment variables included). `autobrowser -V` prints the version.

## Browser engine

Go engines: `clearcote` (default on Linux and Windows), `chrome` (default on macOS), `fingerprint-chromium`, `cloakbrowser`; the legacy Python version also has `patchright` (its default).

| Engine | Stealth method | Chromium | Install |
|---|---|---|---|
| `chrome` | none, system browser with AutomationControlled off | system | Google Chrome installed |
| `patchright` (Python only) | JS injection patches, uses system Chrome (`channel="chrome"`) | system | built-in |
| `cloakbrowser` | C++ level patches, own binary; needs a license key since cloakbrowser 0.8.1 | bundled | optional |
| `clearcote` | C++ level patches, open build (prerelease v0.1.0-pre.26) | 151.0.7922.108 | `autobrowser install` |
| `fingerprint-chromium` | Fingerprint patches on ungoogled-chromium (release 150.0.7871.186) | 150.0.7871.186 | `autobrowser install` |

Switch the engine:

```bash
# Via env var
AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser install
AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser run --url https://example.com
```

Or in `config.yaml`:

```yaml
browser:
  engine: clearcote
```

`autobrowser install` (or the first launch) downloads the pinned build to `~/.autobrowser/browsers/`, or point `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) at a local binary. No extra Python dependency is needed; only `browser.geoip` in the Python build uses the `cloak` extra (included in the release binaries). `fingerprint-chromium` is set the same way. See [docs/configuration.md](docs/configuration.md#browser-engines).

All engines support profiles, proxy, fingerprint injection, viewport, user_agent, all CLI commands, and all API endpoints.

`cloakbrowser` is kept for existing users: since the cloakbrowser package 0.8.1 its browser download needs a license key. From source it needs `pip install -e ".[cloak]"` (in python/); release binaries already include it.

With `chrome` nothing is downloaded: `autobrowser install` prints the Chrome it found; `browser.executablePath` points at another Chrome or Chromium.

## Quick start

### Binary

Download the binary for your platform from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), then:

```bash
autobrowser install                               # download the browser
autobrowser run --url https://example.com --format text
autobrowser run-script --file examples/simple.yaml
```

Use the Go binary `autobrowser-go-<os>-<arch>`; the default engine is `clearcote` on Linux and Windows and `chrome` on macOS (Google Chrome must be installed). The Python binaries `autobrowser-<os>-<arch>` are deprecated (last full release 0.9.0, removal in 1.0.0).

### Docker (recommended for servers)

```bash
docker compose -f go/compose.yaml build cli
docker compose -f go/compose.yaml run --rm cli version
docker compose -f go/compose.yaml run --rm cli show-config
docker compose -f go/compose.yaml run --rm -v "$PWD/examples:/examples:ro" cli run-script --file /examples/simple.yaml
```

The image is built from the Go client (a static binary, Ubuntu 24.04, non-root user `browser`). Engines: `clearcote` (the Linux default, pre-downloaded at build time), `fingerprint-chromium` (downloaded on first launch) and `cloakbrowser` (the free build is downloaded on first launch, license keys are not used; Pro builds are not supported). There is no `patchright` in the image. Examples are not included: mount them as above. See the [known differences](go/README.md#known-differences) of the Go client.

### Local venv (legacy Python version, deprecated)

```bash
cd python
python3 -m venv .venv
.venv/bin/pip install -e .
.venv/bin/autobrowser version
.venv/bin/autobrowser show-config
.venv/bin/autobrowser run-script --file ../examples/simple.yaml
```

### HTTP API server

```bash
# from python/
.venv/bin/autobrowser serve --host 0.0.0.0 --port 8080
# or via Docker
docker compose -f go/compose.yaml up api
```

### MCP server

```bash
claude mcp add autobrowser -- autobrowser mcp
autobrowser install-skill
```

See [`docs/mcp.md`](docs/mcp.md) for other clients.

## Script example (shorthand syntax)

Scenarios support a compact shorthand: use the action name as the YAML key.

```yaml
steps:
  - open: https://example.com/login
  - wait: networkidle
  - fill: ["name=username", "demo-user"]
  - fill: ["name=password", "demo-password"]
  - click: "button[type='submit']"
  - wait: networkidle
  - screenshot: login.png
    fullPage: true
  - get-content: ~

output:
  file: result.html
```

Cloudflare-protected site with a proxy and a profile:

```yaml
session:
  profile: news
  proxy: socks5://user:pass@127.0.0.1:1080
  fingerprint: true
steps:
  - open: https://example.com
  - solve-challenge: ~
  - get-content: ~
```

See [`docs/scripts.md`](docs/scripts.md) for full syntax reference including locator shorthands and all available actions, and [`examples/`](examples/) for ready scenarios.
