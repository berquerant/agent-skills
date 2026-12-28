# Approvable Example: Git Worktree Setup (`git-worktree-setup`)

## 1. Overview & Use Cases

Fetches a remote branch from `origin` and adds an isolated git worktree under `.git-worktree/<branch-name>` relative to the target repository root.

### Triggers & Avoidance Thresholds
- **Multi-Command Chaining**: Combines `git fetch`, `mkdir -p`, and `git worktree add` into a single atomic stage, preventing multi-command line proliferation.
- **Convention Enforcement**: Enforces placing worktrees strictly under `.git-worktree/<branch-name>` and validates `branch_name` against path traversal (`..`) and option injection (leading `-`).
- **Fail-Fast Guarantee**: Fails cleanly under `set -euo pipefail` if the target worktree path already exists or the remote branch cannot be fetched, preventing silent reuse of stale directories.

---

## 2. Approvable Script Implementation

Save this script as `setup_pr_worktree.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Fetches a remote PR branch and adds an isolated git worktree under
#   .git-worktree/<branch-name> relative to the target repository root.
#
# Arguments:
#   $1 - branch_name (remote branch name to checkout; no '..' or leading '-')
#   $2 - repo_dir    (optional, path to main repository root; defaults to '.')
#
# Usage:
#   ./setup_pr_worktree.sh feature/sample-update
#   ./setup_pr_worktree.sh feature/sample-update /path/to/repo
#
# Prerequisites:
#   git, origin remote configured
#
set -euo pipefail

branch_name="${1:?Error: branch name is required}"
repo_dir="${2:-.}"

if [[ ! "${branch_name}" =~ ^[A-Za-z0-9][A-Za-z0-9._/-]*$ ]] \
  || [[ "${branch_name}" == *".."* || "${branch_name}" == *"//"* ]] \
  || [[ "${branch_name}" == *"/" || "${branch_name}" == *"/."* ]] \
  || [[ "${branch_name}" == *.lock ]]; then
  echo "Error: Invalid branch name: ${branch_name}" >&2
  exit 1
fi

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
worktree_path=".git-worktree/${branch_name}"

git fetch origin "${branch_name}"
mkdir -p "$(dirname "${worktree_path}")"
# Safe creation (fails if local branch already exists; use -B only after explicit user confirmation)
git worktree add -b "${branch_name}" "${worktree_path}" "origin/${branch_name}"
echo "Worktree created at ${worktree_path}"
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| `$1` (`branch_name`) | String | Yes | Remote branch name. Validated against `^[A-Za-z0-9][A-Za-z0-9._/-]*$` and rejected if containing `..`, blocking path traversal and leading `-` option injection. |
| `$2` (`repo_dir`) | Path | No | Path to repository root. Defaults to `.`. Verified with `[[ -d ... ]]`. |

- **Exit Codes**:
  - `0`: Success (remote branch fetched and worktree created).
  - `1` (or git non-zero): Invalid arguments, missing repository, existing worktree path, or git fetch/worktree failure.

---

## 4. Safety & Side-Effect Evaluation

- **Mutation Scope**: Creates a local worktree directory strictly under `.git-worktree/` and creates a new local branch from `origin/<branch_name>` (fails if the branch already exists). Does not mutate `main` or active workspace files.
- **Path-Traversal & Option Guard**: Rejecting `..` and leading `-` ensures `worktree_path` cannot escape `.git-worktree/` and arguments cannot be parsed as git flags.
- **Fail-Fast**: `set -euo pipefail` halts execution immediately if `git fetch` fails or `.git-worktree/<branch_name>` already exists.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [global/main/reusable/setup_pr_worktree v1](<file:///tmp/agent-skills-snippets/global--main--reusable--setup_pr_worktree-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/global--main--reusable--setup_pr_worktree-v1-<id8>.sh "feature/sample-update" "/path/to/repo"`
- **Purpose**: Fetch branch `feature/sample-update` and create an isolated worktree under `.git-worktree/feature/sample-update`.
- **Arguments**: `$1` (`branch_name`): `feature/sample-update`; `$2` (`repo_dir`): [repo](<file:///path/to/repo>)
- **Side-Effects & Safety**: Write (fetches remote ref from `origin` and adds local worktree directory under [feature/sample-update](<file:///path/to/repo/.git-worktree/feature/sample-update>); no impact on `main`).
```

---

## 6. Variations & Adaptations

### Detached HEAD Worktree (Read-Only Inspection)
When inspecting a remote PR branch without creating or resetting a local branch ref:

```bash
cd -- "${repo_dir}"
git fetch origin "${branch_name}"
mkdir -p "$(dirname "${worktree_path}")"
git worktree add --detach "${worktree_path}" "origin/${branch_name}"
```
