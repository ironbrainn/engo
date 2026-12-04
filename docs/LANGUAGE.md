# The Engo Language (v0.5)

Engo programs read like English sentences. Every statement ends with a period
(or a line break). Keywords are case-insensitive; variable names are not.

```
try.
    show 10 divided by 0.
on error as err.
    show "caught: " plus err.
end try.
```

## Statements

| Statement | Forms |
|---|---|
| Declare | `create variable named x.` / `create variable named x set to <value>.` (also `called`, `make dynamic field x ...`) |
| Assign | `x is now <value>.` (also `x set to <value>.`) |
| Index assign | `items[0] is now <value>.` / `user["age"] is now <value>.` |
| Print | `show <value>.` |
| Input | `ask <prompt>` (expression; prints prompt without newline and reads one line) |
| Condition | `check if <cond>.` … `otherwise check if <cond>.` … `otherwise.` … `end check.` (also `in case that`) |
| Loop | `repeat while <cond>.` … `end repeat.` runs while the condition is true |
| Loop | `repeat until <cond>.` … `end repeat.` runs until the condition becomes true |
| For each | `for each item in <collection>.` … `end each.` iterates over a list, text, or map keys |
| Error handling | `try.` … `on error [as err].` … `end try.` |
| Raise | `raise <message>.` raises a runtime error |
| Define | `define name.` / `define name with a and b.` … `end define.` |
| Return | `give back <value>.` / `give back.` (only inside a function) |
| Call | `call name.` / `call name with 1 and 2.` / `call module.name with ...` |
| Import | `use "math".` / `use "helpers.eng".` / `use "helpers.eng" as h.` |

`stop here.` closes any block (except the `try` half before `on error`). A whole
`check if / otherwise check if / otherwise` chain shares a single `end check.`
Blocks may nest freely. `named`/`called` are skipped only directly after
`create variable`, and `please` only at the start of a statement; everywhere
else they are ordinary names.

## Error Handling and Sandbox Limits

- `try.` runs its body until it finishes or hits a runtime error. If a runtime error occurs (including inside called functions or from `raise <expr>.`), execution jumps to `on error.` and optionally binds the error message text to `<err>` via `on error as err.`.
- Sandbox limits (`--max-steps`, `--timeout`, `--max-collection`) and stack/call-depth limits are enforced unconditionally and cannot be caught by `try ... on error`.

```
engo run --max-steps 100000 --timeout 2s --max-collection 10000 main.eng
```

## Values

| Type | Examples | Notes |
|---|---|---|
| number (whole) | `42`, `-7` | 64-bit; overflow is an error, never a silent wrap |
| number (decimal) | `3.14`, `0.5` | shown with a point: `10.0` |
| text | `"hello"` | escapes: `\n \t \r \" \\`; indexable by character |
| boolean | `true`, `false` | |
| list | `[1, 2, 3]`, `[]` | mutable, 0-indexed, `+` concatenates two lists |
| map | `{"a": 1, "b": 2}`, `{}` | mutable; keys may be text, whole numbers, or booleans; printed in sorted key order |
| nothing | `nothing` | the explicit empty value |

**Truthiness**: `nothing`, `false`, `0`, `0.0`, `""`, `[]`, and `{}` are false; everything else is true.

**Equality**: `equals` / `is not equal to` compare lists and maps structurally (deep equality).

## Standard Library

### Core Builtins

- Collections: `length(v)`, `push(list, item)`, `pop(list)`, `remove(list, index)`, `slice(seq, start, end)`, `contains(container, item)`, `keys(map)`, `values(map)`, `has_key(map, key)`, `get(map, key, fallback)`, `delete(map, key)`, `range(start, end)`
- Conversions & types: `type_of(v)`, `to_text(v)`, `to_number(v)`
- File I/O: `read_file(path)`, `write_file(path, content)`, `append_file(path, content)`, `file_exists(path)`

### `math`

`math.abs(x)`, `math.floor(x)`, `math.ceil(x)`, `math.round(x)`, `math.round_to(x, places)`, `math.format(x, places)`, `math.sqrt(x)`, `math.pow(base, exp)`, `math.min(a, b)`, `math.max(a, b)`, `math.pi()`

### `text`

`text.upper(s)`, `text.lower(s)`, `text.trim(s)`, `text.split(s, sep)`, `text.join(list, sep)`, `text.replace(s, old, new)`, `text.starts_with(s, prefix)`, `text.ends_with(s, suffix)`, `text.index_of(s, sub)`, `text.repeat(s, count)`, `text.chars(s)`

### `time`

`time.now()`, `time.now_ms()`, `time.format(unixSeconds, layout)`, `time.sleep(ms)`
(`layout` accepts `"date"`, `"datetime"`, `"rfc3339"`, or a Go time layout string, formatted in UTC.)

## Modules

- `use "math".`, `use "text".`, `use "time".` declare standard library modules.
- `use "helpers.eng".` loads another Engo file relative to the current file and brings its definitions into scope.
- `use "helpers.eng" as h.` namespaces the imported file's functions under `h.<name>`.
- Circular imports are detected and rejected; importing the same file twice loads it once.
