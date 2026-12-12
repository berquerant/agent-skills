# `internal/snippet`

Implements the stateless `snippet-analyzer` MCP feature performing AST-based structural analysis, hazard detection, and 4-tier intelligibility scoring for shell and Python snippets backing the [`snippet-review`](../../../skills/snippet-review/SKILL.md) skill.

## Responsibilities

- Parse POSIX/Bash/Zsh/mksh scripts using `mvdan.cc/sh/v3` into concrete syntax trees (`ConfidenceAST`), falling back to heuristic analysis (`ConfidenceHeuristic`) only when parsing fails.
- Analyze Python snippets using an embedded AST helper script ([`python_ast.py`](python_ast.py)) with strict read-only invocation.
- Compute the 5 intelligibility rubric dimensions: SLOC, function count/length, positional arguments, branching/nesting depth, background/subshell/trap/pipeline constructs.
- Detect high-risk constructs (`eval`, `source`, `process_substitution`, `inline_interpreter`, `pipe_to_shell`, `dense_text_engine`, `obscure_param_expansion`, `dynamic_command`) with 1-based line numbers using declarative rules from [`internal/guard`](../guard/README.md) (`DynamicCommandRules`).
- Assign a complexity tier (`LevelTransparent = 1` through `LevelOpaque = 4`) and human-readable scoring drivers.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `snippet_audit` | Read-only | Audit inline snippet code or a saved snippet file across the 5 intelligibility dimensions and assign Level 1–4. |

## Invariants & Security Boundaries

- **Static analysis only**: Target snippet code is never executed; Python analysis parses via `ast.parse` only.
- **Path validation**: `AnalyzeFile` checks file paths with `guard.CheckPathAllowed` before reading.
- **Declarative rule reuse**: Dynamic command wrappers, multi-subcommand CLIs, and inline interpreters are sourced from [`internal/guard/rules.json`](../guard/rules.json).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | Stateless `Feature` implementation (`NewFeature`) registering `snippet_audit`. |
| [`models.go`](models.go) | Complexity tier constants, `Confidence`, `HazardKind`, `Hazard`, `Metrics`, `AuditReport`, and `AuditInput`. |
| [`ast_walk.go`](ast_walk.go) | Shell AST walker extracting metrics and shell-specific hazards via `mvdan.cc/sh/v3`. |
| [`dynamic_command.go`](dynamic_command.go) | Detection of dynamic command dispatch, wrapper indirection, and multi-subcommand CLI patterns driven by `guard.DynamicCommandRules`. |
| [`python_ast.go`](python_ast.go) / [`python_ast.py`](python_ast.py) | Embedded Python AST analyzer for `language="python"` snippets. |
| [`heuristic.go`](heuristic.go) | Fallback line-based metric and hazard estimator when AST parsing cannot complete. |
| [`scorer.go`](scorer.go) | `Analyze`, `AnalyzeFile`, rubric threshold mapping (Levels 1–4), and driver reporting. |
| [`snippet_test.go`](snippet_test.go) | Table-driven tests covering shell/Python AST metrics, each `HazardKind`, and tier classification. |

## Testing

[`snippet_test.go`](snippet_test.go) exercises clean Level 1 scripts, moderately complex Level 2 scripts, high-nesting/multi-function Level 3–4 scripts, every `HazardKind`, Python AST auditing, and heuristic fallbacks.
