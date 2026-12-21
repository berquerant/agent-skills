# `internal/syntaxtree/shsyntax`

Adapts `mvdan.cc/sh/v3/syntax` shell parsing to the language-neutral [`internal/syntaxtree`](../README.md) contract for POSIX `sh`, `bash`, `zsh`, and `mksh` snippets.

## Responsibilities

- Parse shell scripts into concrete ASTs via `mvdan.cc/sh/v3/syntax` using dialect-appropriate `LangVariant` settings (`LangPOSIX`, `LangMirBSDKorn`, `LangBash`).
- Fail immediately on syntax errors without falling back to heuristic regular expressions.
- Project shell statements, functions, conditionals (flattening `elif` arms cleanly), loops, `case` arms, pipelines, subshells, background/coproc jobs, calls, process substitutions, and parameter expansions into immutable `syntaxtree.Node` trees.

## Key Exported API

- `New(dialect string) *Parser` — creates a `syntaxtree.Parser` for `"sh"`, `"posix"`, `"mksh"`, `"bash"`, or `"zsh"`.
- `(*Parser).Parse(code string) (syntaxtree.Tree, error)` — parses and projects shell code into an immutable `syntaxtree.Tree`.

## Invariants & Security Boundaries

- **Library isolation**: `mvdan.cc/sh/v3/syntax` is imported solely inside this package; callers interact only with `syntaxtree.Parser` and `syntaxtree.Tree`.
- **Fail-closed parsing**: Any syntax error returned by `mvdan.cc/sh/v3` is surfaced directly to the caller.
- **Pure static parsing**: Shell code is never executed and no host files are read.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`parser.go`](parser.go) | `Parser` constructor, dialect variant resolution, and shell line/comment counting. |
| [`project.go`](project.go) | Projection of `mvdan.cc/sh/v3/syntax` AST nodes into `syntaxtree.Node` values. |

## Testing

Exercised directly through [`internal/snippet`](../../snippet/README.md) table-driven tests covering all shell rubric tiers, pipelines, process substitutions, parameter expansions, dynamic command detection, and fail-closed syntax errors.
