#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
readonly script_dir repo_root
readonly lint_bin="${repo_root}/mcp/bin/agent-skills-lint"

cd "${repo_root}"

if [ -d "${repo_root}/mcp/cmd/agent-skills-lint" ] && command -v go >/dev/null 2>&1; then
  (cd "${repo_root}/mcp" && go build -o "${lint_bin}" ./cmd/agent-skills-lint)
  exec "${lint_bin}" --strict --registration-doc=skills/skill-router/references/intent-matrix.md --protocol-rules=.agent/protocol-rules.json "$@"
fi

if command -v agent-skills-lint >/dev/null 2>&1; then
  exec agent-skills-lint --strict --registration-doc=skills/skill-router/references/intent-matrix.md --protocol-rules=.agent/protocol-rules.json "$@"
fi

printf 'agent-skills-lint binary not found\n' >&2
exit 1
