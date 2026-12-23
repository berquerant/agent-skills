# `internal/syntaxtree/gosyntax`

Adapts Go's standard library `go/parser` and `go/ast` packages to the language-neutral [`internal/syntaxtree`](../README.md) interface for Go execution snippets.

## Responsibilities

- Parse Go source code with `go/parser.ParseFile` (`ParseComments | AllErrors`), failing closed on any syntax error.
- Compute logical SLOC excluding `package` and `import` declaration boilerplate lines so Go ceremony does not skew rubric scoring.
- Normalize `func main()` as the top-level entrypoint while counting helper functions and closures as `KindFunction`.
- Resolve import aliases (e.g., `osexec "os/exec"`) onto canonical import paths for accurate call and import hazard detection (`os/exec`, `unsafe`, `plugin`, `C`, `os/signal`, `syscall`).
- Project `if`/`else if`, loops, switches, `select`, `&&`/`||`, `go` statements, `os.Args[N]`/`flag.Arg(N)` positional references, and calls into immutable `syntaxtree.Node` trees.

## Key Exported API

- `New() *Parser` — creates a `syntaxtree.Parser` for Go source code.
- `(*Parser).Parse(code string) (syntaxtree.Tree, error)` — parses and projects Go source code into an immutable `syntaxtree.Tree`.

## Invariants & Security Boundaries

- **Zero external dependencies**: Uses solely Go standard library packages (`go/ast`, `go/parser`, `go/token`).
- **Fail-closed parsing**: Any syntax error returned by `go/parser` is surfaced directly to the caller.
- **Pure static parsing**: Go snippet code is never compiled or executed by this package.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`parser.go`](parser.go) | `Parser` constructor, import alias resolution, and boilerplate-aware Go line counting. |
| [`project.go`](project.go) | Projection of `go/ast` declarations and statements into `syntaxtree.Node` values. |
| [`project_expr.go`](project_expr.go) | Projection of `go/ast` expressions, call sites, callee resolution, and argument extraction. |

## Testing

Exercised via [`internal/snippet`](../../snippet/README.md) table-driven tests covering Go rubric levels, `func main()` normalization, `os/exec` dynamic command detection, `go` goroutines, `unsafe`/`C` imports, and fail-closed syntax errors.
