# Approvable Example: Batch PR Status Monitor (`gh-pr-checks`)

## 1. Overview & Use Cases

Monitors and displays CI checks and status check rollups across a fixed batch of active pull requests.

### Triggers & Avoidance Thresholds
- **Repetitive Polling & Parameter Drift**: Repeatedly running status checks with varying arguments (`gh pr checks 10`, `gh pr checks 11`) triggers new approval prompts.
- **Zero-Argument Invariant Pattern**: Currying a fixed batch of target PRs into a zero-argument snippet guarantees invariant command-line invocations for frictionless repetitive polling.
- **Multi-Line Command Threshold**: Replaces multi-line shell loops (`for pr in ...; do gh pr checks ...; done`) with an audited, standalone snippet.

---

## 2. Approvable Script Implementation

Save this script as `check_active_prs_status.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Checks and reports CI checks status for a fixed batch of active pull requests.
#   Currying target PRs into a zero-argument snippet enables invariant,
#   repetitive polling without approval friction.
#
# Arguments:
#   None (target PRs are curried in TARGET_PRS)
#
# Usage:
#   ./check_active_prs_status.sh
#
# Prerequisites:
#   gh (GitHub CLI, authenticated)
#
set -euo pipefail

readonly TARGET_PRS=(42 43 44)

echo "=== Active Batch CI Status ($(date '+%Y-%m-%d %H:%M:%S')) ==="
for pr in "${TARGET_PRS[@]}"; do
  echo "--- PR #${pr} ---"
  gh pr checks "${pr}" || true
done
echo "=== Check complete ==="
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| None | — | — | Target PR numbers are hardcoded in the `readonly TARGET_PRS` array (Level 3 zero-argument curry). |

- **Exit Codes**:
  - `0`: Always exits `0` (individual failing or pending checks do not abort the batch loop thanks to `|| true`).
  - `1`: Unexpected shell or environment error outside `gh pr checks`.

---

## 4. Safety & Side-Effect Evaluation

- **Mutation Risk**: Strictly read-only query operation.
- **External Network Access**: Calls GitHub Status Check API via `gh`.
- **Fault Tolerance**: Contains `|| true` on `gh pr checks` so that pending or failing checks on one PR do not prevent inspecting the remaining candidates.
- **Zero Parameter Drift**: Because no CLI arguments are accepted, the command line is 100% invariant and cannot query unintended targets.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [<project>/<branch>/one-off/check_active_prs_status v1](<file:///tmp/agent-skills-snippets/<project>--<branch>--one-off--check_active_prs_status-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/<project>--<branch>--one-off--check_active_prs_status-v1-<id8>.sh`
- **Purpose**: Poll and report CI checks status for the active PR batch (#42, #43, #44).
- **Arguments**: None (fixed batch curried in `TARGET_PRS=(42 43 44)`).
- **Side-Effects & Safety**: Read-only GitHub CLI queries. Safe for repetitive polling.
```

---

## 6. Variations & Adaptations

### Single-PR Parameterized Variant (Level 2)
When checking an arbitrary single PR number across a target repository with strict integer validation:

```bash
#!/usr/bin/env bash
#
# Description:
#   Checks CI status for a single pull request in a target repository.
#
# Arguments:
#   $1 - repo_dir  (path to local repository root)
#   $2 - pr_number (numeric pull request ID)
#
# Usage:
#   ./check_single_pr_status.sh /path/to/repo 42
#
# Prerequisites:
#   gh (GitHub CLI, authenticated)
#
set -euo pipefail

repo_dir="${1:?Error: repository directory is required}"
pr_number="${2:?Error: PR number is required}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

if [[ ! "${pr_number}" =~ ^[0-9]+$ ]]; then
  echo "Error: PR number must be a positive integer: ${pr_number}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec gh pr checks "${pr_number}"
```
