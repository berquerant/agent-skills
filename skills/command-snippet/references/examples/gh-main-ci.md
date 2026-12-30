# Approvable Example: Default Branch CI Monitor (`gh-main-ci`)

## 1. Overview & Use Cases

Monitors the latest GitHub Actions workflow runs on the default branch (`main`) or for a specific commit SHA following a merge.

### Triggers & Avoidance Thresholds
- **Approval Scope & Read-Only Probe**: Running `gh run list --branch main --limit 3 --json status,conclusion,name,databaseId,headSha,event,url` is concise as a single command, yet extracting it encapsulates directory navigation and enables persistent read-only approval.
- **Sequential Stability Gate**: In automated PR triage, confirming that the default branch CI passes before rebasing the next candidate PR is mandatory. This snippet provides a stable read-only probe.
- **Directory Portability**: Encapsulates target directory navigation so external repositories can be inspected without global path flags.

---

## 2. Approvable Script Implementation

Save this script as `check_main_ci.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Checks the latest GitHub Actions workflow runs on the default branch (main).
#
# Arguments:
#   $1 - repo_dir (path to local repository root)
#
# Usage:
#   ./check_main_ci.sh path/to/repo
#
# Prerequisites:
#   gh (GitHub CLI, authenticated)
#
set -euo pipefail

repo_dir="${1:?Error: repository directory is required}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec gh run list --branch main --limit 3 --json status,conclusion,name,databaseId,headSha,event,url
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| `$1` (`repo_dir`) | Path | Yes | Local repository directory path. Verified with `[[ -d "${repo_dir}" ]]`. |

- **Exit Codes**:
  - `0`: Success (workflow runs listed in JSON format).
  - `1`: Missing argument, invalid directory, or GitHub API failure.

---

## 4. Safety & Side-Effect Evaluation

- **Mutation Risk**: None. Strictly read-only query operation.
- **External Network Access**: Calls GitHub Actions API via `gh`.
- **Clean Execution**: Invokes `exec` to hand off subshell execution directly to `gh`.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [global/main/reusable/check_main_ci v1](<file:///tmp/agent-skills-snippets/global--main--reusable--check_main_ci-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/global--main--reusable--check_main_ci-v1-<id8>.sh "/path/to/repo"`
- **Purpose**: Verify the latest GitHub Actions workflow runs on the `main` branch.
- **Arguments**: `$1` (`repo_dir`): [repo](<file:///path/to/repo>) — repository root directory
- **Side-Effects & Safety**: Read-only GitHub Actions API query. No repository changes.
```

---

## 6. Variations & Adaptations

### Commit-SHA Filtered Variant
When filtering `main` branch runs strictly to a specific merge commit SHA (with strict hexadecimal format validation):

```bash
#!/usr/bin/env bash
#
# Description:
#   Checks GitHub Actions workflow runs on main filtered to a specific commit SHA.
#
# Arguments:
#   $1 - repo_dir   (path to local repository root)
#   $2 - commit_sha (7 to 40 hex character git commit SHA)
#
# Usage:
#   ./check_main_ci_commit.sh path/to/repo a1b2c3d
#
# Prerequisites:
#   gh (GitHub CLI, authenticated)
#
set -euo pipefail

repo_dir="${1:?Error: repository directory is required}"
commit_sha="${2:?Error: commit SHA is required}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Directory not found: ${repo_dir}" >&2
  exit 1
fi

if [[ ! "${commit_sha}" =~ ^[0-9a-fA-F]{7,40}$ ]]; then
  echo "Error: Invalid commit SHA format: ${commit_sha}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec gh run list --branch main --commit "${commit_sha}" --json databaseId,name,status,conclusion,url
```

### Plain Text Summary for Quick Terminal Audit
When structured JSON output is not required and human-readable terminal table output is preferred:

```bash
cd -- "${repo_dir}"
exec gh run list --branch main --limit 5
```
