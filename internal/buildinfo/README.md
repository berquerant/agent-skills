# `internal/buildinfo`

Zero-dependency package exposing the canonical repository URL and link-time or VCS-derived build metadata shared by `agent-skills-mcp` and `agent-skills-lint`.

## Responsibilities

- Provide shared `-ldflags` injection targets (`github.com/berquerant/agent-skills/internal/buildinfo.version`, `.commit`, and `.buildTime`) across all binaries in the module.
- Expose the canonical repository URL (`RepoURL`) for CLI help output.
- Allow standalone CLIs such as [`cmd/agent-skills-lint`](../../cmd/agent-skills-lint/README.md) to report their build metadata without importing [`internal/server`](../server/README.md) or the MCP server dependency tree.

## Key Exported API

- `const RepoURL = "https://github.com/berquerant/agent-skills"` — Canonical repository URL shown in CLI help output.
- `type Info struct { Version, Commit, BuildTime, GoVersion string }` — Resolved build metadata bundle.
- `func (i Info) Format(name string) string` — Formats `Info` as `<name> <version> (commit: <commit>, built: <built>, go: <go>)`.
- `func Version() string` — Returns the link-time stamped version, Go module version, `dev-<short-sha>`, or `"dev"`.
- `func Get() Info` — Returns full build metadata resolved from `-ldflags`, `runtime/debug.ReadBuildInfo`, and `runtime.Version()` (`vcs.time` is intentionally not used as `BuildTime`).

## Invariants & Security Boundaries

- Must remain strictly zero-dependency (standard library `fmt`, `runtime`, and `runtime/debug` only) so lightweight CLIs do not pull in server packages.

## File Layout

| File | Purpose |
|---|---|
| [`doc.go`](doc.go) | Package doc comment. |
| [`buildinfo.go`](buildinfo.go) | `RepoURL`, `version`/`commit`/`buildTime` ldflags targets, `Info`, `Version()`, and `Get()`. |
| [`buildinfo_test.go`](buildinfo_test.go) | Unit tests for link-time and fallback version and metadata resolution. |

## Testing

```bash
go test -v -race ./internal/buildinfo/...
```
