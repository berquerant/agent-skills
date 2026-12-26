# e2e

End-to-end container test suite for the rootless distroless `agent-skills-mcp` and `agent-skills-lint` OCI images.

## Responsibilities

- Verify the `agent-skills-mcp` container using the exact hardened `docker run` flags documented in [README.md](../README.md) and [docs/mcp.md](../docs/mcp.md) (`-i --rm --pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges -v <temp-dir>:/data`, default `CMD ["serve"]`).
- Exercise every registered MCP tool across all 7 feature modules (`cache`, `checkpoint`, `pace-guard`, `snippet-analyzer`, `snippet-manager`, `task-dag`, `worktree`) and fail if any tool reported by `tools/list` is not exercised.
- Verify host bind-mount persistence under `/data` across container restarts.
- Verify CLI container entrypoints (`agent-skills-mcp version`, `agent-skills-lint version`, and `agent-skills-lint --strict`).

## Test Suites & Coverage

| Suite | Target | Coverage |
|---|---|---|
| `TestCLIContainers` | `agent-skills-mcp`, `agent-skills-lint` | `version` output checks and `agent-skills-lint --strict` against a read-only mounted repository |
| `TestMCPContainerAllToolsAndPersistence` | `agent-skills-mcp` | `initialize`, `tools/list` (all 37 tools), all 7 feature tool workflows, embedded security guardrail rejections, `/data` bind-mount file creation, cross-restart state restoration, and 100% tool call coverage assertion |
| `TestMCPContainerHTTPTransport` | `agent-skills-mcp` | `--transport=http` (always stateless) on loopback-published port: `GET /healthz`, stateless `405` checks for `GET`/`DELETE /mcp`, `initialize`, `tools/list` (all 37 tools), and `tools/call` |

## Invariants & Security Boundaries

- **Build-Tag Isolation**: All test files carry `//go:build e2e` so `go test ./...` remains fast and Docker-free.
- **Exact README Hardening**: Containers run with `--pull=never`, `--network=none`, `--read-only`, `--cap-drop=ALL`, and `--security-opt=no-new-privileges`, using the image's default `CMD ["serve"]`.
- **Temporary Host Data Mount**: Each test run mounts a fresh temporary directory (`os.MkdirTemp`) at `/data` with mode `0777` so the rootless container user (`65532:65532`) can write on Linux CI hosts without adding `--user` to the documented `docker run` invocation.
- **Complete Tool Coverage**: The harness records every `tools/call` invocation and asserts at test completion that the exercised tool set equals the full set returned by `tools/list`.

## File Layout

| File | Description |
|---|---|
| [`doc.go`](doc.go) | Package doc comment for `e2e` |
| [`README.md`](README.md) | Package architecture, coverage, and execution guide |
| [`harness_test.go`](harness_test.go) | Hardened Docker container launcher (`mcp.CommandTransport`), JSON tool caller, and coverage tracker |
| [`cli_test.go`](cli_test.go) | Container CLI tests for `agent-skills-mcp version` and `agent-skills-lint` |
| [`lifecycle_test.go`](lifecycle_test.go) | Main E2E suite orchestrating `tools/list`, all 7 feature modules, `/data` mount checks, restart persistence, and full coverage verification |
| [`cache_test.go`](cache_test.go) | E2E workflow for all 7 `cache_*` tools |
| [`checkpoint_test.go`](checkpoint_test.go) | E2E workflow for all 6 `checkpoint_*` tools |
| [`taskdag_test.go`](taskdag_test.go) | E2E workflow for all 7 `dag_*` tools |
| [`snippet_test.go`](snippet_test.go) | E2E workflow for `snippet_audit` and all 7 `snippet-manager` tools |
| [`pace_test.go`](pace_test.go) | E2E workflow for all 6 `pace_*` tools |
| [`worktree_test.go`](worktree_test.go) | E2E workflow for all 3 `worktree_*` tools |
| [`guard_test.go`](guard_test.go) | Negative E2E tests verifying embedded security rules and snippet complexity gates |
| [`http_test.go`](http_test.go) | Stateless Streamable HTTP container E2E tests (`/healthz`, `405` checks, tool execution) |

## Testing

Build the local container images and run the E2E suite via `mise`:

```bash
mise run docker:e2e-test
```

Or run against pre-built images directly (using the same `IMAGE_REGISTRY`, `IMAGE_TAG`, and `VERSION` variables as `docker-bake.hcl`; defaults to `local`, `ci`, and `IMAGE_TAG`):

```bash
IMAGE_REGISTRY=local IMAGE_TAG=ci VERSION=ci go test -tags=e2e -v -count=1 ./e2e/...
```
