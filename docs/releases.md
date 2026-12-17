# Releases / Релизы

## English

Versions follow [SemVer](https://semver.org/): `MAJOR.MINOR.PATCH`. The single source of the version is `version` in `python/pyproject.toml`; `autobrowser version` and the HTTP API read it from package metadata. A release is a git tag `vX.Y.Z` on `main`.

### Making a release

1. Bump `version` in `python/pyproject.toml` and commit: `git commit -am "Release 0.2.0"`.
2. Create an annotated tag: `git tag -a v0.2.0 -m "v0.2.0"`.
3. Push the commit and the tag: `git push origin main v0.2.0`.

The `.github/workflows/release.yml` workflow runs on the tag. It checks that the tag matches the version in `python/pyproject.toml`, builds the wheel, the sdist and single-file binaries (`python/scripts/build-binary.sh` with PyInstaller, named `autobrowser-linux-amd64`, `autobrowser-linux-arm64`, `autobrowser-macos-arm64` and `autobrowser-windows-amd64.exe`, each with a `.sha256`), builds static Go binaries (`go/`, `CGO_ENABLED=0`, named `autobrowser-go-<os>-<arch>[.exe]` for linux amd64/arm64, darwin arm64 and windows amd64, each with a `.sha256`; the tag without `v` is set as the version with `-ldflags -X`), and creates a GitHub Release with all these files. The release notes list the commit subjects since the previous tag.

The Python assets (the wheel, the sdist and `autobrowser-<os>-<arch>` binaries) are deprecated: the last full Python release is 0.9.0, removal is planned for 1.0.0. The Go binaries (`autobrowser-go-<os>-<arch>`) are the main assets.

If the tag does not match the version, the workflow fails and no release is created. Delete the tag (`git tag -d v0.2.0 && git push origin :refs/tags/v0.2.0`), fix the version and tag again.

### Installing a specific version

Add `@<tag>` to the git URL:

```bash
uvx --from "autobrowser-client[cloak] @ git+https://github.com/foxzi/autobrowser-client@v0.6.0#subdirectory=python" autobrowser mcp
```

Without a tag uv installs the latest commit of `main`.

## Русский

Версии по [SemVer](https://semver.org/lang/ru/): `MAJOR.MINOR.PATCH`. Единственный источник версии — поле `version` в `python/pyproject.toml`; `autobrowser version` и HTTP API берут её из метаданных пакета. Релиз — это git-тег `vX.Y.Z` на `main`.

### Как выпустить релиз

1. Поднять `version` в `python/pyproject.toml` и закоммитить: `git commit -am "Release 0.2.0"`.
2. Создать аннотированный тег: `git tag -a v0.2.0 -m "v0.2.0"`.
3. Отправить коммит и тег: `git push origin main v0.2.0`.

На тег запускается workflow `.github/workflows/release.yml`. Он проверяет, что тег совпадает с версией в `python/pyproject.toml`, собирает wheel, sdist и бинари одним файлом (`python/scripts/build-binary.sh` через PyInstaller, имена `autobrowser-linux-amd64`, `autobrowser-linux-arm64`, `autobrowser-macos-arm64` и `autobrowser-windows-amd64.exe`, к каждому `.sha256`), собирает статические Go-бинари (`go/`, `CGO_ENABLED=0`, имена `autobrowser-go-<os>-<arch>[.exe]` для linux amd64/arm64, darwin arm64 и windows amd64, к каждому `.sha256`; тег без `v` записывается как версия через `-ldflags -X`) и создаёт GitHub Release со всеми этими файлами. В заметках к релизу — заголовки коммитов с предыдущего тега.

Python-ассеты (wheel, sdist и бинари `autobrowser-<os>-<arch>`) устарели: последний полноценный Python-релиз - 0.9.0, удаление запланировано в 1.0.0. Основные ассеты - Go-бинари (`autobrowser-go-<os>-<arch>`).

Если тег не совпадает с версией, workflow падает и релиз не создаётся. Удалите тег (`git tag -d v0.2.0 && git push origin :refs/tags/v0.2.0`), исправьте версию и поставьте тег заново.

### Установка конкретной версии

Добавьте `@<тег>` к git-ссылке:

```bash
uvx --from "autobrowser-client[cloak] @ git+https://github.com/foxzi/autobrowser-client@v0.6.0#subdirectory=python" autobrowser mcp
```

Без тега uv ставит последний коммит `main`.
