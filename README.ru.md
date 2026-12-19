# autobrowser-client

[English](README.md) | Русский

Стелс-браузер для сценариев и AI-агентов. Запускает стелс-движки на Chromium, управляемые через CDP (`clearcote` по умолчанию на Linux и Windows, системный Google Chrome (`chrome`) на macOS; также `fingerprint-chromium`, `cloakbrowser`) и добавляет то, чего нет в обычном Playwright: постоянные профили, стабильные отпечатки, SOCKS5-прокси с авторизацией, прохождение проверок Cloudflare, YAML-сценарии, HTTP API и MCP-сервер. Поставляется одним бинарём, который обновляется сам.

## Быстрая установка через AI-агента

Дайте агенту эту ссылку:

```
Install autobrowser by following https://github.com/foxzi/autobrowser-client/blob/main/docs/install-agent.md
```

## Где что лежит, как и почему

### Структура репозитория

- `go/` - единственная версия (go-rod через CDP) и источник Docker-образа (`go/Dockerfile`, `go/compose.yaml`): CLI, HTTP API и MCP-сервер; см. [go/README.ru.md](go/README.ru.md).
- Python-версия удалена в 1.0.0 (0.9.0 - последний релиз с ней); переход: [docs/releases.md](docs/releases.md#переход-с-09x).
- Почему Go: одна кодовая база вместо двух, без Playwright и среды Python, один статический бинарь, Docker-образ 871 МБ (Go) против 2.11 ГБ (Python с движками).
- Общее: `docs/`, `examples/`, `scenario.schema.json`.

### Движки

| Движок | Платформы | Лицензия | По умолчанию | Почему |
|---|---|---|---|---|
| `clearcote` | Linux x64/arm64, Windows x64 | BSD-3 | Linux, Windows | Открытая лицензия, свежий Chromium 151, полный контроль отпечатка, без лицензионного ключа |
| `chrome` | macOS, Linux, Windows (установленный Google Chrome или Chromium) | Google Chrome (freeware) / Chromium (BSD) | macOS | Ни у одного открытого антидетект-движка нет рабочей сборки под macOS; системный Chrome подписан и обновляется Google; контроля отпечатка нет |
| `fingerprint-chromium` | Linux x64, Windows x64 | BSD-3 | - | Запасной вариант, Chromium 150, нет `fingerprintOptions` для экрана и GPU |
| `cloakbrowser` | Linux, macOS, Windows | коммерческая | - | Оставлен для существующих пользователей; Go скачивает бесплатную сборку 146 |

Подробнее: [docs/configuration.md](docs/configuration.md#движки-браузера).

### Установка и запуск

- Бинарь: скачайте `autobrowser-<os>-<arch>[.exe]` (linux-amd64, linux-arm64, darwin-arm64, windows-amd64, у каждого есть `.sha256`) из [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), затем `autobrowser install`.
- На Ubuntu 24.04 бинарю нужны системные библиотеки: `sudo apt-get install -y libatk1.0-0t64 libatk-bridge2.0-0t64 libcups2t64 libasound2t64 libgbm1 libcairo2 libpango-1.0-0 libxcomposite1 libxdamage1 libxfixes3 libxrandr2 libatspi2.0-0t64 libnss3 libnspr4 libxkbcommon0`; см. [docs/troubleshooting.md](docs/troubleshooting.md#17-linux-без-docker-error-while-loading-shared-libraries).
- Docker: `docker compose -f go/compose.yaml ...`, см. [Быстрый старт](#быстрый-старт) ниже.
- MCP: `autobrowser mcp`, см. [docs/mcp.md](docs/mcp.md); агенты ставят его по [docs/install-agent.md](docs/install-agent.md).

### Где что хранится

- Скачанные движки: `~/.autobrowser/browsers`; сборки cloakbrowser и база GeoIP: `~/.cloakbrowser`.
- Профили: `profiles.dir` (по умолчанию `.profiles`, `AUTOBROWSER_PROFILE_DIR`; `/data/profiles` в Docker).
- Расширения профиля: `<profiles.dir>/<профиль>/extensions/<имя>/`, управляются командой `autobrowser extension`; `chrome` их не поддерживает, см. [docs/extensions.md](docs/extensions.md).
- Конфиг: файл YAML/JSON через `-c` / `--config` плюс переменные окружения `AUTOBROWSER_*`.
- Выходные файлы относительно рабочего каталога: `download` по умолчанию пишет в `downloads/`, `save-media` - в `media/` (`dir` меняет каталог); `capture-get` пишет файлы только при заданном `dir`, значения по умолчанию нет.
- `chrome` сам находит системный браузер (macOS `/Applications` или `~/Applications` Google Chrome.app / Chromium.app; Linux `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` в `PATH`; Windows Program Files / LocalAppData); `browser.executablePath` переопределяет путь.

## Чем отличается от Playwright

| | Playwright / Playwright MCP | autobrowser |
|---|---|---|
| Детект автоматизации | Обычная сборка видна проверкам на ботов (`navigator.webdriver`, следы CDP) | Стелс-движки: `clearcote`, `chrome` (системный Chrome, флаги автоматизации выключены), `fingerprint-chromium`, `cloakbrowser` (пропатченные сборки Chromium) |
| Cloudflare / Turnstile | Не обрабатывается | Шаг `solve-challenge` и инструмент `browser_solve_challenge` ждут проверку и нажимают Turnstile |
| Отпечаток | Как у хоста | Свой для каждого профиля шум Canvas, WebGL, Audio, ClientRects и шрифтов, стабильный по seed; платформа и Client Hints подстраиваются под User-Agent |
| Профили | `user_data_dir` нужно вести самому | Именованные постоянные профили: cookies, storage, отпечаток и восстановление открытых вкладок |
| Прокси | Chromium не умеет SOCKS5 с логином и паролем | SOCKS5/HTTP с авторизацией через встроенный локальный relay; пароли скрыты в логах |
| Автоматизация без кода | Нужно писать код | YAML/JSON-сценарии с короткой записью шагов и проверкой без запуска браузера |
| Удалённое управление | Только библиотека | HTTP API с сессиями, токеном, лимитами и таймаутом простоя |
| AI-агенты | Playwright MCP | MCP-сервер с инструментами `browser_*` поверх стелс-движка и готовый skill для агента |
| Человекоподобный ввод | Вручную | Набор текста с задержками, случайные движения мыши, обход вкладок с прокруткой |
| Поставка | Пакет Python/Node и браузеры | Один бинарь для Linux, macOS и Windows с самообновлением; Docker-образы |

## Возможности

### Стелс-движки
- `chrome` (по умолчанию в Go на macOS): системный Google Chrome; `AutomationControlled` выключен, User-Agent в headless исправлен.
- `clearcote` (по умолчанию на Linux и Windows; открытая сборка Clearcote, prerelease) и `fingerprint-chromium` (запасной вариант): открытые сборки Chromium, которые `autobrowser install` скачивает и проверяет по sha256. Подробнее: [docs/configuration.md](docs/configuration.md#движки-браузера).
- `cloakbrowser`: собственная сборка Chromium с патчами в исходниках; оставлен для существующих пользователей; скачивается бесплатная сборка 146.
- Все движки поддерживают все команды CLI, эндпоинты API и инструменты MCP; переключаются через `AUTOBROWSER_BROWSER_ENGINE` или `browser.engine` в конфиге.
- `fingerprintPlatform` / `AUTOBROWSER_FINGERPRINT_PLATFORM` задаёт платформу, которую показывают движки семейства cloakbrowser.
- `webrtcPolicy` / `AUTOBROWSER_BROWSER_WEBRTC_POLICY` задаёт политику обработки IP в WebRTC для всех движков; с прокси по умолчанию `disable_non_proxied_udp` ([подробнее](docs/configuration.md)).
- `fingerprintOptions` / `AUTOBROWSER_FINGERPRINT_*` явно задаёт число ядер, память, бренд, размер экрана и GPU для cloakbrowser, clearcote и fingerprint-chromium ([подробнее](docs/configuration.md)).
- `sandbox` / `AUTOBROWSER_BROWSER_SANDBOX` (по умолчанию `true`) оставляет песочницу Chromium включённой; в Docker-образе значение `false`, под root песочница всегда выключена.

### Профили и сессии
- Именованные профили хранят cookies, localStorage и данные сессии между запусками.
- `--preserve-session` сохраняет открытые вкладки в `tabs.json` и восстанавливает их при следующем запуске.
- `autobrowser profile create|list|info|rename|copy|delete|clear|export|import`: управление профилями, очистка cookies, кэша, storage или истории, перенос профиля zip-архивом ([подробнее](docs/profiles.md)).
- `autobrowser profile cookies import|export|list`: загрузка cookies обычного браузера (Netscape `cookies.txt`, JSON Cookie-Editor, Playwright `storageState`) в профиль и обратно ([подробнее](docs/profiles.md#cookies)).
- Свои расширения Chrome у каждого профиля (распакованная папка, `.crx` или ID из Web Store): `autobrowser extension add|list|remove` ([подробнее](docs/extensions.md)).
- Сессия закрывается сама после `timeouts.idleSessionMs` простоя (по умолчанию 5 минут).

### Отпечатки
- `fingerprint: true` создаёт в профиле `fingerprint.json`: Canvas, WebGL vendor/renderer, AudioContext, ClientRects и метрики шрифтов получают шум от seed, поэтому профиль одинаков при каждом запуске и отличается от других профилей.
- Строки GPU подбираются под User-Agent (Windows, Linux, Android).
- User-Agent не для Linux меняет `navigator.platform`, `userAgentData` и `Sec-CH-UA-Platform`; Android UA включает мобильный режим и touch.
- `autobrowser generate-fingerprint` создаёт отпечаток заранее; в сценарии можно переопределить отдельные поля.

### Прокси
- `socks5://user:pass@host:port` или HTTP-прокси: на запуск (`--proxy`), в сценарии, в профиле (`autobrowser profile proxy set`) или в конфиге; приоритет именно в таком порядке, `--proxy none` отключает все прокси ([подробнее](docs/profiles.md#прокси-профиля)).
- На время сессии запускается локальный relay, благодаря ему SOCKS5 с авторизацией работает в Chromium: `socks2http`, если он установлен, иначе встроенный relay (ничего ставить не нужно).
- `geoip` / `AUTOBROWSER_GEOIP` задаёт часовой пояс и язык браузера по выходному IP, чтобы они совпадали со страной прокси.
- Пароли прокси и чувствительные заголовки (`authorization`, `cookie`, `set-cookie`, `proxy-authorization`) скрываются в выводе и логах.

### YAML-сценарии
- Шаги: `open`, `wait`, `click`, `fill`, `type`, `press`, `scroll`, `find`, `screenshot`, `download`, `save-media`, `capture-start`, `capture-get`, `capture-stop`, `get-content`, `get-cookies`, `get-headers`, `browse-tabs`, `solve-challenge`.
- Короткая запись: `- open: https://example.com`, `- click: "text=Sign in"`; локаторы по CSS, XPath, тексту, id, name, class или атрибуту.
- Другие действия: `hover`, `select`, `upload`, `evaluate`, `extract` (текст или структура `fields`), `wait-text`, `history`, `set`, `assert`, `fail` и др.
- Переменные `${name}` / `${env.NAME}` (`vars:` в файле, `--var NAME=VALUE`), условия и блоки `if`, `try`/`catch`/`finally`, `forEach`, `repeat`, `while`, `include`; опции шага `retry`, `optional`; `--artifacts DIR` сохраняет скриншот и HTML упавших шагов.
- Те же сценарии выполняются через MCP (`browser_run_script`) и HTTP (`POST /api/v1/session/{id}/script`).
- `autobrowser validate-script` проверяет сценарий без браузера; результат в JSON со статусом каждого шага, при ошибке код выхода 1.

### HTTP API
- `autobrowser serve`: сессии, вкладки, навигация, история, снапшоты, скриншоты, скачивание файлов, сохранение медиа страницы, перехват тел ответов, действия с элементами (find, read, click, hover, fill, select, check, upload, submit), мышь и клавиатура, выполнение JavaScript, логи консоли и сети, политика диалогов, профили (создание, переименование, копирование, удаление, очистка, экспорт, импорт, cookies, прокси).
- Bearer-токен (`AUTOBROWSER_API_TOKEN`), лимит сессий, проверки health и ready.

### MCP-сервер для AI-агентов
- `autobrowser mcp` (stdio) даёт агенту 29 инструментов: navigate, history, snapshot, screenshot, click, hover, type, press key, select, file upload, download, save media, capture responses, evaluate, wait for text, get text, scroll, cookies, tabs, logs, dialogs, solve challenge, run script, list and switch profiles, profile proxy, close.
- Снапшот возвращает `ref` элементов, и агент кликает по ссылке, а не подбирает селекторы.
- `autobrowser install-skill` ставит skill, который учит агента циклу snapshot/ref, ожиданиям, работе с Cloudflare и правилам безопасности.

### Поставка
- Один бинарь без Python; релизы для Linux amd64/arm64, macOS arm64 и Windows amd64 с контрольными суммами sha256.
- Самообновление: `mcp` и `serve` раз в сутки проверяют новый релиз; `autobrowser update` обновляет сразу, `AUTOBROWSER_NO_AUTO_UPDATE=1` отключает.
- Бинарь `autobrowser-<os>-<arch>[.exe]` (Linux amd64/arm64, macOS arm64 как `darwin`, Windows amd64, с `.sha256`): движки clearcote, chrome, fingerprint-chromium, cloakbrowser. См. [go/README.ru.md](go/README.ru.md).
- Docker-образ для CLI и API.

## Документация

- MCP-сервер для AI-агентов: [`docs/mcp.md`](docs/mcp.md)
- Skill для агента: [`go/internal/cli/skill/SKILL.md`](go/internal/cli/skill/SKILL.md)
- Установка через AI-агента: [`docs/install-agent.md`](docs/install-agent.md)
- HTTP API: [`docs/api.md`](docs/api.md)
- Конфигурация: [`docs/configuration.md`](docs/configuration.md)
- CLI-сценарии: [`docs/scripts.md`](docs/scripts.md)
- Руководство по сценариям: переменные, шаблоны, JS, файлы: [`docs/scenario-guide.md`](docs/scenario-guide.md)
- Профили: управление, импорт cookies, прокси профиля: [`docs/profiles.md`](docs/profiles.md)
- Рантайм (профили, прокси, отпечатки, хранилище): [`docs/runtime.md`](docs/runtime.md)
- Расширения браузера в профиле: [`docs/extensions.md`](docs/extensions.md)
- Решение проблем (Cloudflare, прокси, движки): [`docs/troubleshooting.md`](docs/troubleshooting.md)
- Релизы и версии: [`docs/releases.md`](docs/releases.md)
- Примеры: [`examples/README.md`](examples/README.md)

## Команды CLI

| Команда | Описание |
|---------|----------|
| `autobrowser version` | Показать версию |
| `autobrowser show-config` | Показать действующую конфигурацию |
| `autobrowser validate-script --file scenario.yaml` | Проверить сценарий без запуска |
| `autobrowser run-script --file scenario.yaml` | Выполнить YAML/JSON-сценарий |
| `autobrowser run --url https://example.com` | Открыть URL и собрать данные |
| `autobrowser serve` | Запустить HTTP API-сервер |
| `autobrowser mcp` | Запустить MCP-сервер (stdio) для AI-агентов |
| `autobrowser install` | Скачать браузер для выбранного движка |
| `autobrowser install-skill [--dir DIR]` | Установить skill для агента |
| `autobrowser update [--check]` | Обновить бинарь до последнего релиза |
| `autobrowser generate-fingerprint --profile DIR` | Создать fingerprint.json для профиля |
| `autobrowser profile create\|list\|info\|rename\|copy\|delete\|clear\|export\|import` | Управление профилями |
| `autobrowser profile cookies import\|export\|list NAME` | Импорт и экспорт cookies профиля |
| `autobrowser profile proxy set\|show\|clear\|test NAME` | Прокси профиля |
| `autobrowser extension add\|list\|remove` | Расширения профиля |

Основные флаги: `run` и `run-script` принимают `--config`, `--profile`, `--proxy`, `--viewport`, `--output`; `run` ещё `--url`, `--headless/--headful`, `--timeout`, `--format`; `run-script` ещё `--var`, `--artifacts`, `--preserve-session`; `mcp` принимает `--config`, `--profile`, `--proxy`, `--headless/--headed`; `serve` - `--config`, `--host`, `--port`.

Справка: `autobrowser -h`, `autobrowser help <command>` или `autobrowser <command> -h` (с примерами и переменными окружения). `autobrowser -V` выводит версию.

## Движок браузера

Go-движки: `clearcote` (по умолчанию на Linux и Windows), `chrome` (по умолчанию на macOS), `fingerprint-chromium`, `cloakbrowser`.

| Движок | Метод маскировки | Chromium | Установка |
|---|---|---|---|
| `chrome` | нет, системный браузер с выключенным AutomationControlled | системный | установленный Google Chrome |
| `cloakbrowser` | Патчи на уровне C++, собственный бинарь | в комплекте | опционально |
| `clearcote` | Патчи на уровне C++, открытая сборка (prerelease v0.1.0-pre.26) | 151.0.7922.108 | `autobrowser install` |
| `fingerprint-chromium` | Патчи отпечатка поверх ungoogled-chromium (релиз 150.0.7871.186) | 150.0.7871.186 | `autobrowser install` |

Переключение движка:

```bash
# Через переменную окружения
AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser install
AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser run --url https://example.com
```

Или в `config.yaml`:

```yaml
browser:
  engine: clearcote
```

`autobrowser install` (или первый запуск) скачивает зафиксированную сборку в `~/.autobrowser/browsers/`, либо укажите в `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) локальный бинарь. `fingerprint-chromium` задаётся так же. См. [docs/configuration.md](docs/configuration.md#движки-браузера).

Все движки поддерживают профили, прокси, внедрение отпечатков, viewport, user_agent, все команды CLI и все эндпоинты API.

`cloakbrowser` оставлен для существующих пользователей; Go скачивает бесплатную сборку 146.

С `chrome` ничего не скачивается: `autobrowser install` выводит найденный Chrome; `browser.executablePath` указывает на другой Chrome или Chromium.

## Быстрый старт

### Бинарь

Скачайте бинарь для своей платформы из [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), затем:

```bash
autobrowser install                               # download the browser
autobrowser run --url https://example.com --format text
autobrowser run-script --file examples/simple.yaml
```

Релизный бинарь называется `autobrowser-<os>-<arch>[.exe]`; движок по умолчанию - `clearcote` на Linux и Windows и `chrome` на macOS (нужен установленный Google Chrome).

### Docker (рекомендуется для серверов)

```bash
docker compose -f go/compose.yaml build cli
docker compose -f go/compose.yaml run --rm cli version
docker compose -f go/compose.yaml run --rm cli show-config
docker compose -f go/compose.yaml run --rm -v "$PWD/examples:/examples:ro" cli run-script --file /examples/simple.yaml
```

Образ собран из Go-клиента (статический бинарь, Ubuntu 24.04, пользователь `browser` без root). Движки: `clearcote` (по умолчанию на Linux, скачивается при сборке), `fingerprint-chromium` (скачивается при первом запуске) и `cloakbrowser` (бесплатная сборка скачивается при первом запуске, лицензионные ключи не используются; Pro-сборки не поддерживаются). Примеры в образ не входят: монтируйте их, как показано выше.

### HTTP API-сервер

```bash
autobrowser serve --host 0.0.0.0 --port 8080
# or via Docker
docker compose -f go/compose.yaml up api
```

### MCP-сервер

```bash
claude mcp add autobrowser -- autobrowser mcp
autobrowser install-skill
```

Другие клиенты описаны в [`docs/mcp.md`](docs/mcp.md).

## Пример сценария (короткая запись)

Сценарии поддерживают компактную короткую запись: имя действия используется как ключ YAML.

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

Сайт под защитой Cloudflare, с прокси и профилем:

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

Полный справочник по синтаксису, включая короткие формы локаторов и все доступные действия, смотрите в [`docs/scripts.md`](docs/scripts.md), а готовые сценарии - в [`examples/`](examples/).
