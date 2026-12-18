# Scenario guide: variables, templates, JS / Руководство по сценариям: переменные, шаблоны, JS

Practical companion to [scripts.md](scripts.md) (the reference of all actions and fields).
Every behaviour below was checked by running scenarios.

Практическое дополнение к [scripts.md](scripts.md) (справочник всех действий и полей).
Всё описанное ниже проверено запуском сценариев.

- [English](#english)
- [Русский](#русский)

---

## English

### 1. Running a scenario

```bash
autobrowser validate-script -f examples/google-search.yaml      # check without a browser
autobrowser run-script -f examples/google-search.yaml \
  -p youtube \                                 # saved profile (cookies, logins)
  --proxy socks5://127.0.0.1:1080 \            # overrides session.proxy
  --var "query=autobrowser github" \           # override vars (repeatable)
  -o result.json                               # JSON result to a file instead of stdout
AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser run-script -f s.yaml   # choose the engine
```

The engine is chosen with `AUTOBROWSER_BROWSER_ENGINE`: clearcote, chrome, fingerprint-chromium or cloakbrowser
(see [go/README.md](../go/README.md)).

The result is JSON `{success, sessionId, profile, steps, vars}`; the exit code is 1 when `success` is false.
Read a value from it: `jq '.vars.results.items' result.json`.

### 2. Variables: where they come from

| Source | Example | Notes |
|--------|---------|-------|
| `vars` in the file | `vars: {query: test}` | defaults, any YAML type |
| `--var NAME=VALUE` | `--var n=3` | overrides `vars`; the value is **always a string** (`"3"`, not `3`) |
| `vars` of an included file | `include: common/login.yaml` | added as defaults below the current ones |
| `as: name` on a step | `evaluate` ... `as: results` | stored only when the step succeeded |
| `set` step | `set: {page: 1}` | sets or overwrites variables |
| loops | `forEach` -> `item` (or `as:`), `index` | `index` is set by `forEach`, `repeat`, `while` |
| `try`/`catch` | `error` = `{message, action, name}` | set before `catch` runs |
| environment | `${env.HOME}` | read-only, not copied into `vars` of the result |

All variables are **global for the run**: there is no block scope. `item`, `index` and `error` stay
defined after their loop or `catch` and are overwritten by the next loop or `catch`.
Use different `as:` names for nested loops, otherwise the inner loop overwrites the outer `item`;
`index` is always the innermost loop's position.

What `as:` stores:

| Action | Stored value |
|--------|--------------|
| `extract` | `data.value` (string, or list with `all: true`; objects with `fields`) |
| `evaluate` | `data.result` (what the JS returned) |
| `read`, `find-all`, `get-content`, `get-cookies`, `get-headers` | the whole `data` |
| `download`, `save-media` | the whole `data` (`{file, bytes, url, mimeType}` / `{saved, skipped}`) |
| `capture-get` | the list of responses (`data`) |

If an `optional: true` step fails, its `as:` variable is **not** set. A later `${name}` then fails
with `undefined variable: name`; guard with `if: {var: name}` (an undefined variable is false there).

### 3. Templates `${...}`

Substitution happens right before a step runs, in every string field of the step (including
`script` of `evaluate`, `locator`, `file`, `value`, `url`, `message`), in conditions of `if`/`while`/`assert`,
in `forEach` and `repeat`, and in the values of `set`.
It does not happen in `as` (a plain name) and in the `include` path (resolved at load time).

| Syntax | Meaning |
|--------|---------|
| `${name}` | variable |
| `${a.b.c}` | key of a dict |
| `${rows.0}`, `${results.items.0.url}` | element of a list by index |
| `${env.NAME}` | environment variable (undefined if not set) |
| `$${` | literal `${` (no substitution) |

Two modes:

1. **The whole string is one template** (`"${obj}"`): the value keeps its type: list, dict, number,
   bool. This is how `forEach: "${links}"` gets a list and `set: {copy: "${obj}"}` copies a dict.
2. **Template inside text** (`"page ${n} of ${total}"`): the value is converted to text.
   Strings and numbers look as expected, but a dict becomes
   `{'a': 1, 'b': True, 'c': None}` and a list `['x', 'y']`: Python-style syntax, **not JSON**.
   To put a structure into text, build the string in JS first (`JSON.stringify(...)`) and store it with `as:`.

Type pitfalls:

- A dict or list put as a whole into a field that expects text (`value: "${obj}"` of `save`/`type`)
  is a step error `invalid value after substitution: value: Input should be a valid string`.
  Like any step error it can be caught with `try`, skipped with `optional: true`, and it respects
  `stopOnError`. Numbers are fine (`value: "${n}"` writes `3`).
- `--var n=3` gives the string `"3"`: `if: {var: n, equals: 3}` is false, `equals: "3"` is true.
  `repeat: "${n}"` accepts both.
- `equals` compares with the YAML type: `equals: yes` is the boolean `true` (YAML 1.1), quote it: `"yes"`.
- Templates are not resolved by `validate-script`: an undefined variable shows up only at run time
  as a step error `undefined variable: name`.
- A locator string is parsed after substitution, so `click: "${target}"` with
  `--var "target=text=Next"` uses a text locator.

```yaml
vars:
  base: https://quotes.toscrape.com
  pages: [1, 2, 3]
steps:
  - forEach: "${pages}"                         # whole-string template -> list
    as: p                                       # index = 0, 1, 2
    do:
      - open: "${base}/page/${p}/"
      - action: extract
        locator: ".quote .text"
        all: true
        as: quotes
      - forEach: "${quotes}"                    # whole-string template -> list
        as: q
        do:
          - set: {last: "${q}"}
  - assert: {var: last}
```

### 4. JavaScript in `evaluate`

#### 4.1 What can be written in `script`

| Form | Example | Result |
|------|---------|--------|
| expression | `document.title + '!'` | value of the expression |
| several statements | `const a = 2; a * 2` | value of the last statement |
| function | `() => document.title` | return value |
| async function | `async () => { await new Promise(r => setTimeout(r, 500)); return 1 }` | awaited result |

- Without `args` the function gets **no arguments**; pass data with `args` (see 4.4).
- JS runs in the **main world** of the page: page globals (`window.jQuery`, app state) are visible,
  and the page sees changes you make.
- Long scripts: use a YAML block `script: |` (no quoting problems, line breaks kept).
- Put your own deadline into polling loops (as in
  `examples/google-search.yaml`: `while (Date.now() - t0 < 20000 && ...)`).

#### 4.2 What comes back

The result must be JSON-like. Checked conversions:

| JS value | `data.result` |
|----------|---------------|
| `undefined`, nothing returned | `null` |
| number, string, bool, plain object, array | as is |
| `Infinity` | `null` |
| `Date` | string `1970-01-01T00:00:00.000Z` |
| `Map`, `Set` | `{}` (data lost) - convert with `Object.fromEntries(...)` / `[...set]` |
| DOM element | `{}` (useless) - return `el.innerText`, `el.href` etc. |

Objects are converted with `JSON.stringify`. Return plain values to get a predictable result.

Return one object with everything you need, and store it with `as:`; then use `${results.items}`,
`${results.captcha}` in later steps.

#### 4.3 `${` inside JS: the most common trap

Templates are substituted in `script` **before** the JS runs. A JS template literal
`` `${x.title}` `` is therefore taken as a scenario variable and the step fails with
`undefined variable: x.title`. To avoid it, keep scenario variables out of the script text and
pass them with `args` (see 4.4). If the script itself needs a template literal, escape it:

```js
// $${ becomes ${ and JS gets its template literal
() => { const i = 1; return `n=$${i + 1}`; }           // -> "n=2"
```

`$` alone is not special: `$('a')`, `$x(...)`, `/\$\{/` regexes work unchanged.

#### 4.4 Passing variables into JS

Recommended: `args`. The value is passed to the function as its single argument (like
`page.evaluate(script, arg)` in Playwright), with no quoting problems:

```yaml
- action: evaluate
  script: "({word, n, items}) => document.title.includes(word) && items.length > n"
  args: {word: "${word}", n: 1, items: "${rows}"}
```

- With `args` the script must be a function source (`(a) => ...`); a plain expression ignores `args`.
- `${...}` is substituted in every string inside `args`; an exact `"${rows}"` keeps the type
  (list, dict, number), so structures arrive as real JS objects.
- A quote in a value (`it's "quoted"`) is not a problem.
- `args` exists only on `evaluate`.

Inserting `${...}` straight into the script text still works, but the value goes in as raw text,
**without escaping**:

```yaml
- action: evaluate
  script: "() => document.title.includes('${word}')"
```

- Fine only for controlled values (numbers, words, selectors without quotes).
- A value with a quote (`it's "quoted"`) breaks the JS: `SyntaxError`.
- A dict or list is inserted in Python-style syntax (`{'a': 1, 'b': True}`) and is not valid JS.
- Other ways out, when `args` is not an option:
  - keep user text out of JS: put it into the page with `type`/`fill` (`value: "${query}"`) and
    read it in JS from the DOM;
  - pass a URL-encoded value and decode it: `--var "q=it%27s"`, JS `decodeURIComponent('${q}')`;
  - for structures produced by a previous `evaluate`, return a JSON string there
    (`return JSON.stringify(obj)`, `as: obj_json`) and insert it as a JS literal:
    `() => { const o = ${obj_json}; return o.a; }` (JSON is valid JS).

#### 4.5 Navigation and timing

- If the page navigates while JS runs (a click or `press: Enter` started a load), the step fails with
  `Execution context was destroyed, most likely because of a navigation`. After an action that
  navigates, wait first: `wait: load`, or `action: wait` with `waitUntil: visible` and a `locator`
  of the element of the new page, then `evaluate`.
- `waitUntil: visible` with a comma-separated locator waits for whichever appears first
  (results **or** captcha); add `index: 0`, since several elements may match.
- Values read by JS from the page are a snapshot: re-run `evaluate` after the page changes.

#### 4.6 Wait for one of several conditions

When the page may end up in one of several states (results or captcha, logged in or login form),
use `wait` with `any` instead of a polling loop in JS. It returns the index of the first
condition that became true; store it with `as` and branch with `if`:

```yaml
- wait:
    any:
      - exists: "#results"            # index 0
      - text: "unusual traffic"       # index 1
      - urlMatches: "/sorry/"         # index 2
  timeout: 15000                      # the whole wait; no timeout inside alternatives
  as: state
- if: {var: state, equals: 0}
  then:
    - extract: "#results h3"
      as: first
  else:
    - fail: "blocked, state ${state}"
```

On timeout the step fails (`wait any timed out after 15000ms: none of [...]`); add `optional: true`
or a `try` to continue. Details: [scripts.md](scripts.md).

### 5. Writing files

| Step | Writes |
|------|--------|
| `screenshot: out.png` (`fullPage: true` for the whole page) | PNG |
| `save` with `file` | page HTML (`format: html`, default) or page text (`format: text`) |
| `save` with `file` and `value` | the given text (since 0.5.3): `value: "${results.text}"` |
| `download: <url>` or `download` with `locator` | a downloaded file in `dir` (default `downloads`) or in `file` |
| `action: save-media` | media files of the page in `dir` (default `media`) |
| `action: capture-get` with `dir` | raw response bodies in `dir` |
| `output.file` at the top level / `-o` | the whole JSON result |

- Paths are **relative to the working directory** and must stay inside it: absolute paths and `..`
  leading outside are rejected. Missing directories are created. Files written to an exact
  `file` path (`screenshot`, `save`, `download` with `file`, `output.file`) are overwritten. Files written
  into a `dir` (`download` without `file`, `save-media`, `capture-get` with `dir`) get a unique name:
  an existing file is kept and the new one becomes `name-1.ext`, `name-2.ext`.
- The file name can be a template: `file: "output/${query}.txt"` (keep the value file-name safe).
- To save several lines, build the text in `evaluate`, e.g.
  `text: items.map((x, i) => (i + 1) + '. ' + x.title + '\n   ' + x.url).join('\n') + '\n'`.
- To save JSON, return `JSON.stringify(data, null, 2)` from `evaluate` and save that string.
- Put screenshots into `finally`: they are taken even when a step failed.
- `download` takes a `url` (plain HTTP GET with the session cookies) or a `locator` (clicks it and waits for the browser download). In `dir` mode an existing file is not overwritten (`name-1.ext`); with `file` it is. `as: r` stores `{file, bytes, url, mimeType}`:
  `- download: https://example.com/report.csv` with `dir: out`. Details: [scripts.md](scripts.md).
- `save-media` (or `save-media: ~` with keys) saves images, video and audio: `locator` (default `img, video, audio`) and/or network log `types`, filtered by a regex `pattern`; `as: r` stores `{saved, skipped}`:
  `- {action: save-media, locator: "article img", dir: out/covers}`. Details: [scripts.md](scripts.md).
- `capture-start` / `capture-get` / `capture-stop` record response bodies of the tab (XHR, fetch, ...): start before the action that triggers the requests, `capture-get` with `as: r` stores a list `{url, method, status, resourceType, mimeType, body, base64, truncated, file}`; shorthand with null value (`- capture-start: ~`) works. Details: [scripts.md](scripts.md).

### 6. YAML details

- Quote locators that start with `#`: unquoted `#id` is a YAML comment.
- Quote values with `: `, `{`, `[`, or values like `yes`, `no`, `on`, `off`, `null`, `1.0`
  when they must stay strings.
- Prefer `"${...}"` in quotes; mandatory when the string starts with `{` or `[` or contains `: `.
- In double quotes `\n` is a newline and `\\` a backslash; inside `script: |` blocks everything is literal,
  so JS escapes (`'\n'`) reach JS as written.

### 7. Full example: search, results to a file, screenshot

`examples/google-search.yaml`, short version:

```yaml
session: {headless: true}
vars:
  query: playwright stealth browser
steps:
  - try:
      - open: https://www.google.com/
      - action: type
        locator: "textarea[name='q'], input[name='q']"
        value: "${query}"                       # text field: no escaping needed
      - press: Enter
      - wait:                                   # results or captcha, whichever comes first
          any:
            - exists: "#search a h3"            # index 0: results
            - urlMatches: "/sorry/"             # index 1: captcha
            - exists: "#captcha-form"           # index 2: captcha
        timeout: 20000
        as: gate
      - if: {var: gate, equals: 0}
        then:
          - action: evaluate
            as: results
            script: |
              () => {
                const items = [...document.querySelectorAll('#search a:has(h3)')].slice(0, 10)
                  .map(a => ({title: a.querySelector('h3').innerText, url: a.href}));
                return {
                  items,
                  // no JS template literal here: ${...} would be taken as a scenario variable
                  text: items.map((x, i) => (i + 1) + '. ' + x.title + '\n   ' + x.url).join('\n') + '\n',
                };
              }
          - action: save
            file: output/google-search.txt
            value: "${results.text}"
        else:
          - fail: "captcha for ${query}"
    finally:
      - screenshot: output/google-search.png
```

### 8. Debugging

- `autobrowser validate-script -f s.yaml` first: catches field names (`type` needs `value`, not `text`).
- `session: {headless: false}` in the scenario to watch the window; `errorArtifacts: output/err` (or `--artifacts`) saves a screenshot and HTML
  of each failed step.
- Print intermediate values: `evaluate` with `as:` and look at `vars` in the result JSON.
- Step errors are in `steps[].error`; `name:` on steps makes them easy to find.

---

## Русский

### 1. Запуск сценария

```bash
autobrowser validate-script -f examples/google-search.yaml      # проверка без браузера
autobrowser run-script -f examples/google-search.yaml \
  -p youtube \                                 # сохранённый профиль (cookies, входы)
  --proxy socks5://127.0.0.1:1080 \            # важнее, чем session.proxy
  --var "query=autobrowser github" \           # переопределить vars (можно несколько раз)
  -o result.json                               # JSON-результат в файл вместо stdout
AUTOBROWSER_BROWSER_ENGINE=clearcote autobrowser run-script -f s.yaml   # выбор движка
```

Движок выбирается через `AUTOBROWSER_BROWSER_ENGINE`: clearcote, chrome, fingerprint-chromium или cloakbrowser
(см. [go/README.ru.md](../go/README.ru.md)).

Результат - JSON `{success, sessionId, profile, steps, vars}`; код выхода 1, если `success` false.
Достать значение: `jq '.vars.results.items' result.json`.

### 2. Переменные: откуда берутся

| Источник | Пример | Замечания |
|----------|--------|-----------|
| `vars` в файле | `vars: {query: test}` | значения по умолчанию, любой тип YAML |
| `--var NAME=VALUE` | `--var n=3` | переопределяет `vars`; значение **всегда строка** (`"3"`, а не `3`) |
| `vars` подключённого файла | `include: common/login.yaml` | добавляются как значения по умолчанию ниже текущих |
| `as: name` у шага | `evaluate` ... `as: results` | сохраняется только при успехе шага |
| шаг `set` | `set: {page: 1}` | задаёт или перезаписывает переменные |
| циклы | `forEach` -> `item` (или `as:`), `index` | `index` задают `forEach`, `repeat`, `while` |
| `try`/`catch` | `error` = `{message, action, name}` | задаётся перед запуском `catch` |
| окружение | `${env.HOME}` | только чтение, в `vars` результата не попадает |

Все переменные **глобальны на весь прогон**: областей видимости у блоков нет. `item`, `index` и
`error` остаются после своего цикла или `catch` и перезаписываются следующим циклом или `catch`.
Во вложенных циклах давайте разные имена через `as:`, иначе внутренний цикл затрёт внешний `item`;
`index` всегда относится к самому внутреннему циклу.

Что сохраняет `as:`:

| Действие | Сохраняется |
|----------|-------------|
| `extract` | `data.value` (строка, или список при `all: true`; объекты с `fields`) |
| `evaluate` | `data.result` (то, что вернул JS) |
| `read`, `find-all`, `get-content`, `get-cookies`, `get-headers` | весь `data` |
| `download`, `save-media` | весь `data` (`{file, bytes, url, mimeType}` / `{saved, skipped}`) |
| `capture-get` | список ответов (`data`) |

Если шаг с `optional: true` упал, его переменная `as:` **не** задаётся. Тогда последующий `${name}`
падает с `undefined variable: name`; проверяйте через `if: {var: name}` (там неопределённая переменная = false).

### 3. Шаблоны `${...}`

Подстановка выполняется прямо перед запуском шага во всех строковых полях шага (включая `script`
у `evaluate`, `locator`, `file`, `value`, `url`, `message`), в условиях `if`/`while`/`assert`,
в `forEach` и `repeat`, в значениях `set`.
Не выполняется в `as` (простое имя) и в пути `include` (разбирается при загрузке).

| Синтаксис | Значение |
|-----------|----------|
| `${name}` | переменная |
| `${a.b.c}` | ключ словаря |
| `${rows.0}`, `${results.items.0.url}` | элемент списка по индексу |
| `${env.NAME}` | переменная окружения (если не задана - ошибка undefined) |
| `$${` | буквальный `${` (без подстановки) |

Два режима:

1. **Вся строка - один шаблон** (`"${obj}"`): значение сохраняет тип: список, словарь, число,
   bool. Так `forEach: "${links}"` получает список, а `set: {copy: "${obj}"}` копирует словарь.
2. **Шаблон внутри текста** (`"страница ${n} из ${total}"`): значение превращается в текст.
   Строки и числа выглядят как ожидается, но словарь становится
   `{'a': 1, 'b': True, 'c': None}`, а список `['x', 'y']`: это синтаксис в стиле Python, **не JSON**.
   Чтобы вставить структуру в текст, соберите строку в JS (`JSON.stringify(...)`) и сохраните через `as:`.

Подводные камни с типами:

- Словарь или список целиком в поле, которое ждёт текст (`value: "${obj}"` у `save`/`type`),
  - ошибка шага `invalid value after substitution: value: Input should be a valid string`.
  Как любая ошибка шага, она ловится через `try`, пропускается при `optional: true` и учитывает
  `stopOnError`. Числа подходят (`value: "${n}"` запишет `3`).
- `--var n=3` даёт строку `"3"`: `if: {var: n, equals: 3}` ложно, `equals: "3"` истинно.
  `repeat: "${n}"` принимает оба варианта.
- `equals` сравнивает с типом из YAML: `equals: yes` - это булево `true` (YAML 1.1), пишите `"yes"`.
- `validate-script` шаблоны не раскрывает: неопределённая переменная проявится только при запуске
  ошибкой шага `undefined variable: name`.
- Строка-локатор разбирается после подстановки, поэтому `click: "${target}"` с
  `--var "target=text=Next"` использует текстовый локатор.

```yaml
vars:
  base: https://quotes.toscrape.com
  pages: [1, 2, 3]
steps:
  - forEach: "${pages}"                         # шаблон на всю строку -> список
    as: p                                       # index = 0, 1, 2
    do:
      - open: "${base}/page/${p}/"
      - action: extract
        locator: ".quote .text"
        all: true
        as: quotes
      - forEach: "${quotes}"                    # шаблон на всю строку -> список
        as: q
        do:
          - set: {last: "${q}"}
  - assert: {var: last}
```

### 4. JavaScript в `evaluate`

#### 4.1 Что можно писать в `script`

| Форма | Пример | Результат |
|-------|--------|-----------|
| выражение | `document.title + '!'` | значение выражения |
| несколько операторов | `const a = 2; a * 2` | значение последнего оператора |
| функция | `() => document.title` | возвращённое значение |
| async-функция | `async () => { await new Promise(r => setTimeout(r, 500)); return 1 }` | дожидается результата |

- Без `args` функция **не получает аргументов**; данные передаются через `args` (см. 4.4).
- JS выполняется в **основном мире** страницы: видны глобальные объекты страницы (`window.jQuery`,
  состояние приложения), и страница видит ваши изменения.
- Длинные скрипты пишите блоком YAML `script: |` (нет проблем с кавычками, переносы сохраняются).
- В циклах ожидания ставьте свой предел времени (как в
  `examples/google-search.yaml`: `while (Date.now() - t0 < 20000 && ...)`).

#### 4.2 Что возвращается

Результат должен быть JSON-подобным. Проверенные преобразования:

| Значение JS | `data.result` |
|-------------|---------------|
| `undefined`, ничего не возвращено | `null` |
| число, строка, bool, обычный объект, массив | как есть |
| `Infinity` | `null` |
| `Date` | строка `1970-01-01T00:00:00.000Z` |
| `Map`, `Set` | `{}` (данные теряются) - преобразуйте `Object.fromEntries(...)` / `[...set]` |
| DOM-элемент | `{}` (бесполезно) - возвращайте `el.innerText`, `el.href` и т.п. |

Объекты преобразуются через `JSON.stringify`. Возвращайте простые значения, чтобы результат был предсказуемым.

Возвращайте один объект со всем нужным и сохраняйте его через `as:`; дальше используйте
`${results.items}`, `${results.captcha}` в следующих шагах.

#### 4.3 `${` внутри JS: самая частая ловушка

Шаблоны подставляются в `script` **до** запуска JS. Поэтому JS-шаблонная строка
`` `${x.title}` `` воспринимается как переменная сценария, и шаг падает с
`undefined variable: x.title`. Чтобы этого избежать, не вставляйте переменные сценария в текст
скрипта, а передавайте их через `args` (см. 4.4). Если шаблонная строка нужна самому скрипту,
экранируйте её:

```js
// $${ превращается в ${, и JS получает свою шаблонную строку
() => { const i = 1; return `n=$${i + 1}`; }           // -> "n=2"
```

Одиночный `$` не особенный: `$('a')`, `$x(...)`, регулярки `/\$\{/` работают без изменений.

#### 4.4 Передача переменных в JS

Рекомендуется `args`. Значение передаётся функции единственным аргументом (как
`page.evaluate(script, arg)` в Playwright), без проблем с кавычками:

```yaml
- action: evaluate
  script: "({word, n, items}) => document.title.includes(word) && items.length > n"
  args: {word: "${word}", n: 1, items: "${rows}"}
```

- С `args` скрипт должен быть кодом функции (`(a) => ...`); обычное выражение игнорирует `args`.
- `${...}` подставляется во всех строках внутри `args`; строка ровно `"${rows}"` сохраняет тип
  (список, словарь, число), поэтому структуры приходят настоящими объектами JS.
- Кавычка в значении (`it's "quoted"`) не проблема.
- `args` есть только у `evaluate`.

Вставка `${...}` прямо в текст скрипта по-прежнему работает, но значение вставляется как сырой текст,
**без экранирования**:

```yaml
- action: evaluate
  script: "() => document.title.includes('${word}')"
```

- Подходит только для контролируемых значений (числа, слова, селекторы без кавычек).
- Значение с кавычкой (`it's "quoted"`) ломает JS: `SyntaxError`.
- Словарь или список вставляется в синтаксисе в стиле Python (`{'a': 1, 'b': True}`) - это не JS.
- Другие выходы, когда `args` не подходит:
  - не пускать пользовательский текст в JS: ввести его на страницу через `type`/`fill`
    (`value: "${query}"`) и прочитать в JS из DOM;
  - передать значение в URL-кодировке и раскодировать: `--var "q=it%27s"`, в JS `decodeURIComponent('${q}')`;
  - для структур из предыдущего `evaluate` вернуть там JSON-строку
    (`return JSON.stringify(obj)`, `as: obj_json`) и вставить её как литерал JS:
    `() => { const o = ${obj_json}; return o.a; }` (JSON - валидный JS).

#### 4.5 Навигация и тайминги

- Если во время работы JS страница уходит на другой адрес (клик или `press: Enter` начали загрузку),
  шаг падает с `Execution context was destroyed, most likely because of a navigation`. После действия,
  вызывающего переход, сначала ждите: `wait: load` или `action: wait` с `waitUntil: visible` и
  `locator` элемента новой страницы, потом `evaluate`.
- `waitUntil: visible` с локатором через запятую ждёт то, что появится первым (результаты **или**
  капча); добавьте `index: 0`, так как совпасть может несколько элементов.
- Значения, прочитанные JS со страницы, - снимок: после изменений страницы запускайте `evaluate` заново.

#### 4.6 Ждать одно из нескольких условий

Если страница может прийти в одно из нескольких состояний (результаты или капча, вход выполнен или
форма входа), используйте `wait` с `any` вместо цикла опроса в JS. Он возвращает индекс первого
условия, которое стало истинным; сохраните его через `as` и ветвитесь через `if`:

```yaml
- wait:
    any:
      - exists: "#results"            # индекс 0
      - text: "unusual traffic"       # индекс 1
      - urlMatches: "/sorry/"         # индекс 2
  timeout: 15000                      # на весь wait; внутри альтернатив timeout нельзя
  as: state
- if: {var: state, equals: 0}
  then:
    - extract: "#results h3"
      as: first
  else:
    - fail: "blocked, state ${state}"
```

По таймауту шаг падает (`wait any timed out after 15000ms: none of [...]`); чтобы продолжить, добавьте
`optional: true` или `try`. Подробности: [scripts.md](scripts.md).

### 5. Запись файлов

| Шаг | Что пишет |
|-----|-----------|
| `screenshot: out.png` (`fullPage: true` - вся страница) | PNG |
| `save` с `file` | HTML страницы (`format: html`, по умолчанию) или текст страницы (`format: text`) |
| `save` с `file` и `value` | заданный текст (с 0.5.3): `value: "${results.text}"` |
| `download: <url>` или `download` с `locator` | скачанный файл в `dir` (по умолчанию `downloads`) или в `file` |
| `action: save-media` | медиафайлы страницы в `dir` (по умолчанию `media`) |
| `action: capture-get` с `dir` | сырые тела ответов в `dir` |
| `output.file` на верхнем уровне / `-o` | весь JSON-результат |

- Пути **относительно рабочего каталога** и должны оставаться внутри него: абсолютные пути и `..`
  за его пределы отклоняются. Недостающие каталоги создаются. Файлы, записываемые по точному
  пути `file` (`screenshot`, `save`, `download` с `file`, `output.file`), перезаписываются. Файлы, записываемые
  в `dir` (`download` без `file`, `save-media`, `capture-get` с `dir`), получают уникальное имя:
  существующий файл сохраняется, новый становится `name-1.ext`, `name-2.ext`.
- Имя файла может быть шаблоном: `file: "output/${query}.txt"` (значение должно быть допустимым в имени файла).
- Для нескольких строк соберите текст в `evaluate`, например
  `text: items.map((x, i) => (i + 1) + '. ' + x.title + '\n   ' + x.url).join('\n') + '\n'`.
- Для JSON верните из `evaluate` `JSON.stringify(data, null, 2)` и сохраните эту строку.
- `download` принимает `url` (обычный HTTP GET с cookies сессии) или `locator` (клик и ожидание скачивания браузером). В режиме `dir` существующий файл не перезаписывается (`name-1.ext`), с `file` - перезаписывается. `as: r` сохраняет `{file, bytes, url, mimeType}`:
  `- download: https://example.com/report.csv` с `dir: out`. Подробнее: [scripts.md](scripts.md).
- `save-media` (или `save-media: ~` с ключами) сохраняет изображения, видео и аудио: `locator` (по умолчанию `img, video, audio`) и/или `types` сетевого лога, с фильтром regex `pattern`; `as: r` сохраняет `{saved, skipped}`:
  `- {action: save-media, locator: "article img", dir: out/covers}`. Подробнее: [scripts.md](scripts.md).
- `capture-start` / `capture-get` / `capture-stop` записывают тела ответов вкладки (XHR, fetch, ...): запускайте до действия, которое вызывает запросы, `capture-get` с `as: r` сохраняет список `{url, method, status, resourceType, mimeType, body, base64, truncated, file}`; работает краткая запись с null (`- capture-start: ~`). Подробнее: [scripts.md](scripts.md).
- Скриншоты кладите в `finally`: они снимутся даже при упавшем шаге.

### 6. Тонкости YAML

- Локаторы, начинающиеся с `#`, берите в кавычки: без них `#id` - комментарий YAML.
- Берите в кавычки значения с `: `, `{`, `[`, а также `yes`, `no`, `on`, `off`, `null`, `1.0`,
  если они должны остаться строками.
- `"${...}"` лучше всегда в кавычках; обязательно, если строка начинается с `{` или `[` или содержит `: `.
- В двойных кавычках `\n` - перевод строки, `\\` - обратный слэш; внутри блока `script: |` всё
  буквально, и JS-экранирование (`'\n'`) доходит до JS как написано.

### 7. Полный пример: поиск, результаты в файл, скриншот

Сокращённая версия `examples/google-search.yaml` - см. английский раздел (п. 7), код тот же.
Главное в нём:

- запрос вводится через `type` с `value: "${query}"` - экранирование не нужно;
- ожидание «результаты или капча» одним шагом `wait` с `any` и `as: gate` (индекс 0 - результаты);
- `if: {var: gate, equals: 0}` выбирает ветку: результаты разбираются в `evaluate`, иначе `fail` с явной ошибкой;
- `evaluate` возвращает объект `{items, text}` в `results`, строка `text` собирается
  конкатенацией, без JS-шаблонных строк;
- `save` с `value: "${results.text}"` пишет `output/google-search.txt`;
- `screenshot` в `finally`.

### 8. Отладка

- Сначала `autobrowser validate-script -f s.yaml`: ловит ошибки в полях (у `type` поле `value`, а не `text`).
- `session: {headless: false}` в сценарии, чтобы видеть окно; `errorArtifacts: output/err` (или `--artifacts`) сохраняет скриншот и
  HTML каждого упавшего шага.
- Промежуточные значения: `evaluate` с `as:` и поле `vars` в JSON-результате.
- Ошибки шагов в `steps[].error`; `name:` у шагов облегчает поиск.
