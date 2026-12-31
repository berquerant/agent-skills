# Audit Report & Hand-Off Plan Template

Use this template when compiling Step 4 reports for `repo-health-audit` (persisted via `checkpoint-log` with `doc_type: "report"`).

---

## Severity & Verdict Scale

- **`[F]` Critical / Blocking**: Broken contract, failed safety/security boundary, contradicted invariant, or failing mandatory gate. Any `[F]` yields overall `🔴 FAIL`.
- **`[W]` Warning / Drift**: Non-blocking convention drift, stale documentation, missing index entry, or maintainability threshold pressure. Zero `[F]` with `>= 1 [W]` yields `🟡 NEEDS IMPROVEMENT`.
- **`[I]` Info / Opportunity**: Optional polish or proactive mechanization candidate. Zero `[F]` and zero `[W]` yields `🟢 PASS`.

---

## Report Template

```markdown
# Repo Health Audit Report

- **Date**: `<YYYY-MM-DD>`
- **Mode**: `Target: <target>` × `Depth: <depth>`
- **Baseline**: `<branch>` @ `<short-sha>` (`git status`: `<clean | dirty summary>`)
- **Overall Verdict**: `🟢 PASS` | `🟡 NEEDS IMPROVEMENT` | `🔴 FAIL` (`<N> [F], <M> [W], <K> [I]`)

## 1. Mechanical Gate Summary

| Gate | Status | Notes / Evidence |
|---|---|---|
| `./bin/lint.sh check` | `PASS` / `FAIL` / `SKIPPED` | `<output summary or skip reason>` |
| `./bin/check-skills.sh` | `PASS` / `FAIL` / `SKIPPED` | `<output summary or skip reason>` |
| `mise run go:test` | `PASS` / `FAIL` / `SKIPPED` | `<output summary or skip reason>` |
| Non-mutating `docs/mcp.md` diff | `PASS` / `FAIL` / `SKIPPED` | `<diff status>` |
| *(Add `thorough` gates as executed)* | | |

## 2. Cross-Artifact Invariant Matrix (I1–I12)

| ID | Invariant | Verdict | Evidence |
|---|---|---|---|
| I1 | Tool–Skill–Reference Mapping | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I2 | MCP Dependency Classification | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I3 | Lint Spec ↔ Implementation Sync | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I4 | Verification Gate Parity | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I5 | Pinned Version Alignment | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I6 | Skill Index Registration | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I7 | MCP Package Documentation Map | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I8 | Security Rule Spec ↔ Guard Impl | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I9 | Token & Progressive-Disclosure Budgets | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I10 | MCP Schema & Runtime Output Compactness | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I11 | Non-Mutating Gates & Dynamic Parity | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |
| I12 | Diagram JSON SSoT, Budgets & No Raw Mermaid | `PASS` / `WARN` / `FAIL` / `N/A` | `<file:line citations>` |

## 3. Domain × Pillar Summary

| Domain | Maintainability | Functionality | Robustness | Efficiency |
|---|---|---|---|---|
| Skills | `PASS` / `WARN` / `FAIL` / `N/A` | `...` | `...` | `...` |
| MCP Server | `...` | `...` | `...` | `...` |
| Lint Binary & DocGen | `...` | `...` | `...` | `...` |
| Guidelines & CI | `...` | `...` | `...` | `...` |

## 4. Detailed Findings

### `<FINDING-ID>` `[F|W|I]` `<Short Title>`
- **Domain / Pillar**: `<skills|mcp|lint|guidelines>` / `<maintainability|functionality|robustness|efficiency>`
- **Invariant**: `<I1–I12 or None>`
- **Evidence**: `<clickable Markdown link(s) with line ranges>`
- **Observation**: `<factual description of the drift, gap, or defect>`
- **Impact**: `<concrete risk to maintainability, functionality, or robustness>`
- **Mechanizable**: `yes` | `no` *(if `yes`, note target linter/script candidate)*
- **Recommended Hand-Off**: `<review-remediation | step-gate | code-refactor | doc-refactor | skill-modernize>`

## 5. Prioritized Hand-Off Plan (Awaiting Approval)

1. **Priority 0 (`[F]` fixes — `review-remediation` / `step-gate`)**: `<finding IDs and summary>`
2. **Priority 1 (Structural `[W]` — `code-refactor`)**: `<finding IDs and summary>`
3. **Priority 2 (Documentation `[W]` — `doc-refactor`)**: `<finding IDs and summary>`
4. **Priority 3 (Mechanization candidates — `skill-modernize`)**: `<finding IDs with mechanizable: yes>`
```
