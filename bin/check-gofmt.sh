#!/usr/bin/env bash
set -euo pipefail

readonly target_dir="${1:-mcp}"

status=0
diff_output="$(gofmt -d -- "${target_dir}")" || status=$?

if [ -n "${diff_output}" ]; then
  printf '%s\n' "${diff_output}" >&2
  echo "Go files are not formatted. Run 'mise run mcp:fmt'." >&2
  exit 1
fi

exit "${status}"
