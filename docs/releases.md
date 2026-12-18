# Releases / Релизы

## English

Versions follow [SemVer](https://semver.org/): `MAJOR.MINOR.PATCH`. The single source of the version is `Version` in `go/internal/cli/cli.go`; release builds set it from the tag with `-ldflags -X`, `autobrowser version` and the HTTP API report it. A release is a git tag `vX.Y.Z` on `main`.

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
