# `internal/skillinstall`

Installs embedded distributable skills into a user-specified directory with containment checks, atomic directory replacement, linter invocation rewriting, and the canonical agent startup prompt.

## Responsibilities

- Discover valid distributable skill directories (direct subdirectories containing `SKILL.md`) from an `fs.FS` in sorted order (`ListSkills`).
- Install all discovered skills into a target directory (`Install`), supporting `DryRun` preview mode and reporting created, replaced, and preserved (non-bundled) entries.
- Rewrite Markdown references from `agent-skills-lint` to `agent-skills lint` (and strip container-image phrasing inapplicable to the binary-only CLI) during extraction (`RewriteLintCommand`).
- Provide the single-source-of-truth agent startup prompt (`StartupPrompt`) embedded from [`startup_prompt.txt`](startup_prompt.txt) and verified against the repository `README.md`.

## Key Exported API

| Symbol | Behavior |
|---|---|
| `ActionCreate`, `ActionReplace` | Per-skill plan/install action kinds. |
| `Options` | Configures `SkillsFS`, `TargetDir`, and `DryRun`. |
| `Result` / `SkillResult` | Deterministic summary of installed/planned skills, preserved pre-existing entries, and non-fatal warnings (e.g. leftover `.tmp-`/`.bak-` entries). |
| `ListSkills(skillsFS)` | Returns sorted skill names containing `SKILL.md`. |
| `Install(opts)` | Validates boundaries, previews or atomically deploys all skills, and leaves unbundled entries untouched. |
| `RewriteLintCommand(content)` | Rewrites `agent-skills-lint` references and container-image phrasing for the unified CLI in Markdown text. |
| `StartupPrompt()` | Returns the canonical 2-line startup directive without trailing newline. |

## Invariants & Security Boundaries

- **Path containment & guardrails**: Rejects sensitive target paths via [`internal/guard`](../guard/README.md) (`CheckPathAllowed`), rejects targets that are files or already contain `SKILL.md` at the root, and performs all mutations inside `os.OpenRoot`.
- **Symlink safety**: Refuses to replace existing symlinks or non-directory entries matching a bundled skill name so external targets are never traversed or deleted.
- **Atomic stage-and-swap**: Stages each skill into a UUIDv7-named temporary sibling inside `os.Root`, swaps existing directories through a backup name, rolls back on rename failure (surfacing the backup name if rollback itself fails), and deletes the backup only after the swap succeeds.
- **Script permissions**: Writes files under `<skill>/scripts/` with mode `0755` because Go `embed.FS` does not preserve Unix execute bits.
- **Leftover reporting**: Detects pre-existing `.tmp-agent-skills-*` and `.bak-agent-skills-*` entries and reports them via `Result.Warnings` without auto-deleting them, avoiding races with concurrent installs.
- **Unbundled preservation**: Leaves pre-existing directories not present in `SkillsFS` untouched (matching `gh skill` behavior).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`install.go`](install.go) | Skill discovery, boundary validation, dry-run planning, and atomic stage-and-swap installer. |
| [`rewrite.go`](rewrite.go) | Markdown rewrite from `agent-skills-lint` to `agent-skills lint`. |
| [`prompt.go`](prompt.go) | Embedded accessor for the canonical agent startup prompt. |
| [`startup_prompt.txt`](startup_prompt.txt) | Single-source-of-truth startup directive text. |
| [`install_test.go`](install_test.go) | Table-driven tests for create, replace, preserve, leftover warnings, dry-run, symlink/path rejection, script permissions, and embedded round-trip linting. |
| [`deploy_test.go`](deploy_test.go) | White-box unit tests for stage cleanup, rename failure, rollback, and backup-removal failure paths. |
| [`rewrite_test.go`](rewrite_test.go) | Unit tests for ordered lint-command rewriting. |
| [`prompt_test.go`](prompt_test.go) | Drift check ensuring `startup_prompt.txt` matches `README.md`. |

## Testing

Tests exercise `Install` against synthetic `fstest.MapFS` trees, the real embedded `agentskills.SkillsFS()` verified with `skilllint.LintTargetsWithOptions(..., Strict: true)` and `.agent/protocol-rules.json`, and `README.md` startup prompt parity.
