# Changelog

All notable changes to Engo are documented in this file.

## [1.0.0] - 2026-12-15

### Added
- File I/O security policy (`internal/stdlib/io_policy.go`) with symlink-aware directory jailing, null-byte and directory-read rejection, and configurable maximum file size (default 10 MiB).
- Uncatchable VM security policy enforcement so sandbox violations cannot be intercepted by `try ... on error`.
- CLI security flags on `engo run`: `--no-io`, `--allow-dir DIR`, and `--max-file-size BYTES`.
- Frozen Engo 1.0 Language Specification (`docs/LANGUAGE.md`) and static documentation site (`docs/index.html`).
- MIT License (`LICENSE`) and 1.0 project documentation (`README.md`).

### Changed
- Bumped CLI version to `1.0.0`.
- Routed default `read_file`, `write_file`, `append_file`, and `file_exists` calls through `IOPolicy`.

## [0.6.0] - 2026-12-04

### Added
- Source formatter (`engo fmt [-w|-c]`).
- Syntax and import checker (`engo check`).
- Built-in test runner (`engo test`) discovering `*_test.eng` suites and zero-argument `test_*` functions.
- Self-extracting standalone executable bundler (`engo build [file] [-o out]`).
- GitHub Actions CI matrix (Linux, macOS, Windows) and tag-triggered release workflow.
- Companion VS Code extension (`engo-language` v1.1.0) with TextMate syntax highlighting and bracket/auto-closing rules.

## [0.5.0] - 2026-12-04

### Added
- Structured error handling (`try. ... on error [as err]. ... end try.`) and `raise <expr>.`.
- 32-bit bytecode operands, dynamic VM globals growth, and compiler constant deduplication.
- Uncatchable VM sandbox limits (`--max-steps`, `--timeout`, `--max-collection`).
- Native Go fuzz tests for lexer and parser, plus VM pipeline benchmarks.

## [0.4.0] - 2026-11-20

### Added
- Lists (`[...]`), maps (`{...}`), indexing, and chained index assignment.
- `for each item in collection. ... end each.` loops and `ask <prompt>` input expressions.
- Standard library core builtins, file I/O, and `math`, `text`, and `time` modules.
- Module loader (`use "path" [as alias].`) with cycle detection and deduplication.

## [0.3.0] - 2026-11-15

### Added
- User-defined functions (`define name with a and b. ... end define.`), `give back`, and `call`.
- Function call frames, local scopes, and runtime stack traces.

## [0.2.0] - 2026-11-10

### Added
- Control flow (`check if`, `otherwise check if`, `otherwise`, `repeat while`, `repeat until`).
- Full expression grammar, booleans, decimals, strings, and contextual noise words.

## [0.1.0] - 2026-11-05

### Added
- Initial lexer, parser, compiler, bytecode VM, tree-walker oracle, and interactive REPL.
