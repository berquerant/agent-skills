# Doctor Report Template

The finding format extends the one in `code-review` Step 3 (Where, Rule, Why, How). The severity labels (🔴 Critical, 🟡 Warning, 🟢 Suggestion, 💡 Positive) are the same.

---

## Finding Format

Each finding has these fields:

1. **Axis**: A, B, C, or D, as defined in [diagnostic-axes.md](diagnostic-axes.md).
2. **Severity**: 🔴 / 🟡 / 🟢 / 💡.
3. **Where**: `[file.ext#Lxx-Lyy](<accessible-target>)`.
4. **Evidence (fact)**: what was directly observed, such as a snippet or tool output. No interpretation.
5. **Reasoning (interpretation)**: why the evidence is a problem, and the failure mode or threat (keep observed facts and interpretations strictly separated).
6. **Rule**: the criterion from the diagnostic axis that applies.
7. **Fix**: a concrete recommendation.
8. **Confidence**: High (directly observed and reproducible), Medium (observed, impact inferred), Low (indirect).

---

## Severity-to-Priority Mapping

Use this single mapping in the improvement plan:

| Severity | Priority | Meaning |
|---|---|---|
| 🔴 Critical | P0 | Fix now. |
| 🟡 Warning | P1 | Fix soon. |
| 🟢 Suggestion | P2 | Improve when convenient. |

For axis B, apply an impact-versus-effort matrix (`P0`–`P3`); findings marked `P3` ("accept debt") are recorded in the report but not added to the plan.

---

## Report Template

```markdown
# 🩺 Doctor Report

**Mode**: <recent|scoped|project> × <full|surface|dir-depth=N|call-depth=N> × <quick|standard|thorough>
**Scope**: <selected files/paths, applied range/paths options, and the rule that selected them>
**Limits**: <Reach cutoffs (excluded deeper dirs/callees/dynamic calls), files not read, tools not run or unavailable>

## Diagnostic Summary
| Axis | Status | Findings (🔴/🟡/🟢) |
|---|---|---|
| A. Documentation & comments | <Good / Needs work / Poor> | <n/n/n> |
| B. Maintainability | <...> | <n/n/n> |
| C. Latent bugs | <...> | <n/n/n> |
| D. Security | <...> | <n/n/n> |

> ⚠️ <Critical security or public exposure risk, if any. Otherwise omit.>

## Findings
### <Axis>: <short title>
- **Severity**: ...
- **Where**: ...
- **Evidence**: ...
- **Reasoning**: ...
- **Rule**: ...
- **Fix**: ...
- **Confidence**: ...

## Improvement Plan
| # | Priority | Items (findings) | Owner skill | Success criterion | Depends on |
|---|---|---|---|---|---|
| 1 | P0 | <action> (<finding refs>) | <skill> | <testable condition> | — |

**Suggested order**: <sequence and reason>
**Risks / assumptions / unchecked areas**: <list>

## Decision
Which items should I proceed with? Nothing will be changed until you approve.
```
