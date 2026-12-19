# autobrowser (Go)

Go client `autobrowser`: the only version since 1.0.0 (the Python version was removed; 0.9.0 was the last release with it). It supports the
clearcote, chrome, fingerprint-chromium and cloakbrowser engines (plain CDP via go-rod, no Node). Static binary, no
runtime dependencies.

## Build

```bash
cd go && CGO_ENABLED=0 go build -o autobrowser ./cmd/autobrowser
```

Release binaries are named `autobrowser-<os>-<arch>[.exe]` (linux amd64/arm64, darwin arm64,
windows amd64) with a `.sha256` next to each; `autobrowser update` picks them.

## Usage

Engines (`browser.engine`, env `AUTOBROWSER_BROWSER_ENGINE`): `clearcote`, `chrome`, `fingerprint-chromium`, `cloakbrowser`. The default is `clearcote` on Linux and Windows and `chrome` (the system Google Chrome, which must be installed) on macOS. To pick another engine:

```bash
export AUTOBROWSER_BROWSER_ENGINE=clearcote   # or chrome / fingerprint-chromium / cloakbrowser; or browser.engine in the config file
autobrowser install                              # download the browser (chrome: prints the found path)
autobrowser run-script -f file.yaml [--var K=V] [-c config.yaml] [-p profile] \
    [--proxy URL] [--viewport WxH] [-o result.json] [--preserve-session] [--artifacts DIR]
autobrowser mcp                                  # MCP server over stdio
autobrowser serve                                # HTTP API
```

Commands: `version`, `show-config`, `validate-script`, `run-script`, `run`, `serve`, `mcp`,
`install`, `install-skill`, `update [--check]`, `generate-fingerprint`, `extension add|list|remove`,
`profile create|list|info|rename|copy|delete|clear|export|import|cookies|proxy` (see [docs/profiles.md](../docs/profiles.md)), `help`.
`--var` is repeatable. The result JSON goes to stdout or to the `-o` file.

## Browser binary lookup

The clearcote and fingerprint-chromium builds are downloaded to `~/.autobrowser/browsers/<engine>-<chromium version>/` (pinned sha256) or taken from `browser.executablePath`; see [docs/configuration.md](../docs/configuration.md#browser-engines).

The `chrome` engine downloads nothing and uses the system browser. `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) overrides the lookup; otherwise it is searched automatically. macOS: `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app/Contents/MacOS/Chromium` and the same under `~/Applications`. Linux: `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` in `PATH`. Windows: `Google\Chrome\Application\chrome.exe` and `Chromium\Application\chrome.exe` under `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%LocalAppData%`. If nothing is found the launch fails with `Google Chrome or Chromium not found for browser.engine=chrome; install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath (AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable`. Chrome has no `--fingerprint` switches: `browser.fingerprintPlatform` and `browser.fingerprintOptions` are ignored with a warning logged once (the JS fingerprint still works). Details: [docs/configuration.md](../docs/configuration.md#browser-engines).

The cloakbrowser binary is located and downloaded by `internal/cloak` with the environment variables
`CLOAKBROWSER_BINARY_PATH`, `CLOAKBROWSER_VERSION` and `CLOAKBROWSER_CACHE_DIR` (default `~/.cloakbrowser`). The download is verified
against an Ed25519-signed SHA256SUMS before it is extracted.
The free build 146 is downloaded; clearcote is recommended instead.

## Behaviour notes

- Regex in scenario conditions (`urlMatches`, `matches`) is Go `regexp` (RE2): no lookahead or backreferences.
- The `text` locator approximates Playwright `get_by_text`: a case-insensitive, whitespace-normalised substring match.
- Before click, fill and similar actions only "attached" and "visible" are checked (not stable, enabled or receives events).
- `fingerprint.json` is parsed with strict types and no extra keys; an invalid file is logged and regenerated.
- The proxy relay masks the password in logs (`***`).
- A profile name is letters, digits, space, `.`, `_`, `-`, up to 64 characters, not starting with `.`; it is checked everywhere a profile is accepted.
- The proxy of a profile is stored in plain text in `<profiles.dir>/<name>/profile.json` (mode 0600); `--proxy` and `session.proxy` win over it, `--proxy none` turns every proxy off.
- `profile cookies` starts the profile in a headless browser, so the profile must be unused; session cookies are imported as persistent for 30 days. Cookies of a profile moved between operating systems may not decrypt (not tested).
- The geoip lookup goes through the configured proxy URL; the proxy environment variables (including `ALL_PROXY`) are ignored then.
- A browser download fails after 60 s without incoming data (stall timeout).

## Migrating from the Python version

- Commands, config keys, environment variables and result formats are the same as in 0.9.x.
- The `patchright` engine is removed: `browser.engine: patchright` returns a clear configuration error. Choose `clearcote`, `chrome`, `fingerprint-chromium` or `cloakbrowser`.
- The default engine is `clearcote` (`chrome` on macOS); run `autobrowser install` to download the browser.
- Python release binaries update to the Go binary with `autobrowser update`; installs through uvx or pip do not update: download the binary from Releases.
- Details: [docs/releases.md](../docs/releases.md#migrating-from-09x).

## Prototype (go/cmd/cdpprobe)

The original throwaway experiment now lives in `go/cmd/cdpprobe`. Paths below are relative to it.

Throwaway prototype: a static Go binary (go-rod, plain CDP, no Node)
drives the cloakbrowser Chromium binary. Question: does it still pass bot checks?

### Build and run

```bash
cd cmd/cdpprobe
CGO_ENABLED=0 go build -ldflags="-s -w" -o go-cdp .
./run.sh out-win -platform windows          # all sites, one variant
./run.sh out-x -url https://example.com/    # single URL
./runall.sh                                 # 4 variants: windows/linux x stealth off/on
./cfloop.sh                                 # Cloudflare only, 3 runs per variant
```

`run.sh` mounts the binary into `parsers-autobrowser:latest` and runs it as the host user.
Flags: `-bin -platform windows|linux -headless -stealth -out -url -runtime-enable`.
Each site produces `<name>.png` (full page), `<name>.html`, `<name>.json`
(final URL, title, `navigator.webdriver`, UA, Cloudflare result).

Launch flags: rod defaults minus `--enable-automation`, plus
`--fingerprint=<rand> --fingerprint-platform=<platform>`. `--no-sandbox` is added according to
`browser.sandbox` (`AUTOBROWSER_BROWSER_SANDBOX`, default `true`): once when it is `false`, always when running as root.

### Results (2026-11-22, headless, inside Docker)

| Site | windows | linux | windows + stealth | linux + stealth |
|---|---|---|---|---|
| browserscan bot-detection (incl. CDP) | Normal | Normal | Normal | Normal |
| BotD | not a bot | not a bot | not a bot | not a bot |
| creepjs headless / stealth | 0% / 0% | 0% / 0% | 0% / 80% | 0% / 80% |
| creepjs like-headless | 25% | 44% | 25% | 44% |
| navigator.webdriver | false | false | false | false |
| sannysoft | ERR_TIMED_OUT | ERR_TIMED_OUT | ERR_TIMED_OUT | ERR_TIMED_OUT |
| areyouheadless | site returns 502 | 502 | 502 | 502 |
| criptonoticias (Cloudflare), passed/runs | 4/4 | 3/4 | 3/4 | 1/4 |

Notes:

- sannysoft did not load (a site/network issue). areyouheadless returns nginx 502.
- go-rod/stealth hurts: creepjs flags it (`hasIframeProxy`), Cloudflare blocks more often.
  The stealth comes from the cloakbrowser binary itself, not from the client.
- Cloudflare blocks, when they happen, end on the Turnstile checkbox; one click
  on the widget did not help within 30 s.
- rod applies a default device (Mac, Chrome/114 UA) to every page. It must be disabled
  with `NoDefaultDevice()`, otherwise the UA contradicts the fingerprint.

### Runtime.enable risk

go-rod does not call `Runtime.enable` explicitly (it uses `Page.enable`, `DOM.enable`,
`Runtime.evaluate`/`callFunctionOn`). browserscan's CDP check reported Normal.
The bundled probe (Error `stack` getter + `console.debug`) reported "not detected"
even with `-runtime-enable`, so that probe does not work on Chrome 146 and proves nothing.
The risk is therefore **not verified**, only "not detected by browserscan".

### Size and startup

| | go-cdp |
|---|---|
| binary size | 11 MB |
| `-h` / `--help` | 0.004 s |

Chromium launch through go-rod: ~110 ms to a ready CDP connection.
