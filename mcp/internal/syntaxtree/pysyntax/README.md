# `internal/syntaxtree/pysyntax`

Adapts `github.com/odvcencio/gotreesitter` (`grammars/python`) to the language-neutral [`internal/syntaxtree`](../README.md) interface for Python execution snippets.

## Responsibilities

- Parse Python source code into a concrete syntax tree via `gotreesitter` (`grammars/python`), releasing tree arena memory via `defer tree.Release()` before returning.
- Fail closed immediately when `HasErrorOrMissing()` detects any `ERROR` or `MISSING` node in the CST.
- Resolve `import ... as ...` and `from ... import ... as ...` aliases onto canonical module/symbol names for accurate call and import hazard inspection.
- Normalize `if __name__ == "__main__":` guards, `elif_clause` arms, `async def`, `sys.argv[N]` positional references, f-string interpolations, and `subprocess.*` command lists into immutable `syntaxtree.Node` trees.

## Key Exported API

- `New() *Parser` — creates a `syntaxtree.Parser` for Python source code.
- `(*Parser).Parse(code string) (syntaxtree.Tree, error)` — parses and projects Python source code into an immutable `syntaxtree.Tree`.

## Invariants & Security Boundaries

- **Isolated Python grammar**: Imports only `github.com/odvcencio/gotreesitter/grammars/python`; Go's linker automatically excludes all other grammar blobs (including copyleft grammars).
- **Zero leaked tree resources**: `tree.Release()` always runs before `Parse` returns.
- **Fail-closed parsing**: Any CST error or missing token returns a parse error rather than silently analyzing partial trees.
- **Pure Go static parsing**: `CGO_ENABLED=0` compatible; Python code is never executed.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`parser.go`](parser.go) | `Parser` constructor, fail-closed error checking, `tree.Release()` lifecycle, and Python line counting. |
| [`project.go`](project.go) | Import alias resolution and projection of `gotreesitter.Node` CSTs into `syntaxtree.Node` values. |
| [`project_call.go`](project_call.go) | Projection of Python call sites, callee resolution, and argument/subprocess list extraction. |

## Testing

Exercised via [`internal/snippet`](../../snippet/README.md) table-driven tests covering Python rubric levels, `if __name__ == "__main__":` normalization, `eval`/`exec`/`__import__`, `subprocess` dynamic/shell=True hazards, `async`/`threading` concurrency, `sys.argv` indexing, and fail-closed syntax errors.
