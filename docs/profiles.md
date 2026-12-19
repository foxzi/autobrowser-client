# Profiles / Профили

## English

A profile is a directory `<profiles.dir>/<name>/` (default `.profiles/<name>`; `profiles.dir`, `AUTOBROWSER_PROFILE_DIR`). It holds the Chromium user-data dir (cookies, storage, history, caches) plus the files of autobrowser: `fingerprint.json`, `extensions/` (see [extensions.md](extensions.md)), `tabs.json` and `profile.json` (the profile proxy). A session started with a profile keeps logins and storage between runs.

This page covers the `autobrowser profile` command, cookie import and export, the proxy of a profile, and the matching HTTP API and MCP tools.

### Profile names

Letters, digits, space, `.`, `_` and `-`, up to 64 characters; the name must not start with `.` and must not start or end with a space. The name becomes a directory right under `profiles.dir`, so `../x`, `a/b` or an empty name are rejected with `INVALID_ARGUMENT`. The check is the same everywhere a profile is accepted: `-p/--profile` of `run`, `run-script` and `mcp`, `session.profile` of a scenario (a validation error), the `profile` of `POST /api/v1/browser/start`, every `autobrowser profile` subcommand, `autobrowser extension` and the profile endpoints of the API.

### The `profile` command

```bash
autobrowser profile create NAME
autobrowser profile list
autobrowser profile info NAME
autobrowser profile rename OLD NEW
autobrowser profile copy SRC DST
autobrowser profile delete NAME [--yes]
autobrowser profile clear NAME [--cookies] [--cache] [--storage] [--history] [--all]
autobrowser profile export NAME [FILE] [--with-secrets]
autobrowser profile import FILE [NAME] [--force]
autobrowser profile cookies import|export|list NAME ...
autobrowser profile proxy set|show|clear|test NAME ...
```

`-c/--config` goes before the subcommand (`autobrowser profile -c config.yaml list`), the other options anywhere after it. Every result is JSON on stdout; `autobrowser help profile` shows the same list.

`list` and `info` (and `GET /api/v1/profiles?details=true`) give one entry per profile:

```json
{
  "name": "work",
  "path": "/data/profiles/work",
  "sizeBytes": 1048576,
  "lockedBy": null,
  "extensions": 0,
  "proxy": "socks5://user:***@host:1080",
  "modified": "2026-12-19T13:01:41Z"
}
```

`lockedBy` is the PID of the live process that uses the profile (`null` if none), `proxy` is the profile proxy with the password hidden (`null` if none). `info` adds `fingerprint` (`seed`, `webglVendor`, `webglRenderer`, or `null` before the first start) and `extensions` as a list of `{name, title, version}`.

#### Locked profiles

`rename`, `copy`, `delete`, `clear`, `export`, `import --force`, `proxy set|clear` and `cookies` take the lock of the profile (`profile.lock`) while they work. If a session uses the profile they fail with `PROFILE_LOCKED` (HTTP 409): stop the session (or the MCP browser) first. An existing target name gives `PROFILE_EXISTS` (HTTP 409), a missing profile `PROFILE_NOT_FOUND` (HTTP 404). `list`, `info`, `proxy show` and `proxy test` work while the profile is in use.

#### copy

Copies the profile to a new name without caches, runtime files and `fingerprint.json`: the copy gets a new fingerprint at its first start, so two profiles never share one. `profile.json` is copied, so the copy keeps the proxy (with its password).

#### clear

Deletes groups of Chromium files; `fingerprint.json`, `extensions/`, `tabs.json` and `profile.json` stay. At least one group is required (`--all` is all four), otherwise the command fails. The result lists the groups in `cleared` and the removed paths in `removed`. Paths are relative to the profile directory (checked on clearcote 151; older builds keep cookies in `Default/Network/Cookies`, which is covered too):

| Option | Removed |
|---|---|
| `--cookies` | `Default/Cookies`, `Default/Network/Cookies` and their `-journal` files |
| `--cache` | `Default/Cache`, `Code Cache`, `GPUCache`, `DawnCache`, `DawnGraphiteCache`, `DawnWebGPUCache`, `Service Worker/CacheStorage`, `Service Worker/ScriptCache`, `Shared Dictionary/cache`; in the profile root `GPUCache`, `GPUPersistentCache`, `ShaderCache`, `GrShaderCache`, `GraphiteDawnCache`, `Crashpad`, `BrowserMetrics`, `component_crx_cache`, `extensions_crx_cache` |
| `--storage` | `Default/Local Storage`, `Session Storage`, `IndexedDB`, `Service Worker`, `File System`, `WebStorage`, `SharedStorage`, `databases`, `blob_storage` |
| `--history` | `Default/History`, `Visited Links`, `Top Sites`, `Favicons`, `Shortcuts`, `Network Action Predictor` (with `-journal` files) and `Sessions` |

#### delete

On a terminal `delete` asks `Delete profile 'NAME' (path)? [y/N]`; anything but `y` or `yes` aborts with exit code 1. Without a terminal (a script, a pipe) it refuses and needs `--yes` / `-y`.

#### export and import

`export NAME [FILE]` writes a zip (default `NAME.zip`) with the top directory `NAME/`. It leaves out caches (the same list as `clear --cache`) and runtime files: `profile.lock`, `DevToolsActivePort`, `SingletonLock`, `SingletonSocket`, `SingletonCookie` and anything that is not a regular file or a directory. `fingerprint.json` and `extensions/` are included. The file is written next to its final name and renamed, so a failed export leaves no partial archive. Result: `{"success", "profile", "file", "files", "sizeBytes"}`.

The proxy user and password are removed from the `profile.json` of the archive (`socks5://host:1080`); `--with-secrets` keeps them. Treat such an archive like a password.

`import FILE [NAME]` unpacks a zip made by `export` (or any zip of a Chromium user-data dir). `NAME` defaults to the single top directory of the archive, then to the file name without `.zip`. An existing profile is replaced only with `--force`, and only if no session uses it; otherwise `PROFILE_EXISTS`. The archive is unpacked to a temporary directory first and moved into place after all checks. Rejected with `INVALID_ARGUMENT`:

- an absolute path, `..`, a backslash in an entry name;
- a symlink or any other entry that is not a regular file or a directory;
- more than 100 000 entries or more than 2 GiB uncompressed (counted while reading, not from the headers);
- an archive without `Default`, `Local State`, `fingerprint.json` or `extensions`.

Runtime files of the archive (`profile.lock`, `Singleton*`, `DevToolsActivePort`) are skipped.

### Cookies

```bash
autobrowser profile cookies import work cookies.txt --domain example.com --replace
autobrowser profile cookies export work --format netscape > cookies.txt
autobrowser profile cookies export work backup.json
autobrowser profile cookies list work
```

The commands start the profile in a headless browser, read or write the cookies through it and close it (closing makes Chromium write them to disk), so the profile must not be in use (`PROFILE_LOCKED`). The profile must exist.

**Import.** The format is detected by the file itself, not the extension:

| Format | How it is recognised |
|---|---|
| Netscape `cookies.txt` | anything else; 7 tab-separated fields, `#HttpOnly_` lines are HttpOnly cookies, other `#` lines and blank lines are ignored |
| Cookie-Editor / EditThisCookie JSON | starts with `[` |
| Playwright `storageState` | starts with `{`; `cookies` and `origins[].localStorage` |

A file without a single cookie (or a localStorage origin) fails with `INVALID_ARGUMENT` and `Unknown cookie file format`. Lines or cookies that cannot be imported (a bad Netscape line, no name or domain, already expired, rejected by Chromium) do not fail the import: they are listed in `skipped` with `name`, `domain`, `line` and `reason`. Result:

```json
{"success": true, "profile": "work", "format": "netscape", "imported": 12,
 "sessionConverted": 3, "skipped": []}
```

- `--domain example.com` imports only that domain and its subdomains.
- `--replace` first deletes the existing cookies of the profile; with `--domain` only those of that domain. Without it the imported cookies are added to the existing ones (same name, domain and path are overwritten).
- A `storageState` with `origins` also sets `localStorage`. This is a real navigation: each origin is opened in a tab (the site is loaded, through the profile proxy if there is one) and the items are written on the page. An origin that does not load is listed in `localStorage.failed` and does not fail the import. The result has `localStorage: {origins, items, failed}`. With `--domain` only the origins of that domain are opened.
- Session cookies (no expiry) are converted to persistent cookies that expire in 30 days (`sessionConverted` counts them): Chromium deletes session cookies of a persistent profile when it starts again, so an imported session cookie would be gone at the next run. Chromium also caps the expiry of a cookie to about 400 days, so a cookie with a later date gets the cap.

**Export.** `--format json` (default) writes Cookie-Editor JSON, `--format netscape` writes `cookies.txt` with `#HttpOnly_` prefixes. Without `FILE` the data goes to stdout (nothing else is printed, so `> cookies.txt` works). With `FILE` it is written with mode `0600` and the result is `{"success", "profile", "file", "format", "cookies"}`. `--domain` filters, the cookies are sorted by domain. The file holds cookie values: it logs you in, keep it secret.

**List.** `cookies list` gives the count per domain without values: `{"success", "profile", "total", "domains": [{"domain", "count"}]}`.

Cookies are encrypted by Chromium. autobrowser starts the browser with `--password-store=basic`, so the key does not come from a system keyring. A profile moved between Linux containers or hosts was checked and works. Moving a profile between operating systems (Linux and macOS or Windows) was not tested and may fail: Chromium may be unable to decrypt the cookies, and the sessions are lost. In that case import the cookies from a file (`profile cookies import`), which does not depend on the encryption.

Cookies of a running session (not of a stopped profile) are available through the existing tools: the `get-cookies` scenario step ([scripts.md](scripts.md)), `browser_cookies` of MCP (get, set, clear; [mcp.md](mcp.md)) and `GET /api/v1/session/{id}/cookies` of the API.

### Profile proxy

A profile can have its own proxy. It is stored in `<profiles.dir>/<name>/profile.json` with mode `0600`:

```json
{
  "proxy": "socks5://user:pass@host:1080"
}
```

The password is stored in plain text; protect the profile directory the way you protect the config with a proxy password. Output (`list`, `info`, `proxy show`, API, MCP) always shows `user:***@`.

```bash
autobrowser profile proxy set work socks5://user:pass@host:1080
autobrowser profile proxy show work     # {"success", "profile", "proxy", "source": "profile"}; "proxy" is null without one
autobrowser profile proxy test work     # {"success", "profile", "proxy", "ip", "country", "timezone", "latencyMs"}
autobrowser profile proxy clear work    # {"success", "profile", "cleared": true|false}
```

`set` accepts `socks5`, `socks5h` or `http` URLs with a host (a URL without a scheme is `socks5`); anything else is `INVALID_ARGUMENT`. `socks5h` is an alias of `socks5`: the relay always resolves names on the proxy side. `set` and `clear` need an unused profile. `test` starts the relay of the browser, finds the exit IP through the proxy and looks up its country and timezone (GeoIP, the database is downloaded on first use); it works while the profile is in use.

The proxy of a session is chosen in this order:

1. `--proxy` of `run`, `run-script` and `mcp`, or `session.proxy` of a scenario (the CLI flag wins over the scenario);
2. the proxy of the profile;
3. the global proxy of the config (`proxy.*`, `AUTOBROWSER_PROXY_*`).

`--proxy none` (`session.proxy: none`, any case) turns every proxy off for that run, including the profile and the config ones. The first two levels override the host, scheme and credentials of the config; `proxy.socks2httpBin` and `proxy.localPort` still come from the config. A run logs `Using proxy from profile 'work': ...` (password masked).

GeoIP (`browser.geoip`) and the WebRTC policy follow the effective proxy: with a profile proxy the timezone and language come from its exit IP and `webrtc.ip_handling_policy` is `disable_non_proxied_udp` (unless `browser.webrtcPolicy` is set), even if `proxy.enabled` is false in the config. With `none` they behave as without a proxy.

`export` removes the proxy user and password from the archive unless `--with-secrets`. `copy` keeps the proxy as it is.

### HTTP API

All of the above is available over HTTP; the endpoints, bodies and answers are in [api.md](api.md#profile-management). Rename, copy, delete, clear, export, import and the proxy changes answer 409 `PROFILE_LOCKED` while a session uses the profile; `POST /api/v1/browser/start` with a profile uses its proxy.

### MCP

`browser_profile_list`, `browser_profile_switch` (`profile`, `create`) and `browser_profile_proxy` (`action` get, set, clear or test) are described in [mcp.md](mcp.md#profiles). `autobrowser mcp --proxy` beats the proxy of the profile, `--proxy none` turns every proxy off. If the browser is open on the profile, `set` and `clear` for it fail with `PROFILE_LOCKED` until `browser_close` (or a switch to another profile). Creating, copying, deleting, clearing, importing and exporting profiles and the cookie commands are CLI/API only.

## Русский

Профиль - это каталог `<profiles.dir>/<name>/` (по умолчанию `.profiles/<name>`; `profiles.dir`, `AUTOBROWSER_PROFILE_DIR`). В нём пользовательский каталог Chromium (cookies, storage, история, кэши) и файлы autobrowser: `fingerprint.json`, `extensions/` (см. [extensions.md](extensions.md)), `tabs.json` и `profile.json` (прокси профиля). Сессия с профилем сохраняет логины и storage между запусками.

Здесь описаны команда `autobrowser profile`, импорт и экспорт cookies, прокси профиля, а также соответствующие HTTP API и MCP-инструменты.

### Имена профилей

Буквы, цифры, пробел, `.`, `_` и `-`, до 64 символов; имя не должно начинаться с `.` и начинаться или заканчиваться пробелом. Имя становится каталогом прямо в `profiles.dir`, поэтому `../x`, `a/b` и пустое имя отклоняются с `INVALID_ARGUMENT`. Проверка одна и та же везде, где принимается профиль: `-p/--profile` у `run`, `run-script` и `mcp`, `session.profile` сценария (ошибка валидации), `profile` в `POST /api/v1/browser/start`, все подкоманды `autobrowser profile`, `autobrowser extension` и эндпоинты профилей API.

### Команда `profile`

```bash
autobrowser profile create NAME
autobrowser profile list
autobrowser profile info NAME
autobrowser profile rename OLD NEW
autobrowser profile copy SRC DST
autobrowser profile delete NAME [--yes]
autobrowser profile clear NAME [--cookies] [--cache] [--storage] [--history] [--all]
autobrowser profile export NAME [FILE] [--with-secrets]
autobrowser profile import FILE [NAME] [--force]
autobrowser profile cookies import|export|list NAME ...
autobrowser profile proxy set|show|clear|test NAME ...
```

`-c/--config` ставится перед подкомандой (`autobrowser profile -c config.yaml list`), остальные опции - в любом месте после неё. Результат - всегда JSON в stdout; тот же список показывает `autobrowser help profile`.

`list` и `info` (и `GET /api/v1/profiles?details=true`) дают запись на каждый профиль:

```json
{
  "name": "work",
  "path": "/data/profiles/work",
  "sizeBytes": 1048576,
  "lockedBy": null,
  "extensions": 0,
  "proxy": "socks5://user:***@host:1080",
  "modified": "2026-12-19T13:01:41Z"
}
```

`lockedBy` - PID живого процесса, который использует профиль (`null`, если такого нет), `proxy` - прокси профиля со скрытым паролем (`null`, если его нет). `info` добавляет `fingerprint` (`seed`, `webglVendor`, `webglRenderer` или `null` до первого запуска) и `extensions` - список `{name, title, version}`.

#### Занятые профили

`rename`, `copy`, `delete`, `clear`, `export`, `import --force`, `proxy set|clear` и `cookies` на время работы берут блокировку профиля (`profile.lock`). Если профиль использует сессия, они завершаются ошибкой `PROFILE_LOCKED` (HTTP 409): сначала остановите сессию (или MCP-браузер). Уже существующее новое имя даёт `PROFILE_EXISTS` (HTTP 409), отсутствующий профиль - `PROFILE_NOT_FOUND` (HTTP 404). `list`, `info`, `proxy show` и `proxy test` работают и при занятом профиле.

#### copy

Копирует профиль под новым именем без кэшей, служебных файлов и `fingerprint.json`: копия получает новый отпечаток при первом запуске, так что два профиля никогда не делят один. `profile.json` копируется, поэтому копия сохраняет прокси (вместе с паролем).

#### clear

Удаляет группы файлов Chromium; `fingerprint.json`, `extensions/`, `tabs.json` и `profile.json` остаются. Нужна хотя бы одна группа (`--all` - все четыре), иначе команда завершается ошибкой. В результате группы в `cleared`, удалённые пути в `removed`. Пути относительные к каталогу профиля (проверено на clearcote 151; старые сборки хранят cookies в `Default/Network/Cookies`, это тоже учтено):

| Опция | Удаляется |
|---|---|
| `--cookies` | `Default/Cookies`, `Default/Network/Cookies` и их `-journal` |
| `--cache` | `Default/Cache`, `Code Cache`, `GPUCache`, `DawnCache`, `DawnGraphiteCache`, `DawnWebGPUCache`, `Service Worker/CacheStorage`, `Service Worker/ScriptCache`, `Shared Dictionary/cache`; в корне профиля `GPUCache`, `GPUPersistentCache`, `ShaderCache`, `GrShaderCache`, `GraphiteDawnCache`, `Crashpad`, `BrowserMetrics`, `component_crx_cache`, `extensions_crx_cache` |
| `--storage` | `Default/Local Storage`, `Session Storage`, `IndexedDB`, `Service Worker`, `File System`, `WebStorage`, `SharedStorage`, `databases`, `blob_storage` |
| `--history` | `Default/History`, `Visited Links`, `Top Sites`, `Favicons`, `Shortcuts`, `Network Action Predictor` (с файлами `-journal`) и `Sessions` |

#### delete

На терминале `delete` спрашивает `Delete profile 'NAME' (path)? [y/N]`; любой ответ, кроме `y` или `yes`, прерывает команду с кодом 1. Без терминала (скрипт, pipe) команда отказывается и требует `--yes` / `-y`.

#### export и import

`export NAME [FILE]` пишет zip (по умолчанию `NAME.zip`) с верхним каталогом `NAME/`. В архив не попадают кэши (тот же список, что у `clear --cache`) и служебные файлы: `profile.lock`, `DevToolsActivePort`, `SingletonLock`, `SingletonSocket`, `SingletonCookie` и всё, что не является обычным файлом или каталогом. `fingerprint.json` и `extensions/` включаются. Файл пишется рядом с итоговым именем и переименовывается, так что неудачный экспорт не оставляет частичный архив. Результат: `{"success", "profile", "file", "files", "sizeBytes"}`.

Из `profile.json` в архиве удаляются имя пользователя и пароль прокси (`socks5://host:1080`); `--with-secrets` их сохраняет. Такой архив нужно хранить как пароль.

`import FILE [NAME]` распаковывает zip, сделанный `export` (или любой zip каталога данных Chromium). `NAME` по умолчанию - единственный верхний каталог архива, затем имя файла без `.zip`. Существующий профиль заменяется только с `--force` и только если его не использует сессия; иначе `PROFILE_EXISTS`. Архив сначала распаковывается во временный каталог и после всех проверок переносится на место. С `INVALID_ARGUMENT` отклоняются:

- абсолютный путь, `..`, обратный слэш в имени записи;
- симлинк или любая другая запись, которая не является обычным файлом или каталогом;
- больше 100 000 записей или больше 2 ГиБ после распаковки (считается при чтении, а не по заголовкам);
- архив без `Default`, `Local State`, `fingerprint.json` и `extensions`.

Служебные файлы архива (`profile.lock`, `Singleton*`, `DevToolsActivePort`) пропускаются.

### Cookies

```bash
autobrowser profile cookies import work cookies.txt --domain example.com --replace
autobrowser profile cookies export work --format netscape > cookies.txt
autobrowser profile cookies export work backup.json
autobrowser profile cookies list work
```

Команды запускают профиль в headless-браузере, читают или записывают cookies через него и закрывают его (при закрытии Chromium сбрасывает cookies на диск), поэтому профиль не должен использоваться (`PROFILE_LOCKED`). Профиль должен существовать.

**Импорт.** Формат определяется по содержимому файла, а не по расширению:

| Формат | Как определяется |
|---|---|
| Netscape `cookies.txt` | всё остальное; 7 полей через табуляцию, строки `#HttpOnly_` - HttpOnly cookies, остальные строки с `#` и пустые игнорируются |
| JSON Cookie-Editor / EditThisCookie | начинается с `[` |
| Playwright `storageState` | начинается с `{`; `cookies` и `origins[].localStorage` |

Файл без единой cookie (или origin с localStorage) даёт `INVALID_ARGUMENT` и `Unknown cookie file format`. Строки и cookies, которые нельзя импортировать (неверная строка Netscape, нет имени или домена, уже истекла, отклонена Chromium), не ломают импорт: они перечислены в `skipped` с `name`, `domain`, `line` и `reason`. Результат:

```json
{"success": true, "profile": "work", "format": "netscape", "imported": 12,
 "sessionConverted": 3, "skipped": []}
```

- `--domain example.com` импортирует только этот домен и его поддомены.
- `--replace` сначала удаляет существующие cookies профиля; с `--domain` - только этого домена. Без него импортируемые cookies добавляются к существующим (одинаковые name, domain и path перезаписываются).
- `storageState` с `origins` ещё и задаёт `localStorage`. Это настоящая навигация: каждый origin открывается во вкладке (сайт загружается, через прокси профиля, если он есть), а значения записываются на странице. Origin, который не загрузился, попадает в `localStorage.failed` и не ломает импорт. В результате есть `localStorage: {origins, items, failed}`. С `--domain` открываются только origin этого домена.
- Сессионные cookies (без срока) превращаются в постоянные со сроком 30 дней (`sessionConverted` считает их): Chromium удаляет сессионные cookies постоянного профиля при следующем запуске, и импортированная сессионная cookie исчезла бы к следующему запуску. Кроме того, Chromium ограничивает срок cookie примерно 400 днями, поэтому cookie с более поздней датой получает это ограничение.

**Экспорт.** `--format json` (по умолчанию) пишет JSON Cookie-Editor, `--format netscape` - `cookies.txt` с префиксами `#HttpOnly_`. Без `FILE` данные идут в stdout (больше ничего не печатается, поэтому работает `> cookies.txt`). С `FILE` файл пишется с правами `0600`, а результат - `{"success", "profile", "file", "format", "cookies"}`. `--domain` фильтрует, cookies отсортированы по домену. В файле значения cookies: он даёт вход в аккаунты, храните его в секрете.

**List.** `cookies list` показывает число cookies по доменам без значений: `{"success", "profile", "total", "domains": [{"domain", "count"}]}`.

Chromium шифрует cookies. autobrowser запускает браузер с `--password-store=basic`, поэтому ключ не берётся из системной связки ключей. Перенос профиля между Linux-контейнерами и хостами проверен и работает. Перенос между операционными системами (Linux и macOS или Windows) не тестировался и может не сработать: Chromium может не расшифровать cookies, и сессии будут потеряны. В этом случае импортируйте cookies из файла (`profile cookies import`), он от шифрования не зависит.

Cookies работающей сессии (а не остановленного профиля) доступны через уже существующие средства: шаг сценария `get-cookies` ([scripts.md](scripts.md)), `browser_cookies` в MCP (get, set, clear; [mcp.md](mcp.md)) и `GET /api/v1/session/{id}/cookies` в API.

### Прокси профиля

У профиля может быть свой прокси. Он хранится в `<profiles.dir>/<name>/profile.json` с правами `0600`:

```json
{
  "proxy": "socks5://user:pass@host:1080"
}
```

Пароль хранится открытым текстом; защищайте каталог профиля так же, как конфиг с паролем прокси. В выводе (`list`, `info`, `proxy show`, API, MCP) всегда `user:***@`.

```bash
autobrowser profile proxy set work socks5://user:pass@host:1080
autobrowser profile proxy show work     # {"success", "profile", "proxy", "source": "profile"}; без прокси "proxy" равен null
autobrowser profile proxy test work     # {"success", "profile", "proxy", "ip", "country", "timezone", "latencyMs"}
autobrowser profile proxy clear work    # {"success", "profile", "cleared": true|false}
```

`set` принимает URL `socks5`, `socks5h` или `http` с хостом (URL без схемы - `socks5`); всё остальное - `INVALID_ARGUMENT`. `socks5h` - синоним `socks5`: relay всегда резолвит имена на стороне прокси. `set` и `clear` требуют неиспользуемый профиль. `test` запускает relay браузера, определяет выходной IP через прокси и находит его страну и часовой пояс (GeoIP, база скачивается при первом использовании); работает и при занятом профиле.

Прокси сессии выбирается в таком порядке:

1. `--proxy` у `run`, `run-script` и `mcp` или `session.proxy` сценария (флаг CLI важнее сценария);
2. прокси профиля;
3. глобальный прокси конфига (`proxy.*`, `AUTOBROWSER_PROXY_*`).

`--proxy none` (`session.proxy: none`, в любом регистре) отключает все прокси для этого запуска, в том числе прокси профиля и конфига. Первые два уровня заменяют host, схему и учётные данные конфига; `proxy.socks2httpBin` и `proxy.localPort` по-прежнему берутся из конфига. При запуске в логе `Using proxy from profile 'work': ...` (пароль скрыт).

GeoIP (`browser.geoip`) и политика WebRTC следуют действующему прокси: с прокси профиля часовой пояс и язык берутся по его выходному IP, а `webrtc.ip_handling_policy` равна `disable_non_proxied_udp` (если не задан `browser.webrtcPolicy`), даже когда в конфиге `proxy.enabled` равен false. С `none` они ведут себя как без прокси.

`export` удаляет имя пользователя и пароль прокси из архива, если нет `--with-secrets`. `copy` переносит прокси как есть.

### HTTP API

Всё перечисленное доступно по HTTP; эндпоинты, тела и ответы описаны в [api.md](api.md#управление-профилями). rename, copy, delete, clear, export, import и изменения прокси отвечают 409 `PROFILE_LOCKED`, пока профиль использует сессия; `POST /api/v1/browser/start` с профилем использует его прокси.

### MCP

`browser_profile_list`, `browser_profile_switch` (`profile`, `create`) и `browser_profile_proxy` (`action` get, set, clear или test) описаны в [mcp.md](mcp.md#профили). `autobrowser mcp --proxy` важнее прокси профиля, `--proxy none` отключает все прокси. Если браузер открыт на профиле, `set` и `clear` для него дают `PROFILE_LOCKED`, пока не будет `browser_close` (или переключения на другой профиль). Создание, копирование, удаление, очистка, импорт и экспорт профилей и команды cookies доступны только в CLI и API.
