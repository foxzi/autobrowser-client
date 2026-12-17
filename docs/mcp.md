# MCP server / MCP-сервер

## English

`autobrowser mcp` runs a Model Context Protocol server over stdio. An AI agent (Claude Code, Claude Desktop, Cursor and others) gets a stealth browser as a set of `browser_*` tools.

### Install: Go binary (recommended)

Each release has the Go binary `autobrowser-go-<os>-<arch>[.exe]` (`linux-amd64`, `linux-arm64`, `darwin-arm64`, `windows-amd64`, each with a `.sha256`). Download it from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), make it executable and use its full path as the MCP command:

```bash
curl -fL https://github.com/foxzi/autobrowser-client/releases/latest/download/autobrowser-go-linux-amd64 -o ~/.local/bin/autobrowser
chmod +x ~/.local/bin/autobrowser
~/.local/bin/autobrowser install
claude mcp add autobrowser -- ~/.local/bin/autobrowser mcp
```

Default engines: `clearcote` on Linux and Windows (downloaded by `autobrowser install` into `~/.autobrowser/browsers/`), `chrome` on macOS (the system Google Chrome, which must be installed; `autobrowser install` only prints the found path, see [configuration.md](configuration.md#browser-engines)). `patchright` is not supported in Go. Set `AUTOBROWSER_BROWSER_ENGINE` to choose `fingerprint-chromium` or `cloakbrowser` (the Chromium of cloakbrowser goes to `~/.cloakbrowser`). Step-by-step guide for an agent: [install-agent.md](install-agent.md). Small behaviour differences from Python are listed in [go/README.md](../go/README.md#known-differences).

The Python version below is deprecated: the last full Python release is 0.9.0, removal is planned for 1.0.0.

### Install: Python binary (legacy, deprecated)

Each release also has a self-contained Python `autobrowser` executable for Linux (amd64, arm64), macOS (arm64) and Windows (amd64): Python and dependencies are inside. Download it from [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), make it executable and use its full path as the MCP command:

```bash
curl -fL https://github.com/foxzi/autobrowser-client/releases/latest/download/autobrowser-linux-amd64 -o ~/.local/bin/autobrowser
chmod +x ~/.local/bin/autobrowser
AUTOBROWSER_BROWSER_ENGINE=clearcote ~/.local/bin/autobrowser install
claude mcp add autobrowser -e AUTOBROWSER_BROWSER_ENGINE=clearcote -- ~/.local/bin/autobrowser mcp
```

The binary unpacks itself into a temporary directory on every start, so the first response takes a few seconds.

To build it yourself: `python/scripts/build-binary.sh` (needs Python 3.11+, result in `python/dist/autobrowser`).

### Install: uv (legacy, deprecated)

You only need [uv](https://docs.astral.sh/uv/getting-started/installation/). uv downloads Python and all dependencies by itself, isolated from the system.

The recommended engine is clearcote (Linux and Windows). It downloads its own Chromium build into `~/.autobrowser/browsers/` on the first start (sha256-verified), with no root and no extra steps. It has no macOS build: on macOS use the Go binary, whose default engine there is chrome (the system Google Chrome). cloakbrowser is not recommended any more: since cloakbrowser 0.8.1 its browser download needs a license key.

`browser.geoip` in the Python build uses `cloakbrowser.geoip`: with uv add the extra, `autobrowser-client[cloak] @ git+...` (the package installs without a license key; the release binaries already include it).

Claude Code:

```bash
claude mcp add autobrowser \
  -e AUTOBROWSER_BROWSER_ENGINE=clearcote \
  -- uvx --from "autobrowser-client @ git+https://github.com/foxzi/autobrowser-client#subdirectory=python" autobrowser mcp
```

Any client with a JSON config (`mcpServers`):

```json
{
  "mcpServers": {
    "autobrowser": {
      "command": "uvx",
      "args": [
        "--from", "autobrowser-client @ git+https://github.com/foxzi/autobrowser-client#subdirectory=python",
        "autobrowser", "mcp"
      ],
      "env": {"AUTOBROWSER_BROWSER_ENGINE": "clearcote"}
    }
  }
}
```

To pin a release, add the tag to the URL: `git+https://github.com/foxzi/autobrowser-client@v0.6.0#subdirectory=python`. See [releases.md](releases.md).

The first start downloads dependencies and the browser, which takes about a minute. To do it in advance, run the same `uvx --from ... autobrowser install` command with the same environment.

The patchright engine (the default of the Python version when `AUTOBROWSER_BROWSER_ENGINE` is not set) needs Google Chrome. On macOS the recommended setup is the Go binary with engine chrome. Install it yourself, or run `autobrowser install`, which on Linux installs a system package and may ask for sudo.

### Options

```
autobrowser mcp [--headless/--headed] [--profile NAME] [--proxy socks5://user:pass@host:port] [--config FILE]
```

- `--headed` shows the browser window. It is also needed for a few Cloudflare-protected sites.
- `--profile` keeps cookies and storage between runs in `.profiles/NAME`. The path is relative to the working directory, and `AUTOBROWSER_PROFILE_DIR` changes it.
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
| `browser_wait_for` | wait for text to appear or disappear |
| `browser_get_text` | visible page text, or the text of one element (`target`/`by`) |
| `browser_scroll` | scroll by mouse wheel (`delta_x`, `delta_y`) or scroll an element (`target`/`by`) into view |
| `browser_cookies` | get, set or clear the browser cookies |
| `browser_tabs` | list / new / close tabs |
| `browser_logs` | console (browser-level messages only, no page `console.log`), network and dialogs log |
| `browser_handle_dialogs` | accept or dismiss alert/confirm/prompt |
| `browser_solve_challenge` | wait through a Cloudflare challenge |
| `browser_run_script` | run a multi-step YAML scenario in one call |
| `browser_close` | close the browser |

Element tools take `target` and `by`. By default `target` is a ref from the latest snapshot (`e12`). With `by` set to `css`, `xpath`, `text`, `id`, `name`, `class` or `attribute` it is a locator value.

`browser_snapshot` and `browser_get_text` also take `max_chars`: the whole output is cut to that many characters and ends with `... [truncated, N more chars]`. With `target`, `browser_snapshot` returns only that element's subtree (its refs work for clicking) and `browser_get_text` its text.

`browser_scroll` scrolls with the mouse wheel by `delta_x` / `delta_y` pixels (positive `delta_y` scrolls down), or, if `target` is set, scrolls that element into view. It returns the same JSON as other actions: `{"pageId", "url", "title"}`.

`browser_cookies` takes `action` (`get`, default; `set`; `clear`). `urls` limits the returned cookies to those that affect the URLs. `set` needs `cookies`, a list as in Playwright `add_cookies` (`name`, `value`, and `url` or `domain` + `path`; optional `expires`, `httpOnly`, `secure`, `sameSite`); without it the tool returns the error `cookies is required to set cookies`. `clear` removes all cookies, or only those matching `name`, `domain`, `path`. Every action returns the cookies after it as a JSON list (Playwright `context.cookies()` format).

Failures come back as tool errors with the browser's message, for example a timeout while waiting for an element.

#### `browser_run_script`

Runs a scenario (see [`scripts.md`](scripts.md)) on the current browser: variables, `if`/`try`/`forEach`/`while`, retries, `assert`, `extract` in one call instead of many tool calls. Parameters:

- `script` - scenario as YAML text (JSON also works), or `file` - path of a scenario file; exactly one of them;
- `vars` - string variables that override the scenario `vars`;
- `page_id` - tab to start on (default: the first tab).

The scenario `session` block is ignored: the run uses the current MCP session. `include` paths are relative to the file's directory, or to the working directory for inline `script`. The result is JSON `{success, steps, vars}`; a failed step gives `success: false` with the error in `steps`, an invalid scenario is a tool error.

### Skill

[`python/skills/autobrowser/SKILL.md`](../python/skills/autobrowser/SKILL.md) teaches the agent how to use the tools: the snapshot/ref loop, waits, Cloudflare handling, tabs, dialogs and safety rules. It is built into the binary and the package: `autobrowser install-skill` writes it to `~/.claude/skills/autobrowser/SKILL.md`, `--dir <path>` picks another skills directory. Without autobrowser installed, for Claude Code:

```bash
mkdir -p ~/.claude/skills/autobrowser
curl -fsSL https://raw.githubusercontent.com/foxzi/autobrowser-client/main/python/skills/autobrowser/SKILL.md \
  -o ~/.claude/skills/autobrowser/SKILL.md
```

or copy the `python/skills/autobrowser` folder to `.claude/skills/` of a project. Other agents can take the file as a system prompt or rules file.

### Updates

The binary updates itself. `autobrowser mcp` and `autobrowser serve` check the latest GitHub release at most once a day in the background; a newer binary is downloaded, verified against its `.sha256` and put in place of the current one. It takes effect on the next start. Log lines go to stderr. `autobrowser update` updates right away, `autobrowser update --check` only reports. Set `AUTOBROWSER_NO_AUTO_UPDATE=1` to turn the background check off. A Go binary updates itself from the `autobrowser-go-*` assets. A pip/uv install is not updated this way: upgrade the package instead.

### Security

The agent controls a real browser. `browser_file_upload` can read any local file the server process can read, and `browser_evaluate` runs arbitrary JS in the page. Connect the server only to agents you trust.

## Русский

`autobrowser mcp` запускает сервер Model Context Protocol через stdio. AI-агент (Claude Code, Claude Desktop, Cursor и другие) получает стелс-браузер в виде набора инструментов `browser_*`.

### Установка: Go-бинарь (рекомендуется)

В каждом релизе есть Go-бинарь `autobrowser-go-<os>-<arch>[.exe]` (`linux-amd64`, `linux-arm64`, `darwin-arm64`, `windows-amd64`, к каждому `.sha256`). Скачайте его со страницы [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), сделайте исполняемым и укажите полный путь как команду MCP:

```bash
curl -fL https://github.com/foxzi/autobrowser-client/releases/latest/download/autobrowser-go-linux-amd64 -o ~/.local/bin/autobrowser
chmod +x ~/.local/bin/autobrowser
~/.local/bin/autobrowser install
claude mcp add autobrowser -- ~/.local/bin/autobrowser mcp
```

Движки по умолчанию: `clearcote` на Linux и Windows (скачивается `autobrowser install` в `~/.autobrowser/browsers/`), `chrome` на macOS (системный Google Chrome, он должен быть установлен; `autobrowser install` только выводит найденный путь, см. [configuration.md](configuration.md#движки-браузера)). `patchright` в Go не поддерживается. Чтобы выбрать `fingerprint-chromium` или `cloakbrowser`, задайте `AUTOBROWSER_BROWSER_ENGINE` (Chromium cloakbrowser попадает в `~/.cloakbrowser`). Пошаговая инструкция для агента: [install-agent.md](install-agent.md). Небольшие отличия в поведении от Python перечислены в [go/README.ru.md](../go/README.ru.md#известные-отличия).

Python-версия ниже устарела (deprecated): последний полноценный Python-релиз - 0.9.0, удаление запланировано в 1.0.0.

### Установка: Python-бинарь (legacy, deprecated)

В каждом релизе есть также самодостаточный Python-файл `autobrowser` `autobrowser` для Linux (amd64, arm64), macOS (arm64) и Windows (amd64): Python и зависимости внутри. Скачайте его со страницы [Releases](https://github.com/foxzi/autobrowser-client/releases/latest), сделайте исполняемым и укажите полный путь как команду MCP:

```bash
curl -fL https://github.com/foxzi/autobrowser-client/releases/latest/download/autobrowser-linux-amd64 -o ~/.local/bin/autobrowser
chmod +x ~/.local/bin/autobrowser
AUTOBROWSER_BROWSER_ENGINE=clearcote ~/.local/bin/autobrowser install
claude mcp add autobrowser -e AUTOBROWSER_BROWSER_ENGINE=clearcote -- ~/.local/bin/autobrowser mcp
```

Бинарь при каждом запуске распаковывается во временный каталог, поэтому первый ответ занимает несколько секунд.

Собрать самому: `python/scripts/build-binary.sh` (нужен Python 3.11+, результат в `python/dist/autobrowser`).

### Установка: uv (legacy, deprecated)

Нужен только [uv](https://docs.astral.sh/uv/getting-started/installation/). Он сам скачает Python и все зависимости и изолирует их от системы.

Рекомендуемый движок: clearcote (Linux и Windows). При первом запуске он сам скачивает свою сборку Chromium в `~/.autobrowser/browsers/` (с проверкой sha256), без root и без дополнительных шагов. Сборки под macOS у него нет: на macOS используйте Go-бинарник, там движок по умолчанию chrome (системный Google Chrome). cloakbrowser больше не рекомендуется: начиная с cloakbrowser 0.8.1 скачивание его браузера требует лицензионный ключ.

`browser.geoip` в Python-версии использует `cloakbrowser.geoip`: при установке через uv добавьте extra, `autobrowser-client[cloak] @ git+...` (пакет ставится без лицензионного ключа; релизные бинари уже содержат его).

Claude Code:

```bash
claude mcp add autobrowser \
  -e AUTOBROWSER_BROWSER_ENGINE=clearcote \
  -- uvx --from "autobrowser-client @ git+https://github.com/foxzi/autobrowser-client#subdirectory=python" autobrowser mcp
```

Любой клиент с JSON-конфигом (`mcpServers`):

```json
{
  "mcpServers": {
    "autobrowser": {
      "command": "uvx",
      "args": [
        "--from", "autobrowser-client @ git+https://github.com/foxzi/autobrowser-client#subdirectory=python",
        "autobrowser", "mcp"
      ],
      "env": {"AUTOBROWSER_BROWSER_ENGINE": "clearcote"}
    }
  }
}
```

Чтобы зафиксировать релиз, добавьте тег к URL: `git+https://github.com/foxzi/autobrowser-client@v0.6.0#subdirectory=python`. Подробнее в [releases.md](releases.md).

Первый запуск скачивает зависимости и браузер, это занимает около минуты. Чтобы сделать это заранее, выполните ту же команду `uvx --from ... autobrowser install` с теми же переменными окружения.

Движку patchright (по умолчанию в Python-версии, если `AUTOBROWSER_BROWSER_ENGINE` не задан) нужен Google Chrome. На macOS рекомендуется Go-бинарник с движком chrome. Установите его сами или выполните `autobrowser install`: на Linux команда ставит системный пакет и может запросить sudo.

### Параметры

```
autobrowser mcp [--headless/--headed] [--profile NAME] [--proxy socks5://user:pass@host:port] [--config FILE]
```

- `--headed` показывает окно браузера. Это нужно и для некоторых сайтов за Cloudflare.
- `--profile` сохраняет cookies и storage между запусками в `.profiles/NAME`. Путь считается от рабочей директории, изменить его можно через `AUTOBROWSER_PROFILE_DIR`.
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
| `browser_wait_for` | дождаться появления или исчезновения текста |
| `browser_get_text` | видимый текст страницы или текст одного элемента (`target`/`by`) |
| `browser_scroll` | прокрутка колесом мыши (`delta_x`, `delta_y`) или прокрутка элемента (`target`/`by`) в область видимости |
| `browser_cookies` | получить, установить или удалить cookies браузера |
| `browser_tabs` | список, новая вкладка, закрыть вкладку |
| `browser_logs` | журнал консоли (только сообщения браузера, без `console.log` страницы), сети и диалогов |
| `browser_handle_dialogs` | принимать или отклонять alert/confirm/prompt |
| `browser_solve_challenge` | дождаться прохождения проверки Cloudflare |
| `browser_run_script` | выполнить многошаговый YAML-сценарий одним вызовом |
| `browser_close` | закрыть браузер |

Инструменты для элементов принимают `target` и `by`. По умолчанию `target` — это ref из последнего snapshot (`e12`). Если `by` равен `css`, `xpath`, `text`, `id`, `name`, `class` или `attribute`, то `target` — значение локатора.

`browser_snapshot` и `browser_get_text` также принимают `max_chars`: весь вывод обрезается до этого числа символов и заканчивается `... [truncated, N more chars]`. С `target` `browser_snapshot` возвращает только поддерево этого элемента (его ref подходят для клика), а `browser_get_text` — его текст.

`browser_scroll` прокручивает колесом мыши на `delta_x` / `delta_y` пикселей (положительный `delta_y` — вниз) или, если задан `target`, прокручивает этот элемент в область видимости. Возвращает тот же JSON, что и другие действия: `{"pageId", "url", "title"}`.

`browser_cookies` принимает `action` (`get` по умолчанию, `set`, `clear`). `urls` ограничивает возвращаемые cookies теми, что относятся к этим URL. Для `set` нужен `cookies` — список как в Playwright `add_cookies` (`name`, `value`, и `url` либо `domain` + `path`; необязательно `expires`, `httpOnly`, `secure`, `sameSite`); без него инструмент вернёт ошибку `cookies is required to set cookies`. `clear` удаляет все cookies или только подходящие по `name`, `domain`, `path`. Каждое действие возвращает cookies после него в виде JSON-списка (формат Playwright `context.cookies()`).

Ошибки возвращаются как ошибки инструмента с сообщением браузера, например таймаут ожидания элемента.

#### `browser_run_script`

Выполняет сценарий (см. [`scripts.md`](scripts.md)) в текущем браузере: переменные, `if`/`try`/`forEach`/`while`, повторы, `assert`, `extract` одним вызовом вместо множества вызовов инструментов. Параметры:

- `script` - сценарий текстом YAML (JSON тоже подходит) или `file` - путь к файлу сценария; ровно один из них;
- `vars` - строковые переменные, переопределяют `vars` сценария;
- `page_id` - вкладка для старта (по умолчанию первая).

Блок `session` сценария игнорируется: используется текущая MCP-сессия. Пути `include` задаются относительно каталога файла, а для встроенного `script` - относительно рабочего каталога. Результат - JSON `{success, steps, vars}`; упавший шаг даёт `success: false` с ошибкой в `steps`, некорректный сценарий - ошибка инструмента.

### Skill

[`python/skills/autobrowser/SKILL.md`](../python/skills/autobrowser/SKILL.md) объясняет агенту, как пользоваться инструментами: цикл snapshot/ref, ожидания, Cloudflare, вкладки, диалоги и правила безопасности. Он встроен в бинарь и пакет: `autobrowser install-skill` записывает его в `~/.claude/skills/autobrowser/SKILL.md`, `--dir <путь>` задаёт другую папку skills. Без установленного autobrowser, для Claude Code:

```bash
mkdir -p ~/.claude/skills/autobrowser
curl -fsSL https://raw.githubusercontent.com/foxzi/autobrowser-client/main/python/skills/autobrowser/SKILL.md \
  -o ~/.claude/skills/autobrowser/SKILL.md
```

или скопируйте папку `python/skills/autobrowser` в `.claude/skills/` проекта. Другим агентам файл можно подключить как системный промпт или файл правил.

### Обновления

Бинарь обновляется сам. `autobrowser mcp` и `autobrowser serve` не чаще раза в сутки в фоне проверяют последний релиз на GitHub; новый бинарь скачивается, сверяется с `.sha256` и заменяет текущий. Новая версия заработает при следующем запуске. Сообщения идут в stderr. `autobrowser update` обновляет сразу, `autobrowser update --check` только сообщает о новой версии. `AUTOBROWSER_NO_AUTO_UPDATE=1` отключает фоновую проверку. Go-бинарь обновляется из ассетов `autobrowser-go-*`. Установка через pip/uv так не обновляется: обновляйте пакет.

### Безопасность

Агент управляет настоящим браузером. `browser_file_upload` может прочитать любой локальный файл, доступный процессу сервера, а `browser_evaluate` выполняет произвольный JS на странице. Подключайте сервер только к агентам, которым доверяете.
