# agent-skills-mcp

Single-binary Model Context Protocol (MCP) server for `agent-skills`, implemented in Go.
Every feature module can be independently enabled or disabled via CLI flags or environment variables.

Repository: https://github.com/berquerant/agent-skills

## Usage

```shell
# Run MCP server over stdio (default subcommand)
agent-skills-mcp [serve] [flags]

# Run MCP server over Streamable HTTP (default: http://127.0.0.1:7999/mcp, healthz: /healthz)
agent-skills-mcp serve --transport=http

# Disable specific features
agent-skills-mcp serve --pace-guard=false --worktree=false

# Print build version
agent-skills-mcp version
```

## Configuration & Precedence

Configuration values are resolved in the following order of precedence (highest to lowest):
1. Command-line flags (e.g. `--task-dag=false`)
2. Environment variables prefixed with `AGENT_SKILLS_MCP_` (e.g. `AGENT_SKILLS_MCP_TASK_DAG=false`)
3. Default values defined for each flag

Environment variables are derived from flag names in uppercase with hyphens replaced by underscores.
e.g. `--snippet-analyzer` -> `AGENT_SKILLS_MCP_SNIPPET_ANALYZER`

## Flags

```text
      --cache[=true|false]              enable cache feature (default true)
      --cache-dir string                cache directory (default: $XDG_CACHE_HOME/agent-skills-mcp/cache)
      --cache-max-entry-size int        maximum uncompressed cache entry size in bytes (default 10485760)
      --cache-max-total-size int        maximum total compressed cache size in bytes (default 524288000)
      --cache-max-ttl int               maximum allowed cache TTL in seconds (default 3600)
      --checkpoint[=true|false]         enable checkpoint feature (default true)
      --checkpoint-root string          checkpoint root directory (default: $XDG_CACHE_HOME/agent-skills-mcp/checkpoints)
      --http-addr string                HTTP listen address when --transport=http (default "127.0.0.1:7999")
      --http-path string                HTTP endpoint path when --transport=http (default "/mcp")
      --log-file string                 optional log file path (default: stderr)
      --log-level string                log level (debug, info, warn, error) (default "warn")
      --max-output-size int             maximum serialized tool output size in bytes (default 32768)
      --pace-guard[=true|false]         enable pace-guard feature (default true)
      --snippet-analyzer[=true|false]   enable snippet-analyzer feature (default true)
      --snippet-manager[=true|false]    enable snippet-manager feature (default true)
      --snippet-root string             snippet root directory (default: $XDG_STATE_HOME/agent-skills-mcp/snippets)
      --state-dir string                state directory (default: $XDG_STATE_HOME/agent-skills-mcp)
      --task-dag[=true|false]           enable task-dag feature (default true)
      --transport string                MCP transport mode (stdio, http) (default "stdio")
      --worktree[=true|false]           enable worktree feature (default true)
```

## Requirements

- Docker / OCI runtime (for rootless distroless container images — recommended for `agent-skills-mcp`)
- Go `1.27.5` or later (only when building from source)

## Installation

Install the **same release version (`<version>`) as your installed skills**.

- **`agent-skills`**: Single standalone binary bundling `mcp`, `lint`, and offline skill installation (`agent-skills install <dir>`; no container image published).
- **`agent-skills-mcp`**: Running the **rootless distroless container image is recommended** for data-only isolation, though the standalone binary is also supported.
- **`agent-skills-lint`**: **Either** the rootless distroless container image or the standalone binary is fine.

```bash
# Recommended for agent-skills-mcp: pull the multi-arch Cosign-signed distroless image
docker pull ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>

# Optional: pull the distroless image for agent-skills-lint
docker pull ghcr.io/berquerant/agent-skills/agent-skills-lint:<version>

# Optional: verify Cosign keyless OIDC image signature
cosign verify \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com \
  --certificate-identity-regexp='^https://github\.com/berquerant/agent-skills/\.github/workflows/release\.yml@refs/tags/' \
  ghcr.io/berquerant/agent-skills/agent-skills-mcp:<version>

# Or download the pre-compiled standalone binaries from GitHub Releases
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-mcp_*_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')" --output agent-skills-mcp
gh release download <version> --repo berquerant/agent-skills --pattern "agent-skills-lint_*_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')" --output agent-skills-lint

# Or build from source at the matching release tag
git clone --depth 1 --branch <version> https://github.com/berquerant/agent-skills.git
(cd agent-skills && go install ./cmd/agent-skills-mcp ./cmd/agent-skills-lint)
```

## Host Configuration Examples

### Container (Recommended)

Pass feature toggles via `-e AGENT_SKILLS_MCP_<FEATURE>=false` or CLI flags after `serve` (all `/data/*` paths are configured via image `ENV`).

```json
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
```

### Standalone Binary

```json
{
  "mcpServers": {
    "agent-skills": {
      "command": "agent-skills-mcp",
      "args": ["serve", "--pace-guard=false"]
    }
  }
}
```

### Streamable HTTP Transport

Run the server over stateless Streamable HTTP (default listen address `127.0.0.1:7999`, MCP endpoint `/mcp`, health check `GET /healthz`; `GET` and `DELETE` on the MCP endpoint return `405 Method Not Allowed`):

```bash
agent-skills-mcp serve --transport=http
```

```json
{
  "mcpServers": {
    "agent-skills": {
      "url": "http://127.0.0.1:7999/mcp"
    }
  }
}
```

## Architecture & Tools Reference

During MCP `initialize`, `agent-skills-mcp` returns feature-scoped protocol gate `instructions` (generated by `server.ServerInstructions`) covering `snippet-manager` (`snippet_list` / `snippet_check_inline`) and `cache` (`cache_get` / `cache_set`) only when those features are enabled.

For internal system architecture, security guardrails, and the complete catalog of tools registered across all 7 features, see [architecture.md](architecture.md). For standalone skill specification linting, use `agent-skills-lint` (either via `ghcr.io/berquerant/agent-skills/agent-skills-lint:<version>` or `./cmd/agent-skills-lint`).
