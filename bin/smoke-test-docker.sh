#!/usr/bin/env bash
#
# Smoke test rootless distroless container images for agent-skills-mcp and agent-skills-lint.
#
# Usage:
#   ./bin/smoke-test-docker.sh [--build]
#
# Environment variables:
#   IMAGE_REGISTRY  Registry prefix for target images (default: local)
#   IMAGE_TAG       Tag for target images (default: ci)
#   VERSION         Expected version string reported by `version` subcommand (default: IMAGE_TAG)
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
readonly script_dir repo_root

build=false
for arg in "$@"; do
  case "${arg}" in
    --build)
      build=true
      ;;
    -h | --help)
      sed -n '2,11p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      printf 'unknown argument: %s\n' "${arg}" >&2
      exit 2
      ;;
  esac
done

readonly image_registry="${IMAGE_REGISTRY:-local}"
readonly image_tag="${IMAGE_TAG:-ci}"
readonly expected_version="${VERSION:-${image_tag}}"
readonly mcp_image="${image_registry}/agent-skills-mcp:${image_tag}"
readonly lint_image="${image_registry}/agent-skills-lint:${image_tag}"

readonly -a docker_hardening_flags=(
  --rm
  --network=none
  --read-only
  --cap-drop=ALL
  --security-opt=no-new-privileges
)

cd "${repo_root}"

if [[ "${build}" == "true" ]]; then
  IMAGE_REGISTRY="${image_registry}" IMAGE_TAG="${image_tag}" VERSION="${expected_version}" \
    docker buildx bake --load
fi

mcp_ver="$(docker run "${docker_hardening_flags[@]}" "${mcp_image}" version)"
if [[ "${mcp_ver}" != "agent-skills-mcp ${expected_version}" ]]; then
  printf 'unexpected agent-skills-mcp version: got %q, want %q\n' "${mcp_ver}" "agent-skills-mcp ${expected_version}" >&2
  exit 1
fi

lint_ver="$(docker run "${docker_hardening_flags[@]}" "${lint_image}" version)"
if [[ "${lint_ver}" != "agent-skills-lint ${expected_version}" ]]; then
  printf 'unexpected agent-skills-lint version: got %q, want %q\n' "${lint_ver}" "agent-skills-lint ${expected_version}" >&2
  exit 1
fi

vol="ci-mcp-data-$$"
docker volume create "${vol}" >/dev/null
trap 'docker volume rm -f "${vol}" >/dev/null 2>&1 || true' EXIT

init_req='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"ci-smoke","version":"1.0"}}}'
init_out="$(
  {
    printf '%s\n' "${init_req}"
    sleep 1
  } | docker run -i "${docker_hardening_flags[@]}" \
    -v "${vol}:/data" \
    "${mcp_image}" serve --pace-guard=false
)"
if ! grep -q '"agent-skills-mcp"' <<<"${init_out}"; then
  printf 'agent-skills-mcp initialize response missing server name: %s\n' "${init_out}" >&2
  exit 1
fi

docker run "${docker_hardening_flags[@]}" \
  -v "${repo_root}:/workspace:ro" \
  "${lint_image}" --strict skills/skill-review

printf 'Docker smoke tests passed (%s, %s).\n' "${mcp_image}" "${lint_image}"
