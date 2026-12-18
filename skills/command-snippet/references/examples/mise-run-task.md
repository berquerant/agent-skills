# Approvable Example: Task-Pinned `mise run` Verification (`mise-run-task`)

## 1. Overview & Use Cases

Executes a single, explicitly pinned verification task (`mise run test`) inside a target repository without exposing arbitrary task dispatch or passthrough arguments.

### Why Subcommand Pinning Alone Is Insufficient
Task runners such as `mise run`, `npm run`, `just`, or `make` act as command dispatchers over project-defined recipes. Pinning only the `run` subcommand leaves the caller able to execute any task in `mise.toml`—including destructive or privileged tasks like `deploy`, `release`, `db:reset`, or `clean`—or pass arbitrary flags:

```bash
# ANTI-PATTERN: Fixing only 'mise run' still permits arbitrary task execution
mise run "$@"                  # Can run: mise run deploy-prod / mise run clean-all
mise run "$1"                  # Dynamic task name acts as an arbitrary command dispatcher
```

To constrain a task-runner snippet safely:
1. **Hardcode the exact task name**: Create one dedicated snippet per safe task (e.g., `mise run test` or `mise run lint`) rather than accepting a task name as `$1`.
2. **Prohibit arbitrary `"$@"` passthrough**: Do not forward arbitrary extra flags or trailing commands into the task.
3. **Encapsulate the repository directory**: Expose only the target repository directory (`$1`, optional) and validate it before changing directories.

---

## 2. Approvable Script Implementation

Save this script as `run_mise_test.sh`:

```bash
#!/usr/bin/env bash
#
# Description:
#   Runs the pinned 'test' task via 'mise run test' inside a target repository.
#   Hardcodes the task name so destructive or deployment tasks in mise.toml
#   cannot be invoked through this snippet.
#
# Arguments:
#   $1 - repo_dir (optional, path to local repository root; defaults to '.')
#
# Usage:
#   ./run_mise_test.sh
#   ./run_mise_test.sh /path/to/repo
#
# Prerequisites:
#   mise, repository mise.toml defining a safe 'test' task
#
set -euo pipefail

repo_dir="${1:-.}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec mise run test
```

---

## 3. Parameters & Validation Specifications

| Parameter | Type | Required | Description & Validation |
|---|---|:---:|---|
| `$1` (`repo_dir`) | Path | No | Local repository root containing `mise.toml`. Defaults to `.`. Verified with `[[ -d "${repo_dir}" ]]`. |

- **Exit Codes**:
  - `0`: The pinned `test` task completed successfully.
  - `1` (or task non-zero): Missing directory, undefined `test` task, or test failure.

---

## 4. Safety & Side-Effect Evaluation

- **Arbitrary Task Dispatch Blocked**: Because the task name `test` is hardcoded and no `"$@"` arguments are forwarded, approving this snippet never grants permission to invoke `deploy`, `release`, or arbitrary `mise exec` commands.
- **Trust Boundary Note**: Inspect the `test` task definition in the target repository's `mise.toml` before granting persistent approval, because `mise run test` executes whatever command that task defines.
- **Execution Model**: Uses `exec` to hand off directly to `mise`.

---

## 5. Pre-Execution Notice Template

Present this notice to the user before running the snippet:

```markdown
### 📋 Snippet Pre-Execution Notice

- **Script**: [<project>/<branch>/reusable/run_mise_test v1](<file:///tmp/agent-skills-snippets/<project>--<branch>--reusable--run_mise_test-v1-<id8>.sh>) (Audit: Level 2 Moderate)
- **Invocation**: `/tmp/agent-skills-snippets/<project>--<branch>--reusable--run_mise_test-v1-<id8>.sh "/path/to/repo"`
- **Purpose**: Run the pinned `test` task defined in [mise.toml](<file:///path/to/repo/mise.toml>) for [repo](<file:///path/to/repo>).
- **Arguments**: `$1` (`repo_dir`): [repo](<file:///path/to/repo>) (repository root directory)
- **Side-Effects & Safety**: Read-only verification task (`mise run test`; constrained strictly to the `test` task defined in [mise.toml](<file:///path/to/repo/mise.toml>)).
```

---

## 6. Variations & Adaptations

### Pinned Lint Task Variant (`mise run lint`)
Create a separate dedicated snippet for linting instead of parameterizing the task name:

```bash
#!/usr/bin/env bash
#
# Description:
#   Runs the pinned 'lint' task via 'mise run lint' inside a target repository.
#
# Arguments:
#   $1 - repo_dir (optional, path to local repository root; defaults to '.')
#
# Usage:
#   ./run_mise_lint.sh /path/to/repo
#
# Prerequisites:
#   mise, repository mise.toml defining a safe 'lint' task
#
set -euo pipefail

repo_dir="${1:-.}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
exec mise run lint
```

### Atomic Verification Pipeline Variant (`test` + `lint`)
When running two deterministic, read-only verification tasks as a single atomic stage:

```bash
#!/usr/bin/env bash
#
# Description:
#   Runs the pinned 'test' and 'lint' mise tasks sequentially as one atomic
#   verification stage inside a target repository.
#
# Arguments:
#   $1 - repo_dir (optional, path to local repository root; defaults to '.')
#
# Usage:
#   ./run_mise_verify.sh /path/to/repo
#
# Prerequisites:
#   mise, repository mise.toml defining safe 'test' and 'lint' tasks
#
set -euo pipefail

repo_dir="${1:-.}"

if [[ ! -d "${repo_dir}" ]]; then
  echo "Error: Repository directory not found: ${repo_dir}" >&2
  exit 1
fi

cd -- "${repo_dir}"
mise run test
mise run lint
```
