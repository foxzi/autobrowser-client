# Browser extensions / Расширения браузера

## English

Each persistent profile can have its own Chrome extensions. They load on every session started with that profile (`-p/--profile` of `run-script`, `run`, `mcp`, the `profile` of an API session or of a scenario `session` block). Sessions without a profile load no extensions.

### Storage

Extensions are unpacked into `<profiles.dir>/<profile>/extensions/<name>/`, each with its `manifest.json`. At start the session passes them to Chromium as `--load-extension=<dirs>` and `--disable-extensions-except=<dirs>`; values of these switches already set in `browser.launchArgs` are merged, not duplicated. The log shows `Loading extensions: <names>`. A subfolder without a valid `manifest.json` is skipped with a warning. You may also copy an unpacked extension into this folder by hand.

The extension state (its settings and storage) is kept in the profile like cookies. An unpacked extension gets an ID derived from its folder path, not its Web Store ID.

### CLI

```bash
autobrowser extension add <profile> <source>   # install or replace
autobrowser extension list <profile>           # name, version, title
autobrowser extension remove <profile> <name>
```

`<source>` is one of:

- an unpacked extension directory (copied);
- a `.crx` file (CRX2/CRX3 header stripped, archive unpacked);
- a Chrome Web Store ID, e.g. `ddkjiahejlhfcafbddmgiahcphecmpfh` (uBlock Origin Lite), or its Web Store URL (`https://chromewebstore.google.com/detail/<slug>/<id>`); the CRX is downloaded from `clients2.google.com`.

The folder name is the Web Store ID for store sources and the sanitized manifest name otherwise (`My Ext!` becomes `my-ext`). Adding the same name again replaces the extension. Archive entries that point outside the folder are rejected; the `_metadata/` folder of a store CRX is dropped (Chrome refuses unpacked extensions with it).

`add` creates the profile if needed. `add` and `remove` fail with `Profile '<name>' is locked by PID <pid>` while a session uses the profile: the list is read only at start, so stop the session first. `-c/--config` selects the config file (it goes before the subcommand); `profiles.dir` / `AUTOBROWSER_PROFILE_DIR` is honoured.

Docker: the profiles live in the `profiles` volume, so add store extensions through the `cli` service:

```bash
docker compose -f go/compose.yaml run --rm cli extension add work ddkjiahejlhfcafbddmgiahcphecmpfh
```

### Engine support

Checked live on 2026-12-17 in Docker (Linux amd64): a local manifest v3 extension with a content script, headless and headed (Xvfb), plus uBlock Origin Lite 2026.1214.1444 from the Web Store (listed as `ENABLED` in `chrome://extensions`).

| Engine | Version tested | Headless | Headed | Web Store extension |
|---|---|---|---|---|
| `clearcote` | 151.0.7922.108 | yes | yes | yes |
| `fingerprint-chromium` | 150.0.7871.186 | yes | yes | yes |
| `cloakbrowser` | 146.0.7680.177.5 | yes | yes | yes |
| `chrome` | Google Chrome 159.0.8154.112 | no | no | no |

Google Chrome 137+ ignores `--load-extension`, and `--disable-features=DisableLoadExtensionCommandLineSwitch` no longer helps on 159. With engine `chrome` the session therefore does not pass the extensions and logs a warning once; use `clearcote`, `fingerprint-chromium` or `cloakbrowser`. Linux arm64 clearcote 151.0.7922.108 was live-tested to start and load pages (the extensions themselves were tested only on Linux amd64). Not checked: Windows and macOS builds.

## Русский

У каждого постоянного профиля могут быть свои расширения Chrome. Они загружаются в каждой сессии, запущенной с этим профилем (`-p/--profile` у `run-script`, `run`, `mcp`, `profile` сессии API или блока `session` сценария). Сессии без профиля расширения не загружают.

### Где хранятся

Расширения распакованы в `<profiles.dir>/<профиль>/extensions/<имя>/`, в каждой папке свой `manifest.json`. При старте сессия передаёт их Chromium через `--load-extension=<папки>` и `--disable-extensions-except=<папки>`; значения этих ключей, уже заданные в `browser.launchArgs`, объединяются, а не дублируются. В логе видно `Loading extensions: <имена>`. Подпапка без корректного `manifest.json` пропускается с предупреждением. Распакованное расширение можно положить в эту папку и вручную.

Состояние расширения (настройки и хранилище) хранится в профиле, как cookies. Распакованное расширение получает ID по пути к папке, а не ID из Web Store.

### CLI

```bash
autobrowser extension add <профиль> <источник>   # установить или заменить
autobrowser extension list <профиль>             # имя, версия, название
autobrowser extension remove <профиль> <имя>
```

`<источник>` - одно из:

- папка с распакованным расширением (копируется);
- файл `.crx` (заголовок CRX2/CRX3 отрезается, архив распаковывается);
- ID расширения в Chrome Web Store, например `ddkjiahejlhfcafbddmgiahcphecmpfh` (uBlock Origin Lite), или его URL (`https://chromewebstore.google.com/detail/<slug>/<id>`); CRX скачивается с `clients2.google.com`.

Имя папки - ID из Web Store для источников из магазина, иначе очищенное имя из манифеста (`My Ext!` превращается в `my-ext`). Повторное добавление с тем же именем заменяет расширение. Записи архива, ведущие за пределы папки, отклоняются; папка `_metadata/` из CRX магазина отбрасывается (Chrome с ней не загружает распакованные расширения).

`add` при необходимости создаёт профиль. `add` и `remove` завершаются ошибкой `Profile '<имя>' is locked by PID <pid>`, пока профиль занят сессией: список читается только при старте, поэтому сначала остановите сессию. `-c/--config` задаёт файл конфигурации (ставится до подкоманды); `profiles.dir` / `AUTOBROWSER_PROFILE_DIR` учитывается.

Docker: профили лежат в томе `profiles`, поэтому расширения из магазина добавляйте через сервис `cli`:

```bash
docker compose -f go/compose.yaml run --rm cli extension add work ddkjiahejlhfcafbddmgiahcphecmpfh
```

### Поддержка движками

Проверено вживую 2026-12-17 в Docker (Linux amd64): локальное расширение manifest v3 с content script, без окна и с окном (Xvfb), плюс uBlock Origin Lite 2026.1214.1444 из Web Store (в `chrome://extensions` значится `ENABLED`).

| Движок | Проверенная версия | Без окна | С окном | Расширение из Web Store |
|---|---|---|---|---|
| `clearcote` | 151.0.7922.108 | да | да | да |
| `fingerprint-chromium` | 150.0.7871.186 | да | да | да |
| `cloakbrowser` | 146.0.7680.177.5 | да | да | да |
| `chrome` | Google Chrome 159.0.8154.112 | нет | нет | нет |

Google Chrome 137+ игнорирует `--load-extension`, а `--disable-features=DisableLoadExtensionCommandLineSwitch` на версии 159 уже не помогает. Поэтому с движком `chrome` сессия не передаёт расширения и один раз пишет предупреждение в лог; используйте `clearcote`, `fingerprint-chromium` или `cloakbrowser`. Linux arm64 clearcote 151.0.7922.108 проверен вживую: запускается и загружает страницы (сами расширения проверялись только на Linux amd64). Не проверено: сборки для Windows и macOS.
