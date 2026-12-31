# Partitioned Review Report Template

Use this template in Step 5 after parallel fact-checking and read-only baseline verification complete.
Assign sequential, stable IDs (`C1`, `C2`, ... for `Critical`; `W1`, `W2`, ... for `Warning`; `S1`, `S2`, ... for `Suggestion`) so downstream `review-remediation` can ingest the report directly without re-normalizing.

Place the **Critical / Public Exposure Alert** banner immediately beneath the metadata header whenever any confirmed `Critical` security, data-loss, or public exposure hazard exists.

---

```markdown
# Partitioned Repository Review Report

- **Target Scope**: `<full repository | subtree path | git range>`
- **Baseline**: `<branch>` @ `<short-sha>` (`git status --short`: `<clean | baseline-matched>`)
- **Comparison Base**: `<base-ref>...<short-sha> (branch diffs only; omit or mark N/A for full-repo reviews)>`
- **Execution Mode**: `<parallel workers | isolated sequential passes>`
- **Overall Verdict**: `[ Clean | Caution | Action Required | Blocked ]`

> [!CAUTION]
> **Critical / Public Exposure Alert** *(include only when confirmed Critical security, secret/exposure, or data-loss findings exist)*:
> - **C1**: <1-line summary and clickable link to [file.ext#Lxx-Lyy](<accessible-target>)>

---

## 1. Partition & Coverage Map

| Cluster ID | Scope / Owned Paths | Profiles Applied | Step 2 Status | Findings (C / W / S) |
|---|---|---|---|---|
| `cluster-1` | `<paths>` | `<profiles>` | `COMPLETED` | `0 / 2 / 1` |
| `cluster-2` | `<paths>` | `<profiles>` | `COMPLETED` | `1 / 1 / 0` |

- **Explicitly Excluded**: `<vendor/, lockfiles, generated dirs, or "None">`
- **Coverage Gaps (`PARTIAL` uninspected / `UNVERIFIED / FAILED`)**: `<list uninspected or failed cluster files, or "None">`
- **Shared Pre-Flight Checks**: `<command: PASS/FAIL/SKIPPED summary>`

---

## 2. Verified Findings

*(Every finding below has been independently verified against primary files or command outputs in Step 5.)*

### Critical (`C1`–`Cn`)
- **C1** `[origin: synthesized | cluster]` (`<cluster(s)>` · `<category>`) — **<Concise Title>**
  - **Where**: `[path/to/file.ext#L10-L24](<accessible-target>)` *(list both sides for cross-cluster contradictions)*
  - **Observed Evidence**: <Exact verified code/config/command observation>
  - **Reasoning & Impact**: <Why this causes a bug, contract drift, or security/exposure hazard>
  - **Recommended Fix**: <Concrete, actionable remedy>
  - **Owner Skill**: `<review-remediation | explore-plan-execute | step-gate | refactor | doc-refactor>`

### Warnings (`W1`–`Wn`)
- **W1** `[origin: cluster | synthesized]` (`<cluster(s)>` · `<category>`) — **<Concise Title>**
  - **Where**: `[path/to/file.ext#L40-L52](<accessible-target>)`
  - **Observed Evidence**: <Exact verified observation>
  - **Reasoning & Impact**: <Concrete risk or drift explanation>
  - **Recommended Fix**: <Concrete remedy>
  - **Owner Skill**: `<owner skill>`

### Suggestions (`S1`–`Sn`)
- **S1** `[origin: cluster]` (`<cluster>` · `<category>`) — **<Concise Title>**
  - **Where**: `[path/to/file.ext#L80-L88](<accessible-target>)`
  - **Observed Evidence**: <Exact verified observation>
  - **Reasoning & Impact**: <Clarity or maintainability benefit>
  - **Recommended Fix**: <Concrete remedy>
  - **Owner Skill**: `<owner skill>`

---

## 3. Systemic Root Causes & Recommended Remediation Order

| Order | Root Cause / Track | Related Finding IDs | Dependency Rationale | Recommended Skill |
|---|---|---|---|---|
| 1 | `RC1`: <Systemic cause> | `C1`, `W1` | Fix upstream contract/code before downstream docs | `review-remediation` / `explore-plan-execute` |
| 2 | `RC2`: <Doc/guideline sync> | `W2`, `S1` | Align docs after code/CI stabilizes | `doc-refactor` |

---

## 4. Verification Audit & Scope Limits

- **Fact-Check Summary**: `<X confirmed, Y adjusted, Z dropped as false positives, K quarantined as unconfirmed>`
- **Unconfirmed / Needs Manual Check**: `<Item + reason it could not be verified, or "None">`
- **Dropped / Needs Evidence (Step 3 Intake)**: `<count and brief reason for unsupported cluster claims quarantined at Step 3, or "None">`
- **Dropped During Fact-Check**: `<Brief count and reason for refuted candidates, or "None">`
- **Clean Areas Confirmed**: `<Clusters or subsystems checked with zero defects>`
- **Scope & Tooling Limits**: `<Excluded paths, skipped tools, or runtime paths not exercised>`
- **Read-Only Integrity**: Verified `git status --short` matches the Step 1 baseline (zero workspace edits).

---

## 5. Recommended Next Steps (Sequential Hand-Off)

No files were modified by this review. Approve one of the following hand-offs to address findings:
- **Phased remediation across multiple findings (with per-phase convergence & holistic diff review)**: `review-remediation`
- **Behavior-preserving structural refactoring**: `code-refactor`
- **Pure documentation & comment updates**: `doc-refactor`
- **Behavioral bug fixes, security remediation, or high-risk cross-cluster changes**: `explore-plan-execute` or `step-gate`
```
