# MCP server / MCP-сервер

## English

`autobrowser mcp` runs a Model Context Protocol server over stdio. An AI agent (Claude Code, Claude Desktop, Cursor and others) gets a stealth browser as a set of `browser_*` tools.

### Install: Go binary (recommended)

Each release has the Go binary `autobrowser-<os>-<arch>[.exe]` (`linux-amd64`, `linux-arm64`, `darwin-arm64`, `windows-amd64`, each with a `.sha256`). Download it from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), make it executable and use its full path as the MCP command:

```bash
curl -fL https://github.com/foxzi/autobrowser-client/releases/latest/download/autobrowser-linux-amd64 -o ~/.local/bin/autobrowser
chmod +x ~/.local/bin/autobrowser
~/.local/bin/autobrowser install
claude mcp add autobrowser -- ~/.local/bin/autobrowser mcp
```

Default engines: `clearcote` on Linux and Windows (downloaded by `autobrowser install` into `~/.autobrowser/browsers/`), `chrome` on macOS (the system Google Chrome, which must be installed; `autobrowser install` only prints the found path, see [configuration.md](configuration.md#browser-engines)). `patchright` is removed: see [releases.md](releases.md#migrating-from-09x). Set `AUTOBROWSER_BROWSER_ENGINE` to choose `fingerprint-chromium` or `cloakbrowser` (the Chromium of cloakbrowser goes to `~/.cloakbrowser`). Step-by-step guide for an agent: [install-agent.md](install-agent.md).

### Options

```
autobrowser mcp [--headless/--headed] [--profile NAME] [--proxy socks5://user:pass@host:port] [--config FILE]
```

- `--headed` shows the browser window. It is also needed for a few Cloudflare-protected sites.
- `--profile` keeps cookies and storage between runs in `.profiles/NAME`. The path is relative to the working directory, and `AUTOBROWSER_PROFILE_DIR` changes it. The name follows the rules in [`profiles.md`](profiles.md#profile-names); the agent can change the profile later with `browser_profile_switch`.
- `--proxy` sets the proxy of the browser. It beats the proxy stored in the profile (`autobrowser profile proxy set`), which in turn beats the proxy of the config; `--proxy none` turns every proxy off. Without `--proxy` the proxy of the current profile is used, also after `browser_profile_switch`.
- Every setting from [`configuration.md`](configuration.md) also works as an environment variable in the `env` block.

### Tools

There is one browser per server process. It starts on the first call and closes with the server. `page_id` is optional everywhere and defaults to the first tab.

| Tool | Purpose |
|---|---|
| `browser_navigate` | open a URL |
| `browser_history` | back / forward / reload |
| `browser_snapshot` | accessibility tree with `[ref=eN]` marks; `target`/`by` limit it to one element's subtree |
| `browser_screenshot` | PNG of the viewport, the full page or one element |
| `browser_click`, `browser_hover` | act on an element |
| `browser_type` | fill an input, with optional Enter |
| `browser_press_key` | press a key |
| `browser_select_option` | choose in a `<select>` |
| `browser_file_upload` | attach local files |
| `browser_evaluate` | run JS in the page |
| `browser_download` | download a file by `url`, or by clicking `target` |
| `browser_save_media` | save page images, video and audio to a directory |
| `browser_capture_start` | start recording response bodies of the tab |
| `browser_capture_get` | return the recorded response bodies |
| `browser_capture_stop` | stop recording and drop the bodies |
| `browser_wait_for` | wait for text to appear or disappear |
| `browser_get_text` | visible page text, or the text of one element (`target`/`by`) |
| `browser_scroll` | scroll by mouse wheel (`delta_x`, `delta_y`) or scroll an element (`target`/`by`) into view |
| `browser_cookies` | get, set or clear the browser cookies |
| `browser_tabs` | list / new / close tabs |
| `browser_logs` | console (browser-level messages only, no page `console.log`), network and dialogs log |
| `browser_handle_dialogs` | accept or dismiss alert/confirm/prompt |
| `browser_solve_challenge` | wait through a Cloudflare challenge |
| `browser_run_script` | run a multi-step YAML scenario in one call |
| `browser_profile_list` | list profiles and the current one |
| `browser_profile_switch` | restart the browser on another profile (`profile`, `create`) |
| `browser_profile_proxy` | get, set, clear or test the proxy of a profile (`action`, `profile`, `proxy`) |
| `browser_close` | close the browser |

Element tools take `target` and `by`. By default `target` is a ref from the latest snapshot (`e12`). With `by` set to `css`, `xpath`, `text`, `id`, `name`, `class` or `attribute` it is a locator value.

`browser_snapshot` and `browser_get_text` also take `max_chars`: the whole output is cut to that many characters and ends with `... [truncated, N more chars]`. With `target`, `browser_snapshot` returns only that element's subtree (its refs work for clicking) and `browser_get_text` its text.

`browser_scroll` scrolls with the mouse wheel by `delta_x` / `delta_y` pixels (positive `delta_y` scrolls down), or, if `target` is set, scrolls that element into view. It returns the same JSON as other actions: `{"pageId", "url", "title"}`.

`browser_cookies` takes `action` (`get`, default; `set`; `clear`). `urls` limits the returned cookies to those that affect the URLs. `set` needs `cookies`, a list as in Playwright `add_cookies` (`name`, `value`, and `url` or `domain` + `path`; optional `expires`, `httpOnly`, `secure`, `sameSite`); without it the tool returns the error `cookies is required to set cookies`. `clear` removes all cookies, or only those matching `name`, `domain`, `path`. Every action returns the cookies after it as a JSON list (Playwright `context.cookies()` format).

`browser_download` takes exactly one of `url` or `target` (an element ref, or a locator with `by`, default `ref`; it is clicked and the browser download is awaited), plus `dir` (default `downloads`), `file` (exact output file), `max_bytes` (default none; a larger file is removed and the call fails with `larger than maxBytes N`), `timeout_ms`, `page_id`. Paths are relative to the MCP server working directory. It returns `{"file", "bytes", "url", "mimeType"}`. Rules: [scripts.md](scripts.md).

`browser_save_media` takes `selector` (CSS; default `img, video, audio` when `types` is not set), `types` (network log resource types, e.g. `image`, `media`), `pattern` (regex for URLs), `dir` (default `media`), `limit` (default 100), `max_bytes`, `page_id`. It returns `{"saved": [{"url", "file", "bytes", "mimeType"}], "skipped": [{"url", "reason"}]}`. Rules: [scripts.md](scripts.md).

`browser_capture_start` takes `pattern` (regex for response URLs), `types` (resource types, e.g. `xhr`, `fetch`), `limit` (default 100), `max_bytes` (default 1048576), `page_id`; call it before the action that triggers the requests. `browser_capture_get` takes `dir` (also write the bodies to files), `clear` (default false), `page_id` and returns the JSON list `[{"url", "method", "status", "resourceType", "mimeType", "body", "base64", "truncated", "file"}]`. `browser_capture_stop` takes `page_id`. Rules: [scripts.md](scripts.md).

Failures come back as tool errors with the browser's message, for example a timeout while waiting for an element.

#### Profiles

`browser_profile_list` takes no arguments and returns `{"current": "name" | null, "profiles": [{"name", "path", "sizeBytes", "lockedBy", "extensions", "proxy", "modified"}]}`; `current` is the `--profile` of the server or the last switch, `null` without a profile.

`browser_profile_switch` takes `profile` (required) and `create` (default false). It closes the current browser (tabs and state are lost, as in `browser_close`), then starts a new one on that profile right away, so a profile used by another process fails the call with `BROWSER_START_FAILED` (`locked by PID N`) and not the next tool. A missing profile gives `PROFILE_NOT_FOUND` unless `create` is true; an invalid name gives `INVALID_ARGUMENT`. If the start fails, the previous profile stays current and the browser stays closed (the next tool starts it as usual). If the profile is already current and the browser runs, nothing restarts and the result has a `note`. It returns `{"profile", "previous", "created", "pages"}`. Create, rename, copy, delete, clear, export and import profiles, and import or export their cookies, with the CLI: `autobrowser profile create|list|info|rename|copy|delete|clear|export|import|cookies|proxy` (see [`profiles.md`](profiles.md)).

`browser_profile_proxy` takes `action` (required: `get`, `set`, `clear` or `test`), `profile` (default: the current profile; an error when there is none) and `proxy` (the URL for `set`: socks5, socks5h or http). Results show the proxy with the password hidden, and `browser_profile_list` shows it in each entry. `test` returns `{"success", "profile", "proxy", "ip", "country", "timezone", "latencyMs"}`. The proxy is applied when a session starts, and the running session locks its profile: `set` and `clear` on the current profile fail with `PROFILE_LOCKED` until you call `browser_close` (or `browser_profile_switch` to another profile); the next tool call starts the browser with the new proxy.

#### `browser_run_script`

Runs a scenario (see [`scripts.md`](scripts.md)) on the current browser: variables, `if`/`try`/`forEach`/`while`, retries, `assert`, `extract` in one call instead of many tool calls. Parameters:

- `script` - scenario as YAML text (JSON also works), or `file` - path of a scenario file; exactly one of them;
- `vars` - string variables that override the scenario `vars`;
- `page_id` - tab to start on (default: the first tab).

The scenario `session` block is ignored: the run uses the current MCP session. `include` paths are relative to the file's directory, or to the working directory for inline `script`. The result is JSON `{success, steps, vars}`; a failed step gives `success: false` with the error in `steps`, an invalid scenario is a tool error.

### Skill

[`go/internal/cli/skill/SKILL.md`](../go/internal/cli/skill/SKILL.md) teaches the agent how to use the tools: the snapshot/ref loop, waits, Cloudflare handling, tabs, dialogs and safety rules. It is built into the binary: `autobrowser install-skill` writes it to `~/.claude/skills/autobrowser/SKILL.md`, `--dir <path>` picks another skills directory. Without autobrowser installed, for Claude Code:

```bash
mkdir -p ~/.claude/skills/autobrowser
curl -fsSL https://raw.githubusercontent.com/foxzi/autobrowser-client/main/go/internal/cli/skill/SKILL.md \
  -o ~/.claude/skills/autobrowser/SKILL.md
```

or copy that file to `.claude/skills/autobrowser/` of a project. Other agents can take the file as a system prompt or rules file.

### Updates

The binary updates itself. `autobrowser mcp` and `autobrowser serve` check the latest GitHub release at most once a day in the background; a newer binary is downloaded, verified against its `.sha256` and put in place of the current one. It takes effect on the next start. Log lines go to stderr. `autobrowser update` updates right away, `autobrowser update --check` only reports. Set `AUTOBROWSER_NO_AUTO_UPDATE=1` to turn the background check off. The binary updates itself from the `autobrowser-<os>-<arch>` release assets.

### Security

The agent controls a real browser. `browser_file_upload` can read any local file the server process can read, and `browser_evaluate` runs arbitrary JS in the page. Connect the server only to agents you trust.

## Русский

`autobrowser mcp` запускает сервер Model Context Protocol через stdio. AI-агент (Claude Code, Claude Desktop, Cursor и другие) получает стелс-браузер в виде набора инструментов `browser_*`.

### Установка: Go-бинарь (рекомендуется)

В каждом релизе есть Go-бинарь `autobrowser-<os>-<arch>[.exe]` (`linux-amd64`, `linux-arm64`, `darwin-arm64`, `windows-amd64`, к каждому `.sha256`). Скачайте его со страницы [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), сделайте исполняемым и укажите полный путь как команду MCP:

```bash
curl -fL https://github.com/foxzi/autobrowser-client/releases/latest/download/autobrowser-linux-amd64 -o ~/.local/bin/autobrowser
chmod +x ~/.local/bin/autobrowser
~/.local/bin/autobrowser install
claude mcp add autobrowser -- ~/.local/bin/autobrowser mcp
```

Движки по умолчанию: `clearcote` на Linux и Windows (скачивается `autobrowser install` в `~/.autobrowser/browsers/`), `chrome` на macOS (системный Google Chrome, он должен быть установлен; `autobrowser install` только выводит найденный путь, см. [configuration.md](configuration.md#движки-браузера)). `patchright` удалён: см. [releases.md](releases.md#переход-с-09x). Чтобы выбрать `fingerprint-chromium` или `cloakbrowser`, задайте `AUTOBROWSER_BROWSER_ENGINE` (Chromium cloakbrowser попадает в `~/.cloakbrowser`). Пошаговая инструкция для агента: [install-agent.md](install-agent.md).

### Параметры

```
autobrowser mcp [--headless/--headed] [--profile NAME] [--proxy socks5://user:pass@host:port] [--config FILE]
```

- `--headed` показывает окно браузера. Это нужно и для некоторых сайтов за Cloudflare.
- `--profile` сохраняет cookies и storage между запусками в `.profiles/NAME`. Путь считается от рабочей директории, изменить его можно через `AUTOBROWSER_PROFILE_DIR`. Имя подчиняется правилам из [`profiles.md`](profiles.md#имена-профилей); позже агент может сменить профиль через `browser_profile_switch`.
- `--proxy` задаёт прокси браузера. Он важнее прокси, сохранённого в профиле (`autobrowser profile proxy set`), а тот важнее прокси из конфига; `--proxy none` отключает все прокси. Без `--proxy` используется прокси текущего профиля, в том числе после `browser_profile_switch`.
- Любую настройку из [`configuration.md`](configuration.md) можно задать переменной окружения в блоке `env`.

### Инструменты

На один процесс сервера приходится один браузер. Он запускается при первом вызове и закрывается вместе с сервером. `page_id` везде необязателен, по умолчанию используется первая вкладка.

| Инструмент | Назначение |
|---|---|
| `browser_navigate` | открыть URL |
| `browser_history` | назад / вперёд / перезагрузка |
| `browser_snapshot` | дерево доступности с метками `[ref=eN]`; `target`/`by` ограничивают его поддеревом одного элемента |
| `browser_screenshot` | PNG области просмотра, всей страницы или элемента |
| `browser_click`, `browser_hover` | действие с элементом |
| `browser_type` | заполнить поле, по желанию нажать Enter |
| `browser_press_key` | нажать клавишу |
| `browser_select_option` | выбрать в `<select>` |
| `browser_file_upload` | прикрепить локальные файлы |
| `browser_evaluate` | выполнить JS на странице |
| `browser_download` | скачать файл по `url` или кликом по `target` |
| `browser_save_media` | сохранить изображения, видео и аудио страницы в каталог |
| `browser_capture_start` | начать запись тел ответов вкладки |
| `browser_capture_get` | вернуть записанные тела ответов |
| `browser_capture_stop` | остановить запись и сбросить тела |
| `browser_wait_for` | дождаться появления или исчезновения текста |
| `browser_get_text` | видимый текст страницы или текст одного элемента (`target`/`by`) |
| `browser_scroll` | прокрутка колесом мыши (`delta_x`, `delta_y`) или прокрутка элемента (`target`/`by`) в область видимости |
| `browser_cookies` | получить, установить или удалить cookies браузера |
| `browser_tabs` | список, новая вкладка, закрыть вкладку |
| `browser_logs` | журнал консоли (только сообщения браузера, без `console.log` страницы), сети и диалогов |
| `browser_handle_dialogs` | принимать или отклонять alert/confirm/prompt |
| `browser_solve_challenge` | дождаться прохождения проверки Cloudflare |
| `browser_run_script` | выполнить многошаговый YAML-сценарий одним вызовом |
| `browser_profile_list` | список профилей и текущий профиль |
| `browser_profile_switch` | перезапустить браузер на другом профиле (`profile`, `create`) |
| `browser_profile_proxy` | показать, задать, удалить или проверить прокси профиля (`action`, `profile`, `proxy`) |
| `browser_close` | закрыть браузер |

Инструменты для элементов принимают `target` и `by`. По умолчанию `target` — это ref из последнего snapshot (`e12`). Если `by` равен `css`, `xpath`, `text`, `id`, `name`, `class` или `attribute`, то `target` — значение локатора.

`browser_snapshot` и `browser_get_text` также принимают `max_chars`: весь вывод обрезается до этого числа символов и заканчивается `... [truncated, N more chars]`. С `target` `browser_snapshot` возвращает только поддерево этого элемента (его ref подходят для клика), а `browser_get_text` — его текст.

`browser_scroll` прокручивает колесом мыши на `delta_x` / `delta_y` пикселей (положительный `delta_y` — вниз) или, если задан `target`, прокручивает этот элемент в область видимости. Возвращает тот же JSON, что и другие действия: `{"pageId", "url", "title"}`.

`browser_cookies` принимает `action` (`get` по умолчанию, `set`, `clear`). `urls` ограничивает возвращаемые cookies теми, что относятся к этим URL. Для `set` нужен `cookies` — список как в Playwright `add_cookies` (`name`, `value`, и `url` либо `domain` + `path`; необязательно `expires`, `httpOnly`, `secure`, `sameSite`); без него инструмент вернёт ошибку `cookies is required to set cookies`. `clear` удаляет все cookies или только подходящие по `name`, `domain`, `path`. Каждое действие возвращает cookies после него в виде JSON-списка (формат Playwright `context.cookies()`).

`browser_download` принимает ровно одно из `url` или `target` (ref элемента или локатор с `by`, по умолчанию `ref`; по нему кликают и ждут скачивание браузером), а также `dir` (по умолчанию `downloads`), `file` (точный файл вывода), `max_bytes` (по умолчанию без ограничения; больший файл удаляется, вызов падает с `larger than maxBytes N`), `timeout_ms`, `page_id`. Пути относительны рабочего каталога MCP-сервера. Возвращает `{"file", "bytes", "url", "mimeType"}`. Правила: [scripts.md](scripts.md).

`browser_save_media` принимает `selector` (CSS; по умолчанию `img, video, audio`, если `types` не задан), `types` (типы ресурсов сетевого лога, например `image`, `media`), `pattern` (regex для URL), `dir` (по умолчанию `media`), `limit` (по умолчанию 100), `max_bytes`, `page_id`. Возвращает `{"saved": [{"url", "file", "bytes", "mimeType"}], "skipped": [{"url", "reason"}]}`. Правила: [scripts.md](scripts.md).

`browser_capture_start` принимает `pattern` (regex для URL ответов), `types` (типы ресурсов, например `xhr`, `fetch`), `limit` (по умолчанию 100), `max_bytes` (по умолчанию 1048576), `page_id`; вызывайте до действия, которое вызывает запросы. `browser_capture_get` принимает `dir` (дополнительно записать тела в файлы), `clear` (по умолчанию false), `page_id` и возвращает JSON-список `[{"url", "method", "status", "resourceType", "mimeType", "body", "base64", "truncated", "file"}]`. `browser_capture_stop` принимает `page_id`. Правила: [scripts.md](scripts.md).

Ошибки возвращаются как ошибки инструмента с сообщением браузера, например таймаут ожидания элемента.

#### Профили

`browser_profile_list` не принимает аргументов и возвращает `{"current": "имя" | null, "profiles": [{"name", "path", "sizeBytes", "lockedBy", "extensions", "proxy", "modified"}]}`; `current` — это `--profile` сервера или последний switch, `null` без профиля.

`browser_profile_switch` принимает `profile` (обязательно) и `create` (по умолчанию false). Он закрывает текущий браузер (вкладки и состояние теряются, как при `browser_close`) и сразу запускает новый на этом профиле, поэтому профиль, занятый другим процессом, даёт ошибку этого вызова `BROWSER_START_FAILED` (`locked by PID N`), а не следующего инструмента. Если профиля нет, будет `PROFILE_NOT_FOUND`, если только `create` не равен true; неверное имя даёт `INVALID_ARGUMENT`. Если запуск не удался, текущим остаётся прежний профиль, а браузер закрыт (следующий инструмент запустит его как обычно). Если профиль уже текущий и браузер работает, перезапуска нет, а в результате есть `note`. Возвращает `{"profile", "previous", "created", "pages"}`. Создавать, переименовывать, копировать, удалять, очищать, экспортировать и импортировать профили, а также импортировать и экспортировать их cookies можно через CLI: `autobrowser profile create|list|info|rename|copy|delete|clear|export|import|cookies|proxy` (см. [`profiles.md`](profiles.md)).

`browser_profile_proxy` принимает `action` (обязательно: `get`, `set`, `clear` или `test`), `profile` (по умолчанию текущий профиль; ошибка, если его нет) и `proxy` (URL для `set`: socks5, socks5h или http). В результатах прокси показан со скрытым паролем, а `browser_profile_list` показывает его в каждой записи. `test` возвращает `{"success", "profile", "proxy", "ip", "country", "timezone", "latencyMs"}`. Прокси применяется при старте сессии, а работающая сессия занимает свой профиль: `set` и `clear` для текущего профиля дают `PROFILE_LOCKED`, пока вы не вызовете `browser_close` (или `browser_profile_switch` на другой профиль); следующий вызов инструмента запустит браузер с новым прокси.

#### `browser_run_script`

Выполняет сценарий (см. [`scripts.md`](scripts.md)) в текущем браузере: переменные, `if`/`try`/`forEach`/`while`, повторы, `assert`, `extract` одним вызовом вместо множества вызовов инструментов. Параметры:

- `script` - сценарий текстом YAML (JSON тоже подходит) или `file` - путь к файлу сценария; ровно один из них;
- `vars` - строковые переменные, переопределяют `vars` сценария;
- `page_id` - вкладка для старта (по умолчанию первая).

Блок `session` сценария игнорируется: используется текущая MCP-сессия. Пути `include` задаются относительно каталога файла, а для встроенного `script` - относительно рабочего каталога. Результат - JSON `{success, steps, vars}`; упавший шаг даёт `success: false` с ошибкой в `steps`, некорректный сценарий - ошибка инструмента.

### Skill

[`go/internal/cli/skill/SKILL.md`](../go/internal/cli/skill/SKILL.md) объясняет агенту, как пользоваться инструментами: цикл snapshot/ref, ожидания, Cloudflare, вкладки, диалоги и правила безопасности. Он встроен в бинарь: `autobrowser install-skill` записывает его в `~/.claude/skills/autobrowser/SKILL.md`, `--dir <путь>` задаёт другую папку skills. Без установленного autobrowser, для Claude Code:

```bash
mkdir -p ~/.claude/skills/autobrowser
curl -fsSL https://raw.githubusercontent.com/foxzi/autobrowser-client/main/go/internal/cli/skill/SKILL.md \
  -o ~/.claude/skills/autobrowser/SKILL.md
```

или скопируйте этот файл в `.claude/skills/autobrowser/` проекта. Другим агентам файл можно подключить как системный промпт или файл правил.

### Обновления

Бинарь обновляется сам. `autobrowser mcp` и `autobrowser serve` не чаще раза в сутки в фоне проверяют последний релиз на GitHub; новый бинарь скачивается, сверяется с `.sha256` и заменяет текущий. Новая версия заработает при следующем запуске. Сообщения идут в stderr. `autobrowser update` обновляет сразу, `autobrowser update --check` только сообщает о новой версии. `AUTOBROWSER_NO_AUTO_UPDATE=1` отключает фоновую проверку. Бинарь обновляется из ассетов релиза `autobrowser-<os>-<arch>`.

### Безопасность

Агент управляет настоящим браузером. `browser_file_upload` может прочитать любой локальный файл, доступный процессу сервера, а `browser_evaluate` выполняет произвольный JS на странице. Подключайте сервер только к агентам, которым доверяете.
