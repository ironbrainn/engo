# The Engo Language (v0.4)

Engo programs read like English sentences. Every statement ends with a period
(or a line break). Keywords are case-insensitive; variable names are not.

```
create variable named scores set to [80, 95, 70].
call push with scores and 100.
for each s in scores.
    show s.
end each.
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
| Define | `define name.` / `define name with a and b.` … `end define.` |
| Return | `give back <value>.` / `give back.` (only inside a function) |
| Call | `call name.` / `call name with 1 and 2.` / `call module.name with ...` |
| Import | `use "math".` / `use "helpers.eng".` / `use "helpers.eng" as h.` |

`stop here.` closes any block. A whole `check if / otherwise check if / otherwise`
chain shares a single `end check.` Blocks may nest freely. `named`/`called` are
skipped only directly after `create variable`, and `please` only at the start
of a statement; everywhere else they are ordinary names.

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

## Operators

From tightest to loosest binding:

| Level | Operators |
|---|---|
| unary | `-x` |
| multiplicative | `times` / `multiplied by` / `*`, `divided by` / `/`, `mod` / `modulo` |
| additive | `plus` / `added with` / `+`, `minus` / `subtracted by` / `-` |
| ordering | `is less than`, `is greater than`, `is at most` (`is less than or equal to`), `is at least` (`is greater than or equal to`) |
| equality | `equals` / `is equal to`, `is not equal to` |
| `not` | `not x` (so `not a equals b` means `not (a equals b)`) |
| `and` | short-circuits; result is true/false |
| `or` | short-circuits; result is true/false |

Use parentheses to group: `(1 plus 2) times 3`.

- **Division:** `6 divided by 3` is `2` (whole when exact); `7 divided by 2` is `3.5`.
- **mod** is the floored remainder: `-7 mod 3` is `2`.
- Mixing whole and decimal numbers gives a decimal. `1 equals 1.0` is true.
- **plus with text:** if either side is text, the result is text: `"n=" plus 5` is `"n=5"`.
  `nothing` can't be joined.
- **equals** never fails: different types are simply not equal.
  Ordering (`is less than` …) needs two numbers or two texts, otherwise it's an error.
  Text compares by character code, so uppercase sorts before lowercase.

## Variables and scope

- A variable lives in the block where it was created; inner blocks can read and
  assign outer variables, and may declare a new variable with the same name
  (shadowing). Declaring the same name twice in one scope is an error.
- `create variable named x.` (no value) leaves `x` **unassigned**; reading it before
  assigning is an error: `'x' has no value yet`. Use `nothing` for a deliberate empty value.
- A variable can't read itself in its own initializer.

## Errors

Every error names its position (`line 4:1: ...`). Syntax errors are reported together
(at most 50); compile errors (undefined or redeclared variable, wrong number of
arguments, unknown function) stop before anything runs; runtime errors (division by
zero, type mismatches, number overflow, unassigned variable, calls nested too deeply)
stop the program after the output printed so far, and show where it happened and how
the program got there:

```
runtime error: division by zero is prohibited
  line 2, in divide
  line 5, in wrapper
  line 8, in the main program
```

Very deep call chains are shortened to their innermost and outermost entries.
Source nested more than 1000 levels deep (blocks or parentheses) is rejected.

## Reserved words

`and or not true false nothing show plus minus times mod modulo equals otherwise define call`
and the multi-word phrases above (`give back`, `end define`, ...) cannot be used as
variable, function or parameter names. `with` is **not** reserved; it only has a meaning
right after a function name in `define` and `call`.

## Not yet in the language

Lists/maps, input, files, modules and error handling are planned (see the roadmap). `engo build` (LLVM IR) is experimental and supports only
whole-number variables and `+ - * /`.
