#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/.." && pwd)"
readonly script_dir repo_root
readonly mcp_dir="${repo_root}/mcp"
readonly mcp_bin="${mcp_dir}/bin/agent-skills-mcp"

generate() {
  (cd "${mcp_dir}" && go build -o "${mcp_bin}" ./cmd/agent-skills-mcp)
  local help_out go_version
  help_out="$("${mcp_bin}" --help)"
  go_version="$(awk '/^go[[:space:]]+/ { print $2; exit }' "${mcp_dir}/go.mod")"

  cat <<README_EOF
# agent-skills-mcp

${help_out}

## Requirements

- Docker / OCI runtime (for rootless distroless container images — recommended for \`agent-skills-mcp\`)
- Go \`${go_version}\` or later (only when building from source)

## Installation

Install the **same release version (\`<version>\`, e.g. \`v0.21.0\`) as your installed skills**.

- **\`agent-skills-mcp\`**: Running the **rootless distroless container image is recommended** for data-only isolation, though the standalone binary is also supported.
- **\`agent-skills-lint\`**: **Either** the rootless distroless container image or the standalone binary is fine.

\`\`\`bash
# Recommended for agent-skills-mcp: pull the multi-arch Cosign-signed distroless image
docker pull ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>

# Optional: pull the distroless image for agent-skills-lint
docker pull ghcr.io/berquerant/agent-skills/agent-skills-lint:<version>

# Optional: verify Cosign keyless OIDC image signature
cosign verify \\
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com \\
  --certificate-identity-regexp='^https://github\\.com/berquerant/agent-skills/\\.github/workflows/release\\.yml@refs/tags/' \\
  ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>

# Or download the pre-compiled standalone binaries from GitHub Releases
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-mcp_*_\$(uname -s | tr '[:upper:]' '[:lower:]')_\$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')" --output agent-skills-mcp
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-lint_*_\$(uname -s | tr '[:upper:]' '[:lower:]')_\$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')" --output agent-skills-lint

# Or build from source at the matching release tag
git clone --depth 1 --branch <version> https://github.com/berquerant/agent-skills.git
(cd agent-skills/mcp && go install ./cmd/agent-skills-mcp ./cmd/agent-skills-lint)
\`\`\`

## Host Configuration Examples

### Container (Recommended)

Pass feature toggles via \`-e AGENT_SKILLS_MCP_<FEATURE>=false\` or CLI flags after \`serve\` (all \`/data/*\` paths are configured via image \`ENV\`).

\`\`\`json
{
  "mcpServers": {
    "agent-skills": {
      "command": "docker",
      "args": [
        "run", "-i", "--rm", "--pull=never", "--network=none", "--read-only",
        "--cap-drop=ALL", "--security-opt=no-new-privileges",
        "-v", "agent-skills-mcp-data:/data",
        "ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>"
      ]
    }
  }
}
\`\`\`

### Standalone Binary

\`\`\`json
{
  "mcpServers": {
    "agent-skills": {
      "command": "agent-skills-mcp",
      "args": ["serve", "--pace-guard=false"]
    }
  }
}
\`\`\`

## Architecture & Tools Reference

For internal system architecture, security guardrails, and the complete catalog of tools registered across all 7 features, see [references/architecture.md](references/architecture.md). For standalone skill specification linting, use \`agent-skills-lint\` (either via \`ghcr.io/berquerant/agent-skills/agent-skills-lint:<version>\` or \`./cmd/agent-skills-lint\`).
README_EOF
}

generate
