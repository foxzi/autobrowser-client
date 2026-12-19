# Troubleshooting and recommendations / Решение проблем и рекомендации

## English

This document collects the hard cases met in practice (Cloudflare, proxies, engines) and how to deal with them. Every recommendation below was checked on real sites; results from a specific date and network may differ for you.

### 1. Diagnose first: what exactly does the site return

Before changing anything, find out which of these cases you have. Look at the main document response (status and headers), the page title and the frames.

| Signal | Meaning |
|---|---|
| `403`, `server: cloudflare`, no `cf-mitigated`, title `403 Forbidden` | Hard block by a WAF rule, decided on the request itself (usually User-Agent). No challenge will appear, retries do not help |
| `cf-mitigated: challenge`, title `Just a moment...`, text "Performing security verification" | Cloudflare challenge (JS / managed / Turnstile). Can be passed with `solve-challenge` |
| frame from `challenges.cloudflare.com` | Turnstile widget on the page; it may need a click |
| redirect to `?ki-cf-botcl=1` and then a challenge | Site-specific bot check that leads to a normal Cloudflare challenge |
| `200`, real page title | No protection triggered |

Useful checks:

- `https://httpbin.org/headers` - what the browser really sends (`User-Agent`, `Sec-Ch-Ua`).
- `https://httpbin.org/ip` - the exit IP (to make sure the proxy is used).
Comparing with `curl` or curl-impersonate is useful: if curl gets a challenge and the browser gets a plain 403, the browser itself (its fingerprint or headers) is the problem, not the IP.

### 2. Plain 403 without a challenge in headless Chrome

**Symptom.** Article pages answer `403 Forbidden` right away, no `cf-mitigated`, no Turnstile frame. Changing the IP, the proxy or the profile does not help. `solve-challenge` fails with `Page blocked without challenge: HTTP 403`.

**Cause.** Headless Chrome sends `HeadlessChrome/<version>` in the User-Agent. Cloudflare WAF rules often block this token immediately.

**Fix.**

- With engine `chrome` nothing to do: in headless mode it replaces `HeadlessChrome` with `Chrome` automatically (section 15).
- When you set the UA yourself: set a normal UA whose Chrome version matches the installed Chrome (`browser.userAgent`, environment variable `AUTOBROWSER_USER_AGENT`). Otherwise the UA disagrees with `Sec-Ch-Ua` and `navigator.userAgentData`, which is a bot signal. Check the version through `https://httpbin.org/headers`.
- Alternative: run with a window (`headless: false`, under Xvfb on a server).

### 3. Cloudflare challenge (managed / Turnstile)

**Fix.** Add the `solve-challenge` step right after `open` (see `examples/cloudflare.yaml`):

```yaml
steps:
  - action: open
    url: https://www.criptonoticias.com/
  - action: solve-challenge
    timeout: 90000
```

How it works:

- waits while the page shows a challenge (`cf-mitigated: challenge`, `window._cf_chl_opt`, or a `challenges.cloudflare.com` frame);
- after 4 s clicks the Turnstile checkbox, no more often than every 8 s;
- returns after 3 challenge-free seconds: `{"challenge": bool, "clicks": n, "url": ...}`.

Errors:

| Error | Meaning | What to do |
|---|---|---|
| `Page blocked without challenge: HTTP 4xx` | Hard block, see section 2 | Fix the UA or the engine; retries are useless |
| `Page blocked after challenge: HTTP 4xx` | The challenge passed but the page still refuses | Try another engine / fingerprint platform / exit IP |
| `Cloudflare challenge not passed in N ms (clicks: n)` | The challenge loops or does not solve | See section 4; try another IP or engine |

Notes:

- The same URL may show a challenge on one run and no challenge on the next. Typical runs needed 0 to 2 clicks, sometimes up to 5.
- Use a timeout of at least 60-90 s.
- Navigate with the `open` step so that the challenge page does not make the navigation hang.

### 4. cloakbrowser: the challenge loops

**Symptom.** The checkbox passes, then the challenge appears again until the timeout.

**Cause.** The fingerprint OS does not match the host. On a desktop Linux host the default Windows fingerprint looped on criptonoticias.com; in the Docker image both platforms passed.

**Fix.** Set the fingerprint platform to the host OS:

```bash
AUTOBROWSER_BROWSER_ENGINE=cloakbrowser AUTOBROWSER_FINGERPRINT_PLATFORM=linux \
  autobrowser run-script --file examples/cloudflare.yaml
```

Config: `browser.fingerprintPlatform: linux` (`windows`, `linux`, `macos`). Do not force `userAgent` with cloakbrowser: a UA that disagrees with the fingerprint is an easy bot signal.

### 5. Which engine to choose

| Situation | Recommendation |
|---|---|
| Default, most sites, Cloudflare with a challenge | clearcote on Linux/Windows, chrome on macOS (headless UA is fixed automatically) |
| The default engine is blocked after the challenge or loops | cloakbrowser with `AUTOBROWSER_FINGERPRINT_PLATFORM=linux` on a Linux host |
| Need a specific OS fingerprint (Windows / macOS) | cloakbrowser with `fingerprintPlatform`, preferably in Docker |
| Need a specific UA (mobile, other OS) | chrome with `userAgent`; non-Linux UAs get platform spoofing automatically (see `docs/configuration.md`) |

The rows above were measured with cloakbrowser; clearcote takes the same `fingerprintPlatform` setting. See [configuration.md](configuration.md#browser-engines).

No engine passes every case every time. In tests on two Cloudflare sites, cloakbrowser through one proxy once failed with a timeout after 5 clicks. If one engine fails steadily, try the other.

### 6. SOCKS5 proxy and socks2http

Chromium cannot use a SOCKS5 proxy with authentication, so autobrowser starts a local HTTP relay (`socks2http`) that forwards to the upstream proxy.

**socks2http is optional.** The binary is searched in `proxy.socks2httpBin` / `AUTOBROWSER_SOCKS2HTTP_BIN`, then in `PATH`; if it is not found, the built-in relay is used (log line `Built-in proxy relay is ready`). If `socks2httpBin` is set explicitly but the file does not exist, the session fails with `socks2http binary not found`. The Docker image does not ship it and uses the built-in relay, which needs no setup. To install it, download a release from https://github.com/foxzi/socks2http/releases, check the sha256 and put it in `PATH`:

```bash
curl -fsSL -o socks2http https://github.com/foxzi/socks2http/releases/download/v1.0.0/socks2http-linux-amd64
chmod +x socks2http && sudo mv socks2http /usr/local/bin/
```

**Check the proxy type before using it.** Some proxies speak only SOCKS5:

```bash
curl -s https://httpbin.org/ip                                 # direct IP
curl -s --socks5-hostname HOST:1080 https://httpbin.org/ip      # SOCKS5
curl -s -x http://HOST:1080 https://httpbin.org/ip              # HTTP (fails on a SOCKS5-only proxy)
```

**Pass the proxy:**

```bash
autobrowser run-script --file examples/proxy.yaml --proxy socks5://user:pass@HOST:1080
```

Environment: `AUTOBROWSER_PROXY_ENABLED`, `AUTOBROWSER_PROXY_SCHEME`, `AUTOBROWSER_PROXY_HOST`, `AUTOBROWSER_PROXY_PORT`, `AUTOBROWSER_PROXY_USERNAME`, `AUTOBROWSER_PROXY_PASSWORD`. Verify the browser exit IP with `https://httpbin.org/ip` (`examples/proxy.yaml` does this).

In a scenario the proxy goes to `session.proxy`; the `--proxy` flag overrides it:

```yaml
session:
  proxy: "socks5://user:pass@HOST:1080"
```

**Timezone and language.** Without `AUTOBROWSER_GEOIP=true` the browser keeps the host timezone and language, which may not match the proxy country. See `browser.geoip` in [configuration.md](configuration.md).

**Not every site works through a proxy.** Through a SOCKS5 proxy the speedtest.net browser test (`examples/speedtest.yaml`) ends with `LATENCY TEST ERROR`, both headless and headful, while without the proxy it passes and curl through the same proxy reaches the Ookla servers. The cause is not established. If a site works directly but not through the proxy, compare both runs before changing the engine or fingerprint.

A different exit IP does not fix a plain 403 caused by the browser fingerprint (section 2).

### 8. Go binary

The Go binary (`autobrowser-<os>-<arch>`, see [go/README.md](../go/README.md)) runs clearcote, chrome, fingerprint-chromium and cloakbrowser.

- The cloakbrowser browser is downloaded to `~/.cloakbrowser` (`CLOAKBROWSER_CACHE_DIR`) on first launch or by
  `autobrowser install`; `CLOAKBROWSER_BINARY_PATH` points to an existing binary. clearcote and
  fingerprint-chromium go to `~/.autobrowser/browsers/` (see section 10).
- Without `socks2http` the Go binary uses its own built-in relay (same log line
  `Built-in proxy relay is ready`).

### 9. Checklist

1. Find out what the site returns (section 1).
2. Plain 403 without a challenge: check the UA through `httpbin.org/headers`; there must be no `HeadlessChrome`.
3. Challenge: add `solve-challenge` with a timeout of 60-90 s.
4. Loop on cloakbrowser: `AUTOBROWSER_FINGERPRINT_PLATFORM=linux`, or run in Docker.
5. Still blocked: switch the engine, then the exit IP.
6. Proxy: check its type with curl, check which relay started in the log, verify the exit IP.
7. `No usable sandbox!` at launch: `AUTOBROWSER_BROWSER_SANDBOX=false` (section 11).

### 10. clearcote / fingerprint-chromium: download errors

- `<engine> is not available for <os-arch>; set browser.executablePath to a local build`: there is no pinned
  build for this platform (clearcote: linux x64/arm64, windows x64; fingerprint-chromium: linux x64, windows x64).
  Build or download the browser yourself and set `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`).
- Checksum mismatch (the archive does not match the sha256 pinned in autobrowser, or for clearcote the pinned
  hash differs from the release's `SHA256SUMS.txt`): usually a broken download or a proxy/captive portal
  returning a wrong file. Delete `~/.autobrowser/browsers/<engine>-<chromium version>/` if it exists, check the
  network and run `autobrowser install` again. Never bypass the check; if it keeps failing, treat the build as untrusted.
- The Docker image downloads clearcote at build time (`autobrowser install` as the `browser` user, into
  `/home/browser/.autobrowser/browsers/`; fingerprint-chromium is downloaded on first launch), so these errors show up in `docker build`; rerun the build.
- Small metadata files (`SHA256SUMS.txt` of clearcote, `SHA256SUMS` and `.sig` of cloakbrowser) are fetched with a 60 s timeout. A network error or HTTP 5xx is retried twice with a 2 s then 4 s pause, and the log shows `Download of <url> failed (<error>), retrying in <delay>`. Before 1.1.0 the timeout was 10 s and slow links (e.g. an arm64 router) failed after the browser archive itself had downloaded. If it still fails, check the network or proxy and rerun `autobrowser install` / `docker build`.

### 11. No usable sandbox

Symptom: the launch fails with `FATAL:...zygote_host_impl_linux.cc:128] No usable sandbox!` (clearcote: `The SUID sandbox helper binary was found, but is not configured correctly`), and the error ends with
`Chromium has no usable sandbox: set browser.sandbox: false (AUTOBROWSER_BROWSER_SANDBOX=false) or run Docker with --security-opt seccomp=unconfined`.

Cause: Chromium cannot create its sandbox. In Docker the default seccomp profile blocks what it needs; on a host,
Ubuntu 23.10+ AppArmor restricts unprivileged user namespaces.

Fix:

- set `browser.sandbox: false` (`AUTOBROWSER_BROWSER_SANDBOX=false`); the shipped Docker image already does;
- or keep the sandbox in Docker: `--security-opt seccomp=unconfined` (compose: `security_opt: [seccomp=unconfined]`) together with `AUTOBROWSER_BROWSER_SANDBOX=true`;
- as root (uid 0) the sandbox is always disabled with a warning in the log, whatever `browser.sandbox` says.

See `browser.sandbox` in [configuration.md](configuration.md).

### 13. Chrome not found (engine chrome)

Symptom: with `browser.engine=chrome` (the Go default on macOS) the launch fails with `Google Chrome or Chromium not found for browser.engine=chrome; install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath (AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable`.

Cause: no Chrome or Chromium was found. Searched: macOS `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app/Contents/MacOS/Chromium` and the same under `~/Applications`; Linux `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` in `PATH`; Windows `Google\Chrome\Application\chrome.exe` and `Chromium\Application\chrome.exe` under `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%LocalAppData%`.

Fix: install Google Chrome (https://www.google.com/chrome/), or set `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) to the browser executable. `autobrowser install` with this engine downloads nothing and prints the found path, so it is a quick check. See [configuration.md](configuration.md#browser-engines).

### 14. Go: patchright is not supported

Symptom: the Go binary fails at launch with `CONFIG_ERROR` (`Go version does not support browser.engine=patchright; ...`), for example after copying a 0.9.x config or an MCP client entry with `AUTOBROWSER_BROWSER_ENGINE=patchright`.

Cause: the `patchright` engine was removed in 1.0.0 together with the Python version. See [releases.md](releases.md#migrating-from-09x).

Fix: set `AUTOBROWSER_BROWSER_ENGINE` (or `browser.engine`) to `chrome` (system Google Chrome, the macOS default), `clearcote` (the Linux and Windows default), `fingerprint-chromium` or `cloakbrowser`, or remove the setting to use the default for the OS. Update the MCP client config too.

### 15. HeadlessChrome in the user agent

Symptom: a headless session shows `HeadlessChrome/<version>` in the user agent, or the site answers a plain 403.

With engine `chrome` in headless mode the Go version replaces `HeadlessChrome` with `Chrome` automatically (in the page, in workers and in the HTTP header) and keeps the real client hints metadata (brands, `sec-ch-ua`). If `browser.userAgent` is set explicitly, that value is used as is, so make sure it does not contain `HeadlessChrome`. See also section 2.

### 16. Extensions do not load (engine chrome)

Symptom: the log says `Google Chrome ignores --load-extension: the profile extensions are not loaded`, and the content scripts of the profile extensions do not run.

Google Chrome 137+ ignores `--load-extension` (checked on 159; `--disable-features=DisableLoadExtensionCommandLineSwitch` no longer helps), so autobrowser does not pass the extensions to it. Use `clearcote`, `fingerprint-chromium` or `cloakbrowser`. Details: [docs/extensions.md](extensions.md).

### 17. Linux without Docker: error while loading shared libraries

Symptom: the browser exits at start with `error while loading shared libraries: libXXX.so: cannot open shared object file`.

The downloaded clearcote needs system libraries that a minimal Linux install does not have. On Ubuntu 24.04 (amd64 and arm64):

```bash
sudo apt-get install -y libatk1.0-0t64 libatk-bridge2.0-0t64 libcups2t64 libasound2t64 libgbm1 libcairo2 libpango-1.0-0 libxcomposite1 libxdamage1 libxfixes3 libxrandr2 libatspi2.0-0t64 libnss3 libnspr4 libxkbcommon0
```

Checked live on Ubuntu 24.04 arm64 in a clean `ubuntu:24.04` container as a non-root user with clearcote 151.0.7922.108. On Debian 12 and Ubuntu 22.04 the same packages have no `t64` suffix. To find any other missing libraries, run:

```bash
ls ~/.autobrowser/browsers/clearcote-*/
ldd ~/.autobrowser/browsers/clearcote-*/chrome | grep "not found"
```

### 18. PROFILE_LOCKED: the profile is in use

Symptom: `rename`, `copy`, `delete`, `clear`, `export`, `import --force`, `profile proxy set|clear` or `profile cookies` fail with `PROFILE_LOCKED` (HTTP 409 in the API) and `locked by PID <pid>`; `mcp` fails with `BROWSER_START_FAILED` on a locked profile.

Cause: a session (CLI run, `serve` session, `mcp` browser) holds the profile lock `profile.lock`. Stop it (`browser_close` in MCP, `POST /api/v1/session/{id}/stop` in the API), then repeat the command. `autobrowser profile list` shows the holder in `lockedBy`. A lock of a dead process is taken over automatically.

### 19. Imported cookies do not work or do not decrypt

- `profile cookies import` reports `sessionConverted`: cookies without an expiry were made persistent for 30 days, because Chromium deletes session cookies of a persistent profile at the next start. Chromium also caps the expiry of any cookie to about 400 days.
- Check what was skipped: `skipped` in the result lists expired cookies, bad Netscape lines and cookies Chromium rejected. Check what is stored with `autobrowser profile cookies list NAME`.
- `Unknown cookie file format` means the file has no cookie at all (empty, HTML, a different JSON). Supported: Netscape `cookies.txt`, Cookie-Editor / EditThisCookie JSON, Playwright `storageState`.
- A site may bind the session to the IP, the user agent or the fingerprint of the browser that created it: use the same proxy and expect a logout if they differ.
- A profile moved from Linux to macOS or Windows (or back) may not decrypt its cookies: Chromium encrypts them with an OS-dependent key. Moving between Linux containers works (`--password-store=basic`); between operating systems it was not tested. Re-import the cookies from a file instead.

### 20. The profile proxy is ignored or used when it should not be

The proxy of a session is, in order: `--proxy` / `session.proxy`, the proxy of the profile (`profile.json`), the proxy of the config. `--proxy none` (or `session.proxy: none`) turns all of them off for the run. Check with `autobrowser profile proxy show NAME` and `proxy test NAME` (exit IP, country, timezone). `set` and `clear` need an unused profile; in MCP call `browser_close` first, the next tool call starts the browser with the new proxy. The log line `Using proxy from profile 'NAME'` shows when the profile proxy is used. The password of the profile proxy is stored in plain text in `profile.json` (mode 0600).

### 21. Invalid profile name

`Invalid profile name '...'` (`INVALID_ARGUMENT`): letters, digits, space, `.`, `_`, `-`, up to 64 characters, not starting with `.` and without leading or trailing space. Names like `../x` or `a/b` are rejected everywhere, see [profiles.md](profiles.md#profile-names).

## Русский

Здесь собраны сложные случаи, которые встречались на практике (Cloudflare, прокси, движки), и способы с ними справиться. Все рекомендации проверены на реальных сайтах, но в другой день и в другой сети результат может отличаться.

### 1. Сначала диагностика: что именно отдаёт сайт

Прежде чем что-то менять, определите, какой у вас случай. Смотрите на ответ основного документа (статус и заголовки), заголовок страницы и фреймы.

| Признак | Значение |
|---|---|
| `403`, `server: cloudflare`, нет `cf-mitigated`, заголовок `403 Forbidden` | Жёсткая блокировка правилом WAF по самому запросу (обычно по User-Agent). Проверки не будет, повторы не помогут |
| `cf-mitigated: challenge`, заголовок `Just a moment...`, текст "Performing security verification" | Проверка Cloudflare (JS / managed / Turnstile). Проходится шагом `solve-challenge` |
| фрейм с `challenges.cloudflare.com` | Виджет Turnstile на странице, может потребоваться клик |
| переход на `?ki-cf-botcl=1`, затем проверка | Проверка ботов на стороне сайта, ведущая к обычной проверке Cloudflare |
| `200`, настоящий заголовок страницы | Защита не сработала |

Полезные проверки:

- `https://httpbin.org/headers` - что браузер реально отправляет (`User-Agent`, `Sec-Ch-Ua`).
- `https://httpbin.org/ip` - внешний IP (убедиться, что прокси используется).
Полезно сравнить с `curl` или curl-impersonate: если curl получает проверку, а браузер получает обычный 403, проблема в самом браузере (его отпечатке или заголовках), а не в IP.

### 2. Обычный 403 без проверки у Chrome без окна

**Признак.** Страницы статей сразу отвечают `403 Forbidden`, нет `cf-mitigated` и фрейма Turnstile. Смена IP, прокси или профиля не помогает. `solve-challenge` падает с `Page blocked without challenge: HTTP 403`.

**Причина.** Chrome без окна отправляет в User-Agent `HeadlessChrome/<версия>`. Правила WAF Cloudflare часто блокируют его сразу.

**Решение.**

- С движком `chrome` ничего делать не нужно: без окна он сам заменяет `HeadlessChrome` на `Chrome` (раздел 15).
- Если вы задаёте UA сами: укажите обычный UA с версией установленного Chrome (`browser.userAgent`, переменная окружения `AUTOBROWSER_USER_AGENT`). Иначе UA расходится с `Sec-Ch-Ua` и `navigator.userAgentData`, а это признак бота. Версию проверяйте через `https://httpbin.org/headers`.
- Альтернатива: запуск с окном (`headless: false`, на сервере под Xvfb).

### 3. Проверка Cloudflare (managed / Turnstile)

**Решение.** Добавьте шаг `solve-challenge` сразу после `open` (см. `examples/cloudflare.yaml`):

```yaml
steps:
  - action: open
    url: https://www.criptonoticias.com/
  - action: solve-challenge
    timeout: 90000
```

Как работает:

- ждёт, пока на странице есть проверка (`cf-mitigated: challenge`, `window._cf_chl_opt` или фрейм `challenges.cloudflare.com`);
- через 4 с кликает чекбокс Turnstile, не чаще раза в 8 с;
- возвращается после 3 секунд без проверки: `{"challenge": bool, "clicks": n, "url": ...}`.

Ошибки:

| Ошибка | Значение | Что делать |
|---|---|---|
| `Page blocked without challenge: HTTP 4xx` | Жёсткая блокировка, см. раздел 2 | Исправить UA или сменить движок; повторы бесполезны |
| `Page blocked after challenge: HTTP 4xx` | Проверка пройдена, но страница всё равно отказывает | Попробовать другой движок / платформу отпечатка / внешний IP |
| `Cloudflare challenge not passed in N ms (clicks: n)` | Проверка зацикливается или не решается | См. раздел 4; попробовать другой IP или движок |

Замечания:

- Один и тот же URL может в одном прогоне показать проверку, а в следующем нет. Обычно хватало 0-2 кликов, иногда до 5.
- Таймаут ставьте не меньше 60-90 с.
- Переходите с `wait_until="commit"` (или шагом `open`), чтобы страница проверки не подвешивала `goto`.

### 4. cloakbrowser: проверка зацикливается

**Признак.** Чекбокс проходит, затем проверка появляется снова, и так до таймаута.

**Причина.** ОС отпечатка не совпадает с хостом. На десктопном Linux-хосте Windows-отпечаток по умолчанию зацикливался на criptonoticias.com; в Docker-образе проходили обе платформы.

**Решение.** Задайте платформу отпечатка как у хоста:

```bash
AUTOBROWSER_BROWSER_ENGINE=cloakbrowser AUTOBROWSER_FINGERPRINT_PLATFORM=linux \
  autobrowser run-script --file examples/cloudflare.yaml
```

В конфиге: `browser.fingerprintPlatform: linux` (`windows`, `linux`, `macos`). Не задавайте `userAgent` для cloakbrowser: UA, не совпадающий с отпечатком, легко выдаёт бота.

### 5. Какой движок выбрать

| Ситуация | Рекомендация |
|---|---|
| По умолчанию, большинство сайтов, Cloudflare с проверкой | clearcote на Linux/Windows, chrome на macOS (UA без окна исправляется автоматически) |
| Движок по умолчанию блокируется после проверки или зацикливается | cloakbrowser с `AUTOBROWSER_FINGERPRINT_PLATFORM=linux` на Linux-хосте |
| Нужен отпечаток конкретной ОС (Windows / macOS) | cloakbrowser с `fingerprintPlatform`, лучше в Docker |
| Нужен конкретный UA (мобильный, другая ОС) | chrome с `userAgent`; для не-Linux UA подмена платформы включается автоматически (см. `docs/configuration.md`) |

Строки выше измерены с cloakbrowser; clearcote принимает ту же настройку `fingerprintPlatform`. См. [configuration.md](configuration.md#движки-браузера).

Ни один движок не проходит все случаи каждый раз. В тестах на двух сайтах с Cloudflare cloakbrowser через один из прокси однажды упал по таймауту после 5 кликов. Если один движок стабильно не проходит, попробуйте другой.

### 6. SOCKS5-прокси и socks2http

Chromium не умеет работать с SOCKS5-прокси с авторизацией, поэтому autobrowser запускает локальный HTTP-релей (`socks2http`), который пересылает трафик на внешний прокси.

**socks2http не обязателен.** Программа ищется в `proxy.socks2httpBin` / `AUTOBROWSER_SOCKS2HTTP_BIN`, затем в `PATH`; если её нет, используется встроенный relay (в логе `Built-in proxy relay is ready`). Если `socks2httpBin` задан явно, а файла нет, сессия падает с `socks2http binary not found`. Docker-образ её не содержит и использует встроенный relay, который не требует настройки. Чтобы установить её, скачайте релиз с https://github.com/foxzi/socks2http/releases, проверьте sha256 и положите в `PATH`:

```bash
curl -fsSL -o socks2http https://github.com/foxzi/socks2http/releases/download/v1.0.0/socks2http-linux-amd64
chmod +x socks2http && sudo mv socks2http /usr/local/bin/
```

**Проверьте тип прокси до использования.** Некоторые прокси работают только как SOCKS5:

```bash
curl -s https://httpbin.org/ip                                 # прямой IP
curl -s --socks5-hostname HOST:1080 https://httpbin.org/ip      # SOCKS5
curl -s -x http://HOST:1080 https://httpbin.org/ip              # HTTP (не работает на SOCKS5-only прокси)
```

**Передача прокси:**

```bash
autobrowser run-script --file examples/proxy.yaml --proxy socks5://user:pass@HOST:1080
```

Переменные окружения: `AUTOBROWSER_PROXY_ENABLED`, `AUTOBROWSER_PROXY_SCHEME`, `AUTOBROWSER_PROXY_HOST`, `AUTOBROWSER_PROXY_PORT`, `AUTOBROWSER_PROXY_USERNAME`, `AUTOBROWSER_PROXY_PASSWORD`. Внешний IP браузера проверяйте через `https://httpbin.org/ip` (это делает `examples/proxy.yaml`).

В сценарии прокси задаётся в `session.proxy`; флаг `--proxy` имеет приоритет:

```yaml
session:
  proxy: "socks5://user:pass@HOST:1080"
```

**Часовой пояс и язык.** Без `AUTOBROWSER_GEOIP=true` у браузера остаются часовой пояс и язык хоста, которые могут не совпадать со страной прокси. См. `browser.geoip` в [configuration.md](configuration.md).

**Не все сайты работают через прокси.** Через SOCKS5-прокси тест speedtest.net в браузере (`examples/speedtest.yaml`) завершается ошибкой `LATENCY TEST ERROR` и без окна, и с окном, а без прокси проходит; curl через тот же прокси до серверов Ookla доходит. Причина не установлена. Если сайт работает напрямую, но не через прокси, сравните оба запуска, прежде чем менять движок или отпечаток.

Другой внешний IP не исправит обычный 403, вызванный отпечатком браузера (раздел 2).

### 8. Go-бинарник

Go-бинарник (`autobrowser-<os>-<arch>`, см. [go/README.ru.md](../go/README.ru.md)) работает с clearcote, chrome, fingerprint-chromium и cloakbrowser.

- Браузер cloakbrowser скачивается в `~/.cloakbrowser` (`CLOAKBROWSER_CACHE_DIR`) при первом запуске или командой
  `autobrowser install`; `CLOAKBROWSER_BINARY_PATH` указывает на уже имеющийся бинарник. clearcote и
  fingerprint-chromium скачиваются в `~/.autobrowser/browsers/` (см. раздел 10).
- Без `socks2http` Go-бинарник использует свой встроенный relay (та же строка в логе
  `Built-in proxy relay is ready`).

### 9. Чек-лист

1. Выясните, что отдаёт сайт (раздел 1).
2. Обычный 403 без проверки: проверьте UA через `httpbin.org/headers`, в нём не должно быть `HeadlessChrome`.
3. Проверка: добавьте `solve-challenge` с таймаутом 60-90 с.
4. Зацикливание на cloakbrowser: `AUTOBROWSER_FINGERPRINT_PLATFORM=linux` или запуск в Docker.
5. Всё ещё блокирует: смените движок, затем внешний IP.
6. Прокси: проверьте тип через curl, посмотрите в логе, какой relay запущен, проверьте внешний IP.
7. `No usable sandbox!` при запуске: `AUTOBROWSER_BROWSER_SANDBOX=false` (раздел 11).

### 10. clearcote / fingerprint-chromium: ошибки загрузки

- `<engine> is not available for <os-arch>; set browser.executablePath to a local build`: для этой платформы нет
  зафиксированной сборки (clearcote: linux x64/arm64, windows x64; fingerprint-chromium: linux x64, windows x64).
  Соберите или скачайте браузер сами и задайте `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`).
- Несовпадение контрольной суммы (архив не совпадает с sha256, зафиксированным в autobrowser, или для clearcote
  зафиксированный хеш отличается от `SHA256SUMS.txt` релиза): обычно битая загрузка или прокси/captive-портал,
  подменивший файл. Удалите `~/.autobrowser/browsers/<движок>-<версия chromium>/`, если она есть, проверьте сеть
  и снова выполните `autobrowser install`. Проверку не обходите; если ошибка повторяется, считайте сборку недоверенной.
- Docker-образ скачивает clearcote при сборке (`autobrowser install` от пользователя `browser`, в
  `/home/browser/.autobrowser/browsers/`; fingerprint-chromium скачивается при первом запуске), поэтому эти ошибки появляются в `docker build`; повторите сборку.
- Небольшие файлы метаданных (`SHA256SUMS.txt` у clearcote, `SHA256SUMS` и `.sig` у cloakbrowser) скачиваются с таймаутом 60 с. Сетевая ошибка или HTTP 5xx повторяется дважды с паузой 2 с, затем 4 с, в логе видно `Download of <url> failed (<error>), retrying in <delay>`. До 1.1.0 таймаут был 10 с, и на медленных каналах (например, на arm64-роутере) загрузка падала уже после того, как сам архив браузера скачался. Если всё равно не получается, проверьте сеть или прокси и повторите `autobrowser install` / `docker build`.

### 11. No usable sandbox (нет песочницы)

Симптом: запуск падает с `FATAL:...zygote_host_impl_linux.cc:128] No usable sandbox!` (у clearcote: `The SUID sandbox helper binary was found, but is not configured correctly`), а ошибка заканчивается строкой
`Chromium has no usable sandbox: set browser.sandbox: false (AUTOBROWSER_BROWSER_SANDBOX=false) or run Docker with --security-opt seccomp=unconfined`.

Причина: Chromium не может создать песочницу. В Docker профиль seccomp по умолчанию блокирует нужные ему вызовы; на хосте
AppArmor в Ubuntu 23.10+ ограничивает непривилегированные user namespaces.

Решение:

- задайте `browser.sandbox: false` (`AUTOBROWSER_BROWSER_SANDBOX=false`); в поставляемом Docker-образе это уже сделано;
- или сохраните песочницу в Docker: `--security-opt seccomp=unconfined` (compose: `security_opt: [seccomp=unconfined]`) вместе с `AUTOBROWSER_BROWSER_SANDBOX=true`;
- под root (uid 0) песочница отключается всегда, с предупреждением в логе, независимо от `browser.sandbox`.

См. `browser.sandbox` в [configuration.md](configuration.md).

### 13. Chrome не найден (движок chrome)

Симптом: с `browser.engine=chrome` (умолчание Go на macOS) запуск падает с ошибкой `Google Chrome or Chromium not found for browser.engine=chrome; install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath (AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable`.

Причина: Chrome или Chromium не найдены. Ищется: macOS `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app/Contents/MacOS/Chromium` и те же пути в `~/Applications`; Linux `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` в `PATH`; Windows `Google\Chrome\Application\chrome.exe` и `Chromium\Application\chrome.exe` в `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%LocalAppData%`.

Решение: установить Google Chrome (https://www.google.com/chrome/) или указать в `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) путь к исполняемому файлу браузера. `autobrowser install` с этим движком ничего не скачивает и печатает найденный путь, так что это быстрая проверка. См. [configuration.md](configuration.md#движки-браузера).

### 14. Go: patchright не поддерживается

Симптом: Go-бинарник при запуске падает с `CONFIG_ERROR` (`Go version does not support browser.engine=patchright; ...`), например после копирования конфига 0.9.x или записи MCP-клиента с `AUTOBROWSER_BROWSER_ENGINE=patchright`.

Причина: движок `patchright` удалён в 1.0.0 вместе с Python-версией. См. [releases.md](releases.md#переход-с-09x).

Решение: задайте `AUTOBROWSER_BROWSER_ENGINE` (или `browser.engine`) равным `chrome` (системный Google Chrome, умолчание на macOS), `clearcote` (умолчание на Linux и Windows), `fingerprint-chromium` или `cloakbrowser`, либо уберите настройку, чтобы использовалось умолчание для ОС. Обновите и конфиг MCP-клиента.

### 15. HeadlessChrome в user agent

Симптом: сессия без окна показывает в user agent `HeadlessChrome/<версия>`, либо сайт отвечает обычным 403.

С движком `chrome` в режиме без окна Go-версия сама заменяет `HeadlessChrome` на `Chrome` (на странице, в воркерах и в HTTP-заголовке) и сохраняет реальные метаданные client hints (brands, `sec-ch-ua`). Если явно задан `browser.userAgent`, используется он как есть, поэтому убедитесь, что в нём нет `HeadlessChrome`. См. также раздел 2.

### 16. Расширения не загружаются (движок chrome)

Симптом: в логе `Google Chrome ignores --load-extension: the profile extensions are not loaded`, content scripts расширений профиля не работают.

Google Chrome 137+ игнорирует `--load-extension` (проверено на 159; `--disable-features=DisableLoadExtensionCommandLineSwitch` уже не помогает), поэтому autobrowser не передаёт ему расширения. Используйте `clearcote`, `fingerprint-chromium` или `cloakbrowser`. Подробнее: [docs/extensions.md](extensions.md).

### 17. Linux без Docker: error while loading shared libraries

Симптом: браузер завершается при запуске с `error while loading shared libraries: libXXX.so: cannot open shared object file`.

Скачанному clearcote нужны системные библиотеки, которых нет в минимальной установке Linux. На Ubuntu 24.04 (amd64 и arm64):

```bash
sudo apt-get install -y libatk1.0-0t64 libatk-bridge2.0-0t64 libcups2t64 libasound2t64 libgbm1 libcairo2 libpango-1.0-0 libxcomposite1 libxdamage1 libxfixes3 libxrandr2 libatspi2.0-0t64 libnss3 libnspr4 libxkbcommon0
```

Проверено вживую на Ubuntu 24.04 arm64 в чистом контейнере `ubuntu:24.04` от обычного пользователя с clearcote 151.0.7922.108. На Debian 12 и Ubuntu 22.04 те же пакеты называются без суффикса `t64`. Чтобы найти другие недостающие библиотеки, выполните:

```bash
ls ~/.autobrowser/browsers/clearcote-*/
ldd ~/.autobrowser/browsers/clearcote-*/chrome | grep "not found"
```

### 18. PROFILE_LOCKED: профиль используется

Симптом: `rename`, `copy`, `delete`, `clear`, `export`, `import --force`, `profile proxy set|clear` или `profile cookies` завершаются ошибкой `PROFILE_LOCKED` (HTTP 409 в API) и `locked by PID <pid>`; `mcp` на занятом профиле даёт `BROWSER_START_FAILED`.

Причина: сессия (запуск CLI, сессия `serve`, браузер `mcp`) держит блокировку профиля `profile.lock`. Остановите её (`browser_close` в MCP, `POST /api/v1/session/{id}/stop` в API) и повторите команду. `autobrowser profile list` показывает владельца в `lockedBy`. Блокировка умершего процесса перехватывается автоматически.

### 19. Импортированные cookies не работают или не расшифровываются

- `profile cookies import` сообщает `sessionConverted`: cookies без срока сделаны постоянными на 30 дней, потому что Chromium удаляет сессионные cookies постоянного профиля при следующем запуске. Кроме того, Chromium ограничивает срок любой cookie примерно 400 днями.
- Посмотрите, что пропущено: `skipped` в результате перечисляет истёкшие cookies, неверные строки Netscape и cookies, отклонённые Chromium. Что сохранено, показывает `autobrowser profile cookies list NAME`.
- `Unknown cookie file format` значит, что в файле нет ни одной cookie (пустой файл, HTML, другой JSON). Поддерживаются Netscape `cookies.txt`, JSON Cookie-Editor / EditThisCookie, Playwright `storageState`.
- Сайт может привязывать сессию к IP, user agent или отпечатку браузера, в котором она создана: используйте тот же прокси и учтите возможный выход из аккаунта, если они различаются.
- Профиль, перенесённый с Linux на macOS или Windows (или обратно), может не расшифровать свои cookies: Chromium шифрует их ключом, зависящим от ОС. Перенос между Linux-контейнерами работает (`--password-store=basic`); между операционными системами не тестировался. Импортируйте cookies заново из файла.

### 20. Прокси профиля игнорируется или применяется не вовремя

Прокси сессии - по порядку: `--proxy` / `session.proxy`, прокси профиля (`profile.json`), прокси из конфига. `--proxy none` (или `session.proxy: none`) отключает все на время запуска. Проверьте через `autobrowser profile proxy show NAME` и `proxy test NAME` (выходной IP, страна, часовой пояс). `set` и `clear` требуют неиспользуемый профиль; в MCP сначала вызовите `browser_close`, следующий вызов инструмента запустит браузер с новым прокси. Строка лога `Using proxy from profile 'NAME'` показывает, что используется прокси профиля. Пароль прокси профиля хранится открытым текстом в `profile.json` (права 0600).

### 21. Недопустимое имя профиля

`Invalid profile name '...'` (`INVALID_ARGUMENT`): буквы, цифры, пробел, `.`, `_`, `-`, до 64 символов, без точки в начале и без пробелов по краям. Имена вроде `../x` или `a/b` отклоняются везде, см. [profiles.md](profiles.md#имена-профилей).
