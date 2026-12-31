# `internal/snippet`

Implements the stateless `snippet-analyzer` MCP feature performing syntax-tree structural analysis, hazard detection, and 4-tier intelligibility scoring for Shell, Go, and Python execution snippets backing the [`snippet-review`](../../skills/snippet-review/SKILL.md) skill.

## Responsibilities

- Parse snippets through the language-neutral [`internal/syntaxtree`](../syntaxtree/README.md) contract (resolved via [`internal/syntaxtree/parsers`](../syntaxtree/parsers/README.md)), failing immediately (`OK: false`, `Status: "analysis_failed"`) on any syntax error.
- Compute the 5 intelligibility rubric dimensions: SLOC, function count/length, positional arguments, branching/nesting depth, background/subshell/trap/pipeline constructs.
- Detect high-risk constructs (`eval`, `source`, `process_substitution`, `inline_interpreter`, `pipe_to_shell`, `dense_text_engine`, `obscure_param_expansion`, `dynamic_command`, `unsafe_construct`) with 1-based line numbers using declarative rules from [`internal/guard`](../guard/README.md) (`DynamicCommandRules`) and language-specific rules for Shell, Go, and Python.
- Assign a complexity tier (`LevelTransparent = 1` through `LevelOpaque = 4`) using language-appropriate rubric profiles (boilerplate-normalized Go profile vs. Shell/Python default profile) and human-readable scoring drivers.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `snippet_audit` | Read-only | Audit inline snippet code across the 5 intelligibility dimensions and assign Level 1–4. |

## Invariants & Security Boundaries

- **Parser-library decoupling**: `internal/snippet` imports only `internal/syntaxtree` and `internal/syntaxtree/parsers`, never concrete AST/CST parser libraries directly.
- **Fail-closed syntax checking**: Any parse error immediately returns `OK: false` (`analysis_failed`) without heuristic fallback.
- **Pure Go static analysis**: Target snippet code is never executed, no host files are read, and no external binaries are invoked.
- **Declarative rule reuse**: Dynamic command wrappers, multi-subcommand CLIs, and inline interpreters are sourced from [`internal/guard/rules.json`](../guard/rules.json), while language-specific hazard catalogs (shell targets, dense text engines, Go unsafe imports/exec calls, Python eval/exec/async APIs, and inline script heuristics) live in embedded [`hazard_rules.json`](hazard_rules.json). Violation-defining hazard entries include a required `reason` field populated into `Hazard.Reason`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | Stateless `Feature` implementation (`NewFeature`) registering `snippet_audit`. |
| [`models.go`](models.go) | Complexity tier constants, `Confidence`, `HazardKind`, `Hazard`, `Metrics`, `AuditReport`, and `AuditInput`. |
| [`ast_walk.go`](ast_walk.go) | Language-neutral `syntaxtree.Node` walker and nesting-depth traversal. |
| [`ast_inspect.go`](ast_inspect.go) | Call, pipeline, parameter-expansion, import, and text-engine inspection helpers over `syntaxtree.Node`. |
| [`fetch_pipeline.go`](fetch_pipeline.go) | AST detection (`DetectFetchFilterPipeline`, `IsShellName`, `FormatCacheFilterAdvisory`) of remote fetch CLIs piped into local filters. |
| [`hazard_rules.json`](hazard_rules.json) | Embedded declarative catalog of Shell, Go, and Python hazard dictionaries (shell targets, dense text engines, inline heuristics, unsafe imports, and dangerous APIs). |
| [`hazard_rules.go`](hazard_rules.go) | `//go:embed hazard_rules.json` loader and fail-fast validator compiling `hazardRules` at package initialization. |
| [`lang_hazards.go`](lang_hazards.go) | Go (`os/exec`, `unsafe`/`plugin`/`C`, `os/signal`, `syscall`) and Python (`eval`/`exec`, `os.system`, `subprocess`, `signal`, concurrency) hazard checks driven by `hazardRules`. |
| [`dynamic_command.go`](dynamic_command.go) | Detection of dynamic command dispatch, wrapper indirection, and multi-subcommand CLI patterns driven by `guard.DynamicCommandRules` and `hazardRules`. |
| [`scorer.go`](scorer.go) | `Analyze`, `NormalizeLanguage`, `IsShellLanguage`, language rubric profiles, tier mapping (Levels 1–4), and driver reporting. |
| [`snippet_test.go`](snippet_test.go), [`dynamic_command_test.go`](dynamic_command_test.go), [`hazard_rules_test.go`](hazard_rules_test.go), [`fetch_pipeline_test.go`](fetch_pipeline_test.go) | Table-driven tests covering embedded hazard rules validation, inline interpreter and dynamic command hazards, fetch-filter pipeline detection, shell syntax tree metrics, each `HazardKind`, unsupported languages, syntax-error fail-closed behavior, and tier classification. |
| [`multilang_test.go`](multilang_test.go) | Table-driven tests covering Go and Python rubric levels, entrypoint normalization, hazards, and fail-closed syntax errors. |

## Testing

[`snippet_test.go`](snippet_test.go) exercises clean Level 1 scripts, moderately complex Level 2 scripts, high-nesting/multi-function Level 3–4 scripts, every `HazardKind`, unsupported languages, and immediate fail-closed handling on syntax errors.
