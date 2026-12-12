# `internal/server`

Assembles a configured `mcp.Server` instance, structured logger, and active feature set for `agent-skills-mcp`.

## Responsibilities

- Validate required storage directories (`cfg.ValidateDirs()`) fail-fast before starting the server.
- Configure `log/slog` text logging targeting `stderr` or an explicit `--log-file` (`0600`).
- Construct the default `feature.Registry` containing all 8 built-in feature modules in `feature.FeatureNames` canonical order when no custom registry is supplied.
- Register enabled features onto the underlying `github.com/modelcontextprotocol/go-sdk/mcp` server and emit a single startup summary line to the log writer.
- Resolve build version metadata from `-ldflags` or `runtime/debug.ReadBuildInfo`.
- Manage clean teardown of active features and any opened log file via `Instance.Close()`.

## File Layout

| File | Role |
|---|---|
| `doc.go` | Package documentation comment. |
| `server.go` | `ServerName`, `BuildVersion`, `Instance`, `New`, logger setup, and default registry wiring. |
| `server_test.go` | Lifecycle, feature toggling, log level/file handling, and startup summary tests. |
| `schema_test.go` | External (`server_test`) JSON Schema compliance tests ensuring all registered tools expose concrete typed schemas. |
| `annotations_test.go` | Verifies every registered tool defines explicit MCP `ToolAnnotations`. |

## Key Exported API

- `const ServerName = "agent-skills-mcp"` — Canonical MCP implementation name.
- `func BuildVersion() string` — Returns link-time version, Go module version, `dev-<short-sha>`, or `"dev"`.
- `type Instance struct` — Bundles `*mcp.Server`, `*feature.Active`, `*feature.Config`, and managed log file handle.
- `func New(cfg *feature.Config, reg *feature.Registry, clock feature.Clock, errOut io.Writer) (*Instance, error)` — Builds and validates a runnable `Instance`.
- `func (inst *Instance) Close() error` — Closes active features and any opened log file, returning the first error encountered.

## Registered Default Features

`ensureRegistry` wires all 8 built-in features in `feature.FeatureNames` order: `cache`, `task-dag`, `skill-lint`, `snippet-analyzer`, `snippet-manager`, `checkpoint`, `pace-guard`, and `worktree`.

## Invariants & Security Boundaries

- **Never write to `stdout`**: Startup summaries and structured logs go strictly to `errOut` (default `os.Stderr`) or `cfg.LogFile`.
- **Fail-fast cleanup**: If registry setup or feature registration fails after opening `cfg.LogFile`, `New` closes the file handle before returning the error.
- **Strict schema compliance**: `schema_test.go` enforces that no tool input or output schema emits untyped wildcards.

## Testing

Tests use `internal/testutil.ConnectInMemory` and `testutil.ManualClock` to run full end-to-end JSON-RPC tool discovery, schema inspection, and annotation verification over in-memory transports.
