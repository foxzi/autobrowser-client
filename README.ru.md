# autobrowser-client

[English](README.md) | Русский

Стелс-браузер для сценариев и AI-агентов. Запускает Chromium через совместимые с Playwright стелс-движки (`patchright` по умолчанию; опционально `clearcote` (рекомендуется), `fingerprint-chromium`, `cloakbrowser`) и добавляет то, чего нет в обычном Playwright: постоянные профили, стабильные отпечатки, SOCKS5-прокси с авторизацией, прохождение проверок Cloudflare, YAML-сценарии, HTTP API и MCP-сервер. Поставляется одним бинарём, который обновляется сам.

## Быстрая установка через AI-агента

Дайте агенту эту ссылку:

```
Install autobrowser by following https://github.com/foxzi/autobrowser-client/blob/main/docs/install-agent.md
```

## Чем отличается от Playwright

| | Playwright / Playwright MCP | autobrowser |
|---|---|---|
| Детект автоматизации | Обычная сборка видна проверкам на ботов (`navigator.webdriver`, следы CDP) | Стелс-движки: `patchright` (пропатченный драйвер, системный Chrome), `clearcote`, `fingerprint-chromium` или `cloakbrowser` (пропатченные сборки Chromium) |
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
- `patchright` (по умолчанию): пропатченный драйвер Playwright с системным Google Chrome.
- `clearcote` (рекомендуется; открытая сборка Clearcote, prerelease) и `fingerprint-chromium` (запасной вариант): открытые сборки Chromium, которые `autobrowser install` скачивает и проверяет по sha256. Подробнее: [docs/configuration.md](docs/configuration.md#движки-браузера).
- `cloakbrowser`: собственная сборка Chromium с патчами в исходниках; начиная с cloakbrowser 0.8.1 её скачивание требует лицензионный ключ (коммерческий), оставлен для существующих пользователей.
- Все движки поддерживают все команды CLI, эндпоинты API и инструменты MCP; переключаются через `AUTOBROWSER_BROWSER_ENGINE` или `browser.engine` в конфиге.
- `fingerprintPlatform` / `AUTOBROWSER_FINGERPRINT_PLATFORM` задаёт платформу, которую показывают движки семейства cloakbrowser.
- `webrtcPolicy` / `AUTOBROWSER_BROWSER_WEBRTC_POLICY` задаёт политику обработки IP в WebRTC для всех движков; с прокси по умолчанию `disable_non_proxied_udp` ([подробнее](docs/configuration.md)).
- `fingerprintOptions` / `AUTOBROWSER_FINGERPRINT_*` явно задаёт число ядер, память, бренд, размер экрана и GPU для cloakbrowser, clearcote и fingerprint-chromium ([подробнее](docs/configuration.md)).
- `sandbox` / `AUTOBROWSER_BROWSER_SANDBOX` (по умолчанию `true`) оставляет песочницу Chromium включённой; в Docker-образе значение `false`, под root песочница всегда выключена.

### Профили и сессии
- Именованные профили хранят cookies, localStorage и данные сессии между запусками.
- `--preserve-session` сохраняет открытые вкладки в `tabs.json` и восстанавливает их при следующем запуске.
- Сессия закрывается сама после `timeouts.idleSessionMs` простоя (по умолчанию 5 минут).

### Отпечатки
- `fingerprint: true` создаёт в профиле `fingerprint.json`: Canvas, WebGL vendor/renderer, AudioContext, ClientRects и метрики шрифтов получают шум от seed, поэтому профиль одинаков при каждом запуске и отличается от других профилей.
- Строки GPU подбираются под User-Agent (Windows, Linux, Android).
- User-Agent не для Linux меняет `navigator.platform`, `userAgentData` и `Sec-CH-UA-Platform`; Android UA включает мобильный режим и touch.
- `autobrowser generate-fingerprint` создаёт отпечаток заранее; в сценарии можно переопределить отдельные поля.

### Прокси
- `socks5://user:pass@host:port` или HTTP-прокси: на запуск (`--proxy`), в сценарии или в конфиге.
- На время сессии запускается локальный relay, благодаря ему SOCKS5 с авторизацией работает в Chromium: `socks2http`, если он установлен, иначе встроенный relay на Python (ничего ставить не нужно).
- `geoip` / `AUTOBROWSER_GEOIP` задаёт часовой пояс и язык браузера по выходному IP, чтобы они совпадали со страной прокси.
- Пароли прокси и чувствительные заголовки (`authorization`, `cookie`, `set-cookie`, `proxy-authorization`) скрываются в выводе и логах.

### YAML-сценарии
- Шаги: `open`, `wait`, `click`, `fill`, `type`, `press`, `scroll`, `find`, `screenshot`, `get-content`, `get-cookies`, `get-headers`, `browse-tabs`, `solve-challenge`.
- Короткая запись: `- open: https://example.com`, `- click: "text=Sign in"`; локаторы по CSS, XPath, тексту, id, name, class или атрибуту.
- Другие действия: `hover`, `select`, `upload`, `evaluate`, `extract`, `wait-text`, `history`, `set`, `assert`, `fail` и др.
- Переменные `${name}` / `${env.NAME}` (`vars:` в файле, `--var NAME=VALUE`), условия и блоки `if`, `try`/`catch`/`finally`, `forEach`, `repeat`, `while`, `include`; опции шага `retry`, `optional`; `--artifacts DIR` сохраняет скриншот и HTML упавших шагов.
- Те же сценарии выполняются через MCP (`browser_run_script`) и HTTP (`POST /api/v1/session/{id}/script`).
- `autobrowser validate-script` проверяет сценарий без браузера; результат в JSON со статусом каждого шага, при ошибке код выхода 1.

### HTTP API
- `autobrowser serve`: сессии, вкладки, навигация, история, снапшоты, скриншоты, действия с элементами (find, read, click, hover, fill, select, check, upload, submit), мышь и клавиатура, выполнение JavaScript, логи консоли и сети, политика диалогов, профили.
- Bearer-токен (`AUTOBROWSER_API_TOKEN`), лимит сессий, проверки health и ready.

### MCP-сервер для AI-агентов
- `autobrowser mcp` (stdio) даёт агенту 21 инструмент: navigate, history, snapshot, screenshot, click, hover, type, press key, select, file upload, evaluate, wait for text, get text, scroll, cookies, tabs, logs, dialogs, solve challenge, run script, close.
- Снапшот возвращает `ref` элементов, и агент кликает по ссылке, а не подбирает селекторы.
- `autobrowser install-skill` ставит skill, который учит агента циклу snapshot/ref, ожиданиям, работе с Cloudflare и правилам безопасности.

### Поставка
- Один бинарь без Python; релизы для Linux amd64/arm64, macOS arm64 и Windows amd64 с контрольными суммами sha256.
- Самообновление: `mcp` и `serve` раз в сутки проверяют новый релиз; `autobrowser update` обновляет сразу, `AUTOBROWSER_NO_AUTO_UPDATE=1` отключает.
- Альтернативный Go-бинарь `autobrowser-go-<os>-<arch>[.exe]` (Linux amd64/arm64, macOS arm64 как `darwin`, Windows amd64, с `.sha256`): те же команды, API и MCP-инструменты, только движки clearcote / fingerprint-chromium / cloakbrowser. `autobrowser update` у Go-бинаря берёт Go-ассеты. См. [go/README.ru.md](go/README.ru.md).
- Docker-образ (Go-сборка) для CLI и API; Python-клиент также ставится как Python-пакет.

## Структура репозитория

- `python/` - основной Python-клиент (production): CLI, HTTP API, MCP-сервер, тесты, сборка бинарников.
- `go/` - Go-версия (go-rod через CDP, только движки clearcote / fingerprint-chromium / cloakbrowser) и Docker-образ: тот же CLI, HTTP API и MCP-сервер, с несколькими [известными отличиями](go/README.ru.md#известные-отличия); см. [go/README.ru.md](go/README.ru.md).
- Общее для обеих версий: `docs/`, `examples/`, `scenario.schema.json`.

CI собирает обе версии; релиз публикует Python-бинари (`autobrowser-<os>-<arch>`) и Go-бинари (`autobrowser-go-<os>-<arch>`).

## Документация

- MCP-сервер для AI-агентов: [`docs/mcp.md`](docs/mcp.md)
- Skill для агента: [`python/skills/autobrowser/SKILL.md`](python/skills/autobrowser/SKILL.md)
- Установка через AI-агента: [`docs/install-agent.md`](docs/install-agent.md)
- HTTP API: [`docs/api.md`](docs/api.md)
- Конфигурация: [`docs/configuration.md`](docs/configuration.md)
- CLI-сценарии: [`docs/scripts.md`](docs/scripts.md)
- Руководство по сценариям: переменные, шаблоны, JS, файлы: [`docs/scenario-guide.md`](docs/scenario-guide.md)
- Рантайм (профили, прокси, отпечатки, хранилище): [`docs/runtime.md`](docs/runtime.md)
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

Основные флаги: `run` и `run-script` принимают `--config`, `--profile`, `--proxy`, `--viewport`, `--output`; `run` ещё `--url`, `--headless/--headful`, `--timeout`, `--format`; `run-script` ещё `--var`, `--artifacts`, `--preserve-session`; `mcp` принимает `--config`, `--profile`, `--proxy`, `--headless/--headed`; `serve` - `--config`, `--host`, `--port`.

Справка: `autobrowser -h`, `autobrowser help <command>` или `autobrowser <command> -h` (с примерами и переменными окружения). `autobrowser -V` выводит версию.

## Движок браузера

Поддерживаются четыре движка. По умолчанию используется `patchright`.

| Движок | Метод маскировки | Chromium | Установка |
|---|---|---|---|
| `patchright` (по умолчанию) | Патчи через JS-инъекции, использует системный Chrome (`channel="chrome"`) | системный | встроен |
| `cloakbrowser` | Патчи на уровне C++, собственный бинарь; начиная с cloakbrowser 0.8.1 нужен лицензионный ключ | в комплекте | опционально |
| `clearcote` (рекомендуется) | Патчи на уровне C++, открытая сборка (prerelease v0.1.0-pre.26) | 151.0.7922.108 | `autobrowser install` |
| `fingerprint-chromium` | Патчи отпечатка поверх ungoogled-chromium (релиз 150.0.7871.186) | 150.0.7871.186 | `autobrowser install` |

Рекомендуемый стелс-движок - `clearcote` (Linux и Windows; сборки под macOS нет, там используйте `patchright`). Переключение на него:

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

`autobrowser install` (или первый запуск) скачивает зафиксированную сборку в `~/.autobrowser/browsers/`, либо укажите в `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) локальный бинарь. Дополнительные Python-зависимости не нужны; только `browser.geoip` в Python-версии использует extra `cloak` (он есть в релизных бинарях). `fingerprint-chromium` задаётся так же. См. [docs/configuration.md](docs/configuration.md#движки-браузера).

Все движки поддерживают профили, прокси, внедрение отпечатков, viewport, user_agent, все команды CLI и все эндпоинты API.

`cloakbrowser` оставлен для существующих пользователей: начиная с пакета cloakbrowser 0.8.1 скачивание его браузера требует лицензионный ключ. Из исходников нужен `pip install -e ".[cloak]"` (в python/); релизные бинари уже содержат его.

Go-бинарь запускает `clearcote`, `fingerprint-chromium` и `cloakbrowser` (встроены, Python не нужен): задайте `AUTOBROWSER_BROWSER_ENGINE` одним из них (рекомендуется `clearcote`), затем `autobrowser install` скачает браузер.

## Быстрый старт

### Бинарь

Скачайте бинарь для своей платформы из [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), затем:

```bash
export AUTOBROWSER_BROWSER_ENGINE=clearcote       # Linux / Windows; на macOS оставьте patchright по умолчанию
autobrowser install                               # download the browser
autobrowser run --url https://example.com --format text
autobrowser run-script --file examples/simple.yaml
```

Go-бинарь (`autobrowser-go-<os>-<arch>` из того же релиза) используется так же; он не запускает `patchright`, поэтому перед `install` и остальными командами задайте `AUTOBROWSER_BROWSER_ENGINE=clearcote` (или `fingerprint-chromium`).

### Docker (рекомендуется для серверов)

```bash
docker compose -f go/compose.yaml build cli
docker compose -f go/compose.yaml run --rm cli version
docker compose -f go/compose.yaml run --rm cli show-config
docker compose -f go/compose.yaml run --rm -v "$PWD/examples:/examples:ro" cli run-script --file /examples/simple.yaml
```

Образ собран из Go-клиента (статический бинарь, Ubuntu 24.04, пользователь `browser` без root). Движки: `clearcote` (по умолчанию, скачивается при сборке), `fingerprint-chromium` (скачивается при первом запуске) и `cloakbrowser` (бесплатная сборка скачивается при первом запуске, лицензионные ключи не используются; Pro-сборки не поддерживаются). `patchright` в образе нет. Примеры в образ не входят: монтируйте их, как показано выше. См. [известные отличия](go/README.ru.md#известные-отличия) Go-клиента.

### Локальный venv (режим разработки)

```bash
cd python
python3 -m venv .venv
.venv/bin/pip install -e .
.venv/bin/autobrowser version
.venv/bin/autobrowser show-config
.venv/bin/autobrowser run-script --file ../examples/simple.yaml
```

### HTTP API-сервер

```bash
# from python/
.venv/bin/autobrowser serve --host 0.0.0.0 --port 8080
# or via Docker
docker compose -f go/compose.yaml up api
```

### MCP-сервер

```bash
claude mcp add autobrowser -e AUTOBROWSER_BROWSER_ENGINE=clearcote -- autobrowser mcp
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
