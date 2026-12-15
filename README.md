# autobrowser-client

English | [Русский](README.ru.md)

A stealth browser for scripts and AI agents. It runs Chromium through Playwright-compatible stealth engines (`patchright` by default; optional `clearcote` (recommended), `fingerprint-chromium`, `cloakbrowser`) and adds what plain Playwright lacks: persistent profiles, consistent fingerprints, authenticated SOCKS5 proxies, Cloudflare challenge handling, YAML scenarios, an HTTP API and an MCP server. Ships as a single binary that updates itself.

## Quick install for AI agents

Give your agent this link:

```
Install autobrowser by following https://github.com/foxzi/autobrowser-client/blob/main/docs/install-agent.md
```

## Why not just Playwright

| | Playwright / Playwright MCP | autobrowser |
|---|---|---|
| Automation detection | Default build is visible to bot checks (`navigator.webdriver`, CDP traces) | Stealth engines: `patchright` (patched driver, system Chrome), `clearcote`, `fingerprint-chromium` or `cloakbrowser` (patched Chromium builds) |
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
- `patchright` (default): patched Playwright driver running the system Google Chrome.
- `clearcote` (recommended; Clearcote open build, a prerelease) and `fingerprint-chromium` (fallback): open Chromium builds downloaded and sha256-verified by `autobrowser install`. Details: [docs/configuration.md](docs/configuration.md#browser-engines).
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
- Alternative Go binary `autobrowser-go-<os>-<arch>[.exe]` (Linux amd64/arm64, macOS arm64 as `darwin`, Windows amd64, with `.sha256`): the same commands, API and MCP tools, clearcote / fingerprint-chromium / cloakbrowser engines only. `autobrowser update` of a Go binary picks the Go assets. See [go/README.md](go/README.md).
- Docker image (Go build) for the CLI and the API; the Python client is also installable as a Python package.

## Repository layout

- `python/` - the main Python client (production): CLI, HTTP API, MCP server, tests, binary build.
- `go/` - Go version (go-rod over CDP, clearcote / fingerprint-chromium / cloakbrowser engines only) and the Docker image: same CLI, HTTP API and MCP server, with a few [known differences](go/README.md#known-differences); see [go/README.md](go/README.md).
- Shared between versions: `docs/`, `examples/`, `scenario.schema.json`.

CI builds both versions; a release publishes the Python binaries (`autobrowser-<os>-<arch>`) and the Go binaries (`autobrowser-go-<os>-<arch>`).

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

Four engines are supported. Default is `patchright`.

| Engine | Stealth method | Chromium | Install |
|---|---|---|---|
| `patchright` (default) | JS injection patches, uses system Chrome (`channel="chrome"`) | system | built-in |
| `cloakbrowser` | C++ level patches, own binary; needs a license key since cloakbrowser 0.8.1 | bundled | optional |
| `clearcote` (recommended) | C++ level patches, open build (prerelease v0.1.0-pre.26) | 151.0.7922.108 | `autobrowser install` |
| `fingerprint-chromium` | Fingerprint patches on ungoogled-chromium (release 150.0.7871.186) | 150.0.7871.186 | `autobrowser install` |

The recommended stealth engine is `clearcote` (Linux and Windows; no macOS build, use `patchright` there). Switch to it:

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

The Go binary runs `clearcote`, `fingerprint-chromium` and `cloakbrowser` (built in, no Python needed): set `AUTOBROWSER_BROWSER_ENGINE` to one of them (`clearcote` recommended), then `autobrowser install` downloads the browser.

## Quick start

### Binary

Download the binary for your platform from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), then:

```bash
export AUTOBROWSER_BROWSER_ENGINE=clearcote       # Linux / Windows; on macOS keep the default patchright
autobrowser install                               # download the browser
autobrowser run --url https://example.com --format text
autobrowser run-script --file examples/simple.yaml
```

The Go binary (`autobrowser-go-<os>-<arch>` from the same release) is used the same way; it does not run `patchright`, so set `AUTOBROWSER_BROWSER_ENGINE=clearcote` (or `fingerprint-chromium`) before `install` and the other commands.

### Docker (recommended for servers)

```bash
docker compose -f go/compose.yaml build cli
docker compose -f go/compose.yaml run --rm cli version
docker compose -f go/compose.yaml run --rm cli show-config
docker compose -f go/compose.yaml run --rm -v "$PWD/examples:/examples:ro" cli run-script --file /examples/simple.yaml
```

The image is built from the Go client (a static binary, Ubuntu 24.04, non-root user `browser`). Engines: `clearcote` (default, pre-downloaded at build time), `fingerprint-chromium` (downloaded on first launch) and `cloakbrowser` (the free build is downloaded on first launch, license keys are not used; Pro builds are not supported). There is no `patchright` in the image. Examples are not included: mount them as above. See the [known differences](go/README.md#known-differences) of the Go client.

### Local venv (dev mode)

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
claude mcp add autobrowser -e AUTOBROWSER_BROWSER_ENGINE=clearcote -- autobrowser mcp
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
