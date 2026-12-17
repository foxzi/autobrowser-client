# Configuration / Конфигурация

## English

### Purpose

This document describes how `autobrowser-client` should be configured for CLI usage, HTTP API usage, Docker runtime, and script execution.

### Configuration sources

The project should support these configuration sources:

- CLI arguments
- environment variables
- configuration file in `YAML` or `JSON`
- built-in default values

Priority order:

1. CLI arguments
2. environment variables
3. configuration file
4. default values

### Supported configuration areas

The configuration should cover at least:

- browser launch mode
- profile storage
- HTTP API host and port
- timeouts
- logging
- proxy settings
- output limits
- authentication token for API
- session lifetime and limits

### Recommended configuration file

Example `config.yaml`:

```yaml
browser:
  headless: true
  engine: clearcote   # Go: clearcote (default on Linux/Windows), chrome (default on macOS), fingerprint-chromium, cloakbrowser; Python: patchright (default), cloakbrowser, clearcote, fingerprint-chromium
  executablePath: ''   # clearcote / fingerprint-chromium / chrome: local binary, skips the download or the lookup
  fingerprintPlatform: linux   # cloakbrowser/clearcote/fingerprint-chromium: windows | linux | macos
  webrtcPolicy: disable_non_proxied_udp   # default | default_public_and_private_interfaces | default_public_interface_only | disable_non_proxied_udp
  fingerprintOptions:   # cloakbrowser/clearcote/fingerprint-chromium, all keys optional
    hardwareConcurrency: 8
    deviceMemory: 8
    brand: Edge
    brandVersion: 140.0.3485.54
    platformVersion: 10.0.0
    screenWidth: 1920
    screenHeight: 1080
    gpuVendor: Google Inc. (NVIDIA)
    gpuRenderer: ANGLE (NVIDIA, NVIDIA GeForce RTX 3060, D3D11)
  geoip: false
  sandbox: true
  launchArgs: []
  userAgent: Mozilla/5.0
  viewport:
    width: 1280
    height: 720

profiles:
  dir: /data/profiles

api:
  host: 127.0.0.1
  port: 8080
  token: ""
  maxSessions: 10

timeouts:
  startupMs: 30000
  actionMs: 10000
  navigationMs: 30000
  idleSessionMs: 300000

proxy:
  enabled: false
  scheme: socks5
  host: 127.0.0.1
  port: 1080
  username: ""
  password: ""
  socks2httpBin: ""       # path to socks2http binary; if empty: PATH, then built-in relay
  localPort: 0            # 0 = auto-select free port

logging:
  level: INFO
  file: ""
  maskSecrets: true

output:
  maxContentBytes: 1048576
  contentFormat: html
```

### Environment variables

All supported environment variables:

```env
AUTOBROWSER_HEADLESS=true
AUTOBROWSER_BROWSER_ENGINE=clearcote
AUTOBROWSER_BROWSER_EXECUTABLE_PATH=
AUTOBROWSER_FINGERPRINT_PLATFORM=linux
AUTOBROWSER_BROWSER_WEBRTC_POLICY=disable_non_proxied_udp
AUTOBROWSER_FINGERPRINT_HARDWARE_CONCURRENCY=8
AUTOBROWSER_FINGERPRINT_DEVICE_MEMORY=8
AUTOBROWSER_FINGERPRINT_BRAND=Edge
AUTOBROWSER_FINGERPRINT_BRAND_VERSION=140.0.3485.54
AUTOBROWSER_FINGERPRINT_PLATFORM_VERSION=10.0.0
AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH=1920
AUTOBROWSER_FINGERPRINT_SCREEN_HEIGHT=1080
AUTOBROWSER_FINGERPRINT_GPU_VENDOR=Google Inc. (NVIDIA)
AUTOBROWSER_FINGERPRINT_GPU_RENDERER=ANGLE (NVIDIA, NVIDIA GeForce RTX 3060, D3D11)
AUTOBROWSER_GEOIP=false
AUTOBROWSER_BROWSER_SANDBOX=true
AUTOBROWSER_USER_AGENT=Mozilla/5.0
AUTOBROWSER_VIEWPORT_WIDTH=1280
AUTOBROWSER_VIEWPORT_HEIGHT=720
AUTOBROWSER_PROFILE_DIR=/data/profiles
AUTOBROWSER_API_HOST=127.0.0.1
AUTOBROWSER_API_PORT=8080
AUTOBROWSER_API_TOKEN=
AUTOBROWSER_API_MAX_SESSIONS=10
AUTOBROWSER_LOG_LEVEL=INFO
AUTOBROWSER_LOG_FILE=
AUTOBROWSER_PROXY_ENABLED=false
AUTOBROWSER_PROXY_SCHEME=socks5
AUTOBROWSER_PROXY_HOST=127.0.0.1
AUTOBROWSER_PROXY_PORT=1080
AUTOBROWSER_PROXY_USERNAME=
AUTOBROWSER_PROXY_PASSWORD=
AUTOBROWSER_SOCKS2HTTP_BIN=
AUTOBROWSER_PROXY_LOCAL_PORT=0
AUTOBROWSER_TIMEOUT_STARTUP_MS=30000
AUTOBROWSER_TIMEOUT_ACTION_MS=10000
AUTOBROWSER_TIMEOUT_NAVIGATION_MS=30000
AUTOBROWSER_SESSION_IDLE_MS=300000
AUTOBROWSER_MAX_CONTENT_BYTES=1048576
AUTOBROWSER_CONTENT_FORMAT=html
```

`AUTOBROWSER_NO_AUTO_UPDATE=1` is not a config key: it turns off the background self-update of the release binaries (Python and Go).

### CLI override examples

Examples of runtime override:

```bash
autobrowser run --url https://example.com --headless --timeout 10000
```

```bash
autobrowser run-script --file scenario.yaml --profile test1
```

### Browser engines

`browser.engine` (env `AUTOBROWSER_BROWSER_ENGINE`) selects the stealth engine. Go version (main): `clearcote` | `chrome` | `fingerprint-chromium` | `cloakbrowser`; the default is `clearcote` on Linux and Windows and `chrome` on macOS. Python version (legacy, deprecated): `patchright` | `cloakbrowser` | `clearcote` | `fingerprint-chromium`; the Python default stays `patchright`.

| Engine | Platforms | License | Default | Why |
|---|---|---|---|---|
| `clearcote` | Linux x64/arm64, Windows x64 (no macOS build) | BSD-3 | Go: Linux, Windows | Open license, fresh Chromium 151, full fingerprint control (`--fingerprint*` switches, all `browser.fingerprintOptions`), no license key; downloaded automatically to `~/.autobrowser/browsers` |
| `chrome` | macOS, Linux, Windows (system install) | Google Chrome proprietary freeware / Chromium BSD | Go: macOS | No open antidetect engine has a working macOS build (clearcote dropped macOS); system Chrome is signed and updated by Google; but no fingerprint control |
| `fingerprint-chromium` | Linux x64, Windows x64 | BSD-3 | fallback | Chromium 150; no `screenWidth`/`screenHeight`/`gpuVendor`/`gpuRenderer` options |
| `cloakbrowser` | Linux, macOS, Windows | commercial | - | Python 0.8.1+ needs a license key; Go downloads the free build 146 |
| `patchright` | where Google Chrome is installed | - | Python only (legacy) | Drives system Chrome via Playwright; not supported in Go (fails at launch with `CONFIG_ERROR`: use `chrome`, `clearcote`, `fingerprint-chromium` or `cloakbrowser`) |

| Engine | Stealth method | Chromium | Hard dep |
|---|---|---|---|
| `patchright` | JS injection via init scripts, uses system Chrome (`channel="chrome"`) | system | yes |
| `cloakbrowser` | C++ level patches, own binary auto-downloaded on first use; needs a license key since cloakbrowser 0.8.1 (commercial) | bundled | no (optional) |
| `clearcote` | C++ level patches, open build downloaded by autobrowser | 151.0.7922.108 | no |
| `chrome` | none: system Google Chrome / Chromium (Go only) | system | no |
| `fingerprint-chromium` | Fingerprint patches on ungoogled-chromium, downloaded by autobrowser | 150.0.7871.186 | no |

All engines support profiles, proxy, fingerprint injection, viewport, userAgent, all CLI commands, and all API endpoints. `clearcote` and `fingerprint-chromium` work in both the Python and the Go build.

`clearcote` is the default and recommended stealth engine on Linux and Windows; `fingerprint-chromium` is the fallback (linux x64, windows x64). They exist because CloakBrowser became commercial: since the cloakbrowser package 0.8.1 the browser download needs a license key (a free key by email with one concurrent session, or a paid one), so a fresh `cloakbrowser` setup fails without it. cloakbrowser stays supported for existing users who have a key or an already downloaded binary. clearcote has no macOS build: on macOS the Go version uses `chrome` by default (the Python version uses patchright).

| Engine | Binary source | Version | License | Platforms | Notes |
|---|---|---|---|---|---|
| `clearcote` | [clearcotelabs/clearcote-browser](https://github.com/clearcotelabs/clearcote-browser), release `v0.1.0-pre.26` (prerelease) | Chromium 151.0.7922.108 | BSD-3-Clause | linux x64, linux arm64, windows x64 | Prerelease from a single open-core vendor, Chromium 151 lags stable; WebGL renderer does not change with the seed |
| `fingerprint-chromium` | [adryfish/fingerprint-chromium](https://github.com/adryfish/fingerprint-chromium), release `150.0.7871.186` | Chromium 150 | BSD-3-Clause | linux x64, windows x64 | No upstream checksums or signatures; single-maintainer project |

Only linux x64 was tested live. On other platforms the launch fails with `<engine> is not available for <os-arch>; set browser.executablePath to a local build`.

`autobrowser install` (or the first launch) downloads the pinned build into `~/.autobrowser/browsers/<engine>-<chromium version>/` (for example `clearcote-151.0.7922.108`, `fingerprint-chromium-150.0.7871.186`) and verifies the sha256 pinned in the code. For Clearcote the pinned hash is also cross-checked against the release's `SHA256SUMS.txt`. fingerprint-chromium publishes no checksums: its pinned sha256 was computed by us. autobrowser does not verify the GPG signature of Clearcote (key fingerprint `CA96 F185 F96A 693A EDB3 AC1F CB00 D851 B7A8 6B0F`, see its `docs/VERIFY.md`); the pinned sha256 is enough, and you can verify the signature manually with `gpg` if you want.

`browser.executablePath` (env `AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) is the path to a local binary for `clearcote`, `fingerprint-chromium` and `chrome`; it skips the download (or the Chrome lookup). `CLOAKBROWSER_BINARY_PATH` keeps working for `cloakbrowser` only.

Launch flags are the same as for cloakbrowser: `--fingerprint=<random seed>`, `--fingerprint-platform` from `browser.fingerprintPlatform`, `launchArgs`, profiles, headless, viewport, userAgent. Proxy: neither engine supports SOCKS5 with a username and password natively; the built-in relay handles it (http and socks5 with auth), nothing to configure.

clearcote and fingerprint-chromium need no extra Python dependency: the Python build drives them through patchright with `executable_path`. Only `cloakbrowser` and `browser.geoip` (below) need the `cloak` extra. Release binaries (Python) already include it. From source, install the optional dependency first (the package is not on PyPI):

```bash
cd python
pip install -e ".[cloak]"
```

Engine is a process-wide setting (config file or env var `AUTOBROWSER_BROWSER_ENGINE`). It cannot be changed per session or per API request.

The Go binary (`autobrowser-go-<os>-<arch>`, see [go/README.md](../go/README.md)) supports `clearcote`, `chrome`, `fingerprint-chromium` and `cloakbrowser`. `patchright` is Python-only: with `AUTOBROWSER_BROWSER_ENGINE=patchright` it fails at launch with `CONFIG_ERROR` telling to use `chrome` (system Google Chrome), `clearcote`, `fingerprint-chromium` or `cloakbrowser`. It needs neither pip nor the `cloak` extra: `autobrowser install` and the geoip lookup download what they need themselves.

#### Engine `chrome` (Go)

Runs the system Google Chrome or Chromium; nothing is downloaded. It is the Go default on macOS, because no open antidetect engine has a working macOS build.

- The executable is found automatically. macOS: `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app/Contents/MacOS/Chromium` and the same paths under `~/Applications`. Linux: `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` in `PATH`. Windows: `Google\Chrome\Application\chrome.exe` and `Chromium\Application\chrome.exe` under `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%LocalAppData%`.
- `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) overrides the lookup.
- If nothing is found the launch fails with `Google Chrome or Chromium not found for browser.engine=chrome; install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath (AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable`.
- Chrome is started with `--disable-blink-features=AutomationControlled`, so `navigator.webdriver` is `false`.
- In headless mode the `HeadlessChrome` token of the user agent is replaced by `Chrome` (also in workers and in the HTTP header); the real client hints metadata (brands, `sec-ch-ua`) is kept. An explicit `browser.userAgent` is used as is instead.
- There are no `--fingerprint` switches: `browser.fingerprintPlatform` and `browser.fingerprintOptions` are ignored and a warning is logged once. The JS fingerprint (the `fingerprint` of a scenario or profile, `fingerprint.json`) still works, because it is a page script.
- `browser.geoip`: the timezone is set through CDP `Emulation.setTimezoneOverride` on every page, the locale through `--accept-lang` (`navigator.languages` and `Accept-Language`).
- `browser.webrtcPolicy` (written to `<user-data-dir>/Default/Preferences`) and the proxy relay work as for the other engines.
- `autobrowser install` with this engine prints the found Chrome path and downloads nothing.
- CI job `chrome-smoke` (macos-15 with preinstalled Google Chrome, and ubuntu) runs a script with `navigator.webdriver` false and no `HeadlessChrome`, plus MCP `initialize` / `tools/list` (`go/scripts/smoke_chrome.sh`).

`browser.fingerprintPlatform` (env `AUTOBROWSER_FINGERPRINT_PLATFORM`) sets the OS that cloakbrowser, clearcote and fingerprint-chromium present (`--fingerprint-platform`): `windows`, `linux` or `macos`. Unset keeps the engine default (Windows for cloakbrowser). If a Cloudflare challenge loops (checkbox passes, then the challenge reappears), set `linux`: on a desktop Linux host the Windows fingerprint looped on criptonoticias.com while `linux` passed (in the Docker image both passed). Ignored by patchright.

`browser.webrtcPolicy` (env `AUTOBROWSER_BROWSER_WEBRTC_POLICY`) sets the Chromium WebRTC IP handling policy, which decides which local and public IPs a page can read through ICE candidates: `default`, `default_public_and_private_interfaces`, `default_public_interface_only` or `disable_non_proxied_udp`. Unset: `disable_non_proxied_udp` when `proxy.enabled` is true (WebRTC UDP would bypass the proxy and leak the real IP), otherwise the setting is not touched and the engine default applies. Chromium has no working command-line switch for it (`--force-webrtc-ip-handling-policy` is ignored by every engine), so the value is written to `<user-data-dir>/Default/Preferences` (`webrtc.ip_handling_policy`) before the browser starts; other keys of an existing file are kept. This also covers incognito contexts. With `--profile` the value stays in the profile's `Preferences`; without a profile a temporary profile directory is used and removed on close. It applies to all engines.

Live result, ICE candidates with a STUN server in Docker (container IP `172.17.0.4`):

| engine | no setting, fresh profile | `default` | `disable_non_proxied_udp` |
|---|---|---|---|
| patchright (Chrome) | mDNS host + srflx 172.17.0.4 (also behind an HTTP proxy) | same | none |
| clearcote | none | mDNS host + srflx | none |
| fingerprint-chromium | none | host 172.17.0.4 + srflx | none |
| cloakbrowser | none | host 172.17.0.4 + srflx | none |

On Chrome `default_public_interface_only` gives only srflx, and `default_public_and_private_interfaces` gives the raw host IP + srflx.

`browser.fingerprintOptions` sets individual fingerprint values explicitly instead of the engine's random choice. All keys are optional and unset by default (the engine decides); an unknown key or a value `<= 0` for a number is a config error. Each key maps to a command-line switch (env `AUTOBROWSER_FINGERPRINT_<KEY>`, for example `AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH`):

| key | env | switch |
|---|---|---|
| `hardwareConcurrency` (int > 0) | `AUTOBROWSER_FINGERPRINT_HARDWARE_CONCURRENCY` | `--fingerprint-hardware-concurrency` |
| `deviceMemory` (int > 0, GB) | `AUTOBROWSER_FINGERPRINT_DEVICE_MEMORY` | `--fingerprint-device-memory` (`--fingerprint-memory` on fingerprint-chromium) |
| `brand` (e.g. `Edge`) | `AUTOBROWSER_FINGERPRINT_BRAND` | `--fingerprint-brand` |
| `brandVersion` (e.g. `140.0.3485.54`) | `AUTOBROWSER_FINGERPRINT_BRAND_VERSION` | `--fingerprint-brand-version` |
| `platformVersion` (e.g. `10.0.0`) | `AUTOBROWSER_FINGERPRINT_PLATFORM_VERSION` | `--fingerprint-platform-version` |
| `screenWidth` (int > 0) | `AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH` | `--fingerprint-screen-width` |
| `screenHeight` (int > 0) | `AUTOBROWSER_FINGERPRINT_SCREEN_HEIGHT` | `--fingerprint-screen-height` |
| `gpuVendor` | `AUTOBROWSER_FINGERPRINT_GPU_VENDOR` | `--fingerprint-gpu-vendor` |
| `gpuRenderer` | `AUTOBROWSER_FINGERPRINT_GPU_RENDERER` | `--fingerprint-gpu-renderer` |

The switches are appended to the launch arguments after `--fingerprint-platform`, in the order of the table, so an option overrides the same switch in `launchArgs`. A key the engine does not support is skipped and `browser.fingerprintOptions.<key> is not supported by <engine>, ignored` is logged once per process. With a profile, `gpuVendor`/`gpuRenderer` also replace the WebGL values of the profile's `fingerprint.json` for the session (the file is not rewritten).

Live check (PASS = the page saw the value, UNSUPPORTED = the engine ignores the switch):

| option | clearcote | fingerprint-chromium | cloakbrowser | patchright |
|---|---|---|---|---|
| hardwareConcurrency | PASS | PASS | PASS | UNSUPPORTED |
| deviceMemory | PASS | PASS | PASS | UNSUPPORTED |
| brand | PASS | PASS | PASS | UNSUPPORTED |
| brandVersion | PASS | PASS | PASS | UNSUPPORTED |
| platformVersion | PASS | PASS | PASS | UNSUPPORTED |
| screenWidth | PASS | UNSUPPORTED | PASS | UNSUPPORTED |
| screenHeight | PASS | UNSUPPORTED | PASS | UNSUPPORTED |
| gpuVendor | PASS | UNSUPPORTED | PASS | UNSUPPORTED |
| gpuRenderer | PASS | UNSUPPORTED | PASS | UNSUPPORTED |

The check read `navigator.hardwareConcurrency`, `navigator.deviceMemory`, the `userAgentData` brands, `getHighEntropyValues` (`platformVersion`, `fullVersionList`), `screen.width`/`screen.height` and WebGL `UNMASKED_VENDOR`/`UNMASKED_RENDERER`. `brand: Edge` also adds `Edg/<version>` to the user agent. On clearcote `screenWidth`/`screenHeight` change `screen.width`/`screen.height` but not `screen.availWidth`/`screen.availHeight`.

`browser.geoip` (env `AUTOBROWSER_GEOIP`, default `false`) sets the browser timezone and language from the exit IP: through the proxy when one is configured, otherwise the machine's own public IP. Without it the browser keeps the host timezone, which may not match the proxy country (for example `Europe/Moscow` with a Finnish IP), and anti-bot systems can treat that as a sign of spoofing. It works with all engines: cloakbrowser gets the `--fingerprint-timezone`/`--lang` flags, clearcote and fingerprint-chromium get `--timezone=<tz>` and `--accept-lang=<locale>` (they ignore cloakbrowser's `--fingerprint-timezone`/`--fingerprint-locale`), patchright gets the context `timezone_id`/`locale`. The language follows the country, so sites switch their UI language too (a Finnish IP gives `fi-FI`). In Python the lookup uses cloakbrowser's GeoIP module for all engines: it needs `pip install 'cloakbrowser[geoip]'` (included in the `cloak` extra and the Python release binaries; the Go binary and the Docker image have GeoIP built in), finds the exit IP through public echo services (api.ipify.org, checkip.amazonaws.com, ifconfig.me) and on first use downloads the GeoLite2-City database (~70 MB) to `~/.cloakbrowser/geoip/`. If the lookup fails, the session does not start.

`browser.sandbox` (env `AUTOBROWSER_BROWSER_SANDBOX`, default `true`) keeps the Chromium sandbox on. With `false`, `--no-sandbox` is added exactly once. When the process runs as root (uid 0, Linux/macOS), `--no-sandbox` is always added and a warning is logged once, because Chromium refuses to start sandboxed as root. It applies to all engines (patchright, cloakbrowser, clearcote, fingerprint-chromium). `launchArgs` are passed as they are, so a `--no-sandbox` you put there stays. For the "No usable sandbox" launch error see [troubleshooting.md](troubleshooting.md#11-no-usable-sandbox).

### Headless user agent (patchright)

Headless Chrome sends `HeadlessChrome/<version>` in the User-Agent, and Cloudflare often answers it with a plain 403 before any challenge. When patchright runs headless and `userAgent` is not set, the session detects the real browser UA (a short extra headless launch on start) and uses it with `HeadlessChrome` replaced by `Chrome`. An explicit `userAgent` disables this.

### Platform spoofing

When `userAgent` contains a non-Linux OS identifier (e.g. Windows or macOS), the browser automatically adjusts `navigator.platform`, `navigator.userAgentData.platform`, and Client Hints (Sec-CH-UA-Platform) to match. This prevents antibot systems from detecting a mismatch between the UA string and JavaScript platform properties.

Supported platforms:
- **Windows**: `navigator.platform` = `Win32`, Client Hints platform = `Windows`
- **macOS**: `navigator.platform` = `MacIntel`, Client Hints platform = `macOS`
- **Android**: `navigator.platform` = `Linux armv8l`, Client Hints platform = `Android`, device model extracted from UA
- **Linux**: no spoofing needed (native OS)

For mobile User-Agent strings (Android), the browser context is automatically configured with `is_mobile: true` and `has_touch: true`. This affects viewport behavior and enables touch event emulation.

The examples below are the `session` block of a scenario; the same value works as `browser.userAgent` in the config file or `AUTOBROWSER_USER_AGENT`.

Example — pretend to be a Windows machine:

```yaml
session:
  userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
```

Example — pretend to be an Android device:

```yaml
session:
  userAgent: "Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Mobile Safari/537.36"
```

### Rules for secrets

- API tokens, proxy passwords, and sensitive headers must not be printed in full in logs.
- Secret values may be passed through environment variables.
- Example files should use empty placeholders instead of real secrets.

### Validation requirements

Configuration validation should check:

- valid host and port values
- positive timeout values
- existing profile directory or ability to create it
- valid logging level
- consistent proxy settings
- content size limits

### Docker notes

When running in Docker:

- configuration should be passable through environment variables;
- profile storage should be mounted as a volume;
- API host and port should be configurable;
- the default container base is `Ubuntu 24.04`;
- the image is built from the Go client (`go/Dockerfile`, `docker compose -f go/compose.yaml build`): a static binary `/usr/local/bin/autobrowser`, non-root user `browser`, `WORKDIR /app`, `VOLUME /data/profiles` (`AUTOBROWSER_PROFILE_DIR=/data/profiles`), port 8080, healthcheck `/health`;
- examples are not in the image: mount them, e.g. `-v "$PWD/examples:/examples:ro"` and `--file /examples/simple.yaml`;
- the Go client has [known differences](../go/README.md#known-differences) from the Python one.
- Docker's default seccomp profile leaves Chromium no usable sandbox, so the image sets `AUTOBROWSER_BROWSER_SANDBOX=false`. To keep the sandbox, relax seccomp and enable it back (compose: `security_opt: [seccomp=unconfined]`):

```bash
docker run --rm --security-opt seccomp=unconfined -e AUTOBROWSER_BROWSER_SANDBOX=true autobrowser-client:dev ...
```

#### Browser engines in Docker

The Docker image runs the Go client, which supports three engines (there is no `patchright` in the image):

| Engine | Binary location | Enabled by default |
|---|---|---|
| `clearcote` | pre-downloaded at build time into `/home/browser/.autobrowser/browsers/` (amd64 and arm64) | yes (the Linux default; the image no longer sets `AUTOBROWSER_BROWSER_ENGINE`) |
| `fingerprint-chromium` | downloaded on first launch into `/home/browser/.autobrowser/browsers/` | opt-in |
| `cloakbrowser` | the pinned free build `146.0.7680.177.5` is downloaded on first launch into `/home/browser/.cloakbrowser/`; no license key needed, `CLOAKBROWSER_LICENSE_KEY` is ignored, Pro builds are not supported | opt-in |

`socks2http` is not installed in the image: SOCKS5/HTTP proxies with auth go through the Go client's built-in relay (it still uses `socks2http` if it is found via `AUTOBROWSER_SOCKS2HTTP_BIN` or `PATH`).

GeoIP (`AUTOBROWSER_GEOIP=true`): the Go client downloads `GeoLite2-City.mmdb` on first use into `/home/browser/.cloakbrowser/geoip/`. That directory is not a volume, so the database is downloaded again in each new container; mount a volume at `/home/browser/.cloakbrowser` to keep it (it also keeps the cloakbrowser build).

Switch engines at runtime — no rebuild needed:

```bash
# use clearcote (default)
docker run --rm autobrowser-client:dev ...

# use fingerprint-chromium (downloaded on first launch)
docker run --rm -e AUTOBROWSER_BROWSER_ENGINE=fingerprint-chromium autobrowser-client:dev ...

# use cloakbrowser (free build, downloaded on first launch; keep it in a volume)
docker run --rm -v cloakbrowser:/home/browser/.cloakbrowser -e AUTOBROWSER_BROWSER_ENGINE=cloakbrowser autobrowser-client:dev ...
```

## Русский

### Назначение

Этот документ описывает, как должна настраиваться система `autobrowser-client` для CLI, HTTP API, Docker и выполнения сценариев.

### Источники конфигурации

Проект должен поддерживать следующие источники конфигурации:

- аргументы CLI
- переменные окружения
- конфигурационный файл в формате `YAML` или `JSON`
- встроенные значения по умолчанию

Порядок приоритета:

1. аргументы CLI
2. переменные окружения
3. конфигурационный файл
4. значения по умолчанию

### Поддерживаемые области конфигурации

Конфигурация должна покрывать как минимум:

- режим запуска браузера
- хранение профилей
- host и port HTTP API
- таймауты
- логирование
- параметры прокси
- ограничения вывода
- токен аутентификации API
- время жизни и лимиты сессий

### Рекомендуемый конфигурационный файл

Пример `config.yaml`:

```yaml
browser:
  headless: true
  engine: clearcote   # Go: clearcote (по умолчанию на Linux/Windows), chrome (по умолчанию на macOS), fingerprint-chromium, cloakbrowser; Python: patchright (по умолчанию), cloakbrowser, clearcote, fingerprint-chromium
  executablePath: ''   # clearcote / fingerprint-chromium / chrome: локальный бинарник, пропускает загрузку или поиск
  fingerprintPlatform: linux   # cloakbrowser/clearcote/fingerprint-chromium: windows | linux | macos
  webrtcPolicy: disable_non_proxied_udp   # default | default_public_and_private_interfaces | default_public_interface_only | disable_non_proxied_udp
  fingerprintOptions:   # cloakbrowser/clearcote/fingerprint-chromium, all keys optional
    hardwareConcurrency: 8
    deviceMemory: 8
    brand: Edge
    brandVersion: 140.0.3485.54
    platformVersion: 10.0.0
    screenWidth: 1920
    screenHeight: 1080
    gpuVendor: Google Inc. (NVIDIA)
    gpuRenderer: ANGLE (NVIDIA, NVIDIA GeForce RTX 3060, D3D11)
  geoip: false
  sandbox: true
  launchArgs: []
  userAgent: Mozilla/5.0
  viewport:
    width: 1280
    height: 720

profiles:
  dir: /data/profiles

api:
  host: 127.0.0.1
  port: 8080
  token: ""
  maxSessions: 10

timeouts:
  startupMs: 30000
  actionMs: 10000
  navigationMs: 30000
  idleSessionMs: 300000

proxy:
  enabled: false
  scheme: socks5
  host: 127.0.0.1
  port: 1080
  username: ""
  password: ""
  socks2httpBin: ""       # путь к бинарнику socks2http; если пусто: PATH, затем встроенный relay
  localPort: 0            # 0 = автовыбор свободного порта

logging:
  level: INFO
  file: ""
  maskSecrets: true

output:
  maxContentBytes: 1048576
  contentFormat: html
```

### Переменные окружения

Все поддерживаемые переменные окружения:

```env
AUTOBROWSER_HEADLESS=true
AUTOBROWSER_BROWSER_ENGINE=clearcote
AUTOBROWSER_BROWSER_EXECUTABLE_PATH=
AUTOBROWSER_FINGERPRINT_PLATFORM=linux
AUTOBROWSER_BROWSER_WEBRTC_POLICY=disable_non_proxied_udp
AUTOBROWSER_FINGERPRINT_HARDWARE_CONCURRENCY=8
AUTOBROWSER_FINGERPRINT_DEVICE_MEMORY=8
AUTOBROWSER_FINGERPRINT_BRAND=Edge
AUTOBROWSER_FINGERPRINT_BRAND_VERSION=140.0.3485.54
AUTOBROWSER_FINGERPRINT_PLATFORM_VERSION=10.0.0
AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH=1920
AUTOBROWSER_FINGERPRINT_SCREEN_HEIGHT=1080
AUTOBROWSER_FINGERPRINT_GPU_VENDOR=Google Inc. (NVIDIA)
AUTOBROWSER_FINGERPRINT_GPU_RENDERER=ANGLE (NVIDIA, NVIDIA GeForce RTX 3060, D3D11)
AUTOBROWSER_GEOIP=false
AUTOBROWSER_BROWSER_SANDBOX=true
AUTOBROWSER_USER_AGENT=Mozilla/5.0
AUTOBROWSER_VIEWPORT_WIDTH=1280
AUTOBROWSER_VIEWPORT_HEIGHT=720
AUTOBROWSER_PROFILE_DIR=/data/profiles
AUTOBROWSER_API_HOST=127.0.0.1
AUTOBROWSER_API_PORT=8080
AUTOBROWSER_API_TOKEN=
AUTOBROWSER_API_MAX_SESSIONS=10
AUTOBROWSER_LOG_LEVEL=INFO
AUTOBROWSER_LOG_FILE=
AUTOBROWSER_PROXY_ENABLED=false
AUTOBROWSER_PROXY_SCHEME=socks5
AUTOBROWSER_PROXY_HOST=127.0.0.1
AUTOBROWSER_PROXY_PORT=1080
AUTOBROWSER_PROXY_USERNAME=
AUTOBROWSER_PROXY_PASSWORD=
AUTOBROWSER_SOCKS2HTTP_BIN=
AUTOBROWSER_PROXY_LOCAL_PORT=0
AUTOBROWSER_TIMEOUT_STARTUP_MS=30000
AUTOBROWSER_TIMEOUT_ACTION_MS=10000
AUTOBROWSER_TIMEOUT_NAVIGATION_MS=30000
AUTOBROWSER_SESSION_IDLE_MS=300000
AUTOBROWSER_MAX_CONTENT_BYTES=1048576
AUTOBROWSER_CONTENT_FORMAT=html
```

`AUTOBROWSER_NO_AUTO_UPDATE=1` - не ключ конфига: она отключает фоновое самообновление release-бинарей (Python и Go).

### Примеры переопределения через CLI

Примеры переопределения параметров во время запуска:

```bash
autobrowser run --url https://example.com --headless --timeout 10000
```

```bash
autobrowser run-script --file scenario.yaml --profile test1
```

### Движки браузера

`browser.engine` (env `AUTOBROWSER_BROWSER_ENGINE`) выбирает движок. Go-версия (основная): `clearcote` | `chrome` | `fingerprint-chromium` | `cloakbrowser`; по умолчанию `clearcote` на Linux и Windows и `chrome` на macOS. Python-версия (устаревшая, deprecated): `patchright` | `cloakbrowser` | `clearcote` | `fingerprint-chromium`; значение по умолчанию в Python остаётся `patchright`.

| Движок | Платформы | Лицензия | По умолчанию | Почему |
|---|---|---|---|---|
| `clearcote` | Linux x64/arm64, Windows x64 (сборки под macOS нет) | BSD-3 | Go: Linux, Windows | Открытая лицензия, свежий Chromium 151, полный контроль отпечатка (переключатели `--fingerprint*`, все `browser.fingerprintOptions`), лицензионный ключ не нужен; скачивается автоматически в `~/.autobrowser/browsers` |
| `chrome` | macOS, Linux, Windows (системная установка) | Google Chrome проприетарный freeware / Chromium BSD | Go: macOS | Ни у одного открытого антидетект-движка нет рабочей сборки под macOS (clearcote отказался от macOS); системный Chrome подписан и обновляется Google; но контроля отпечатка нет |
| `fingerprint-chromium` | Linux x64, Windows x64 | BSD-3 | запасной | Chromium 150; нет опций `screenWidth`/`screenHeight`/`gpuVendor`/`gpuRenderer` |
| `cloakbrowser` | Linux, macOS, Windows | коммерческая | - | В Python 0.8.1+ нужен лицензионный ключ; Go скачивает бесплатную сборку 146 |
| `patchright` | где установлен Google Chrome | - | только Python (legacy) | Управляет системным Chrome через Playwright; в Go не поддерживается (при запуске `CONFIG_ERROR`: используйте `chrome`, `clearcote`, `fingerprint-chromium` или `cloakbrowser`) |

| Движок | Метод стелс | Chromium | Обяз. зависимость |
|---|---|---|---|
| `patchright` | JS-инъекции через init-скрипты, системный Chrome (`channel="chrome"`) | системный | да |
| `cloakbrowser` | Патчи на уровне C++, собственный бинарник (автозагрузка при первом запуске); начиная с cloakbrowser 0.8.1 нужен лицензионный ключ (коммерческий) | встроенный | нет (опционально) |
| `clearcote` | Патчи на уровне C++, открытая сборка, скачивается autobrowser | 151.0.7922.108 | нет |
| `chrome` | нет: системный Google Chrome / Chromium (только Go) | системный | нет |
| `fingerprint-chromium` | Патчи отпечатка поверх ungoogled-chromium, скачивается autobrowser | 150.0.7871.186 | нет |

Все движки поддерживают профили, прокси, инъекцию fingerprint, viewport, userAgent, все CLI-команды и все API-endpoints. `clearcote` и `fingerprint-chromium` работают и в Python-, и в Go-сборке.

`clearcote` - движок по умолчанию и рекомендуемый стелс-движок на Linux и Windows; `fingerprint-chromium` - запасной вариант (linux x64, windows x64). Они добавлены, потому что CloakBrowser стал коммерческим: начиная с пакета cloakbrowser 0.8.1 скачивание браузера требует лицензионный ключ (бесплатный ключ по email с одной одновременной сессией или платный), поэтому новая установка `cloakbrowser` без ключа не работает. cloakbrowser остаётся поддержанным для тех, у кого есть ключ или уже скачанный бинарник. Сборки clearcote под macOS нет: на macOS Go-версия по умолчанию использует `chrome` (Python-версия - patchright).

| Движок | Источник бинарника | Версия | Лицензия | Платформы | Примечания |
|---|---|---|---|---|---|
| `clearcote` | [clearcotelabs/clearcote-browser](https://github.com/clearcotelabs/clearcote-browser), релиз `v0.1.0-pre.26` (prerelease) | Chromium 151.0.7922.108 | BSD-3-Clause | linux x64, linux arm64, windows x64 | Prerelease одного open-core вендора, Chromium 151 отстаёт от stable; WebGL renderer не меняется от seed |
| `fingerprint-chromium` | [adryfish/fingerprint-chromium](https://github.com/adryfish/fingerprint-chromium), релиз `150.0.7871.186` | Chromium 150 | BSD-3-Clause | linux x64, windows x64 | Нет checksums и подписей у апстрима; проект одного мейнтейнера |

Вживую проверен только linux x64. На других платформах запуск завершается ошибкой `<engine> is not available for <os-arch>; set browser.executablePath to a local build`.

`autobrowser install` (или первый запуск) скачивает зафиксированную сборку в `~/.autobrowser/browsers/<движок>-<версия chromium>/` (например, `clearcote-151.0.7922.108`, `fingerprint-chromium-150.0.7871.186`) и проверяет sha256, зафиксированный в коде. Для Clearcote зафиксированный хеш дополнительно сверяется с `SHA256SUMS.txt` релиза. fingerprint-chromium не публикует checksums: его sha256 вычислен нами. autobrowser не проверяет GPG-подпись Clearcote (отпечаток ключа `CA96 F185 F96A 693A EDB3 AC1F CB00 D851 B7A8 6B0F`, см. его `docs/VERIFY.md`); зафиксированного sha256 достаточно, а подпись при желании можно проверить вручную через `gpg`.

`browser.executablePath` (env `AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) - путь к локальному бинарнику для `clearcote`, `fingerprint-chromium` и `chrome`; загрузка (или поиск Chrome) пропускается. `CLOAKBROWSER_BINARY_PATH` по-прежнему работает только для `cloakbrowser`.

Флаги запуска те же, что у cloakbrowser: `--fingerprint=<случайный seed>`, `--fingerprint-platform` из #### Движок `chrome` (Go)

Запускает системный Google Chrome или Chromium; ничего не скачивается. Это умолчание Go на macOS, потому что ни у одного открытого антидетект-движка нет рабочей сборки под macOS.

- Исполняемый файл ищется автоматически. macOS: `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app/Contents/MacOS/Chromium` и те же пути в `~/Applications`. Linux: `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` в `PATH`. Windows: `Google\Chrome\Application\chrome.exe` и `Chromium\Application\chrome.exe` в `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%LocalAppData%`.
- `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) переопределяет поиск.
- Если ничего не найдено, запуск падает с ошибкой `Google Chrome or Chromium not found for browser.engine=chrome; install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath (AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable`.
- Chrome запускается с `--disable-blink-features=AutomationControlled`, поэтому `navigator.webdriver` равен `false`.
- В режиме без окна токен `HeadlessChrome` в user agent заменяется на `Chrome` (в том числе в воркерах и в HTTP-заголовке); реальные метаданные client hints (brands, `sec-ch-ua`) сохраняются. Если явно задан `browser.userAgent`, используется он.
- Переключателей `--fingerprint` нет: `browser.fingerprintPlatform` и `browser.fingerprintOptions` игнорируются, один раз пишется предупреждение. JS-отпечаток (`fingerprint` сценария или профиля, `fingerprint.json`) работает, потому что это скрипт страницы.
- `browser.geoip`: часовой пояс задаётся через CDP `Emulation.setTimezoneOverride` на каждой странице, язык - через `--accept-lang` (`navigator.languages` и `Accept-Language`).
- `browser.webrtcPolicy` (записывается в `<user-data-dir>/Default/Preferences`) и relay прокси работают так же, как для других движков.
- `autobrowser install` с этим движком выводит найденный путь к Chrome и ничего не скачивает.
- CI-задача `chrome-smoke` (macos-15 с предустановленным Google Chrome и ubuntu) запускает скрипт с `navigator.webdriver` равным false и без `HeadlessChrome`, а также MCP `initialize` / `tools/list` (`go/scripts/smoke_chrome.sh`).

`browser.fingerprintPlatform`, `launchArgs`, профили, headless, viewport, userAgent. Прокси: ни один из движков не поддерживает SOCKS5 с логином и паролем сам; это делает встроенный relay (http и socks5 с авторизацией), настраивать ничего не нужно.

clearcote и fingerprint-chromium не требуют дополнительных Python-зависимостей: Python-версия запускает их через patchright с `executable_path`. Extra `cloak` нужен только для `cloakbrowser` и для `browser.geoip` (ниже). Release-бинари (Python) уже содержат его. При установке из исходников сначала поставьте опциональную зависимость (пакета нет в PyPI):

```bash
cd python
pip install -e ".[cloak]"
```

Движок — это настройка уровня процесса (конфиг-файл или переменная окружения `AUTOBROWSER_BROWSER_ENGINE`). Его нельзя изменить на уровне сессии или API-запроса.

Go-бинарь (`autobrowser-go-<os>-<arch>`, см. [go/README.ru.md](../go/README.ru.md)) поддерживает `clearcote`, `chrome`, `fingerprint-chromium` и `cloakbrowser`. `patchright` есть только в Python: с `AUTOBROWSER_BROWSER_ENGINE=patchright` Go-бинарь при запуске даёт `CONFIG_ERROR` с советом использовать `chrome` (системный Google Chrome), `clearcote`, `fingerprint-chromium` или `cloakbrowser`. Ему не нужны ни pip, ни extra `cloak`: `autobrowser install` и определение geoip скачивают всё необходимое сами.

`browser.fingerprintPlatform` (env `AUTOBROWSER_FINGERPRINT_PLATFORM`) задаёт ОС, которую показывают cloakbrowser, clearcote и fingerprint-chromium (`--fingerprint-platform`): `windows`, `linux` или `macos`. Если не задано, используется значение движка по умолчанию (Windows у cloakbrowser). Если Cloudflare challenge зацикливается (чекбокс пройден, но challenge появляется снова), ставьте `linux`: на десктопном Linux-хосте Windows-отпечаток зацикливался на criptonoticias.com, а `linux` проходил (в Docker-образе проходили оба). Для patchright игнорируется.

`browser.webrtcPolicy` (env `AUTOBROWSER_BROWSER_WEBRTC_POLICY`) задаёт политику обработки IP в WebRTC Chromium, то есть какие локальные и публичные IP страница может прочитать через ICE-кандидаты: `default`, `default_public_and_private_interfaces`, `default_public_interface_only` или `disable_non_proxied_udp`. Если не задано: `disable_non_proxied_udp`, когда `proxy.enabled` равен true (UDP WebRTC обошёл бы прокси и раскрыл настоящий IP), иначе настройка не трогается и действует значение движка. У Chromium нет рабочего флага командной строки (`--force-webrtc-ip-handling-policy` игнорируется всеми движками), поэтому значение записывается в `<user-data-dir>/Default/Preferences` (`webrtc.ip_handling_policy`) до запуска браузера; остальные ключи существующего файла сохраняются. Это действует и на инкогнито-контексты. С `--profile` значение остаётся в `Preferences` профиля; без профиля используется временный каталог профиля, который удаляется при закрытии. Применяется ко всем движкам.

Живой результат, ICE-кандидаты со STUN-сервером в Docker (IP контейнера `172.17.0.4`):

| движок | без настройки, чистый профиль | `default` | `disable_non_proxied_udp` |
|---|---|---|---|
| patchright (Chrome) | mDNS host + srflx 172.17.0.4 (и за HTTP-прокси тоже) | так же | нет |
| clearcote | нет | mDNS host + srflx | нет |
| fingerprint-chromium | нет | host 172.17.0.4 + srflx | нет |
| cloakbrowser | нет | host 172.17.0.4 + srflx | нет |

В Chrome `default_public_interface_only` даёт только srflx, а `default_public_and_private_interfaces` даёт реальный host IP + srflx.

`browser.fingerprintOptions` задаёт отдельные значения отпечатка явно вместо случайного выбора движка. Все ключи необязательные и по умолчанию не заданы (решает движок); неизвестный ключ или число `<= 0` дают ошибку конфигурации. Каждый ключ соответствует флагу командной строки (env `AUTOBROWSER_FINGERPRINT_<KEY>`, например `AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH`):

| ключ | env | флаг |
|---|---|---|
| `hardwareConcurrency` (целое > 0) | `AUTOBROWSER_FINGERPRINT_HARDWARE_CONCURRENCY` | `--fingerprint-hardware-concurrency` |
| `deviceMemory` (целое > 0, ГБ) | `AUTOBROWSER_FINGERPRINT_DEVICE_MEMORY` | `--fingerprint-device-memory` (`--fingerprint-memory` у fingerprint-chromium) |
| `brand` (например `Edge`) | `AUTOBROWSER_FINGERPRINT_BRAND` | `--fingerprint-brand` |
| `brandVersion` (например `140.0.3485.54`) | `AUTOBROWSER_FINGERPRINT_BRAND_VERSION` | `--fingerprint-brand-version` |
| `platformVersion` (например `10.0.0`) | `AUTOBROWSER_FINGERPRINT_PLATFORM_VERSION` | `--fingerprint-platform-version` |
| `screenWidth` (целое > 0) | `AUTOBROWSER_FINGERPRINT_SCREEN_WIDTH` | `--fingerprint-screen-width` |
| `screenHeight` (целое > 0) | `AUTOBROWSER_FINGERPRINT_SCREEN_HEIGHT` | `--fingerprint-screen-height` |
| `gpuVendor` | `AUTOBROWSER_FINGERPRINT_GPU_VENDOR` | `--fingerprint-gpu-vendor` |
| `gpuRenderer` | `AUTOBROWSER_FINGERPRINT_GPU_RENDERER` | `--fingerprint-gpu-renderer` |

Флаги добавляются к аргументам запуска после `--fingerprint-platform` в порядке таблицы, поэтому опция переопределяет такой же флаг из `launchArgs`. Ключ, который движок не поддерживает, пропускается, а сообщение `browser.fingerprintOptions.<key> is not supported by <engine>, ignored` пишется в лог один раз за процесс. С профилем `gpuVendor`/`gpuRenderer` также заменяют значения WebGL из `fingerprint.json` профиля на время сессии (файл не перезаписывается).

Живая проверка (PASS = страница увидела значение, UNSUPPORTED = движок игнорирует флаг):

| опция | clearcote | fingerprint-chromium | cloakbrowser | patchright |
|---|---|---|---|---|
| hardwareConcurrency | PASS | PASS | PASS | UNSUPPORTED |
| deviceMemory | PASS | PASS | PASS | UNSUPPORTED |
| brand | PASS | PASS | PASS | UNSUPPORTED |
| brandVersion | PASS | PASS | PASS | UNSUPPORTED |
| platformVersion | PASS | PASS | PASS | UNSUPPORTED |
| screenWidth | PASS | UNSUPPORTED | PASS | UNSUPPORTED |
| screenHeight | PASS | UNSUPPORTED | PASS | UNSUPPORTED |
| gpuVendor | PASS | UNSUPPORTED | PASS | UNSUPPORTED |
| gpuRenderer | PASS | UNSUPPORTED | PASS | UNSUPPORTED |

Проверка читала `navigator.hardwareConcurrency`, `navigator.deviceMemory`, бренды `userAgentData`, `getHighEntropyValues` (`platformVersion`, `fullVersionList`), `screen.width`/`screen.height` и WebGL `UNMASKED_VENDOR`/`UNMASKED_RENDERER`. `brand: Edge` также добавляет `Edg/<версия>` в user agent. На clearcote `screenWidth`/`screenHeight` меняют `screen.width`/`screen.height`, но не `screen.availWidth`/`screen.availHeight`.

`browser.geoip` (env `AUTOBROWSER_GEOIP`, по умолчанию `false`) задаёт часовой пояс и язык браузера по выходному IP: через прокси, если он настроен, иначе по собственному публичному IP машины. Без этой настройки у браузера остаётся часовой пояс хоста, который может не совпадать со страной прокси (например, `Europe/Moscow` при финском IP), и антибот-системы могут принять это за признак подмены. Работает со всеми движками: cloakbrowser получает флаги `--fingerprint-timezone`/`--lang`, clearcote и fingerprint-chromium получают `--timezone=<tz>` и `--accept-lang=<locale>` (флаги `--fingerprint-timezone`/`--fingerprint-locale` cloakbrowser они игнорируют), patchright получает `timezone_id`/`locale` контекста. Язык берётся по стране, поэтому сайты тоже переключают язык интерфейса (финский IP даёт `fi-FI`). В Python определение идёт через модуль GeoIP из cloakbrowser для всех движков: нужен `pip install 'cloakbrowser[geoip]'` (входит в extra `cloak` и Python release-бинари; Go-бинарь и Docker-образ имеют GeoIP встроенным), выходной IP узнаётся через публичные сервисы (api.ipify.org, checkip.amazonaws.com, ifconfig.me), а при первом использовании скачивается база GeoLite2-City (~70 МБ) в `~/.cloakbrowser/geoip/`. Если определить не удалось, сессия не запускается.

`browser.sandbox` (env `AUTOBROWSER_BROWSER_SANDBOX`, по умолчанию `true`) оставляет песочницу Chromium включённой. При `false` флаг `--no-sandbox` добавляется ровно один раз. Если процесс запущен от root (uid 0, Linux/macOS), `--no-sandbox` добавляется всегда, а предупреждение пишется в лог один раз: Chromium не стартует с песочницей под root. Работает со всеми движками (patchright, cloakbrowser, clearcote, fingerprint-chromium). `launchArgs` передаются как есть, поэтому указанный там `--no-sandbox` остаётся. Про ошибку запуска «No usable sandbox» см. [troubleshooting.md](troubleshooting.md#11-no-usable-sandbox-нет-песочницы).

### User-Agent в режиме без окна (patchright)

Chrome без окна отправляет в User-Agent `HeadlessChrome/<версия>`, и Cloudflare часто сразу отвечает на это обычным 403, без challenge. Если patchright запущен без окна и `userAgent` не задан, сессия определяет реальный UA браузера (короткий дополнительный запуск при старте) и использует его, заменив `HeadlessChrome` на `Chrome`. Явный `userAgent` отключает эту замену.

### Подмена платформы (platform spoofing)

Если `userAgent` содержит идентификатор другой ОС (например, Windows или macOS), браузер автоматически подменяет `navigator.platform`, `navigator.userAgentData.platform` и Client Hints (Sec-CH-UA-Platform), чтобы они соответствовали UA-строке. Это предотвращает обнаружение несоответствия антибот-системами.

Поддерживаемые платформы:
- **Windows**: `navigator.platform` = `Win32`, Client Hints = `Windows`
- **macOS**: `navigator.platform` = `MacIntel`, Client Hints = `macOS`
- **Android**: `navigator.platform` = `Linux armv8l`, Client Hints = `Android`, модель устройства извлекается из UA
- **Linux**: подмена не нужна (родная ОС)

Для мобильных User-Agent строк (Android) контекст браузера автоматически настраивается с `is_mobile: true` и `has_touch: true`. Это влияет на поведение viewport и включает эмуляцию тач-событий.

Примеры ниже - блок `session` сценария; то же значение работает как `browser.userAgent` в конфиг-файле или `AUTOBROWSER_USER_AGENT`.

Пример — притвориться Windows-машиной:

```yaml
session:
  userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
```

Пример — притвориться Android-устройством:

```yaml
session:
  userAgent: "Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Mobile Safari/537.36"
```

### Правила для секретов

- Токены API, пароли прокси и чувствительные заголовки не должны выводиться в логах полностью.
- Секретные значения могут передаваться через переменные окружения.
- В примерах и шаблонах должны использоваться пустые значения или заглушки вместо реальных секретов.

### Требования к валидации

Проверка конфигурации должна контролировать:

- корректность host и port;
- положительные значения таймаутов;
- существование директории профилей или возможность ее создать;
- допустимый уровень логирования;
- согласованность настроек прокси;
- ограничения на размер сохраняемого содержимого.

### Примечания для Docker

При запуске в Docker:

- конфигурация должна передаваться через переменные окружения;
- хранилище профилей должно подключаться как volume;
- host и port API должны настраиваться;
- базовый образ контейнера по умолчанию - `Ubuntu 24.04`;
- образ собирается из Go-клиента (`go/Dockerfile`, `docker compose -f go/compose.yaml build`): статический бинарь `/usr/local/bin/autobrowser`, пользователь `browser` без root, `WORKDIR /app`, `VOLUME /data/profiles` (`AUTOBROWSER_PROFILE_DIR=/data/profiles`), порт 8080, healthcheck `/health`;
- примеров в образе нет: монтируйте их, например `-v "$PWD/examples:/examples:ro"` и `--file /examples/simple.yaml`;
- у Go-клиента есть [известные отличия](../go/README.ru.md#известные-отличия) от Python-версии.
- Профиль seccomp Docker по умолчанию не оставляет Chromium рабочей песочницы, поэтому образ задаёт `AUTOBROWSER_BROWSER_SANDBOX=false`. Чтобы сохранить песочницу, ослабьте seccomp и включите её обратно (compose: `security_opt: [seccomp=unconfined]`):

```bash
docker run --rm --security-opt seccomp=unconfined -e AUTOBROWSER_BROWSER_SANDBOX=true autobrowser-client:dev ...
```

#### Движки браузера в Docker

В Docker-образе работает Go-клиент, он поддерживает три движка (`patchright` в образе нет):

| Движок | Расположение бинарника | По умолчанию |
|---|---|---|
| `clearcote` | скачивается при сборке образа в `/home/browser/.autobrowser/browsers/` (amd64 и arm64) | да (умолчание Linux; образ больше не задаёт `AUTOBROWSER_BROWSER_ENGINE`) |
| `fingerprint-chromium` | скачивается при первом запуске в `/home/browser/.autobrowser/browsers/` | включается явно |
| `cloakbrowser` | зафиксированная бесплатная сборка `146.0.7680.177.5` скачивается при первом запуске в `/home/browser/.cloakbrowser/`; лицензионный ключ не нужен, `CLOAKBROWSER_LICENSE_KEY` игнорируется, Pro-сборки не поддерживаются | включается явно |

`socks2http` в образе не установлен: SOCKS5/HTTP-прокси с авторизацией идут через встроенный relay Go-клиента (если `socks2http` найден через `AUTOBROWSER_SOCKS2HTTP_BIN` или `PATH`, он всё равно используется).

GeoIP (`AUTOBROWSER_GEOIP=true`): Go-клиент при первом использовании скачивает `GeoLite2-City.mmdb` в `/home/browser/.cloakbrowser/geoip/`. Этот каталог не является volume, поэтому в каждом новом контейнере база скачивается заново; чтобы сохранить её, смонтируйте volume в `/home/browser/.cloakbrowser` (там же сохранится сборка cloakbrowser).

Переключить движок можно в рантайме без пересборки образа:

```bash
# использовать clearcote (по умолчанию)
docker run --rm autobrowser-client:dev ...

# использовать fingerprint-chromium (скачивается при первом запуске)
docker run --rm -e AUTOBROWSER_BROWSER_ENGINE=fingerprint-chromium autobrowser-client:dev ...

# использовать cloakbrowser (бесплатная сборка, скачивается при первом запуске; храните её в volume)
docker run --rm -v cloakbrowser:/home/browser/.cloakbrowser -e AUTOBROWSER_BROWSER_ENGINE=cloakbrowser autobrowser-client:dev ...
```
