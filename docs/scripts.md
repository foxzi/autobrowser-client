# CLI Scripts / CLI-сценарии

## English

### Purpose

CLI scripts provide a simple declarative way to run browser automation without calling the HTTP API directly and without composing long CLI command lines.

They are intended for simple, repeatable scenarios such as:

- opening one or more pages;
- waiting for page load or DOM state changes;
- finding and interacting with elements;
- collecting page content, cookies, headers, text, or attributes;
- saving results to stdout or a file.

### Supported format

Scripts must be provided as `YAML` or `JSON` files.

Recommended command:

```bash
autobrowser run-script --file scenario.yaml
```

Validation without browser start:

```bash
autobrowser validate-script --file scenario.yaml
```

### Design rules

The script format is intentionally limited:

- declarative structure only (no user-defined functions or embedded code, except the `evaluate` action);
- one ordered list of steps;
- flow control through blocks: `if`, `try`/`catch`/`finally`, `forEach`, `repeat`, `while`, `include` (see "Control blocks").

This keeps the format predictable and easy to validate.

### Top-level structure

A script may contain the following sections:

- `session` - browser session parameters;
- `steps` - ordered actions to execute;
- `output` - final result handling;
- `stopOnError` - stop on first failed step or continue;
- `vars` - variables (defaults), see "Variables";
- `errorArtifacts` - directory for screenshots and HTML of failed steps.

Minimal example:

```yaml
session:
  headless: true
  profile: test1
  userAgent: Mozilla/5.0
  timeout: 10000

steps:
  - action: open
    url: https://example.com/login

  - action: fill
    locator:
      type: name
      value: username
    value: demo-user

  - action: fill
    locator:
      type: name
      value: password
    value: demo-password

  - action: click
    locator:
      type: css
      value: button[type='submit']

  - action: wait
    waitUntil: networkidle

  - action: get-content
    format: html

output:
  file: result.html
```

### `session`

Typical fields:

- `headless`
- `profile`
- `profileDir`
- `userAgent`
- `proxy` — proxy URL, e.g. `socks5://user:pass@host:port`
- `viewport` — browser viewport size, e.g. `{width: 1920, height: 1080}`
- `timeout`
- `preserveSession` — save open tabs to `tabs.json` on stop, restore them on next start (default: `false`)
- `fingerprint` — browser fingerprint spoofing. Accepts `true`, `false`, or an object with overrides. Default `null`: on when the session uses a profile, off without one; `false` turns it off, `true` alone does nothing without a profile (see [runtime.md](runtime.md#fingerprint-spoofing)).

Example:

```yaml
session:
  headless: true
  profile: test1
  profileDir: /data/profiles
  userAgent: Mozilla/5.0
  proxy: socks5://user:pass@host:port
  viewport:
    width: 1920
    height: 1080
  timeout: 10000
  preserveSession: true
  fingerprint: true
```

> The CLI flags `--proxy`, `--viewport`, and `--preserve-session` override the values set in the scenario file.

`session.profile` must be a valid profile name (letters, digits, space, `.`, `_`, `-`, up to 64 characters, not starting with `.`), otherwise the scenario fails validation. Without `session.proxy` and `--proxy` the proxy of the profile is used, then the proxy of the config; `proxy: none` turns every proxy off. See [profiles.md](profiles.md#profile-proxy).

> When an Android User-Agent is specified, the browser context is automatically configured with `is_mobile: true` and `has_touch: true`, enabling mobile viewport behavior and touch event emulation.

#### Fingerprint overrides

The `fingerprint` field accepts three forms:

```yaml
# Enable with auto-generated config (stored in profile/fingerprint.json)
fingerprint: true

# Disable
fingerprint: false

# Override specific fields
fingerprint:
  seed: 12345
  canvas: true
  webgl: true
  webglVendor: "Google Inc. (NVIDIA)"
  webglRenderer: "ANGLE (NVIDIA, GeForce RTX 3060)"
  audio: true
  clientRects: true
  fonts: true
```

Available override fields: `seed`, `canvas`, `webgl`, `webglVendor`, `webglRenderer`, `audio`, `clientRects`, `fonts`.

### `steps`

Each step must include `action` and action-specific fields.

Supported actions:

| Action | Description | Required fields | Optional fields |
|--------|-------------|-----------------|-----------------|
| `open` | Navigate to URL | `url` | `waitUntil` (`load` default, `domcontentloaded`), `timeout` (ms, default `timeouts.navigationMs`) |
| `wait` | Wait for event or timeout | `waitUntil` or `timeout`, or `any` | `locator` (for `visible`/`hidden`), `as` (with `any`) |
| `find` | Find element(s) | `locator` | `index`, `timeout` |
| `click` | Click element | `locator` | `index`, `timeout` |
| `fill` | Instantly fill a field | `locator`, `value` | `index`, `timeout` |
| `type` | Type character by character (human-like) | `locator`, `value` | `delay` (ms, default 50), `index`, `timeout` |
| `press` | Press a key | `key` | — |
| `scroll` | Scroll page | `deltaX` or `deltaY` | — |
| `screenshot` | Take a page screenshot | `file` | `fullPage` (default false) |
| `get-content` | Get page content | — | `format` (`html` or `text`) |
| `get-cookies` | Get cookies | — | — |
| `get-headers` | Get HTTP headers | — | — |
| `save` | Save page content, or `value` text, to a file | `file` | `format` (`html` or `text`), `value` (text to write instead of the page, e.g. `"${results.text}"`) |
| `browse-tabs` | Bring each tab to front, wait, scroll | — | `deltaY` (scroll amount, default 400), `timeout` |
| `solve-challenge` | Wait for a Cloudflare challenge to pass, clicking the Turnstile checkbox; fails on timeout or final HTTP >= 400 (error says `blocked without challenge` or `blocked after challenge`) | — | `timeout` (default 60000) |

All steps support optional `page` field to target a specific tab (e.g. `page: page_1`). Default is the first page.

All steps support optional `stopOnError` to override the global `stopOnError` setting.

### Locator format

DOM-related steps should use a unified locator object compatible with the HTTP API:

```yaml
locator:
  type: css
  value: button[type='submit']
```

Supported locator types:

- `css`
- `xpath`
- `id`
- `name`
- `class`
- `text`
- `attribute`
- `ref` - ref from the latest page snapshot (MCP `browser_snapshot`, API `GET .../snapshot`), e.g. `e2`

### Shorthand locator strings / Сокращённая запись локатора

**English**

Instead of the dict form you can pass the locator as a plain string. Parsing rules:

1. `type=value` — if the prefix before the first `=` is a known type, it is used directly.  
   Example: `"css=button[type=submit]"`, `"name=username"`, `"xpath=//div"`.
2. String starting with `//` or `/` → `xpath`.
3. String matching `^#[a-zA-Z_][\w-]*$` → `id` (leading `#` stripped).
4. String matching `^\.[a-zA-Z_][\w-]*$` → `class` (leading `.` stripped).
5. Anything else → `css`.

```yaml
# equivalent forms:
- action: click
  locator: "css=button[type=submit]"

- action: click
  locator: "#submit-btn"

- action: click
  locator: "//div[@id='x']"

# dict form still works:
- action: click
  locator:
    type: css
    value: button[type=submit]
```

---

**Русский**

Вместо объектной формы локатор можно указать строкой. Правила разбора:

1. `тип=значение` — если префикс до первого `=` является известным типом, он используется напрямую.  
   Пример: `"css=button[type=submit]"`, `"name=username"`, `"xpath=//div"`.
2. Строка начинается с `//` или `/` → `xpath`.
3. Строка соответствует `^#[a-zA-Z_][\w-]*$` → `id` (символ `#` удаляется).
4. Строка соответствует `^\.[a-zA-Z_][\w-]*$` → `class` (символ `.` удаляется).
5. Всё остальное → `css`.

Объектная форма по-прежнему работает без изменений.

### Shorthand step syntax / Сокращённая запись шагов

**English**

Instead of the full `{action: …, field: value}` dict form you can write the action name as the YAML key and pass its primary argument as the value. Both forms may coexist in the same file.

| Shorthand | Expands to |
|---|---|
| `- open: <url>` | `{action: open, url: <url>}` |
| `- wait: <ms>` (integer) | `{action: wait, timeout: <ms>}` |
| `- wait: load\|domcontentloaded\|networkidle` | `{action: wait, waitUntil: <state>}` |
| `- wait: {any: [<condition>, ...]}` | `{action: wait, any: [<condition>, ...]}` |
| `- click: <locator-str>` | `{action: click, locator: <locator-str>}` |
| `- find: <locator-str>` | `{action: find, locator: <locator-str>}` |
| `- fill: [<locator>, <value>]` | `{action: fill, locator: <loc>, value: <val>}` |
| `- type: [<locator>, <value>]` | `{action: type, locator: <loc>, value: <val>}` |
| `- press: <key>` | `{action: press, key: <key>}` |
| `- screenshot: <file>` | `{action: screenshot, file: <file>}` |
| `- save: <file>` | `{action: save, file: <file>}` |
| `- download: <url>` | `{action: download, url: <url>}` |
| `- get-content: ~` | `{action: get-content}` |
| `- get-cookies: ~` | `{action: get-cookies}` |
| `- get-headers: ~` | `{action: get-headers}` |
| `- browse-tabs: ~` | `{action: browse-tabs}` |
| `- solve-challenge: ~` | `{action: solve-challenge}` |

Extra step-level options (`timeout`, `stopOnError`, `fullPage`, etc.) can be added alongside the shorthand key:

```yaml
steps:
  # simple open
  - open: https://example.com

  # wait for network idle
  - wait: networkidle

  # wait 2 seconds
  - wait: 2000

  # click by CSS shorthand
  - click: "#submit-btn"

  # fill using string locator shorthand; both steps are equivalent
  - fill: ["name=username", "demo-user"]
  - action: fill
    locator: name=username
    value: demo-user

  # screenshot with extra option
  - screenshot: out.png
    fullPage: true

  # null-value actions
  - get-content: ~
  - get-cookies: ~
  - get-headers: ~
```

The `<locator-str>` value uses the same string parsing rules described in "Shorthand locator strings" above.

---

**Русский**

Вместо полной объектной формы `{action: …, field: value}` можно записать имя действия как ключ YAML, а его основной аргумент — как значение. Обе формы могут использоваться в одном файле.

| Сокращение | Разворачивается в |
|---|---|
| `- open: <url>` | `{action: open, url: <url>}` |
| `- wait: <мс>` (целое число) | `{action: wait, timeout: <мс>}` |
| `- wait: load\|domcontentloaded\|networkidle` | `{action: wait, waitUntil: <state>}` |
| `- wait: {any: [<condition>, ...]}` | `{action: wait, any: [<condition>, ...]}` |
| `- click: <локатор>` | `{action: click, locator: <локатор>}` |
| `- find: <локатор>` | `{action: find, locator: <локатор>}` |
| `- fill: [<локатор>, <значение>]` | `{action: fill, locator: …, value: …}` |
| `- type: [<локатор>, <значение>]` | `{action: type, locator: …, value: …}` |
| `- press: <клавиша>` | `{action: press, key: <клавиша>}` |
| `- screenshot: <файл>` | `{action: screenshot, file: <файл>}` |
| `- save: <файл>` | `{action: save, file: <файл>}` |
| `- download: <url>` | `{action: download, url: <url>}` |
| `- get-content: ~` | `{action: get-content}` |
| `- get-cookies: ~` | `{action: get-cookies}` |
| `- get-headers: ~` | `{action: get-headers}` |
| `- browse-tabs: ~` | `{action: browse-tabs}` |
| `- solve-challenge: ~` | `{action: solve-challenge}` |

Дополнительные поля шага (`timeout`, `stopOnError`, `fullPage` и т.д.) можно добавлять рядом с ключом сокращения. Объектная форма по-прежнему работает без изменений.

### Additional actions

| Action | Description | Fields | Result `data` |
|--------|-------------|--------|---------------|
| `hover`, `dblclick`, `focus`, `clear`, `check`, `uncheck`, `submit` | Act on an element | `locator` | - |
| `select` | Choose in a `<select>` | `locator`, `value` (one) or `options` (list) | `{selected}` |
| `upload` | Attach files to a file input | `locator`, `files` (list of paths) | `{files}` |
| `evaluate` | Run JS (expression or function source) | `script`; optional `args` | `{result}` |
| `history` | Navigate history | `direction`: `back`, `forward`, `reload` | `{url}` |
| `wait-text` | Wait for text in the page | `text`, `gone` (wait until it disappears, default false) | - |
| `extract` | Read text or an attribute | `locator`, `attribute` (default: inner text), `all` (list of all matches), `fields` (objects, see below) | `{value}` |
| `download` | Download a file by URL or by clicking an element | `url` or `locator` (exactly one); optional `dir` (default `downloads`), `file`, `maxBytes`, `timeout` | `{file, bytes, url, mimeType}` |
| `save-media` | Save page images, video and audio | `locator` and/or `types`; optional `pattern`, `dir` (default `media`), `limit` (default 100), `maxBytes`, `timeout` | `{saved, skipped}` |
| `capture-start` | Start recording response bodies of the tab | optional `pattern`, `types`, `limit` (default 100), `maxBytes` (default 1048576) | - |
| `capture-get` | Return recorded responses | optional `dir`, `clear`, `timeout` | list of `{url, method, status, resourceType, mimeType, body, base64, truncated, file}` |
| `capture-stop` | Stop recording, drop the bodies | - | - |
| `find-all`, `read` | List matching elements / read an element | `locator` | as in the HTTP API |
| `mouse-move` | Move the mouse | `x`, `y`, `steps` | as in the HTTP API |
| `mouse-scroll-to` | Scroll an element into view | `locator` | as in the HTTP API |
| `mouse-random` | Human-like random mouse path | `endX`, `endY`; optional `startX`, `startY`, `steps`, `durationMs`, `jitter`, `seed` | as in the HTTP API |
| `set` | Set variables | `vars` (mapping) | `{vars}` |
| `assert` | Fail unless a condition holds | `condition`, `message` (optional) | `{condition: true}` |
| `fail` | Always fail with a message (catchable) | `message` | - |

`press` takes an optional `locator`: then the key is pressed on that element. `type` waits a random delay in `[delay*0.5, delay*1.5]` between characters. `wait` with `waitUntil: visible|hidden` requires a `locator`.

Shorthand forms: `hover`/`dblclick`/`focus`/`clear`/`check`/`uncheck`/`submit`/`extract`/`find-all`/`read`/`mouse-scroll-to: <locator>`; `mouse-move: ~` and `mouse-random: ~` with their fields next to the key; `select: [<locator>, <option or list>]`; `upload: [<locator>, <file or list>]`; `evaluate: <script>`; `download: <url>`; `history: <direction>`; `wait-text: <text>`; `set: {name: value}`; `assert: <condition>`; `fail: <message>`.

#### `extract` with `fields`

`fields` (a map: field name -> field spec) makes `extract` return objects instead of text. `locator` is the container: without `all` the first container gives one object (no container is an error or timeout, as in a plain `extract`); with `all: true` a list of objects, one per container (`[]` if none). The result is stored in `value` / via `as`.

A field spec is a CSS selector string (inner text of the first match inside the container) or an object:

| Key | Meaning |
|-----|---------|
| `selector` | CSS selector inside the container; omitted = the container itself |
| `attr` | attribute value |
| `prop` | DOM property, e.g. `href`/`src` give absolute URLs |
| `fields` | nested object built from the matched element |
| `all` | `true`: list of values of all matches (`[]` if none) |

At most one of `attr`/`prop`/`fields`. A missing element gives `null`. Field selectors are CSS only (the container `locator` may be any locator type). `fields` is allowed only in `extract` and not together with `attribute`. There is no separate MCP tool or API route: use it in scenarios (`browser_run_script`, the API run-script endpoint, `run-script`).

```yaml
- open: https://books.toscrape.com/
- action: extract
  locator: "article.product_pod"
  all: true
  fields:
    title: {selector: "h3 a", attr: title}
    price: .price_color
    link: {selector: "h3 a", prop: href}
    cover: {selector: img, prop: src}
  as: books
```

#### `download`

Exactly one of `url` or `locator` is required:

- `url` - Go-side HTTP GET with the session cookies for that URL, the browser user agent, the current page as `Referer`, through the session proxy relay when a proxy is configured; the body is streamed to disk. Only `http`/`https`; HTTP status >= 400 is a step error.
- `locator` - clicks the first match and waits for the browser download it starts (CDP `Browser.setDownloadBehavior`); the file gets the browser's suggested name.

`dir` is the output directory (default `downloads`), `file` an exact output file instead of a name in `dir` (overwritten if it exists), `maxBytes` limits the file size (default unlimited): in `url` mode streaming stops when the limit is exceeded, in `locator` mode the finished file is checked; in both cases the file is removed and the step fails with `larger than maxBytes N`. `timeout` in ms covers the whole download (default: the action timeout). Paths must be relative and inside the working directory, like `save`/`screenshot`. In `dir` mode the name comes from `Content-Disposition`, the last URL path segment or the suggested name; it is sanitized (letters, digits, `.`, `_`, `-`), the extension is added from the mime type when missing, and an existing file is not overwritten (`name-1.ext`, `name-2.ext`). The step stores `{file, bytes, url, mimeType}` (`url` is the final URL after redirects) and supports `as`.

```yaml
- open: https://example.com/login
- download: https://example.com/reports/latest.csv
  dir: out/reports
  as: report
- action: download
  locator: "#export"
  file: out/export.xlsx
  timeout: 60000
```

#### `save-media`

Saves media resources of the page into `dir` (default `media`). Shorthand: `save-media: ~` (null value) with the other keys after it. Sources:

- `locator` (any locator type; default CSS `img, video, audio` when `types` is not set): `img`/`source` give the largest `srcset` candidate (by `w`/`x` descriptor), else `currentSrc`/`src`; `video`/`audio` give `currentSrc`/`src` and the `src` of child `<source>` elements; `a` gives `href`; other elements `src` or `href`. URLs are made absolute.
- `types` - resource types as in the network log `resourceType` (`image`, `media`, `font`, ...): URLs of successful responses (status < 400) among the last 500 network log entries of the tab. With `types` and no `locator` only the network log is used; with both, both.

`pattern` is a Go regular expression (unanchored, like the condition `urlMatches`) the URLs must match; an invalid regex is a validation error. URLs are deduplicated; `limit` (default 100) caps the files, `maxBytes` skips bigger files (default unlimited). `http`/`https` URLs are fetched like `download` (session cookies, user agent, referer, proxy relay; `timeout` per file); `data:` URLs are decoded (base64 or percent-encoded); `blob:` URLs are read in the page up to `maxBytes` or 10 MB; other schemes are skipped. File names come from the URL, sanitized like `download` and unique (`name-1.ext`), `data.<ext>` for `data:` URLs. A failure of one file does not fail the step: it goes to `skipped`. The step stores `{saved: [{url, file, bytes, mimeType}], skipped: [{url, reason}]}` (long `data:` URLs are shortened) and supports `as`.

```yaml
- open: https://books.toscrape.com/
- action: save-media
  locator: "article.product_pod img"
  dir: out/covers
- action: save-media
  types: [image, media]
  pattern: "\\.(jpg|png|mp4)(\\?|$)"
  dir: out/net
  limit: 50
  maxBytes: 5000000
```

#### `capture-start`, `capture-get`, `capture-stop`

Record response bodies (XHR, fetch, ...) of one tab. All three accept the shorthand with a null value (`- capture-start: ~` and other keys after it) or `action:`. Capture is per tab (the step `page` or the current tab); tabs opened later are not captured.

- `capture-start` starts recording. `pattern` - Go regular expression (unanchored, like `urlMatches`) the response URL must match, all URLs when not set; `types` - resource types as in the network log `resourceType` (`xhr`, `fetch`, `document`, `script`, `image`, ...), all when not set; `limit` keeps the newest N bodies (default 100); `maxBytes` cuts each body and marks it truncated (default 1048576). A new `capture-start` drops the earlier capture. Run it before the action that triggers the requests (for example before `open`, to catch requests made while the page loads). Bodies are read via CDP `Network.getResponseBody` when the response has finished loading; redirects and failed requests are not recorded.
- `capture-get` returns the list of recorded responses, oldest first, and supports `as`: `{url, method, status, resourceType, mimeType, body, base64, truncated, file}`. `body` is a parsed value for a JSON MIME type (contains `json`) that is not truncated; a string for truncated or invalid JSON, `text/*`, JavaScript and XML; a base64 string with `base64: true` for anything else. `dir` also writes each (possibly truncated) raw body to a file there (relative path inside the working directory, name from the URL path, unique like `save-media`); the `file` field exists only with `dir`. `clear: true` drops the returned bodies from the capture (recording continues). It waits up to `timeout` for bodies still being read; without a started capture it is an error. In the shorthand form put `capture-get` first when using `clear`, because `clear` is also an action name (or use `action: capture-get`).
- `capture-stop` stops recording and drops the recorded bodies.

```yaml
- capture-start: ~
  pattern: "/api/"
  types: [xhr, fetch]
- open: https://example.com/
- click: "#load-more"
- action: capture-get
  dir: out/bodies
  as: responses
- capture-stop: ~
```

#### `evaluate` with `args`

`args` (any YAML value) is passed to the script as its single argument, like `page.evaluate(script, arg)` in Playwright:

- with `args`, `script` must be a function source, e.g. `(a) => a.n + 1` or `({sel, n}) => ...`; the function is called with `args`;
- a plain expression (`document.title`) ignores `args`; without `args` nothing changes;
- `${...}` is substituted in every string inside `args` (nested maps and lists too); an exact `"${x}"` keeps the type of `x` (number, list, map);
- `args` is allowed only on `evaluate` (`'args' is not supported by '<action>'` otherwise); `evaluate: "(a) => ..."` shorthand takes a sibling `args:` key.

```yaml
vars: {sel: h1}
steps:
  - open: https://example.com
  - evaluate: "({sel, n}) => document.querySelector(sel).innerText.length + n"
    args: {sel: "${sel}", n: 10}
    as: size
```

#### `wait` with `any`

`wait` with `any` polls until one of several conditions is true and tells which one:

- each alternative is a regular condition (same keys as `if` / `assert`: `exists`, `visible`, `text`, `url`, `urlMatches`, `title`, `var`, `not`, `all`, `any`);
- alternatives are checked in order, a pass every 250 ms; the first true one wins (at least one pass is always made);
- the limit is the step `timeout`, or the action timeout (`session.timeout`) if it is not set; an alternative must not have its own `timeout`;
- result `data` is `{matched: i}` (0-based index); `as: name` stores `i` in a variable, so `if: {var: name, equals: 1}` can branch on it;
- on timeout the step fails: `wait any timed out after <ms>ms: none of [<alternatives as JSON>]`;
- validation: `any` needs at least one condition, cannot be combined with `waitUntil`, is allowed only on `wait`, and `as` on `wait` requires `any`.

```yaml
- wait:
    any:
      - visible: "#results"
      - text: "unusual traffic"
  timeout: 15000
  as: gate
- if: {var: gate, equals: 1}
  then:
    - fail: blocked by captcha
```

### Variables

Details, pitfalls and examples (types, `${` in JS, writing files): [scenario-guide.md](scenario-guide.md).

Variables are defined in the root `vars` mapping (defaults) and overridden from the command line: `autobrowser run-script -f s.yaml --var user=me --var pass=secret`.

- `${name}` is substituted at execution time in every string field of a step: `url`, `value`, `key`, `file`, `script`, `message`, locator value, condition strings, items of `files`. Numeric fields (`timeout`) are not substituted.
- `${env.NAME}` reads the environment variable `NAME`. Dotted paths index dicts and lists: `${item.url}`, `${error.message}`, `${rows.0}`.
- A string that is exactly one `${...}` keeps the type of the value (list, dict, number); otherwise the value is interpolated as text.
- `$${` is a literal `${`. An undefined variable is a step error: `undefined variable: name`.
- Variables are global for the run. The final variables (without environment) are in `vars` of the result.
- A locator written as a string with `${...}` is parsed after substitution, so a variable can hold `xpath=//a` or `text=Next`.
- `as: name` stores the result of a value-producing action (`extract` -> value, `evaluate` -> result, `read`, `find-all`, `get-content`, `get-cookies`, `get-headers` -> the whole `data`) into the variable `name`. The name is a plain identifier (`[A-Za-z_][A-Za-z0-9_]*`), not a template: `as: first_${index}` is a validation error. Inside a loop the variable is overwritten on every iteration. `set` sets variables directly.

```yaml
vars:
  base: https://quotes.toscrape.com
steps:
  - open: "${base}"
  - action: extract
    locator: h1
    as: title
  - assert: {var: title, contains: Quotes}
```

### Conditions

Used by `if`, `while` and `assert`. A condition is a mapping with exactly one of:

| Key | True when |
|-----|-----------|
| `exists: <locator>` | the locator matches at least one element |
| `visible: <locator>` | the first match is visible |
| `text: <str>` | the page text contains the string |
| `url: <str>` / `urlMatches: <regex>` | the URL contains the string / matches the regex |
| `title: <str>` | the title contains the string |
| `var: <name>` | the variable is truthy (undefined = false); with `equals`, `contains` or `matches` it is compared |
| `not: <condition>` | the inner condition is false |
| `all: [..]` / `any: [..]` | all / any of the conditions are true |

Regex in `urlMatches` and `matches`: RE2 syntax (Go regexp): no lookahead or backreferences.

A leaf condition accepts `timeout: <ms>`: it is polled every 250 ms until true or until the time is up. The default is `0`: one check, no waiting. Checking a condition never fails because an element is missing.

### Step options

Any action step accepts:

- `name` - a label copied into the result;
- `retry: N` - extra attempts after a failure (default 0), `retryDelay: ms` between them (default 1000); the result has `attempts`;
- `optional: true` - a failure is recorded (`success: true`, `optional: true`, `error`) and never stops the script;
- `stopOnError` - override the root setting for this step;
- `page` - target tab.

### Control blocks

A block is a step without `action`, recognised by its key. Blocks accept `name`.

```yaml
steps:
  - if: {exists: "#cookie-accept"}
    then:
      - click: "#cookie-accept"
    else:                      # optional
      - wait: 100

  - try:
      - click: "#maybe"
    catch:                     # optional; variable "error" = {message, action, name}
      - screenshot: failed.png
    finally:                   # optional, always runs
      - get-cookies: ~

  - forEach: ["a", "b"]        # or "${list_var}"
    as: item                   # default "item"; variable "index" is the 0-based position
    do:
      - open: "https://example.com/${item}"

  - repeat: 3                  # variable "index"
    do:
      - action: scroll
        deltaY: 400

  - while: {exists: "a.next"}
    max: 50                    # default 100; exceeding it is an error
    do:
      - click: "a.next"

  - include: common/login.yaml
```

`include` inserts the `steps` of another file at load time; its `vars` are added as defaults under the current ones. The path is relative to the including file and must stay inside its directory (absolute paths, paths escaping the directory and include cycles are validation errors). For inline scripts (MCP, HTTP API) the base directory is the working directory.

Failure semantics follow exceptions:

- A step that fails (after retries, not `optional`) with an effective `stopOnError: true` raises a failure; with `false` it is recorded and execution continues.
- `try` catches a failure raised inside it: `catch` runs with the `error` variable and the failure is marked `handled: true`. Without `catch` the failure propagates after `finally`. A failure inside `catch` or `finally` propagates.
- `fail` raises immediately and can be caught.
- An unhandled failure at top level stops the script. Script `success` is true when there is no unhandled failure and no recorded failure; handled failures do not count.

### Error artifacts

`errorArtifacts: <dir>` in the scenario, or `autobrowser run-script --artifacts DIR`: when a non-optional step fails (last attempt), a viewport screenshot and the page HTML are saved as `<dir>/<NNN>-<action>.png` and `.html` (the counter grows during the run). The step result gets `artifacts: {screenshot, html}`. The paths follow the same rules as other output files (inside the working directory). A failure to save artifacts is logged and never raised.

### Editor support

`scenario.schema.json` in the repository root is a JSON Schema (draft 2020-12) for scenario files: completion, hover docs and error highlighting for every action, shorthand step, condition and block. It is for editors only; `autobrowser validate-script` uses the validator built into the client.

Per file (VS Code with the Red Hat YAML extension, Neovim/Helix with yaml-language-server), first line of the scenario:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/foxzi/autobrowser-client/main/scenario.schema.json
```

For a whole folder, in VS Code `settings.json`:

```json
{
  "yaml.schemas": {
    "https://raw.githubusercontent.com/foxzi/autobrowser-client/main/scenario.schema.json": ["examples/*.yaml", "scenarios/**/*.yaml"]
  }
}
```

JetBrains IDEs: Settings -> Languages & Frameworks -> Schemas and DTDs -> JSON Schema Mappings, add the file or URL and the file patterns. A local path (`./scenario.schema.json`) works instead of the URL inside this repository.

### Validation

`autobrowser validate-script -f s.yaml` loads the scenario without starting a browser. `run-script`, `browser_run_script` (MCP) and `POST /api/v1/session/{id}/script` run the same check before the first step, so an invalid scenario never runs partially.

The check uses the validator built into the client (not `scenario.schema.json`) and covers:

- action names, required fields of each action (`open` needs `url`, `click` needs `locator`, ...) and unknown keys;
- locator types and shorthand strings, `waitUntil` values, field types;
- shorthand steps, conditions (exactly one primary key) and blocks (`try` needs `catch` or `finally`, `as` only on value-producing actions);
- `include`: the file exists, stays inside the directory, no cycles.

`${...}` values are not resolved at this point: an undefined variable or a locator built from a variable fails only when the step runs.

On success it prints `{"success": true, "steps": N, "stopOnError": bool}` (exit code 0). On error it prints to stderr and exits with code 1:

```json
{"success": false, "error": {"code": "SCRIPT_VALIDATION_ERROR", "message": "1 validation error for ScriptDefinition\nsteps.0\n  Value error, 'open' step requires 'url' ..."}}
```

The message contains the path to the invalid field (`steps.0` - first step). MCP returns the same text as a tool error, the HTTP API as a 400 response with the same `code`.

### Execution result

`run-script` prints JSON `{success, sessionId, profile, steps, vars}` (`vars` - final variables); exit code 1 when `success` is false. Flat steps are `{action, success, durationMs, data, error}` plus `name`, `attempts`, `optional`, `handled`, `artifacts` when relevant. Blocks produce nested nodes:

- `if`: `{action: "if", success, condition: bool, branch: "then"|"else"|null, steps: [...]}`
- `try`: `{action: "try", success, steps: [...], catch: [...], finally: [...]}`
- `forEach` / `repeat` / `while`: `{action, success, iterations: [[...], ...]}`
- `include` is flattened at load time and has no result node.

## Русский

### Назначение

CLI-сценарии дают простой декларативный способ запускать автоматизацию браузера без прямого вызова HTTP API и без длинных команд с большим числом флагов.

Они предназначены для простых повторяемых сценариев, например:

- открыть одну или несколько страниц;
- дождаться загрузки страницы или изменения состояния DOM;
- найти элемент и выполнить действие;
- получить содержимое страницы, cookies, headers, текст или атрибуты;
- сохранить результат в stdout или файл.

### Поддерживаемый формат

Сценарии должны передаваться в виде файлов `YAML` или `JSON`.

Рекомендуемая команда запуска:

```bash
autobrowser run-script --file scenario.yaml
```

Проверка сценария без запуска браузера:

```bash
autobrowser validate-script --file scenario.yaml
```

### Правила проектирования

Формат сценария намеренно ограничен:

- только декларативная структура (без пользовательских функций и встроенного кода, кроме действия `evaluate`);
- один упорядоченный список шагов;
- управление потоком через блоки: `if`, `try`/`catch`/`finally`, `forEach`, `repeat`, `while`, `include` (см. «Блоки управления»).

Это делает формат предсказуемым и удобным для валидации.

### Структура верхнего уровня

Сценарий может содержать следующие секции:

- `session` - параметры браузерной сессии;
- `steps` - упорядоченные действия для выполнения;
- `output` - правила обработки итогового результата;
- `stopOnError` - остановка на первой ошибке или продолжение выполнения;
- `vars` - переменные (значения по умолчанию), см. «Переменные»;
- `errorArtifacts` - каталог для скриншотов и HTML упавших шагов.

Минимальный пример:

```yaml
session:
  headless: true
  profile: test1
  userAgent: Mozilla/5.0
  timeout: 10000

steps:
  - action: open
    url: https://example.com/login

  - action: fill
    locator:
      type: name
      value: username
    value: demo-user

  - action: fill
    locator:
      type: name
      value: password
    value: demo-password

  - action: click
    locator:
      type: css
      value: button[type='submit']

  - action: wait
    waitUntil: networkidle

  - action: get-content
    format: html

output:
  file: result.html
```

### `session`

Типовые поля:

- `headless`
- `profile`
- `profileDir`
- `userAgent`
- `proxy` — URL прокси, например `socks5://user:pass@host:port`
- `viewport` — размер окна браузера, например `{width: 1920, height: 1080}`
- `timeout`
- `preserveSession` — сохранять открытые вкладки в `tabs.json` при остановке, восстанавливать при следующем запуске (по умолчанию: `false`)
- `fingerprint` — подмена отпечатка браузера. Принимает `true`, `false` или объект с переопределениями. По умолчанию `null`: включена, если у сессии есть профиль, без профиля выключена; `false` выключает, `true` без профиля ничего не делает (см. [runtime.md](runtime.md#подмена-отпечатка-браузера-fingerprint-spoofing)).

Пример:

```yaml
session:
  headless: true
  profile: test1
  profileDir: /data/profiles
  userAgent: Mozilla/5.0
  proxy: socks5://user:pass@host:port
  viewport:
    width: 1920
    height: 1080
  timeout: 10000
  preserveSession: true
  fingerprint: true
```

> CLI-флаги `--proxy`, `--viewport` и `--preserve-session` имеют приоритет над значениями из файла сценария.

`session.profile` должен быть допустимым именем профиля (буквы, цифры, пробел, `.`, `_`, `-`, до 64 символов, без точки в начале), иначе сценарий не пройдёт валидацию. Без `session.proxy` и `--proxy` используется прокси профиля, затем прокси из конфига; `proxy: none` отключает все прокси. См. [profiles.md](profiles.md#прокси-профиля).

> При указании Android User-Agent контекст браузера автоматически настраивается с `is_mobile: true` и `has_touch: true`, включая мобильное поведение viewport и эмуляцию тач-событий.

#### Переопределение отпечатка

Поле `fingerprint` принимает три формы:

```yaml
# Включить с автогенерацией конфига (сохраняется в profile/fingerprint.json)
fingerprint: true

# Выключить
fingerprint: false

# Переопределить конкретные поля
fingerprint:
  seed: 12345
  canvas: true
  webgl: true
  webglVendor: "Google Inc. (NVIDIA)"
  webglRenderer: "ANGLE (NVIDIA, GeForce RTX 3060)"
  audio: true
  clientRects: true
  fonts: true
```

Доступные поля для переопределения: `seed`, `canvas`, `webgl`, `webglVendor`, `webglRenderer`, `audio`, `clientRects`, `fonts`.

### `steps`

Каждый шаг должен содержать поле `action` и набор параметров, зависящих от действия.

Поддерживаемые действия:

| Действие | Описание | Обязательные поля | Необязательные поля |
|----------|----------|-------------------|---------------------|
| `open` | Открыть URL | `url` | `waitUntil` (`load` по умолчанию, `domcontentloaded`), `timeout` (мс, по умолчанию `timeouts.navigationMs`) |
| `wait` | Ждать событие или таймаут | `waitUntil` или `timeout`, либо `any` | `locator` (для `visible`/`hidden`), `as` (с `any`) |
| `find` | Найти элемент(ы) | `locator` | `index`, `timeout` |
| `click` | Кликнуть по элементу | `locator` | `index`, `timeout` |
| `fill` | Мгновенно заполнить поле | `locator`, `value` | `index`, `timeout` |
| `type` | Посимвольный ввод (имитация человека) | `locator`, `value` | `delay` (мс, по умолчанию 50), `index`, `timeout` |
| `press` | Нажать клавишу | `key` | — |
| `scroll` | Прокрутить страницу | `deltaX` или `deltaY` | — |
| `screenshot` | Сделать скриншот страницы | `file` | `fullPage` (по умолчанию false) |
| `get-content` | Получить содержимое страницы | — | `format` (`html` или `text`) |
| `get-cookies` | Получить cookies | — | — |
| `get-headers` | Получить HTTP-заголовки | — | — |
| `save` | Сохранить содержимое страницы или текст `value` в файл | `file` | `format` (`html` или `text`), `value` (текст вместо страницы, например `"${results.text}"`) |
| `browse-tabs` | Переключить каждый таб, подождать, прокрутить | — | `deltaY` (величина прокрутки, по умолчанию 400), `timeout` |
| `solve-challenge` | Дождаться прохождения Cloudflare challenge, кликая чекбокс Turnstile; ошибка по таймауту или при итоговом HTTP >= 400 (в тексте ошибки `blocked without challenge` или `blocked after challenge`) | — | `timeout` (по умолчанию 60000) |

Каждый шаг поддерживает необязательное поле `page` для указания конкретной вкладки (например `page: page_1`). По умолчанию используется первая страница.

Каждый шаг поддерживает необязательное поле `stopOnError` для переопределения глобальной настройки `stopOnError`.

### Формат локатора

Шаги, работающие с DOM, должны использовать единый объект локатора, совместимый с HTTP API:

```yaml
locator:
  type: css
  value: button[type='submit']
```

Поддерживаемые типы локаторов:

- `css`
- `xpath`
- `id`
- `name`
- `class`
- `text`
- `attribute`
- `ref` - ref из последнего снимка страницы (MCP `browser_snapshot`, API `GET .../snapshot`), например `e2`

### Дополнительные действия

| Действие | Описание | Поля | `data` результата |
|----------|----------|------|-------------------|
| `hover`, `dblclick`, `focus`, `clear`, `check`, `uncheck`, `submit` | Действие с элементом | `locator` | - |
| `select` | Выбор в `<select>` | `locator`, `value` (один) или `options` (список) | `{selected}` |
| `upload` | Прикрепить файлы к file input | `locator`, `files` (список путей) | `{files}` |
| `evaluate` | Выполнить JS (выражение или код функции) | `script`; необязательно `args` | `{result}` |
| `history` | Навигация по истории | `direction`: `back`, `forward`, `reload` | `{url}` |
| `wait-text` | Дождаться текста на странице | `text`, `gone` (ждать исчезновения, по умолчанию false) | - |
| `extract` | Прочитать текст или атрибут | `locator`, `attribute` (по умолчанию: текст), `all` (список всех совпадений), `fields` (объекты, см. ниже) | `{value}` |
| `download` | Скачать файл по URL или кликом по элементу | `url` или `locator` (ровно одно); необязательно `dir` (по умолчанию `downloads`), `file`, `maxBytes`, `timeout` | `{file, bytes, url, mimeType}` |
| `save-media` | Сохранить изображения, видео и аудио страницы | `locator` и/или `types`; необязательно `pattern`, `dir` (по умолчанию `media`), `limit` (по умолчанию 100), `maxBytes`, `timeout` | `{saved, skipped}` |
| `capture-start` | Начать запись тел ответов вкладки | необязательно `pattern`, `types`, `limit` (по умолчанию 100), `maxBytes` (по умолчанию 1048576) | - |
| `capture-get` | Вернуть записанные ответы | необязательно `dir`, `clear`, `timeout` | список `{url, method, status, resourceType, mimeType, body, base64, truncated, file}` |
| `capture-stop` | Остановить запись, сбросить тела | - | - |
| `find-all`, `read` | Список подходящих элементов / чтение элемента | `locator` | как в HTTP API |
| `mouse-move` | Переместить мышь | `x`, `y`, `steps` | как в HTTP API |
| `mouse-scroll-to` | Прокрутить элемент в область видимости | `locator` | как в HTTP API |
| `mouse-random` | Случайная «человеческая» траектория мыши | `endX`, `endY`; необязательно `startX`, `startY`, `steps`, `durationMs`, `jitter`, `seed` | как в HTTP API |
| `set` | Задать переменные | `vars` (словарь) | `{vars}` |
| `assert` | Упасть, если условие не выполнено | `condition`, `message` (необязательно) | `{condition: true}` |
| `fail` | Всегда падает с сообщением (можно перехватить) | `message` | - |

У `press` есть необязательный `locator`: тогда клавиша нажимается на этом элементе. `type` ждёт случайную паузу в диапазоне `[delay*0.5, delay*1.5]` между символами. `wait` с `waitUntil: visible|hidden` требует `locator`.

Сокращённая запись: `hover`/`dblclick`/`focus`/`clear`/`check`/`uncheck`/`submit`/`extract`/`find-all`/`read`/`mouse-scroll-to: <локатор>`; `mouse-move: ~` и `mouse-random: ~` с полями рядом с ключом; `select: [<локатор>, <значение или список>]`; `upload: [<локатор>, <файл или список>]`; `evaluate: <скрипт>`; `download: <url>`; `history: <направление>`; `wait-text: <текст>`; `set: {имя: значение}`; `assert: <условие>`; `fail: <сообщение>`.

#### `extract` с `fields`

`fields` (словарь: имя поля -> описание поля) заставляет `extract` вернуть объекты вместо текста. `locator` - контейнер: без `all` первый контейнер даёт один объект (нет контейнера - ошибка или таймаут, как в обычном `extract`); с `all: true` - список объектов, по одному на контейнер (`[]`, если их нет). Результат сохраняется в `value` / через `as`.

Описание поля - CSS-селектор строкой (текст первого совпадения внутри контейнера) или объект:

| Ключ | Значение |
|------|----------|
| `selector` | CSS-селектор внутри контейнера; без него - сам контейнер |
| `attr` | значение атрибута |
| `prop` | свойство DOM, например `href`/`src` дают абсолютные URL |
| `fields` | вложенный объект из найденного элемента |
| `all` | `true`: список значений всех совпадений (`[]`, если нет) |

Не более одного из `attr`/`prop`/`fields`. Нет элемента - `null`. Селекторы полей только CSS (`locator` контейнера может быть любого типа). `fields` допустим только в `extract` и не вместе с `attribute`. Отдельного MCP-инструмента и API-маршрута нет: используйте в сценариях (`browser_run_script`, API run-script, `run-script`).

```yaml
- open: https://books.toscrape.com/
- action: extract
  locator: "article.product_pod"
  all: true
  fields:
    title: {selector: "h3 a", attr: title}
    price: .price_color
    link: {selector: "h3 a", prop: href}
    cover: {selector: img, prop: src}
  as: books
```

#### `download`

Нужно ровно одно из `url` или `locator`:

- `url` - HTTP GET на стороне Go с cookies сессии для этого URL, user agent браузера и текущей страницей в `Referer`, через прокси-релей сессии, если прокси задан; тело пишется на диск потоком. Только `http`/`https`; HTTP-статус >= 400 - ошибка шага.
- `locator` - кликает по первому совпадению и ждёт скачивание, которое запускает браузер (CDP `Browser.setDownloadBehavior`); файл получает имя, предложенное браузером.

`dir` - каталог вывода (по умолчанию `downloads`), `file` - точный файл вывода вместо имени в `dir` (перезаписывается, если существует), `maxBytes` ограничивает размер файла (по умолчанию без ограничения): в режиме `url` скачивание прерывается при превышении, в режиме `locator` проверяется готовый файл; в обоих случаях файл удаляется, а шаг падает с `larger than maxBytes N`. `timeout` в мс покрывает всё скачивание (по умолчанию - таймаут действия). Пути должны быть относительными и внутри рабочего каталога, как у `save`/`screenshot`. В режиме `dir` имя берётся из `Content-Disposition`, последнего сегмента пути URL или предложенного имени; оно очищается (буквы, цифры, `.`, `_`, `-`), расширение добавляется по mime-типу, если его нет, существующий файл не перезаписывается (`name-1.ext`, `name-2.ext`). Шаг сохраняет `{file, bytes, url, mimeType}` (`url` - итоговый URL после редиректов) и поддерживает `as`.

```yaml
- open: https://example.com/login
- download: https://example.com/reports/latest.csv
  dir: out/reports
  as: report
- action: download
  locator: "#export"
  file: out/export.xlsx
  timeout: 60000
```

#### `save-media`

Сохраняет медиаресурсы страницы в `dir` (по умолчанию `media`). Сокращённая запись: `save-media: ~` (значение null), остальные ключи после неё. Источники:

- `locator` (любой тип локатора; по умолчанию CSS `img, video, audio`, если `types` не задан): `img`/`source` дают самого большого кандидата `srcset` (по дескриптору `w`/`x`), иначе `currentSrc`/`src`; `video`/`audio` дают `currentSrc`/`src` и `src` дочерних `<source>`; `a` даёт `href`; прочие элементы - `src` или `href`. URL приводятся к абсолютным.
- `types` - типы ресурсов как в `resourceType` сетевого лога (`image`, `media`, `font`, ...): URL успешных ответов (статус < 400) среди последних 500 записей сетевого лога вкладки. С `types` без `locator` используется только сетевой лог; с обоими - оба источника.

`pattern` - регулярное выражение Go (без привязки к краям, как в условии `urlMatches`), которому должны соответствовать URL; неверное выражение - ошибка валидации. URL дедуплицируются; `limit` (по умолчанию 100) ограничивает число файлов, `maxBytes` пропускает более крупные файлы (по умолчанию без ограничения). `http`/`https` скачиваются как в `download` (cookies сессии, user agent, referer, прокси-релей; `timeout` на каждый файл); `data:` декодируются (base64 или percent-encoding); `blob:` читаются на странице до `maxBytes` или 10 МБ; остальные схемы пропускаются. Имена берутся из URL, очищаются как в `download` и уникальны (`name-1.ext`), для `data:` - `data.<ext>`. Ошибка одного файла не роняет шаг: он попадает в `skipped`. Шаг сохраняет `{saved: [{url, file, bytes, mimeType}], skipped: [{url, reason}]}` (длинные `data:` URL сокращаются) и поддерживает `as`.

```yaml
- open: https://books.toscrape.com/
- action: save-media
  locator: "article.product_pod img"
  dir: out/covers
- action: save-media
  types: [image, media]
  pattern: "\\.(jpg|png|mp4)(\\?|$)"
  dir: out/net
  limit: 50
  maxBytes: 5000000
```

#### `capture-start`, `capture-get`, `capture-stop`

Записывают тела ответов (XHR, fetch, ...) одной вкладки. Все три принимают краткую запись с null (`- capture-start: ~` и другие ключи после него) или `action:`. Перехват работает на вкладку (`page` шага или текущая); вкладки, открытые позже, не перехватываются.

- `capture-start` начинает запись. `pattern` - регулярное выражение Go (без привязки, как `urlMatches`), которому должен соответствовать URL ответа, без него - все URL; `types` - типы ресурсов как в `resourceType` сетевого лога (`xhr`, `fetch`, `document`, `script`, `image`, ...), без него - все; `limit` оставляет новейшие N тел (по умолчанию 100); `maxBytes` обрезает каждое тело и помечает его как truncated (по умолчанию 1048576). Новый `capture-start` сбрасывает прежний перехват. Запускайте его до действия, которое вызывает запросы (например, до `open`, чтобы поймать запросы при загрузке страницы). Тела читаются через CDP `Network.getResponseBody`, когда ответ полностью загружен; редиректы и неудавшиеся запросы не записываются.
- `capture-get` возвращает список записанных ответов, старые первыми, и поддерживает `as`: `{url, method, status, resourceType, mimeType, body, base64, truncated, file}`. `body` - разобранное значение для JSON MIME-типа (содержит `json`) без обрезки; строка для обрезанного или некорректного JSON, `text/*`, JavaScript и XML; строка base64 с `base64: true` для остального. `dir` дополнительно записывает каждое (возможно обрезанное) сырое тело в файл там (относительный путь внутри рабочего каталога, имя из пути URL, уникальное как у `save-media`); поле `file` есть только с `dir`. `clear: true` убирает возвращённые тела из перехвата (запись продолжается). Ждёт до `timeout` тела, которые ещё читаются; без запущенного перехвата - ошибка. В краткой записи с `clear` ставьте `capture-get` первым ключом, так как `clear` - ещё и имя действия (или используйте `action: capture-get`).
- `capture-stop` останавливает запись и сбрасывает записанные тела.

```yaml
- capture-start: ~
  pattern: "/api/"
  types: [xhr, fetch]
- open: https://example.com/
- click: "#load-more"
- action: capture-get
  dir: out/bodies
  as: responses
- capture-stop: ~
```

#### `evaluate` с `args`

`args` (любое значение YAML) передаётся в скрипт единственным аргументом, как `page.evaluate(script, arg)` в Playwright:

- с `args` `script` должен быть кодом функции, например `(a) => a.n + 1` или `({sel, n}) => ...`; функция вызывается с `args`;
- обычное выражение (`document.title`) игнорирует `args`; без `args` ничего не меняется;
- `${...}` подставляется во всех строках внутри `args` (во вложенных словарях и списках тоже); строка ровно `"${x}"` сохраняет тип `x` (число, список, словарь);
- `args` разрешён только у `evaluate` (иначе `'args' is not supported by '<action>'`); сокращение `evaluate: "(a) => ..."` принимает соседний ключ `args:`.

```yaml
vars: {sel: h1}
steps:
  - open: https://example.com
  - evaluate: "({sel, n}) => document.querySelector(sel).innerText.length + n"
    args: {sel: "${sel}", n: 10}
    as: size
```

#### `wait` с `any`

`wait` с `any` опрашивает, пока не выполнится одно из нескольких условий, и сообщает, какое именно:

- каждая альтернатива - обычное условие (те же ключи, что у `if` / `assert`: `exists`, `visible`, `text`, `url`, `urlMatches`, `title`, `var`, `not`, `all`, `any`);
- альтернативы проверяются по порядку, проход каждые 250 мс; побеждает первая истинная (минимум один проход делается всегда);
- лимит - `timeout` шага, а если он не задан - таймаут действий (`session.timeout`); у альтернативы собственного `timeout` быть не должно;
- `data` результата - `{matched: i}` (индекс с 0); `as: name` сохраняет `i` в переменную, и `if: {var: name, equals: 1}` ветвится по нему;
- по таймауту шаг падает: `wait any timed out after <мс>ms: none of [<альтернативы в JSON>]`;
- валидация: в `any` нужно хотя бы одно условие, нельзя сочетать с `waitUntil`, разрешён только у `wait`, а `as` у `wait` требует `any`.

```yaml
- wait:
    any:
      - visible: "#results"
      - text: "unusual traffic"
  timeout: 15000
  as: gate
- if: {var: gate, equals: 1}
  then:
    - fail: blocked by captcha
```

### Переменные

Подробности, подводные камни и примеры (типы, `${` в JS, запись файлов): [scenario-guide.md](scenario-guide.md).

Переменные задаются в корневом `vars` (значения по умолчанию) и переопределяются из командной строки: `autobrowser run-script -f s.yaml --var user=me --var pass=secret`.

- `${name}` подставляется во время выполнения во все строковые поля шага: `url`, `value`, `key`, `file`, `script`, `message`, значение локатора, строки условий, элементы `files`. Числовые поля (`timeout`) не подставляются.
- `${env.NAME}` читает переменную окружения `NAME`. Точечные пути индексируют словари и списки: `${item.url}`, `${error.message}`, `${rows.0}`.
- Строка, состоящая ровно из одного `${...}`, сохраняет тип значения (список, словарь, число); иначе значение вставляется как текст.
- `$${` - буквальное `${`. Неопределённая переменная - ошибка шага: `undefined variable: name`.
- Переменные глобальны на весь запуск. Итоговые переменные (без окружения) попадают в `vars` результата.
- Локатор-строка с `${...}` разбирается после подстановки, поэтому переменная может содержать `xpath=//a` или `text=Next`.
- `as: name` сохраняет результат действия в переменную `name` (`extract` -> значение, `evaluate` -> результат, `read`, `find-all`, `get-content`, `get-cookies`, `get-headers` -> весь `data`). Имя - простой идентификатор (`[A-Za-z_][A-Za-z0-9_]*`), а не шаблон: `as: first_${index}` - ошибка валидации. В цикле переменная перезаписывается на каждой итерации. `set` задаёт переменные напрямую.

```yaml
vars:
  base: https://quotes.toscrape.com
steps:
  - open: "${base}"
  - action: extract
    locator: h1
    as: title
  - assert: {var: title, contains: Quotes}
```

### Условия

Используются в `if`, `while` и `assert`. Условие - словарь ровно с одним из ключей:

| Ключ | Истинно, когда |
|------|----------------|
| `exists: <локатор>` | локатор находит хотя бы один элемент |
| `visible: <локатор>` | первое совпадение видимо |
| `text: <строка>` | текст страницы содержит строку |
| `url: <строка>` / `urlMatches: <regex>` | URL содержит строку / соответствует regex |
| `title: <строка>` | заголовок содержит строку |
| `var: <имя>` | переменная истинна (не задана = ложь); с `equals`, `contains` или `matches` сравнивается |
| `not: <условие>` | вложенное условие ложно |
| `all: [..]` / `any: [..]` | все / любое из условий истинны |

Regex в `urlMatches` и `matches`: синтаксис RE2 (Go regexp): без lookahead и обратных ссылок.

У простого условия есть `timeout: <мс>`: оно проверяется каждые 250 мс, пока не станет истинным или не истечёт время. По умолчанию `0`: одна проверка без ожидания. Отсутствие элемента никогда не приводит к ошибке проверки.

### Опции шага

Любой шаг-действие принимает:

- `name` - метка, копируется в результат;
- `retry: N` - дополнительные попытки после ошибки (по умолчанию 0), `retryDelay: мс` между ними (по умолчанию 1000); в результате есть `attempts`;
- `optional: true` - ошибка записывается (`success: true`, `optional: true`, `error`) и никогда не останавливает сценарий;
- `stopOnError` - переопределить корневую настройку для шага;
- `page` - целевая вкладка.

### Блоки управления

Блок - шаг без `action`, определяется по ключу. Блоки принимают `name`.

```yaml
steps:
  - if: {exists: "#cookie-accept"}
    then:
      - click: "#cookie-accept"
    else:                      # необязательно
      - wait: 100

  - try:
      - click: "#maybe"
    catch:                     # необязательно; переменная "error" = {message, action, name}
      - screenshot: failed.png
    finally:                   # необязательно, выполняется всегда
      - get-cookies: ~

  - forEach: ["a", "b"]        # или "${list_var}"
    as: item                   # по умолчанию "item"; переменная "index" - позиция с нуля
    do:
      - open: "https://example.com/${item}"

  - repeat: 3                  # переменная "index"
    do:
      - action: scroll
        deltaY: 400

  - while: {exists: "a.next"}
    max: 50                    # по умолчанию 100; превышение - ошибка
    do:
      - click: "a.next"

  - include: common/login.yaml
```

`include` на этапе загрузки вставляет `steps` другого файла; его `vars` добавляются как значения по умолчанию под текущие. Путь задаётся относительно включающего файла и должен оставаться внутри его каталога (абсолютные пути, выход за каталог и циклы include - ошибки валидации). Для встроенных сценариев (MCP, HTTP API) базовый каталог - рабочий.

Семантика ошибок как у исключений:

- Шаг, упавший (после повторов, не `optional`) при действующем `stopOnError: true`, вызывает сбой; при `false` ошибка записывается и выполнение продолжается.
- `try` перехватывает сбой внутри себя: выполняется `catch` с переменной `error`, сбой помечается `handled: true`. Без `catch` сбой идёт дальше после `finally`. Сбой внутри `catch` или `finally` идёт дальше.
- `fail` падает сразу, его можно перехватить.
- Необработанный сбой на верхнем уровне останавливает сценарий. `success` сценария истинен, если нет необработанных и записанных сбоев; обработанные не считаются.

### Артефакты ошибок

`errorArtifacts: <каталог>` в сценарии или `autobrowser run-script --artifacts DIR`: при падении неопционального шага (последняя попытка) сохраняются скриншот области просмотра и HTML страницы как `<каталог>/<NNN>-<действие>.png` и `.html` (счётчик растёт в течение запуска). В результате шага появляется `artifacts: {screenshot, html}`. Пути подчиняются тем же правилам, что и другие выходные файлы (внутри рабочего каталога). Ошибка сохранения артефактов логируется и не пробрасывается.

### Поддержка в редакторах

`scenario.schema.json` в корне репозитория - JSON Schema (draft 2020-12) для файлов сценариев: автодополнение, подсказки и подсветка ошибок для всех действий, сокращённых шагов, условий и блоков. Схема нужна только редакторам; `autobrowser validate-script` проверяет встроенным в клиент валидатором.

Для одного файла (VS Code с расширением Red Hat YAML, Neovim/Helix с yaml-language-server) первая строка сценария:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/foxzi/autobrowser-client/main/scenario.schema.json
```

Для папки целиком, в `settings.json` VS Code:

```json
{
  "yaml.schemas": {
    "https://raw.githubusercontent.com/foxzi/autobrowser-client/main/scenario.schema.json": ["examples/*.yaml", "scenarios/**/*.yaml"]
  }
}
```

JetBrains IDE: Settings -> Languages & Frameworks -> Schemas and DTDs -> JSON Schema Mappings, добавьте файл или URL и шаблоны файлов. Внутри этого репозитория вместо URL подходит локальный путь (`./scenario.schema.json`).

### Валидация

`autobrowser validate-script -f s.yaml` загружает сценарий без запуска браузера. `run-script`, `browser_run_script` (MCP) и `POST /api/v1/session/{id}/script` выполняют ту же проверку до первого шага, поэтому некорректный сценарий не выполняется частично.

Проверка идёт встроенным в клиент валидатором (не по `scenario.schema.json`) и охватывает:

- имена действий, обязательные поля каждого действия (`open` требует `url`, `click` - `locator`, ...) и неизвестные ключи;
- типы локаторов и сокращённые строки, значения `waitUntil`, типы полей;
- сокращённые шаги, условия (ровно один основной ключ) и блоки (`try` требует `catch` или `finally`, `as` только у действий, возвращающих значение);
- `include`: файл существует, не выходит за каталог, нет циклов.

Значения `${...}` на этом этапе не подставляются: неопределённая переменная или локатор из переменной дают ошибку только при выполнении шага.

При успехе печатается `{"success": true, "steps": N, "stopOnError": bool}` (код выхода 0). При ошибке JSON выводится в stderr, код выхода 1:

```json
{"success": false, "error": {"code": "SCRIPT_VALIDATION_ERROR", "message": "1 validation error for ScriptDefinition\nsteps.0\n  Value error, 'open' step requires 'url' ..."}}
```

Сообщение содержит путь к некорректному полю (`steps.0` - первый шаг). MCP возвращает тот же текст как ошибку инструмента, HTTP API - как ответ 400 с тем же `code`.

### Результат выполнения

`run-script` печатает JSON `{success, sessionId, profile, steps, vars}` (`vars` - итоговые переменные); код выхода 1, если `success` ложен. Плоские шаги: `{action, success, durationMs, data, error}` плюс `name`, `attempts`, `optional`, `handled`, `artifacts` при необходимости. Блоки дают вложенные узлы:

- `if`: `{action: "if", success, condition: bool, branch: "then"|"else"|null, steps: [...]}`
- `try`: `{action: "try", success, steps: [...], catch: [...], finally: [...]}`
- `forEach` / `repeat` / `while`: `{action, success, iterations: [[...], ...]}`
- `include` разворачивается при загрузке и узла результата не имеет.
