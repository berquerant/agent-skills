#!/usr/bin/env bash
set -euo pipefail

readonly mcp_bin="${1:-bin/agent-skills-mcp}"
if (($# > 0)); then
  shift
fi
if (($# > 0)); then
  readonly -a subcmd=("$@")
else
  readonly -a subcmd=("serve")
fi

if [[ ! -x "${mcp_bin}" ]]; then
  printf 'MCP binary not found or not executable: %s\n' "${mcp_bin}" >&2
  exit 1
fi

tmp_dir="$(mktemp -d)"
trap 'rm -rf "${tmp_dir}"' EXIT

readonly stderr_file="${tmp_dir}/inspector.stderr"

set +e
mcp-inspector --cli \
  "${mcp_bin}" "${subcmd[@]}" \
  "--state-dir=${tmp_dir}/state" \
  "--cache-dir=${tmp_dir}/cache" \
  "--checkpoint-root=${tmp_dir}/checkpoints" \
  "--snippet-root=${tmp_dir}/snippets" \
  --protocol-era modern \
  --method tools/list \
  --strict \
  --format json \
  >/dev/null 2>"${stderr_file}"
status=$?
set -e

if ((status != 0)); then
  cat "${stderr_file}" >&2
  printf 'mcp-inspector exited with status %d\n' "${status}" >&2
  exit "${status}"
fi

if grep -qE '^(Warning|Error):' "${stderr_file}"; then
  cat "${stderr_file}" >&2
  printf 'mcp-inspector reported schema warnings or errors\n' >&2
  exit 1
fi

echo "mcp-inspector strict schema check passed (0 errors, 0 warnings)."
