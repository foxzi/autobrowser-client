# autobrowser (Go)

Go-клиент `autobrowser`: единственная версия начиная с 1.0.0 (Python-версия удалена; 0.9.0 - последний релиз с ней). Поддерживаются движки
clearcote, chrome, fingerprint-chromium и cloakbrowser (чистый CDP через go-rod, без Node). Статический бинарник без
внешних зависимостей.

## Сборка

```bash
cd go && CGO_ENABLED=0 go build -o autobrowser ./cmd/autobrowser
```

Релизные бинарники называются `autobrowser-<os>-<arch>[.exe]` (linux amd64/arm64, darwin arm64,
windows amd64), рядом лежит `.sha256`; `autobrowser update` берёт именно их.

## Использование

Движки (`browser.engine`, env `AUTOBROWSER_BROWSER_ENGINE`): `clearcote`, `chrome`, `fingerprint-chromium`, `cloakbrowser`. По умолчанию `clearcote` на Linux и Windows и `chrome` (системный Google Chrome, он должен быть установлен) на macOS. Чтобы выбрать другой движок:

```bash
export AUTOBROWSER_BROWSER_ENGINE=clearcote   # или chrome / fingerprint-chromium / cloakbrowser; или browser.engine в конфиге
autobrowser install                              # скачать браузер (chrome: выводит найденный путь)
autobrowser run-script -f file.yaml [--var K=V] [-c config.yaml] [-p profile] \
    [--proxy URL] [--viewport WxH] [-o result.json] [--preserve-session] [--artifacts DIR]
autobrowser mcp                                  # MCP-сервер через stdio
autobrowser serve                                # HTTP API
```

Команды: `version`, `show-config`, `validate-script`, `run-script`, `run`, `serve`, `mcp`,
`install`, `install-skill`, `update [--check]`, `generate-fingerprint`, `extension add|list|remove`,
`profile create|list|info|rename|copy|delete|clear|export|import|cookies|proxy` (см. [docs/profiles.md](../docs/profiles.md)), `help`.
`--var` можно повторять. JSON-результат выводится в stdout или в файл `-o`.

## Поиск бинарника браузера

Сборки clearcote и fingerprint-chromium скачиваются в `~/.autobrowser/browsers/<движок>-<версия chromium>/` (зафиксированный sha256) или берутся из `browser.executablePath`; см. [docs/configuration.md](../docs/configuration.md#движки-браузера).

Движок `chrome` ничего не скачивает и использует системный браузер. `browser.executablePath` (`AUTOBROWSER_BROWSER_EXECUTABLE_PATH`) переопределяет поиск; иначе браузер ищется автоматически. macOS: `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app/Contents/MacOS/Chromium` и те же пути в `~/Applications`. Linux: `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser` в `PATH`. Windows: `Google\Chrome\Application\chrome.exe` и `Chromium\Application\chrome.exe` в `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%LocalAppData%`. Если ничего не найдено, запуск падает с ошибкой `Google Chrome or Chromium not found for browser.engine=chrome; install Google Chrome (https://www.google.com/chrome/) or set browser.executablePath (AUTOBROWSER_BROWSER_EXECUTABLE_PATH) to the browser executable`. У Chrome нет переключателей `--fingerprint`: `browser.fingerprintPlatform` и `browser.fingerprintOptions` игнорируются, один раз пишется предупреждение (JS-отпечаток работает). Подробнее: [docs/configuration.md](../docs/configuration.md#движки-браузера).

Бинарник cloakbrowser ищется и скачивается пакетом `internal/cloak` с переменными окружения
`CLOAKBROWSER_BINARY_PATH`, `CLOAKBROWSER_VERSION` и `CLOAKBROWSER_CACHE_DIR` (по умолчанию `~/.cloakbrowser`). Загрузка проверяется
по подписанному Ed25519 файлу SHA256SUMS до распаковки.
Скачивается бесплатная сборка 146; рекомендуется clearcote.

## Особенности поведения

- Regex в условиях сценариев (`urlMatches`, `matches`) - это Go `regexp` (RE2): без lookahead и обратных ссылок.
- Локатор `text` приближает Playwright `get_by_text`: подстрока без учёта регистра, с нормализацией пробелов.
- Перед click, fill и подобными действиями проверяется только, что элемент в DOM и виден (не stable, не enabled, не receives events).
- `fingerprint.json` разбирается со строгой типизацией и без лишних ключей; неверный файл логируется и создаётся заново.
- Прокси-релей маскирует пароль в логах (`***`).
- Имя профиля - буквы, цифры, пробел, `.`, `_`, `-`, до 64 символов, без точки в начале; проверяется везде, где принимается профиль.
- Прокси профиля хранится открытым текстом в `<profiles.dir>/<name>/profile.json` (права 0600); `--proxy` и `session.proxy` важнее него, `--proxy none` отключает все прокси.
- `profile cookies` запускает профиль в headless-браузере, поэтому профиль должен быть свободен; сессионные cookies импортируются постоянными на 30 дней. Cookies профиля, перенесённого между операционными системами, могут не расшифроваться (не проверялось).
- GeoIP-запрос идёт через заданный URL прокси; переменные окружения прокси (включая `ALL_PROXY`) тогда игнорируются.
- Скачивание браузера падает после 60 с без поступающих данных (таймаут простоя).

## Переход с Python-версии

- Команды, ключи конфигурации, переменные окружения и форматы результатов те же, что в 0.9.x.
- Движок `patchright` удалён: `browser.engine: patchright` возвращает понятную ошибку конфигурации. Выберите `clearcote`, `chrome`, `fingerprint-chromium` или `cloakbrowser`.
- Движок по умолчанию - `clearcote` (на macOS `chrome`); выполните `autobrowser install`, чтобы скачать браузер.
- Python-бинарники из релизов обновляются до Go-бинарника командой `autobrowser update`; установки через uvx или pip не обновляются: скачайте бинарник из Releases.
- Подробности: [docs/releases.md](../docs/releases.md#переход-с-09x).

## Прототип (go/cmd/cdpprobe)

Исходный одноразовый эксперимент теперь лежит в `go/cmd/cdpprobe`. Пути ниже указаны относительно него.

Одноразовый прототип: статический бинарник на Go (go-rod, чистый CDP, без Node)
управляет Chromium из cloakbrowser. Вопрос: проходит ли он проверки на ботов?

### Сборка и запуск

```bash
cd cmd/cdpprobe
CGO_ENABLED=0 go build -ldflags="-s -w" -o go-cdp .
./run.sh out-win -platform windows          # все сайты, один вариант
./run.sh out-x -url https://example.com/    # один URL
./runall.sh                                 # 4 варианта: windows/linux x stealth вкл/выкл
./cfloop.sh                                 # только Cloudflare, по 3 прогона на вариант
```

`run.sh` монтирует бинарник в `parsers-autobrowser:latest` и запускает от пользователя хоста.
Флаги: `-bin -platform windows|linux -headless -stealth -out -url -runtime-enable`.
По каждому сайту сохраняются `<name>.png` (вся страница), `<name>.html`, `<name>.json`
(итоговый URL, заголовок, `navigator.webdriver`, UA, результат Cloudflare).

Флаги запуска: стандартные флаги rod без `--enable-automation`, плюс
`--fingerprint=<случайное> --fingerprint-platform=<платформа>`. `--no-sandbox` добавляется по
`browser.sandbox` (`AUTOBROWSER_BROWSER_SANDBOX`, по умолчанию `true`): один раз при `false`, всегда под root.

### Результаты (2026-11-22, headless, в Docker)

| Сайт | windows | linux | windows + stealth | linux + stealth |
|---|---|---|---|---|
| browserscan bot-detection (вкл. CDP) | Normal | Normal | Normal | Normal |
| BotD | не бот | не бот | не бот | не бот |
| creepjs headless / stealth | 0% / 0% | 0% / 0% | 0% / 80% | 0% / 80% |
| creepjs like-headless | 25% | 44% | 25% | 44% |
| navigator.webdriver | false | false | false | false |
| sannysoft | ERR_TIMED_OUT | ERR_TIMED_OUT | ERR_TIMED_OUT | ERR_TIMED_OUT |
| areyouheadless | сайт отдаёт 502 | 502 | 502 | 502 |
| criptonoticias (Cloudflare), прошёл/прогонов | 4/4 | 3/4 | 3/4 | 1/4 |

Замечания:

- sannysoft не открылся (проблема сайта или сети). areyouheadless отдаёт nginx 502.
- go-rod/stealth вредит: creepjs его видит (`hasIframeProxy`), Cloudflare блокирует чаще.
  Незаметность даёт сам бинарник cloakbrowser, а не клиент.
- Блокировки Cloudflare заканчиваются на чекбоксе Turnstile; один клик
  по виджету за 30 с не помог.
- rod по умолчанию эмулирует устройство (Mac, UA Chrome/114) на каждой странице. Это нужно
  отключать через `NoDefaultDevice()`, иначе UA противоречит отпечатку.

### Риск Runtime.enable

go-rod не вызывает `Runtime.enable` явно (использует `Page.enable`, `DOM.enable`,
`Runtime.evaluate`/`callFunctionOn`). Проверка CDP на browserscan показала Normal.
Встроенная ловушка (getter `stack` у Error + `console.debug`) показала «не обнаружено»
даже с `-runtime-enable`, то есть на Chrome 146 она не работает и ничего не доказывает.
Поэтому риск **не проверен**, известно только «browserscan не обнаружил».

### Размер и запуск

| | go-cdp |
|---|---|
| размер бинарника | 11 МБ |
| `-h` / `--help` | 0,004 с |

Запуск Chromium через go-rod: ~110 мс до готового CDP-соединения.
