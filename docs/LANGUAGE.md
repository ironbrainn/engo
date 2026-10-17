# The Engo Language (v0.2)

Engo programs read like English sentences. Every statement ends with a period
(or a line break). Keywords are case-insensitive; variable names are not.

```
# comments run from # to the end of the line
create variable named score set to 10.
repeat until score equals 0.
    show score.
    score is now score minus 5.
end repeat.
```

## Statements

| Statement | Forms |
|---|---|
| Declare | `create variable named x.` / `create variable named x set to <value>.` (also `called`, `make dynamic field x ...`) |
| Assign | `x is now <value>.` (also `x set to <value>.`) |
| Print | `show <value>.` |
| Condition | `check if <cond>.` … `otherwise check if <cond>.` … `otherwise.` … `end check.` (also `in case that`) |
| Loop | `repeat while <cond>.` … `end repeat.` runs while the condition is true |
| Loop | `repeat until <cond>.` … `end repeat.` runs until the condition becomes true |

`stop here.` closes any block. A whole `check if / otherwise check if / otherwise`
chain shares a single `end check.` Blocks may nest freely. `named`/`called` are
skipped only directly after `create variable`, and `please` only at the start
of a statement; everywhere else they are ordinary names.

## Values

| Type | Examples | Notes |
|---|---|---|
| number (whole) | `42`, `-7` | 64-bit; overflow is an error, never a silent wrap |
| number (decimal) | `3.14`, `0.5` | shown with a point: `10.0` |
| text | `"hello"` | escapes: `\n \t \r \" \\` |
| boolean | `true`, `false` | |
| nothing | `nothing` | the explicit empty value |

**Truthiness** (used by `check if`, loops, `and`, `or`, `not`): `nothing`, `false`,
`0`, `0.0` and `""` are false; everything else is true.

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

Every error names its position (`line 4:1: ...`). Syntax errors are all reported
together; compile errors (undefined or redeclared variable) stop before anything runs;
runtime errors (division by zero, type mismatches, number overflow, unassigned
variable) stop the program after output printed so far.

## Reserved words

`and or not true false nothing show plus minus times mod modulo equals otherwise`
and the multi-word phrases above cannot be used as variable names.

## Not yet in the language

Functions, lists/maps, input, files, modules and error handling are planned
(see the roadmap). `engo build` (LLVM IR) is experimental and supports only
whole-number variables and `+ - * /`.
