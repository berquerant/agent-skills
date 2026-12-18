# Triage, Phasing, and Convergence Reference

Supporting heuristics, blocking rules, and report templates for `review-remediation`.

---

## 1. Severity Normalization Map

Map heterogeneous review inputs into three normalized tiers before assigning IDs:

| Source Severity / Signal | Normalized Tier | Default ID Prefix |
|---|---|---|
| `Critical`, `Blocker`, `[F]` (Fail), `P0`, security/exposure hazard, crash/data-loss bug | `Critical` | `C1`, `C2`, ... |
| `Warning`, `High`, `Medium`, `[W]` (Warn), `P1`, edge-case bug, drift, maintainability debt | `Warning` | `W1`, `W2`, ... |
| `Suggestion`, `Low`, `Nitpick`, `P2`, style polish, optional refactoring | `Suggestion` | `S1`, `S2`, ... |

For free-form human or external tool comments without explicit labels, infer the tier from impact and mark inferred tiers with `(inferred)` so the user can adjust them during Step 1.

---

## 2. Phase Grouping Heuristics

Balance priority (risk reduction first) with implementation efficiency (avoiding repeated churn on the same code):

1. **Isolate High-Risk Blockers First**:
   - Place `Critical` findings—especially security vulnerabilities, public-exposure leaks, and correctness bugs—in Phase 1 (or separate early phases if unrelated).
   - Avoid mixing low-priority `Suggestion` edits into a `Critical` security phase when doing so makes the security diff harder to verify.
2. **Respect Structural Dependencies**:
   - If a finding requires renaming an API, moving a module, or changing a schema, schedule it before downstream findings in the same files.
3. **Batch by Locality & Kind**:
   - Group related `Warnings` and `Suggestions` affecting the same file, component, or cross-cutting pattern (e.g., error handling, doc links) into one phase.
   - Keep each phase small enough to review cleanly in one pass (typically 1–6 findings or 1 logical subsystem).
4. **Always Reserve the Final Phase**:
   - End every plan with a dedicated **Final Phase: Holistic Review** covering the cumulative diff from baseline to catch cross-phase interactions.

---

## 3. Blocking Criteria & Convergence Cap

### What Blocks Phase Completion
A phase (or the Final Phase) is **not** complete while any of the following exist within its scope:
- Any target finding ID assigned to this phase remains unresolved (unless explicitly reclassified by the user as `Won't Fix` or `Deferred`).
- Any user-approved review for the phase (one or more perspectives) discovers a **new `Critical` or `Warning`** issue introduced by the phase's edits (e.g., regression, broken link, security flaw, missing edge case).
- Any user-approved test, lint, type-check, static validation, or other gate action for the phase fails.

### What Does Not Block Phase Completion
- Newly surfaced minor `Suggestion` / nitpick items that were not part of the selected target IDs. Record them under **Non-Blocking Notes** for the final summary instead of re-entering the fix loop.
- Pre-existing issues outside the phase's scope (surface them as notes if severe, or escalate immediately if they are `Critical` security/exposure hazards).

### Convergence Cap & Escalation
- Allow at most **3 in-scope review iterations** per phase (and at most **3 holistic review iterations** in the Final Phase).
- If blocking findings persist after iteration 3—or if an oscillation pattern appears (fixing A re-breaks B)—halt immediately, summarize the remaining blocker and root cause, and ask the user how to proceed.

---

## 4. Scope Tracking Without Per-Phase Commits

When per-phase commits are disabled, maintain a lightweight phase scope map after each phase:

```markdown
| Phase | Target IDs | Touched Files / Ranges | Status | Iterations |
|---|---|---|---|---|
| Phase 1 | C1, C2 | `src/auth.go#L40-L85` | Converged | 1 |
| Phase 2 | W1, W2, S1 | `src/handler.go#L12-L90`, `docs/api.md#L15-L30` | Converged | 2 |
```

Use this map during each phase's in-scope review to inspect only the current phase's edits while deferring cross-phase diff inspection to the Final Phase.

---

## 5. Templates

### Phased Remediation Plan Template

```markdown
## Remediation Plan

- **Baseline**: `<commit-sha>` (`<clean / dirty notes>`)
- **Selected Findings**: `<e.g. All Critical + W1, W2, S1>`
- **Pacing Mode**: `<Continuous (halt on anomaly) | Phase-gated>`
- **Per-Phase Commits**: `<Disabled | Enabled (via change-message)>`

### Phase 1: <Title (Highest Priority)>
- **Target IDs**: `C1`, `C2`
- **Scope**: `<files or components>`
- **Changes**: `<concise summary of planned edits>`
- **Gate — Reviews (proposed default, multiple allowed)**: `<e.g. code-review, doc-review>`
- **Gate — Tests / Lint / Other Actions (proposed default)**: `<e.g. go test ./..., golangci-lint run>`
- **Done when**: Target IDs resolved, all approved reviews report zero blocking findings in phase scope, and all approved checks/actions succeed.

### Phase 2: <Title>
...

### Final Phase: Holistic Review
- **Scope**: Cumulative diff from `<baseline>` across all modified files
- **Gate — Reviews (proposed default, multiple allowed)**: `<e.g. code-review + doc-review + skill-review>`
- **Gate — Tests / Lint / Other Actions (proposed default)**: `<e.g. full test suite, repo lint, publish dry-run>`
- **Done when**: All approved checks/actions pass and all approved holistic reviews report zero blocking findings across the entire change set.

> Approve this plan and the proposed per-phase / final-phase gate criteria as-is, or let me know which reviews, tests, linters, or other actions you would like to add, remove, or change.
```

### Final Remediation Summary Template

```markdown
## Remediation Summary

### Finding Ledger
| ID | Severity | Status | Phase | Notes |
|---|---|---|---|---|
| C1 | Critical | Resolved | Phase 1 | Fixed validation and added regression test |
| W1 | Warning | Won't Fix | Phase 2 | Intentional per API contract (confirmed with user) |
| S2 | Suggestion | Unselected | — | Out of scope per Step 1 |

### Phase Execution & Verification
- **Phase 1**: Converged in 1 iteration — Reviews: `<e.g. code-review>` (0 blockers) — Checks/Actions: `<verification command>` passed — Commit: `<sha or N/A>`
- **Final Phase (Holistic Review)**: Converged in 1 iteration — Reviews: `<e.g. code-review, doc-review>` (0 blockers) — Checks/Actions: `<full checks>` passed

### Non-Blocking Notes
- `<Optional minor suggestions noted during re-reviews, or "None">`
```
