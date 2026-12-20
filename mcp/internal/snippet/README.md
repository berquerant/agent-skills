# `internal/snippet`

Implements the stateless `snippet-analyzer` MCP feature performing AST-based structural analysis, hazard detection, and 4-tier intelligibility scoring for inline shell snippets backing the [`snippet-review`](../../../skills/snippet-review/SKILL.md) skill.

## Responsibilities

- Parse POSIX/Bash/Zsh/mksh scripts using `mvdan.cc/sh/v3` into concrete syntax trees (`ConfidenceAST`), falling back to heuristic analysis (`ConfidenceHeuristic`) only when parsing fails.
- Compute the 5 intelligibility rubric dimensions: SLOC, function count/length, positional arguments, branching/nesting depth, background/subshell/trap/pipeline constructs.
- Detect high-risk constructs (`eval`, `source`, `process_substitution`, `inline_interpreter`, `pipe_to_shell`, `dense_text_engine`, `obscure_param_expansion`, `dynamic_command`) with 1-based line numbers using declarative rules from [`internal/guard`](../guard/README.md) (`DynamicCommandRules`).
- Assign a complexity tier (`LevelTransparent = 1` through `LevelOpaque = 4`) and human-readable scoring drivers.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `snippet_audit` | Read-only | Audit inline shell snippet code across the 5 intelligibility dimensions and assign Level 1–4. |

## Invariants & Security Boundaries

- **Pure Go static analysis**: Target snippet code is never executed, no host files are read, and no external binaries are invoked.
- **Declarative rule reuse**: Dynamic command wrappers, multi-subcommand CLIs, and inline interpreters are sourced from [`internal/guard/rules.json`](../guard/rules.json).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | Stateless `Feature` implementation (`NewFeature`) registering `snippet_audit`. |
| [`models.go`](models.go) | Complexity tier constants, `Confidence`, `HazardKind`, `Hazard`, `Metrics`, `AuditReport`, and `AuditInput`. |
| [`ast_walk.go`](ast_walk.go) | Shell AST walker and nesting-depth traversal via `mvdan.cc/sh/v3`. |
| [`ast_inspect.go`](ast_inspect.go) | Call, pipeline, parameter-expansion, and text-engine inspection helpers. |
| [`dynamic_command.go`](dynamic_command.go) | Detection of dynamic command dispatch, wrapper indirection, and multi-subcommand CLI patterns driven by `guard.DynamicCommandRules`. |
| [`heuristic.go`](heuristic.go) | Fallback line-based metric and hazard estimator when AST parsing cannot complete. |
| [`scorer.go`](scorer.go) | `Analyze`, `NormalizeLanguage`, rubric threshold mapping (Levels 1–4), and driver reporting. |
| [`snippet_test.go`](snippet_test.go) | Table-driven tests covering shell AST metrics, each `HazardKind`, unsupported languages, and tier classification. |

## Testing

[`snippet_test.go`](snippet_test.go) exercises clean Level 1 scripts, moderately complex Level 2 scripts, high-nesting/multi-function Level 3–4 scripts, every `HazardKind`, unsupported languages, and heuristic fallbacks.
