# Releases / Релизы

## English

Versions follow [SemVer](https://semver.org/): `MAJOR.MINOR.PATCH`. The single source of the version is `Version` in `go/internal/cli/cli.go`; release builds set it from the tag with `-ldflags -X`, `autobrowser version` and the HTTP API report it. A release is a git tag `vX.Y.Z` on `main`.

### Unreleased

Profile management. The version number is not changed here; the release notes of a tag list the commit subjects.

- `autobrowser profile create|list|info|rename|copy|delete|clear|export|import`: manage profiles; `delete` asks on a terminal and needs `--yes` without one; `clear` removes cookies, cache, storage or history; `export` and `import` move a profile as a zip (zip slip, absolute paths, symlinks and oversized archives are rejected). See [profiles.md](profiles.md).
- Profile names are validated everywhere (letters, digits, space, `.`, `_`, `-`, up to 64 characters, not starting with `.`): `-p ../x` is rejected with `INVALID_ARGUMENT`. Before, only `POST /api/v1/profile/create` checked the name (no `/`, `\`, leading `.`); the error text now says why (`Invalid profile name 'a/b': ...`).
- `autobrowser profile cookies import|export|list`: Netscape `cookies.txt` (with `#HttpOnly_`), Cookie-Editor / EditThisCookie JSON and Playwright `storageState` (with `localStorage`); session cookies are imported as persistent for 30 days.
- Per-profile proxy in `profile.json` (`autobrowser profile proxy set|show|clear|test`). Priority: `--proxy` / `session.proxy`, profile proxy, config proxy; `--proxy none` turns every proxy off. GeoIP and the WebRTC policy follow the effective proxy. `socks5h` is accepted as an alias of `socks5`. Behaviour change: a profile that has a proxy now uses it; `autobrowser mcp --proxy` and `run --proxy` no longer rewrite the config, they are passed to the session.
- HTTP API: `GET /api/v1/profile/{name}`, `rename`, `copy`, `DELETE`, `clear`, `export`, `POST /api/v1/profile/import`, `GET /api/v1/profiles?details=true`, `proxy` (GET, PUT, DELETE, `test`) and `cookies` (POST, GET, `summary`) endpoints; new errors `PROFILE_EXISTS` and `PROFILE_LOCKED` (HTTP 409), `PROFILE_NOT_FOUND` (404). `POST /api/v1/profile/create` answers an existing name with 409 `PROFILE_EXISTS` (was a plain `detail`). See [api.md](api.md#profile-management).
- MCP: new tools `browser_profile_list`, `browser_profile_switch` and `browser_profile_proxy`; the server has 29 tools (was 26). See [mcp.md](mcp.md#profiles).

### Making a release

1. Bump `Version` in `go/internal/cli/cli.go` (and `ARG VERSION` in `go/Dockerfile`) and commit: `git commit -am "Bump version to 1.0.1"`.
2. Create an annotated tag: `git tag -a v1.0.1 -m "v1.0.1"`.
3. Push the commit and the tag: `git push origin main v1.0.1`.

The `.github/workflows/release.yml` workflow runs on the tag. It checks that the tag matches `Version` in `go/internal/cli/cli.go`, builds static Go binaries (`go/`, `CGO_ENABLED=0`) and creates a GitHub Release with them. The release notes list the commit subjects since the previous tag.

### Assets

| Asset | Platform |
|---|---|
| `autobrowser-linux-amd64` | Linux x64 |
| `autobrowser-linux-arm64` | Linux arm64 |
| `autobrowser-darwin-arm64` | macOS Apple Silicon |
| `autobrowser-windows-amd64.exe` | Windows x64 |

Each asset has a `.sha256` next to it. `autobrowser update` and the daily auto-update download the asset of the current platform and verify its checksum.

Legacy copies: the same binaries are also uploaded as `autobrowser-go-<os>-<arch>[.exe]` (the name Go 0.9.x updaters download) and `autobrowser-macos-arm64` (the name the Python 0.9.x updater downloads on macOS), each with a `.sha256`. They are still published so 0.9.x installs can update with `autobrowser update`; they will be dropped in a future release, announced in this file.

If the tag does not match the version, the workflow fails and no release is created. Delete the tag (`git tag -d v1.0.1 && git push origin :refs/tags/v1.0.1`), fix the version and tag again.

### Migrating from 0.9.x

1.0.0 removes the Python version; the Go binary is the only one. It accepts the same commands, config file and `AUTOBROWSER_*` variables.

- Go 0.9.x binary: `autobrowser update` (or auto-update) installs the latest release through the legacy `autobrowser-go-*` copy. Later updates use the new names.
- Python 0.9.x binary: `autobrowser update` (or auto-update) replaces it with the Go binary as a drop-in (Linux and Windows through `autobrowser-<os>-<arch>`, macOS through the legacy `autobrowser-macos-arm64` copy). After that:
  - the default engine changes from `patchright` to `clearcote` (Linux, Windows) or `chrome` (macOS, the system Google Chrome);
  - run `autobrowser install` once to download the browser of the engine;
  - `browser.engine: patchright` set explicitly fails with a clear error: choose `clearcote`, `chrome`, `fingerprint-chromium` or `cloakbrowser`.
- Installs from source with `uvx` or `pip` get no updates any more: download the binary of your platform from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), or use the Docker image (`go/compose.yaml`).

### Installing a specific version

Download the asset from the release page of the tag, e.g. `https://github.com/foxzi/autobrowser-client/releases/download/v1.0.0/autobrowser-linux-amd64`, and check it against its `.sha256`. Set `AUTOBROWSER_NO_AUTO_UPDATE=1` to stay on that version.

## Русский

Версии по [SemVer](https://semver.org/lang/ru/): `MAJOR.MINOR.PATCH`. Единственный источник версии — `Version` в `go/internal/cli/cli.go`; релизная сборка берёт её из тега через `-ldflags -X`, её показывают `autobrowser version` и HTTP API. Релиз — это git-тег `vX.Y.Z` на `main`.

### Не выпущено

Управление профилями. Номер версии здесь не меняется; в заметках релиза тега перечислены заголовки коммитов.

- `autobrowser profile create|list|info|rename|copy|delete|clear|export|import`: управление профилями; `delete` спрашивает подтверждение на терминале, а без него требует `--yes`; `clear` удаляет cookies, кэш, storage или историю; `export` и `import` переносят профиль zip-архивом (zip slip, абсолютные пути, симлинки и слишком большие архивы отклоняются). См. [profiles.md](profiles.md).
- Имена профилей проверяются везде (буквы, цифры, пробел, `.`, `_`, `-`, до 64 символов, без точки в начале): `-p ../x` отклоняется с `INVALID_ARGUMENT`. Раньше имя проверял только `POST /api/v1/profile/create` (без `/`, `\`, точки в начале); текст ошибки теперь объясняет причину (`Invalid profile name 'a/b': ...`).
- `autobrowser profile cookies import|export|list`: Netscape `cookies.txt` (с `#HttpOnly_`), JSON Cookie-Editor / EditThisCookie и Playwright `storageState` (с `localStorage`); сессионные cookies импортируются постоянными на 30 дней.
- Прокси профиля в `profile.json` (`autobrowser profile proxy set|show|clear|test`). Приоритет: `--proxy` / `session.proxy`, прокси профиля, прокси конфига; `--proxy none` отключает все прокси. GeoIP и политика WebRTC следуют действующему прокси. `socks5h` принимается как синоним `socks5`. Изменение поведения: профиль с прокси теперь использует его; `autobrowser mcp --proxy` и `run --proxy` больше не переписывают конфиг, а передаются в сессию.
- HTTP API: `GET /api/v1/profile/{name}`, `rename`, `copy`, `DELETE`, `clear`, `export`, `POST /api/v1/profile/import`, `GET /api/v1/profiles?details=true`, эндпоинты `proxy` (GET, PUT, DELETE, `test`) и `cookies` (POST, GET, `summary`); новые ошибки `PROFILE_EXISTS` и `PROFILE_LOCKED` (HTTP 409), `PROFILE_NOT_FOUND` (404). `POST /api/v1/profile/create` на существующее имя отвечает 409 `PROFILE_EXISTS` (раньше простой `detail`). См. [api.md](api.md#управление-профилями).
- MCP: новые инструменты `browser_profile_list`, `browser_profile_switch` и `browser_profile_proxy`; в сервере 29 инструментов (было 26). См. [mcp.md](mcp.md#профили).

### Как выпустить релиз

1. Поднять `Version` в `go/internal/cli/cli.go` (и `ARG VERSION` в `go/Dockerfile`) и закоммитить: `git commit -am "Bump version to 1.0.1"`.
2. Создать аннотированный тег: `git tag -a v1.0.1 -m "v1.0.1"`.
3. Отправить коммит и тег: `git push origin main v1.0.1`.

На тег запускается workflow `.github/workflows/release.yml`. Он проверяет, что тег совпадает с `Version` в `go/internal/cli/cli.go`, собирает статические Go-бинари (`go/`, `CGO_ENABLED=0`) и создаёт с ними GitHub Release. В заметках к релизу — заголовки коммитов с предыдущего тега.

### Ассеты

| Ассет | Платформа |
|---|---|
| `autobrowser-linux-amd64` | Linux x64 |
| `autobrowser-linux-arm64` | Linux arm64 |
| `autobrowser-darwin-arm64` | macOS Apple Silicon |
| `autobrowser-windows-amd64.exe` | Windows x64 |

Рядом с каждым лежит `.sha256`. `autobrowser update` и ежедневное автообновление скачивают ассет текущей платформы и проверяют контрольную сумму.

Копии для совместимости: те же бинари выкладываются ещё как `autobrowser-go-<os>-<arch>[.exe]` (это имя скачивают Go-бинари 0.9.x) и `autobrowser-macos-arm64` (это имя скачивает Python-бинарь 0.9.x на macOS), каждая со своим `.sha256`. Они по-прежнему выкладываются, чтобы установки 0.9.x могли обновиться через `autobrowser update`; их уберут в одном из следующих релизов, об этом будет сказано в этом файле.

Если тег не совпадает с версией, workflow падает и релиз не создаётся. Удалите тег (`git tag -d v1.0.1 && git push origin :refs/tags/v1.0.1`), исправьте версию и поставьте тег заново.

### Переход с 0.9.x

В 1.0.0 Python-версия удалена, остался только Go-бинарь. Он принимает те же команды, файл конфига и переменные `AUTOBROWSER_*`.

- Go-бинарь 0.9.x: `autobrowser update` (или автообновление) ставит последний релиз через копию `autobrowser-go-*`. Следующие обновления идут по новым именам.
- Python-бинарь 0.9.x: `autobrowser update` (или автообновление) заменяет его Go-бинарём без других действий (Linux и Windows через `autobrowser-<os>-<arch>`, macOS через копию `autobrowser-macos-arm64`). После этого:
  - движок по умолчанию меняется с `patchright` на `clearcote` (Linux, Windows) или `chrome` (macOS, системный Google Chrome);
  - один раз выполните `autobrowser install`, чтобы скачать браузер движка;
  - явно заданный `browser.engine: patchright` даёт понятную ошибку: выберите `clearcote`, `chrome`, `fingerprint-chromium` или `cloakbrowser`.
- Установки из исходников через `uvx` или `pip` больше не обновляются: скачайте бинарь своей платформы из [Releases](https://github.com/foxzi/autobrowser-client/releases/latest) или используйте Docker-образ (`go/compose.yaml`).

### Установка конкретной версии

Скачайте ассет со страницы релиза тега, например `https://github.com/foxzi/autobrowser-client/releases/download/v1.0.0/autobrowser-linux-amd64`, и сверьте его с `.sha256`. Чтобы остаться на этой версии, задайте `AUTOBROWSER_NO_AUTO_UPDATE=1`.
