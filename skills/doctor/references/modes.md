# Doctor Modes

`doctor` has three independent mode axes: **Target**, **Reach**, and **Depth**. Choose one value on each axis (omitted axes and options use their defaults).

---

## 1. Target Axis (Spatial & Temporal Scope)

| Mode | Scope | Options & Defaults |
|---|---|---|
| `recent` *(default)* | Files touched by recent changes, plus the uncommitted working tree. | `range`: defaults to the fallback order below; override with a git ref range (e.g. `v1.0.0..HEAD`) or time window (e.g. `7 days ago`).<br>`paths`: optional path filter (default: all changed files). |
| `scoped` | A user-specified subset of directories, modules, or files. | `paths`: **required** (one or more directories, modules, or files).<br>`range`: optional git ref range or time window to narrow `paths` to recently changed files (default: none — inspect current files under `paths`). |
| `project` | Every tracked source, configuration, and documentation file, excluding vendored and generated directories (for example `vendor/`, `node_modules/`, `dist/`, `build/`, `target/`). | `paths`: full tracked repository excluding vendored/generated paths. |

### Default `range` rules for `recent`

When `range` is not explicitly given, combine these in order and state which rule applied:

1. Uncommitted changes: `git status --short`, `git diff HEAD`.
2. On a topic branch: the diff against the default branch, as described in Step 1 of `code-review` (for example `git diff origin/main...HEAD`).
3. On the default branch with a clean tree: the commit window used by `project-audit` Step 1.2, which is the larger of the last 20 commits or the last 1 hour.

For `recent` (and `scoped` with `range`), read the touched files in full where needed to judge context, but report findings only on lines in or near the change unless a related problem is clearly caused by the change.

---

## 2. Reach Axis (Structural Horizon)

`Reach` controls how deeply into the codebase structure `doctor` descends within the selected `Target`.

| Mode | Horizon | Default & Examples |
|---|---|---|
| `full` *(default)* | Inspect down to leaf internal implementations within the `Target` scope. | No structural cutoff. |
| `surface` | Inspect only entry points, public interfaces, module boundaries, configuration, and top-level documentation. | Skips private helpers and deep internal implementation details. |
| `dir-depth=<N>` | Limit inspection to files within `N` directory levels below the repository root (or the `scoped` base directory). | Default `N = 2` (e.g. `root/file` is depth 0, `root/d1/file` is depth 1, `root/d1/d2/file` is depth 2; files under `root/d1/d2/d3/` are excluded). |
| `call-depth=<N>` | Start at entry points or public boundaries within `Target` and follow statically resolvable callees up to `N` hops downward. | Default `N = 2` (`entry point (0) -> direct callee (1) -> transitive callee (2)`). Deeper callees and unresolved dynamic dispatches are treated as black boxes. |

### Reach limits rule

Whenever `Reach` is not `full`, declare the structural cutoff explicitly in the report's `Limits` section:
- `surface`: list the entry points / public boundaries inspected and note that private/internal implementations were excluded.
- `dir-depth=<N>`: state the base path, `N`, and excluded deeper directories.
- `call-depth=<N>`: state the starting entry points, `N`, and any unresolved dynamic/DI calls or deeper callees not inspected.

---

## 3. Depth Axis (Inspection Rigor & Tooling)

| Mode | Coverage (within Target × Reach) | Checks |
|---|---|---|
| `quick` *(default)* | Sample the most important files: entry points, files with the largest or most frequent changes, and public interfaces. | Grep-based pattern searches and static reading of sampled files. **No build, lint, or test command runs.** Report only the top findings per axis. |
| `standard` | Read all files in scope for `recent` / `scoped`, or prioritize key modules and hotspots when `project` is large. | Everything in `quick`, plus cheap automated checks when available (linter, type-checker, and targeted unit tests for the scope). Surface all P0/P1 findings without exhaustive deep tracing. |
| `thorough` | Read every file in scope. | Everything in `standard`, plus full test suites, dependency vulnerability scans, commit-history scans (for `recent` or `range`), and deep tracing of callers and failure paths. |

Each depth must declare its limits in the report:
- `quick`: list the files that were not read and note that no build, lint, or test tools were run.
- `standard`: list any skipped files (if `project` was sampled), unavailable tools, and deeper checks not run (e.g. full vulnerability scans, exhaustive caller tracing).
- `thorough`: list any tools that were unavailable or failed, and the checks performed manually instead.

---

## 4. Defaults and Recommended Presets

- **Default when unspecified**: propose `recent` × `full` × `quick` and ask for confirmation.
- **Implicit inference**: if the user names specific paths or modules, propose `scoped` (`paths: ...`); if they ask for an overview without internal details, propose `surface`, `dir-depth=2`, or `call-depth=2`.

| Use Case | Recommended Preset (`Target × Reach × Depth`) |
|---|---|
| Fast sanity check on current work | `recent × full × quick` *(default)* |
| Pre-merge / PR quality check | `recent × full × standard` |
| Targeted package or module checkup | `scoped (paths: ...) × full × standard` |
| Whole-repo overview without diving into internals | `project × surface × standard` or `project × dir-depth=2 × quick` |
| Entry-point flow check (API/CLI boundaries) | `project × call-depth=2 × standard` |
| High-assurance pre-release or critical-area audit | `scoped × full × thorough` or `project × full × thorough` |

For `project × full × thorough` (the most expensive combination), tell the user the size of the scope (file count) and ask for confirmation before starting if it is large.
