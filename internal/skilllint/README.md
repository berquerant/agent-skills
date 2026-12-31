# `internal/skilllint`

Implements the stateless static linter for automated Agent Skills Specification conformance checks (A through L) backing the [`skill-review`](../../skills/skill-review/SKILL.md) skill and standalone [`agent-skills-lint`](../../cmd/agent-skills-lint/README.md) CLI binary.

## Responsibilities

- Parse `SKILL.md` YAML frontmatter, headings, links, external URLs, and directory contents without executing any skill scripts.
- Run deterministic static checks A through L covering inventory, frontmatter schema, description quality, `Step`/`Verify` structure, relative link portability, script permissions, security hygiene, repository index alignment, reference self-containment, and protocol gate consistency.
- Support single-skill (`LintSkill`), full-repository (`LintAll`), and multi-target (`LintTargets`) batch reporting with optional `--strict` warning-as-error mode.
- Render structured `BatchReport` outputs as Markdown or JSON via `RenderOutput`.

## Key Exported API

- `type Options struct` — Configures `Strict` mode, optional repo-relative `RegistrationDocs` checked by Check H alongside `README.md` and `AGENTS.md`, and optional `ProtocolRulesFile` enabling Check L.
- `func LintSkill(path string, strict bool) (SkillReport, error)` / `func LintSkillWithOptions(path string, opts Options) (SkillReport, error)` — Run checks A through L on a single skill directory and return a `SkillReport` (Check L runs when `opts.ProtocolRulesFile` is set).
- `func LintAll(root string, strict bool) (BatchReport, error)` — Discover and lint all skills under a repository or skills directory and return a `BatchReport`.
- `func LintTargets(targets []string, strict bool) (BatchReport, error)` / `func LintTargetsWithOptions(targets []string, opts Options) (BatchReport, error)` — Lint one or more skill directories or repository roots and return a deduplicated `BatchReport`.
- `func BuildBatchReport(reports []SkillReport, rootDir string, strict bool) BatchReport` — Aggregate per-skill reports into a `BatchReport`.
- `func RenderOutput(w io.Writer, batch BatchReport, format, cwd string) error` — Render a `BatchReport` as Markdown or JSON (delegating to `RenderMarkdown` / `RenderJSON`).

## Invariants & Security Boundaries

- **Pure static inspection**: Never executes scripts inside target skill directories and never fetches external URLs.
- **Path containment & guardrails**: Target paths are validated with [`internal/guard`](../guard/README.md) (`CheckPathAllowed`) and inspected inside bounded roots.
- **Deterministic output**: Skill discovery, findings, and metadata maps are sorted deterministically so reports produce stable diffs.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`models.go`](models.go) | `Severity`, `CheckID` (`A`–`L`), `Finding`, `SkillReport`, `BatchReport`, and `BuildBatchReport`. |
| [`parser.go`](parser.go) | Frontmatter, heading, link, and file inventory parsing for skill directories. |
| [`linter.go`](linter.go) | Entry points (`LintSkill`, `LintAll`, `LintTargets`) orchestrating check execution and deterministic sorting. |
| [`repo_index.go`](repo_index.go) | Shared per-repository cache of sibling names/regexes, repo registration docs, and reference headings for multi-skill lint runs. |
| [`checks_meta.go`](checks_meta.go) | Frontmatter schema/strict-key validation (6 Agent Skills Spec fields), naming, description, and structural section checks (`Checks A–D`). |
| [`checks_links.go`](checks_links.go) | Relative link integrity, portability/secret scanning, script permissions, external URL inventory, and command/prompt hygiene including manual CoT and hyperbolic all-caps checks (`Checks E, F, J, K`). |
| [`checks_repo.go`](checks_repo.go) | Sibling references, cross-skill link detection, repository catalog registration, and duplicate reference headings (`Checks G, H, I`). |
| [`checks_protocol.go`](checks_protocol.go) | Opt-in JSON-driven protocol gate and prose threshold rules loader & evaluator (`Check L`). Each rule requires a non-empty `reason` surfaced in finding messages. `prose_forbidden_patterns` skips fenced code blocks; `gate_requirements` supports configurable `scope` (`body` default strips frontmatter/HTML comments, `prose` also strips code fences, `raw` keeps all text). |
| [`render.go`](render.go) | `RenderOutput` for Markdown (including G/I/J summary table) and JSON CLI report formatting. |
| [`skilllint_test.go`](skilllint_test.go), [`checks_protocol_test.go`](checks_protocol_test.go), [`checks_edge_test.go`](checks_edge_test.go), [`render_test.go`](render_test.go) | Table-driven tests covering checks A–L, YAML anchor/alias lexer checks, opt-in protocol rules JSON/scope, strict mode, and Markdown/JSON rendering. |

## Testing

[`skilllint_test.go`](skilllint_test.go), [`checks_protocol_test.go`](checks_protocol_test.go), and [`render_test.go`](render_test.go) use synthetic temporary skill directories to exercise every check ID (`A`–`L`), opt-in protocol rules JSON loading/errors, warning-vs-error semantics in strict mode, and output rendering.
