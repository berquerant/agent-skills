# Diagnostic Axes

`doctor` diagnoses four axes. This file does not restate the checks. It points to the sibling skill that defines them, and adds only the depth rules, reach considerations, and owner-skill routing that belong to `doctor`.

---

## Axis A: Documentation & Comments

Covers missing documentation, and comments that are too few, too many, outdated, or low quality.

- **Criteria**:
  - The 5 documentation dimensions in `doc-review` (Code-Truth Alignment, Structural Clarity, Technical Hygiene, Public Exposure Safety, and Information Economy).
  - The "hard-to-understand code" categories and the Why-first principle in `doc-refactor` Step 1 and Step 2.
- **Look for**: missing README or usage docs; undocumented public interfaces; complex logic without a Why comment; comments that only restate the code; comments that contradict the code.
- **`quick`**: public interfaces and entry points of the sampled files (reading and pattern search only).
- **`standard`**: all public interfaces, entry points, and non-trivial blocks in the inspected files; verify doc examples/links against code.
- **`thorough`**: every public symbol, configuration doc, and complex block in scope.
- **With limited `Reach`** (`surface`, `dir-depth`, `call-depth`): high effectiveness for README, entry points, and public API docs; record in `Limits` that deep internal comments were not inspected.

## Axis B: Maintainability

Covers code that is hard to understand, change, or test.

- **Criteria**: `project-audit` maintainability heuristics (size and complexity thresholds, debt markers, duplication and coupling, testability, dead code).
- **`quick`**: large files and debt markers (`TODO`, `FIXME`, `HACK`) via static inspection and grep.
- **`standard`**: size/complexity hotspots, debt markers, obvious duplication or boundary coupling, and missing tests for key units in scope (using cheap lint/complexity output if available).
- **`thorough`**: all heuristics across every file in scope, including cross-module duplication, coupling, test gaps, and dead code.
- **With limited `Reach`**: effective for top-level layout, module boundaries, and oversized entry points; record in `Limits` that internal duplication and leaf-level dead code beyond the cutoff were not checked.

## Axis C: Latent Bugs

Covers behavior that is likely wrong, even if no test fails today.

- **Criteria**: General Review focus in `code-review` Step 1 and the static analysis in its Step 2.
- **Look for**: unchecked errors and return values; off-by-one and boundary mistakes; nil/null handling; resource leaks; race conditions; time-of-check/time-of-use gaps; unhandled edge cases; logic that contradicts its comments or docs.
- **`quick`**: pattern searches and static reading of sampled files only (no linter, build, or test runs).
- **`standard`**: run cheap linter, type-checker, and targeted unit tests when available, plus static inspection of error handling and boundary logic in scope.
- **`thorough`**: trace the logic of each unit in scope, including callers and failure paths, and run the full test suite.
- **With limited `Reach`**: catches boundary validation and top-level error propagation bugs; record in `Limits` that internal logic below the `Reach` cutoff was not traced.

## Axis D: Security

Covers vulnerabilities and exposure risks.

- **Criteria**: Security and OWASP criteria in `code-review` (hardcoded secrets, injection, unsafe deserialization, auth/authz flaws, SSRF/path traversal, dependency CVEs).
- **`quick`**: secret and credential pattern searches, plus injection and unsafe-input patterns from the checklists (static reading and grep only).
- **`standard`**: secret/exposure searches, auth/input-boundary checks across inspected files, and cheap security linters when available.
- **`thorough`**: the full checklists, dependency vulnerability scanning when available, and commit-history secret scanning for `recent` or `range` scopes as well as the working tree.
- **With limited `Reach`**: strong fit for external input validation, auth boundaries, and exposed configs; record in `Limits` that deeper internal sinks and full dependency scans (unless `thorough`) were not inspected.

---

## Owner-Skill Routing

Use this table in Step 4 to assign an owner skill to each plan item.

| Finding type | Owner skill | Notes |
|---|---|---|
| Documentation and comment gaps or quality (A) | `doc-refactor` | Pure documentation and comments, no code change. Use `comprehensive` mode when new comments are needed. |
| Structural problems and debt (B) | `code-refactor` | Behavior-preserving. |
| Latent bugs (C) | `explore-plan-execute` | Fixes change behavior, which `code-refactor` never does. Plan the fix and its test first. Any behavior-preserving cleanup afterward goes to `code-refactor`. |
| Security issues (D) | `explore-plan-execute` | Treat critical items as P0. Use `step-gate` when the fix is high-risk or spans several steps. Behavior-preserving cleanup afterward goes to `code-refactor`. |
| Multiple findings across priorities/axes | `review-remediation` | Phased remediation with per-phase convergence and a final holistic review. |
| Several dependent items, or high-risk changes | `step-gate` | One approved step at a time. |
| Fixes that need a design | `explore-plan-execute` | Full implementation plan first. |

A finding that spans axes (for example a bug caused by a misleading comment) gets one plan item per owner skill, ordered so that code changes come before the comment updates that describe them.
