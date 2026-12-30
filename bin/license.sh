#!/usr/bin/env bash

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly script_dir

go_licenses() {
  go tool go-licenses "$@"
}

# Omit the trailing slash so the root package (github.com/berquerant/agent-skills) is ignored alongside subpackages.
readonly -a ignore=(--ignore "github.com/berquerant/agent-skills")
# Only distributed binaries are included; cmd/gen-docs is dev-only and never released.
readonly -a targets=(./cmd/agent-skills ./cmd/agent-skills-mcp ./cmd/agent-skills-lint)

report() {
  go_licenses report "${targets[@]}" "${ignore[@]}" --template="${script_dir}/notice-template.md"
}

check() {
  go_licenses check "${targets[@]}" "${ignore[@]}"
}

readonly cmd="${1:-}"
case "${cmd}" in
  report) report ;;
  check) check ;;
  *)
    echo 'Available command: report,check' >&2
    exit 1
    ;;
esac
