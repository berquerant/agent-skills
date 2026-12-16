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
  help_out="$("${mcp_bin}" --help 2>&1)"
  go_version="$(awk '/^go[[:space:]]+/ { print $2; exit }' "${mcp_dir}/go.mod")"

  cat <<README_EOF
# agent-skills-mcp

${help_out}

## Requirements

- Go \`${go_version}\` or later

## Installation

Install the **same release version (\`<version>\`, e.g. \`v0.15.0\`) as your installed skills**:

\`\`\`bash
# Download the pre-compiled binary from GitHub Releases
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-mcp_*_\$(uname -s | tr '[:upper:]' '[:lower:]')_\$(uname -m | sed 's/x86_64/amd64/')" --output agent-skills-mcp

# Or build from source at the matching release tag
git clone --depth 1 --branch <version> https://github.com/berquerant/agent-skills.git
(cd agent-skills/mcp && go install ./cmd/agent-skills-mcp)
\`\`\`

## Host Configuration Example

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

For internal system architecture, security guardrails, and the complete catalog of tools registered across all 7 features, see [references/architecture.md](references/architecture.md). For standalone skill specification linting, build or install \`agent-skills-lint\` (\`./cmd/agent-skills-lint\`).
README_EOF
}

generate
