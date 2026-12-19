# HTTP API / HTTP API

## English

### Purpose

`autobrowser-client` exposes an HTTP API for starting browser sessions, managing profiles, extracting page data, and performing interactive browser actions.

The API is intended for remote or service-to-service control when plain CLI execution is not enough.

### Base path and versioning

- Base prefix: `/api/v1`
- Health endpoint: `/health`
- Readiness endpoint: `/ready`

Backward-incompatible changes should only be introduced in a new API version.

### General response format

Successful response shape:

```json
{
  "success": true,
  "sessionId": "sess_123",
  "pageId": "page_1",
  "action": "click",
  "durationMs": 124,
  "result": {}
}
```

Error response shape:

```json
{
  "success": false,
  "error": {
    "code": "TIMEOUT",
    "message": "Locator.click: Timeout 10000ms exceeded. ..."
  }
}
```

Request body validation errors use the FastAPI format: HTTP 422 with `{"detail": [...]}`. `POST /api/v1/profile/create` answers an invalid name with HTTP 400 and `{"detail": "..."}`; an existing name gives HTTP 409 and the `PROFILE_EXISTS` error object.

### Authentication

- API authentication is optional: it is on when `api.token` / `AUTOBROWSER_API_TOKEN` is set.
- Every request then needs the header below, otherwise HTTP 401 with code `UNAUTHORIZED`.
- `/health`, `/ready`, `/docs` and `/openapi.json` stay open.

Header:

```http
Authorization: Bearer <token>
```

### Core endpoints

#### Service endpoints

- `GET /health` - liveness check
- `GET /ready` - readiness check
- `GET /api/v1/info` - name, version, API host and port

#### Session management

- `POST /api/v1/browser/start` - start browser session
- `GET /api/v1/sessions` - list all active sessions
- `GET /api/v1/session/{id}` - get session status
- `POST /api/v1/session/{id}/stop` - stop active session

#### Profile management

- `POST /api/v1/profile/create` - create profile
- `GET /api/v1/profiles` - list profile names; with `?details=true` objects with `name`, `path`, `sizeBytes`, `lockedBy`, `extensions`, `proxy` (password hidden, `null` without one), `modified`
- `GET /api/v1/profile/{name}` - details: the list entry plus `fingerprint` and `extensions`
- `POST /api/v1/profile/{name}/rename` - body `{"newName": "..."}`; answer `{"success": true, "profile": new, "from": old, "path": dir}`
- `POST /api/v1/profile/{name}/copy` - body `{"newName": "..."}`; like rename plus `note`; caches and `fingerprint.json` are not copied, the copy gets a new fingerprint at its first start
- `DELETE /api/v1/profile/{name}` - delete; answer `{"success": true, "profile": name, "deleted": dir}`
- `POST /api/v1/profile/{name}/clear` - body `{"cookies": bool, "cache": bool, "storage": bool, "history": bool, "all": bool}`; at least one must be true, otherwise 400 `INVALID_ARGUMENT`; answer `{"success": true, "profile": name, "cleared": [...], "removed": [...]}`
- `GET /api/v1/profile/{name}/export` - the profile as `application/zip` (`<name>.zip`) without caches and runtime files; the proxy user and password are removed from `profile.json` unless `?withSecrets=true`
- `POST /api/v1/profile/import?name=<name>&force=true` - the raw zip as the request body (`Content-Type: application/zip`, up to 2 GiB); `name` defaults to the top directory of the archive (400 if it has none), `force` replaces an existing profile; answer `{"success": true, "profile": name, "path": dir}`
- `GET /api/v1/profile/{name}/proxy` - the profile proxy with the password hidden: `{"success": true, "profile": name, "proxy": "socks5://user:***@host:1080" | null}`
- `PUT /api/v1/profile/{name}/proxy` - body `{"proxy": "socks5://user:pass@host:1080"}` (socks5, socks5h or http; anything else 400 `INVALID_ARGUMENT`); answer like GET; needs an unused profile
- `DELETE /api/v1/profile/{name}/proxy` - remove the proxy; answer `{"success": true, "profile": name, "cleared": true|false}`
- `POST /api/v1/profile/{name}/proxy/test` - exit IP through the proxy: `{"success": true, "profile", "proxy", "ip", "country", "timezone", "latencyMs"}`; 400 `INVALID_ARGUMENT` when the profile has no proxy, 422 `ACTION_FAILED` when the proxy does not answer; works while the profile is in use
- `POST /api/v1/profile/{name}/cookies?domain=<domain>&replace=true` - the cookie file as the raw request body (up to 10 MiB): Netscape `cookies.txt`, Cookie-Editor JSON or Playwright `storageState` (format detected; `storageState` also sets `localStorage`, loading each origin); answer `{"success": true, "profile", "format", "imported", "sessionConverted", "skipped": [...]}` plus `localStorage` for `storageState`; a file without a cookie is 400 `INVALID_ARGUMENT`
- `GET /api/v1/profile/{name}/cookies?format=json|netscape&domain=<domain>` - the cookies of the profile as a file (`application/json` by default, `text/plain` for `netscape`)
- `GET /api/v1/profile/{name}/cookies/summary?domain=<domain>` - the count per domain without values: `{"success": true, "profile", "total", "domains": [{"domain", "count"}]}`

Rename, copy, delete, clear, export, import with `force`, proxy `PUT`/`DELETE` and the cookie endpoints answer 409 `PROFILE_LOCKED` while a session uses the profile (the cookie endpoints start the profile in a headless browser, so it must be unused). Names follow the same rules as in `profile create`; an invalid name is 400 `INVALID_ARGUMENT`, a missing profile 404 `PROFILE_NOT_FOUND`. Details of profiles, the proxy and cookies: [profiles.md](profiles.md); `POST /api/v1/browser/start` with `profile` uses the profile proxy.

#### Page data

- `GET /api/v1/session/{id}/cookies` - get cookies
- `GET /api/v1/session/{id}/headers` - get request and response headers
- `GET /api/v1/session/{id}/content` - get page content (query param `fmt`: `html` or `text`)

`headers` and `content` take an optional query param `page_id` (default: the first tab).

#### DOM interaction

- `POST .../elements/find` - find element (body: `ElementRequest`)
- `POST .../elements/find-all` - find all matching elements (body: `ElementRequest`)
- `POST .../elements/read` - read element details: text, innerHTML, visible, enabled, checked, value (body: `ElementRequest`)
- `POST .../elements/click` - click element (body: `ClickRequest`, optional `double: true`)
- `POST .../elements/hover` - hover over element (body: `ElementRequest`)
- `POST .../elements/focus` - focus element (body: `ElementRequest`)
- `POST .../elements/fill` - fill input (body: `FillRequest`, optional `clearBefore: true`)
- `POST .../elements/clear` - clear input (body: `ElementRequest`)
- `POST .../elements/select` - select option (body: `SelectRequest`, `option: string | string[]`)
- `POST .../elements/check` - check/uncheck checkbox (body: `CheckRequest`, `checked: bool`)
- `POST .../elements/wait` - wait for element or navigation (body: `WaitRequest`)
- `POST .../forms/submit` - submit form (body: `ElementRequest`)

> All DOM paths are prefixed with `/api/v1/session/{id}/pages/{pageId}`.

#### Mouse and keyboard

- `POST .../mouse/move` - move to coordinates (body: `MouseMoveRequest`)
- `POST .../mouse/move-to` - move to element by locator (body: `ElementRequest`)
- `POST .../mouse/scroll` - scroll by delta (body: `ScrollRequest`)
- `POST .../mouse/scroll-to` - scroll to element (body: `ElementRequest`)
- `POST .../mouse/move-random` - human-like random movement (body: `MouseRandomRequest`)
- `POST .../keyboard/press` - press key (body: `PressRequest`)

> All mouse/keyboard paths are prefixed with `/api/v1/session/{id}/pages/{pageId}`.

#### Action chains

- `POST /api/v1/session/{id}/pages/{pageId}/actions/run` - run a sequence of actions
- `POST /api/v1/session/{id}/script` - run a scenario (variables, conditions, loops) on the session; see "Run script"

#### Pages and agent operations

- `GET /api/v1/session/{id}/pages` - list open tabs (tabs opened by the page, e.g. popups, are registered automatically)
- `POST /api/v1/session/{id}/pages` - open a new tab (body: `{"url": "..."}`, optional)
- `DELETE /api/v1/session/{id}/pages/{pageId}` - close a tab
- `GET .../snapshot` - accessibility tree with `[ref=eN]` marks (query param `timeout`, default 10000); pass a ref as locator `{"type": "ref", "value": "e2"}`
- `POST .../screenshot` - PNG in base64 (body: `fullPage`, optional `locator` for one element)
- `POST .../navigate` - go to URL (body: `url`, `waitUntil`, `timeout`)
- `POST .../history` - `direction`: `back`, `forward` or `reload`
- `POST .../download` - download a file (body: `url` or `locator`, exactly one; `dir`, default `downloads`; `file`; `maxBytes`, default none, a larger file is removed and the step fails; `timeout`, default 30000); result `{file, bytes, url, mimeType}`, invalid combination -> 400 `INVALID_ARGUMENT`; rules in [scripts.md](scripts.md)
- `POST .../media/save` - save page media (body: `locator` and/or `types`, network log resource types; `pattern`, regex for URLs; `dir`, default `media`; `limit`, default 100; `maxBytes`; `timeout`, default 30000, per file); result `{saved: [{url, file, bytes, mimeType}], skipped: [{url, reason}]}`; rules in [scripts.md](scripts.md)
- `POST .../capture/start` - start recording response bodies of the tab (body: `pattern`, regex for URLs; `types`, resource types; `limit`, default 100; `maxBytes`, default 1048576); a new start drops the earlier capture; rules in [scripts.md](scripts.md)
- `POST .../capture/get` - recorded responses, oldest first (body: `dir`, also write the bodies to files; `clear`, default false, drop the returned bodies; `timeout`, default 30000); result is a list of `{url, method, status, resourceType, mimeType, body, base64, truncated, file}`; no capture started -> error
- `POST .../capture/stop` - stop recording and drop the bodies (no body)
- `POST .../evaluate` - run JS expression or function source (body: `expression`, `isolated`, default main world)
- `POST .../wait-text` - wait for text to appear, or to disappear with `gone: true`
- `POST .../elements/upload` - attach local files (body: `locator`, `files`: server-side paths); works on `input[type=file]` or on an element that opens a file chooser
- `GET .../logs/{kind}` - event log of the tab, `kind`: `console`, `network` or `dialogs`; `?clear=true` empties it after reading (last 500 entries kept)
- `POST /api/v1/session/{id}/dialog-policy` - how to answer `alert`/`confirm`/`prompt` (body: `accept`, `promptText`); default is dismiss, every dialog is recorded in `logs/dialogs`

> Console log contains only browser-level messages (failed resources, security warnings). Page `console.log` and uncaught errors are not recorded, to stay undetectable (the CDP `Runtime` domain stays off).

> Refs are valid until the page changes; take a new snapshot after navigation or DOM updates.

### Request models

#### ElementRequest

```json
{ "locator": { "type": "css", "value": "..." }, "timeout": 10000 }
```

#### ClickRequest

```json
{ "locator": { "type": "css", "value": "..." }, "timeout": 10000, "double": false }
```

#### FillRequest

```json
{ "locator": { "type": "css", "value": "..." }, "value": "text", "clearBefore": false, "timeout": 10000 }
```

#### SelectRequest

```json
{ "locator": { "type": "css", "value": "..." }, "option": "value", "timeout": 10000 }
```

#### CheckRequest

```json
{ "locator": { "type": "css", "value": "..." }, "checked": true, "timeout": 10000 }
```

#### WaitRequest

```json
{ "locator": { "type": "css", "value": "..." }, "state": "visible", "timeout": 10000 }
```

Without locator (wait for navigation):

```json
{ "waitUntil": "load", "timeout": 10000 }
```

#### MouseMoveRequest

```json
{ "x": 100, "y": 200, "steps": 1 }
```

#### ScrollRequest

```json
{ "deltaX": 0, "deltaY": 500 }
```

#### MouseRandomRequest

```json
{ "startX": 0, "startY": 0, "endX": 500, "endY": 300, "steps": 25, "durationMs": 300, "jitter": 3.0, "seed": null }
```

#### PressRequest

```json
{ "key": "Enter" }
```

#### ActionChainRequest

```json
{ "steps": [ { "action": "click", "locator": { "type": "css", "value": "..." } } ], "timeout": 10000 }
```

### Shared request objects

#### Locator

```json
{
  "locator": {
    "type": "css",
    "value": "button[type='submit']"
  }
}
```

Supported `type` values:

- `css`
- `xpath`
- `id`
- `name`
- `class`
- `text`
- `attribute`
- `ref` - ref from `snapshot` (e.g. `e2`)

#### Wait options

`WaitRequest` with a `locator` waits for the element `state`: `attached`, `detached`, `visible` (default) or `hidden`.
Without a locator it waits for the page load state `waitUntil`: `load` (default), `domcontentloaded` or `networkidle`.
`navigate` takes the same `waitUntil` values plus `commit` (it is ignored: the binary always waits for `load`). `timeout` is in milliseconds.

### Example requests

#### Start browser session

Note: the browser engine (`clearcote`, `fingerprint-chromium` or `cloakbrowser`) is a process-wide setting configured via config file or `AUTOBROWSER_BROWSER_ENGINE` env var. It is not a per-session or per-request parameter.

```json
{
  "headless": true,
  "urls": ["https://example.com"],
  "profile": "test1",
  "userAgent": "Mozilla/5.0",
  "viewport": {"width": 1920, "height": 1080}
}
```

#### Find element

```json
{
  "locator": {
    "type": "css",
    "value": "button[type='submit']"
  },
  "timeout": 5000
}
```

#### Fill input

```json
{
  "locator": {
    "type": "name",
    "value": "email"
  },
  "value": "user@example.com",
  "clearBefore": true,
  "timeout": 5000
}
```

#### Run action chain

```json
{
  "steps": [
    {
      "action": "find",
      "locator": {
        "type": "id",
        "value": "login"
      }
    },
    {
      "action": "fill",
      "locator": {
        "type": "name",
        "value": "username"
      },
      "value": "demo-user"
    }
  ]
}
```

#### Run script

`POST /api/v1/session/{id}/script` runs a scenario in the format of [`scripts.md`](scripts.md) on an existing session. The scenario `session` block is ignored.

```json
{
  "script": {
    "steps": [
      {"open": "https://example.com"},
      {"action": "extract", "locator": "p", "as": "intro"},
      {"assert": {"var": "intro", "contains": "documentation"}}
    ]
  },
  "vars": {"key": "value"},
  "pageId": "page_1"
}
```

- `script` - an object, or a YAML string (`include` paths are relative to the server working directory);
- `vars` - optional, overrides the scenario `vars`;
- `pageId` - optional, default is the first tab.

Response: `{"success", "sessionId", "steps", "vars", "durationMs"}`. A failing step gives HTTP 200 with `success: false` and the error inside `steps`; an invalid script gives HTTP 400 with `SCRIPT_VALIDATION_ERROR`.

### Error codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INVALID_ARGUMENT` | 400 | Bad request or invalid parameter (also: profile name, proxy URL, cookie file, profile archive) |
| `CONFIG_ERROR` | 400 | Configuration error |
| `SCRIPT_VALIDATION_ERROR` | 400 | Invalid scenario |
| `UNAUTHORIZED` | 401 | Missing or invalid token |
| `SESSION_NOT_FOUND` | 404 | Session ID not found |
| `PAGE_NOT_FOUND` | 404 | Page ID not found |
| `PROFILE_NOT_FOUND` | 404 | Profile not found |
| `PROFILE_EXISTS` | 409 | Profile with this name already exists |
| `PROFILE_LOCKED` | 409 | Profile is used by a running session |
| `ACTION_FAILED` | 422 | Browser action failed (JS error, element not found, etc.) |
| `NOT_IMPLEMENTED` | 501 | Feature not implemented |
| `BROWSER_START_FAILED` | 502 | Browser failed to start, profile locked by another process, session limit (`api.maxSessions`) reached |
| `TIMEOUT` | 504 | Operation timed out |
| `INTERNAL_ERROR` | 500 | Unexpected server error; any other code is also returned with 500 |

### OpenAPI

Interactive documentation is available at `/docs` (Swagger UI), `/redoc` and `/openapi.json` when the server is running. `/docs` and `/openapi.json` bypass token authentication. The OpenAPI document is `go/internal/api/openapi.json`, served by `autobrowser serve`.

## Русский

### Назначение

`autobrowser-client` предоставляет HTTP API для запуска браузерных сессий, управления профилями, получения данных страницы и выполнения интерактивных действий в браузере.

API предназначен для удаленного управления или взаимодействия между сервисами, когда обычного запуска через CLI недостаточно.

### Базовый путь и версионирование

- Базовый префикс: `/api/v1`
- Endpoint проверки живости: `/health`
- Endpoint проверки готовности: `/ready`

Несовместимые с предыдущими версиями изменения должны выноситься только в новую версию API.

### Общий формат ответа

Форма успешного ответа:

```json
{
  "success": true,
  "sessionId": "sess_123",
  "pageId": "page_1",
  "action": "click",
  "durationMs": 124,
  "result": {}
}
```

Форма ответа с ошибкой:

```json
{
  "success": false,
  "error": {
    "code": "TIMEOUT",
    "message": "Locator.click: Timeout 10000ms exceeded. ..."
  }
}
```

Ошибки валидации тела запроса - в формате FastAPI: HTTP 422 и `{"detail": [...]}`. `POST /api/v1/profile/create` на некорректное имя отвечает HTTP 400 и `{"detail": "..."}`; на уже существующее - HTTP 409 и объект ошибки `PROFILE_EXISTS`.

### Аутентификация

- Аутентификация API опциональна: включается, если задан `api.token` / `AUTOBROWSER_API_TOKEN`.
- Тогда каждый запрос должен передавать заголовок ниже, иначе HTTP 401 с кодом `UNAUTHORIZED`.
- `/health`, `/ready`, `/docs` и `/openapi.json` остаются открытыми.

Заголовок:

```http
Authorization: Bearer <token>
```

### Основные endpoints

#### Сервисные endpoints

- `GET /health` - проверка живости
- `GET /ready` - проверка готовности
- `GET /api/v1/info` - имя, версия, хост и порт API

#### Управление сессиями

- `POST /api/v1/browser/start` - запуск браузерной сессии
- `GET /api/v1/sessions` - список всех активных сессий
- `GET /api/v1/session/{id}` - получение статуса сессии
- `POST /api/v1/session/{id}/stop` - остановка активной сессии

#### Управление профилями

- `POST /api/v1/profile/create` - создание профиля
- `GET /api/v1/profiles` - список имен профилей; с `?details=true` объекты с `name`, `path`, `sizeBytes`, `lockedBy`, `extensions`, `proxy` (пароль скрыт, `null` без прокси), `modified`
- `GET /api/v1/profile/{name}` - подробности: запись списка плюс `fingerprint` и `extensions`
- `POST /api/v1/profile/{name}/rename` - тело `{"newName": "..."}`; ответ `{"success": true, "profile": new, "from": old, "path": dir}`
- `POST /api/v1/profile/{name}/copy` - тело `{"newName": "..."}`; ответ как у rename плюс `note`; кэши и `fingerprint.json` не копируются, копия получает новый отпечаток при первом запуске
- `DELETE /api/v1/profile/{name}` - удаление; ответ `{"success": true, "profile": name, "deleted": dir}`
- `POST /api/v1/profile/{name}/clear` - тело `{"cookies": bool, "cache": bool, "storage": bool, "history": bool, "all": bool}`; хотя бы одно должно быть true, иначе 400 `INVALID_ARGUMENT`; ответ `{"success": true, "profile": name, "cleared": [...], "removed": [...]}`
- `GET /api/v1/profile/{name}/export` - профиль как `application/zip` (`<name>.zip`) без кэшей и служебных файлов; имя пользователя и пароль прокси удаляются из `profile.json`, если нет `?withSecrets=true`
- `POST /api/v1/profile/import?name=<name>&force=true` - zip как сырое тело запроса (`Content-Type: application/zip`, до 2 ГиБ); `name` по умолчанию - верхний каталог архива (400, если его нет), `force` заменяет существующий профиль; ответ `{"success": true, "profile": name, "path": dir}`
- `GET /api/v1/profile/{name}/proxy` - прокси профиля со скрытым паролем: `{"success": true, "profile": name, "proxy": "socks5://user:***@host:1080" | null}`
- `PUT /api/v1/profile/{name}/proxy` - тело `{"proxy": "socks5://user:pass@host:1080"}` (socks5, socks5h или http; иначе 400 `INVALID_ARGUMENT`); ответ как у GET; нужен неиспользуемый профиль
- `DELETE /api/v1/profile/{name}/proxy` - удалить прокси; ответ `{"success": true, "profile": name, "cleared": true|false}`
- `POST /api/v1/profile/{name}/proxy/test` - выходной IP через прокси: `{"success": true, "profile", "proxy", "ip", "country", "timezone", "latencyMs"}`; 400 `INVALID_ARGUMENT`, если у профиля нет прокси, 422 `ACTION_FAILED`, если прокси не отвечает; работает и при занятом профиле
- `POST /api/v1/profile/{name}/cookies?domain=<domain>&replace=true` - файл cookies как сырое тело запроса (до 10 МиБ): Netscape `cookies.txt`, JSON Cookie-Editor или Playwright `storageState` (формат определяется сам; `storageState` ещё задаёт `localStorage`, загружая каждый origin); ответ `{"success": true, "profile", "format", "imported", "sessionConverted", "skipped": [...]}` и `localStorage` для `storageState`; файл без cookies - 400 `INVALID_ARGUMENT`
- `GET /api/v1/profile/{name}/cookies?format=json|netscape&domain=<domain>` - cookies профиля как файл (по умолчанию `application/json`, для `netscape` - `text/plain`)
- `GET /api/v1/profile/{name}/cookies/summary?domain=<domain>` - число cookies по доменам без значений: `{"success": true, "profile", "total", "domains": [{"domain", "count"}]}`

rename, copy, delete, clear, export, import с `force`, `PUT`/`DELETE` прокси и эндпоинты cookies отвечают 409 `PROFILE_LOCKED`, пока профиль используется сессией (эндпоинты cookies запускают профиль в headless-браузере, поэтому он должен быть свободен). Правила имен те же, что у `profile create`; некорректное имя - 400 `INVALID_ARGUMENT`, отсутствующий профиль - 404 `PROFILE_NOT_FOUND`. Подробности о профилях, прокси и cookies: [profiles.md](profiles.md); `POST /api/v1/browser/start` с `profile` использует прокси профиля.

#### Данные страницы

- `GET /api/v1/session/{id}/cookies` - получение cookies
- `GET /api/v1/session/{id}/headers` - получение заголовков запроса и ответа
- `GET /api/v1/session/{id}/content` - получение содержимого страницы (query-параметр `fmt`: `html` или `text`)

`headers` и `content` принимают необязательный query-параметр `page_id` (по умолчанию первая вкладка).

#### Работа с DOM

- `POST .../elements/find` - поиск элемента (тело: `ElementRequest`)
- `POST .../elements/find-all` - поиск всех совпадающих элементов (тело: `ElementRequest`)
- `POST .../elements/read` - чтение элемента: text, innerHTML, visible, enabled, checked, value (тело: `ElementRequest`)
- `POST .../elements/click` - клик по элементу (тело: `ClickRequest`, необязательное `double: true`)
- `POST .../elements/hover` - наведение на элемент (тело: `ElementRequest`)
- `POST .../elements/focus` - фокус на элемент (тело: `ElementRequest`)
- `POST .../elements/fill` - заполнение поля (тело: `FillRequest`, необязательное `clearBefore: true`)
- `POST .../elements/clear` - очистка поля (тело: `ElementRequest`)
- `POST .../elements/select` - выбор опции (тело: `SelectRequest`, `option: string | string[]`)
- `POST .../elements/check` - отметка/снятие чекбокса (тело: `CheckRequest`, `checked: bool`)
- `POST .../elements/wait` - ожидание элемента или навигации (тело: `WaitRequest`)
- `POST .../forms/submit` - отправка формы (тело: `ElementRequest`)

> Все DOM-пути начинаются с `/api/v1/session/{id}/pages/{pageId}`.

#### Мышь и клавиатура

- `POST .../mouse/move` - перемещение к координатам (тело: `MouseMoveRequest`)
- `POST .../mouse/move-to` - перемещение к элементу по локатору (тело: `ElementRequest`)
- `POST .../mouse/scroll` - прокрутка по дельте (тело: `ScrollRequest`)
- `POST .../mouse/scroll-to` - прокрутка к элементу (тело: `ElementRequest`)
- `POST .../mouse/move-random` - рандомное движение мыши (тело: `MouseRandomRequest`)
- `POST .../keyboard/press` - нажатие клавиши (тело: `PressRequest`)

> Все пути мыши/клавиатуры начинаются с `/api/v1/session/{id}/pages/{pageId}`.

#### Цепочки действий

- `POST /api/v1/session/{id}/pages/{pageId}/actions/run` - запуск последовательности действий
- `POST /api/v1/session/{id}/script` - запуск сценария (переменные, условия, циклы) в сессии; см. «Запуск сценария»

#### Вкладки и операции для агентов

- `GET /api/v1/session/{id}/pages` - список открытых вкладок (вкладки, открытые страницей, например popup, регистрируются автоматически)
- `POST /api/v1/session/{id}/pages` - открыть новую вкладку (тело: `{"url": "..."}`, необязательно)
- `DELETE /api/v1/session/{id}/pages/{pageId}` - закрыть вкладку
- `GET .../snapshot` - дерево доступности с метками `[ref=eN]` (query-параметр `timeout`, по умолчанию 10000); ref передается как локатор `{"type": "ref", "value": "e2"}`
- `POST .../screenshot` - PNG в base64 (тело: `fullPage`, необязательный `locator` для одного элемента)
- `POST .../navigate` - переход по URL (тело: `url`, `waitUntil`, `timeout`)
- `POST .../history` - `direction`: `back`, `forward` или `reload`
- `POST .../download` - скачать файл (тело: `url` или `locator`, ровно одно; `dir`, по умолчанию `downloads`; `file`; `maxBytes`, по умолчанию без ограничения, больший файл удаляется, а шаг падает; `timeout`, по умолчанию 30000); результат `{file, bytes, url, mimeType}`, недопустимая комбинация -> 400 `INVALID_ARGUMENT`; правила в [scripts.md](scripts.md)
- `POST .../media/save` - сохранить медиа страницы (тело: `locator` и/или `types`, типы ресурсов сетевого лога; `pattern`, regex для URL; `dir`, по умолчанию `media`; `limit`, по умолчанию 100; `maxBytes`; `timeout`, по умолчанию 30000, на каждый файл); результат `{saved: [{url, file, bytes, mimeType}], skipped: [{url, reason}]}`; правила в [scripts.md](scripts.md)
- `POST .../capture/start` - начать запись тел ответов вкладки (тело: `pattern`, regex для URL; `types`, типы ресурсов; `limit`, по умолчанию 100; `maxBytes`, по умолчанию 1048576); новый start сбрасывает прежний перехват; правила в [scripts.md](scripts.md)
- `POST .../capture/get` - записанные ответы, старые первыми (тело: `dir`, дополнительно записать тела в файлы; `clear`, по умолчанию false, убрать возвращённые тела; `timeout`, по умолчанию 30000); результат - список `{url, method, status, resourceType, mimeType, body, base64, truncated, file}`; перехват не запущен -> ошибка
- `POST .../capture/stop` - остановить запись и сбросить тела (без тела запроса)
- `POST .../evaluate` - выполнить JS-выражение или функцию (тело: `expression`, `isolated`, по умолчанию main world)
- `POST .../wait-text` - ждать появления текста, или исчезновения при `gone: true`
- `POST .../elements/upload` - прикрепить локальные файлы (тело: `locator`, `files`: пути на сервере); работает с `input[type=file]` и с элементом, который открывает выбор файла
- `GET .../logs/{kind}` - журнал событий вкладки, `kind`: `console`, `network` или `dialogs`; `?clear=true` очищает его после чтения (хранятся последние 500 записей)
- `POST /api/v1/session/{id}/dialog-policy` - как отвечать на `alert`/`confirm`/`prompt` (тело: `accept`, `promptText`); по умолчанию dismiss, каждый диалог записывается в `logs/dialogs`

> Журнал console содержит только сообщения уровня браузера (ошибки загрузки ресурсов, предупреждения безопасности). `console.log` страницы и необработанные ошибки не записываются, чтобы не выдавать автоматизацию (домен CDP `Runtime` выключен).

> Ref действительны, пока страница не изменилась; после навигации или обновления DOM сделайте новый snapshot.

### Модели запросов

#### ElementRequest

```json
{ "locator": { "type": "css", "value": "..." }, "timeout": 10000 }
```

#### ClickRequest

```json
{ "locator": { "type": "css", "value": "..." }, "timeout": 10000, "double": false }
```

#### FillRequest

```json
{ "locator": { "type": "css", "value": "..." }, "value": "text", "clearBefore": false, "timeout": 10000 }
```

#### SelectRequest

```json
{ "locator": { "type": "css", "value": "..." }, "option": "value", "timeout": 10000 }
```

#### CheckRequest

```json
{ "locator": { "type": "css", "value": "..." }, "checked": true, "timeout": 10000 }
```

#### WaitRequest

```json
{ "locator": { "type": "css", "value": "..." }, "state": "visible", "timeout": 10000 }
```

Без локатора (ожидание навигации):

```json
{ "waitUntil": "load", "timeout": 10000 }
```

#### MouseMoveRequest

```json
{ "x": 100, "y": 200, "steps": 1 }
```

#### ScrollRequest

```json
{ "deltaX": 0, "deltaY": 500 }
```

#### MouseRandomRequest

```json
{ "startX": 0, "startY": 0, "endX": 500, "endY": 300, "steps": 25, "durationMs": 300, "jitter": 3.0, "seed": null }
```

#### PressRequest

```json
{ "key": "Enter" }
```

#### ActionChainRequest

```json
{ "steps": [ { "action": "click", "locator": { "type": "css", "value": "..." } } ], "timeout": 10000 }
```

### Общие объекты запроса

#### Locator

```json
{
  "locator": {
    "type": "css",
    "value": "button[type='submit']"
  }
}
```

Поддерживаемые значения `type`:

- `css`
- `xpath`
- `id`
- `name`
- `class`
- `text`
- `attribute`
- `ref` - ref из `snapshot` (например `e2`)

#### Параметры ожидания

`WaitRequest` с `locator` ждёт состояние элемента `state`: `attached`, `detached`, `visible` (по умолчанию) или `hidden`.
Без локатора он ждёт состояние загрузки страницы `waitUntil`: `load` (по умолчанию), `domcontentloaded` или `networkidle`.
`navigate` принимает те же значения `waitUntil` и ещё `commit` (он игнорируется: бинарь всегда ждёт `load`). `timeout` - в миллисекундах.

### Примеры запросов

#### Запуск браузерной сессии

Примечание: движок браузера (`clearcote`, `fingerprint-chromium` или `cloakbrowser`) — это настройка уровня процесса, задаётся через конфиг-файл или переменную окружения `AUTOBROWSER_BROWSER_ENGINE`. Изменить его на уровне сессии или API-запроса нельзя.

```json
{
  "headless": true,
  "urls": ["https://example.com"],
  "profile": "test1",
  "userAgent": "Mozilla/5.0",
  "viewport": {"width": 1920, "height": 1080}
}
```

#### Поиск элемента

```json
{
  "locator": {
    "type": "css",
    "value": "button[type='submit']"
  },
  "timeout": 5000
}
```

#### Заполнение поля

```json
{
  "locator": {
    "type": "name",
    "value": "email"
  },
  "value": "user@example.com",
  "clearBefore": true,
  "timeout": 5000
}
```

#### Запуск цепочки действий

```json
{
  "steps": [
    {
      "action": "find",
      "locator": {
        "type": "id",
        "value": "login"
      }
    },
    {
      "action": "fill",
      "locator": {
        "type": "name",
        "value": "username"
      },
      "value": "demo-user"
    }
  ]
}
```

#### Запуск сценария

`POST /api/v1/session/{id}/script` выполняет сценарий формата [`scripts.md`](scripts.md) в существующей сессии. Блок `session` сценария игнорируется.

```json
{
  "script": {
    "steps": [
      {"open": "https://example.com"},
      {"action": "extract", "locator": "p", "as": "intro"},
      {"assert": {"var": "intro", "contains": "documentation"}}
    ]
  },
  "vars": {"key": "value"},
  "pageId": "page_1"
}
```

- `script` - объект или строка YAML (пути `include` задаются относительно рабочего каталога сервера);
- `vars` - необязательно, переопределяет `vars` сценария;
- `pageId` - необязательно, по умолчанию первая вкладка.

Ответ: `{"success", "sessionId", "steps", "vars", "durationMs"}`. Упавший шаг даёт HTTP 200 с `success: false` и ошибкой внутри `steps`; некорректный сценарий - HTTP 400 с `SCRIPT_VALIDATION_ERROR`.

### Коды ошибок

| Код | HTTP-статус | Описание |
|-----|-------------|----------|
| `INVALID_ARGUMENT` | 400 | Некорректный запрос или параметр (в том числе имя профиля, URL прокси, файл cookies, архив профиля) |
| `CONFIG_ERROR` | 400 | Ошибка конфигурации |
| `SCRIPT_VALIDATION_ERROR` | 400 | Некорректный сценарий |
| `UNAUTHORIZED` | 401 | Отсутствующий или недействительный токен |
| `SESSION_NOT_FOUND` | 404 | Сессия не найдена |
| `PAGE_NOT_FOUND` | 404 | Страница не найдена |
| `PROFILE_NOT_FOUND` | 404 | Профиль не найден |
| `PROFILE_EXISTS` | 409 | Профиль с таким именем уже существует |
| `PROFILE_LOCKED` | 409 | Профиль используется запущенной сессией |
| `ACTION_FAILED` | 422 | Ошибка действия в браузере (ошибка JS, элемент не найден и т.п.) |
| `NOT_IMPLEMENTED` | 501 | Функция не реализована |
| `BROWSER_START_FAILED` | 502 | Браузер не удалось запустить, профиль занят другим процессом, достигнут лимит сессий (`api.maxSessions`) |
| `TIMEOUT` | 504 | Таймаут операции |
| `INTERNAL_ERROR` | 500 | Непредвиденная ошибка сервера; любой другой код тоже возвращается с 500 |

### OpenAPI

Интерактивная документация доступна по адресам `/docs` (Swagger UI), `/redoc` и `/openapi.json` при запущенном сервере. `/docs` и `/openapi.json` не требуют токена. Документ OpenAPI лежит в `go/internal/api/openapi.json` и отдаётся командой `autobrowser serve`.
