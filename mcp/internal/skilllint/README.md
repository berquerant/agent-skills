# `internal/skilllint`

Implements the stateless static linter for automated Agent Skills Specification conformance checks (A through K) backing the [`skill-review`](../../../skills/skill-review/SKILL.md) skill and standalone [`agent-skills-lint`](../../cmd/agent-skills-lint/README.md) CLI binary.

## Responsibilities

- Parse `SKILL.md` YAML frontmatter, headings, links, external URLs, and directory contents without executing any skill scripts.
- Run deterministic static checks A through K covering inventory, frontmatter schema, description quality, `Step`/`Verify` structure, relative link portability, script permissions, security hygiene, repository index alignment, and reference self-containment.
- Support single-skill (`LintSkill`), full-repository (`LintAll`), and multi-target (`LintTargets`) batch reporting with optional `--strict` warning-as-error mode.
- Render structured `BatchReport` outputs as Markdown or JSON via `RenderOutput`.

## Key Exported API

- `func LintSkill(path string, strict bool) (SkillReport, error)` — Run checks A through K on a single skill directory and return a `SkillReport`.
- `func LintAll(root string, strict bool) (BatchReport, error)` — Discover and lint all skills under a repository or skills directory and return a `BatchReport`.
- `func LintTargets(targets []string, strict bool) (BatchReport, error)` — Lint one or more skill directories or repository roots and return a deduplicated `BatchReport`.
- `func BuildBatchReport(reports []SkillReport, strict bool) BatchReport` — Aggregate per-skill reports into a `BatchReport`.
- `func RenderOutput(w io.Writer, batch BatchReport, format, cwd string) error` — Render a `BatchReport` as Markdown or JSON (delegating to `RenderMarkdown` / `RenderJSON`).

## Invariants & Security Boundaries

- **Pure static inspection**: Never executes scripts inside target skill directories and never fetches external URLs.
- **Path containment & guardrails**: Target paths are validated with [`internal/guard`](../guard/README.md) (`CheckPathAllowed`) and inspected inside bounded roots.
- **Deterministic output**: Skill discovery, findings, and metadata maps are sorted deterministically so reports produce stable diffs.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`models.go`](models.go) | `Severity`, `CheckID` (`A`–`K`), `Finding`, `SkillReport`, `BatchReport`, and `BuildBatchReport`. |
| [`parser.go`](parser.go) | Frontmatter, heading, link, and file inventory parsing for skill directories. |
| [`linter.go`](linter.go) | Entry points (`LintSkill`, `LintAll`, `LintTargets`) orchestrating check execution and deterministic sorting. |
| [`checks_meta.go`](checks_meta.go) | Frontmatter, naming, description, and structural section checks. |
| [`checks_links.go`](checks_links.go) | Relative link integrity, cross-skill link detection, and reference self-containment checks. |
| [`checks_repo.go`](checks_repo.go) | Repository-level skill catalog synchronization and security/hygiene checks. |
| [`render.go`](render.go) | `RenderOutput` for Markdown and JSON CLI report formatting. |
| [`skilllint_test.go`](skilllint_test.go), [`render_test.go`](render_test.go) | Table-driven tests covering checks A–K, strict mode, and Markdown/JSON rendering. |

## Testing

[`skilllint_test.go`](skilllint_test.go) and [`render_test.go`](render_test.go) use synthetic temporary skill directories to exercise every check ID (`A`–`K`), warning-vs-error semantics in strict mode, and output rendering.
