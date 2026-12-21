# `internal/snippet`

Implements the stateless `snippet-analyzer` MCP feature performing AST-based structural analysis, hazard detection, and 4-tier intelligibility scoring for inline shell snippets backing the [`snippet-review`](../../../skills/snippet-review/SKILL.md) skill.

## Responsibilities

- Parse snippets through the language-neutral [`internal/syntaxtree`](../syntaxtree/README.md) contract (resolved via [`internal/syntaxtree/parsers`](../syntaxtree/parsers/README.md)), failing immediately (`OK: false`, `Status: "analysis_failed"`) on any syntax error.
- Compute the 5 intelligibility rubric dimensions: SLOC, function count/length, positional arguments, branching/nesting depth, background/subshell/trap/pipeline constructs.
- Detect high-risk constructs (`eval`, `source`, `process_substitution`, `inline_interpreter`, `pipe_to_shell`, `dense_text_engine`, `obscure_param_expansion`, `dynamic_command`) with 1-based line numbers using declarative rules from [`internal/guard`](../guard/README.md) (`DynamicCommandRules`).
- Assign a complexity tier (`LevelTransparent = 1` through `LevelOpaque = 4`) and human-readable scoring drivers.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `snippet_audit` | Read-only | Audit inline snippet code across the 5 intelligibility dimensions and assign Level 1–4. |

## Invariants & Security Boundaries

- **Parser-library decoupling**: `internal/snippet` imports only `internal/syntaxtree` and `internal/syntaxtree/parsers`, never concrete AST/CST parser libraries directly.
- **Fail-closed syntax checking**: Any parse error immediately returns `OK: false` (`analysis_failed`) without heuristic fallback.
- **Pure Go static analysis**: Target snippet code is never executed, no host files are read, and no external binaries are invoked.
- **Declarative rule reuse**: Dynamic command wrappers, multi-subcommand CLIs, and inline interpreters are sourced from [`internal/guard/rules.json`](../guard/rules.json).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | Stateless `Feature` implementation (`NewFeature`) registering `snippet_audit`. |
| [`models.go`](models.go) | Complexity tier constants, `Confidence`, `HazardKind`, `Hazard`, `Metrics`, `AuditReport`, and `AuditInput`. |
| [`ast_walk.go`](ast_walk.go) | Language-neutral `syntaxtree.Node` walker and nesting-depth traversal. |
| [`ast_inspect.go`](ast_inspect.go) | Call, pipeline, parameter-expansion, and text-engine inspection helpers over `syntaxtree.Node`. |
| [`dynamic_command.go`](dynamic_command.go) | Detection of dynamic command dispatch, wrapper indirection, and multi-subcommand CLI patterns driven by `guard.DynamicCommandRules`. |
| [`scorer.go`](scorer.go) | `Analyze`, `NormalizeLanguage`, rubric threshold mapping (Levels 1–4), and driver reporting. |
| [`snippet_test.go`](snippet_test.go) | Table-driven tests covering syntax tree metrics, each `HazardKind`, unsupported languages, syntax-error fail-closed behavior, and tier classification. |

## Testing

[`snippet_test.go`](snippet_test.go) exercises clean Level 1 scripts, moderately complex Level 2 scripts, high-nesting/multi-function Level 3–4 scripts, every `HazardKind`, unsupported languages, and immediate fail-closed handling on syntax errors.
