# `internal/server`

Assembles a configured `mcp.Server` instance, structured logger, and active feature set for `agent-skills-mcp`.

## Responsibilities

- Validate required storage directories (`cfg.ValidateDirs()`) fail-fast before starting the server.
- Configure `log/slog` text logging targeting `stderr` or an explicit `--log-file` (`0600`).
- Construct the default [`feature.Registry`](../feature/README.md) wiring all 7 built-in features in `feature.FeatureNames` canonical order ([`cache`](../cache/README.md), [`task-dag`](../taskdag/README.md), [`snippet-analyzer`](../snippet/README.md), [`snippet-manager`](../snippetmgr/README.md), [`checkpoint`](../checkpoint/README.md), [`pace-guard`](../pace/README.md), and [`worktree`](../worktree/README.md)) when no custom registry is supplied.
- Register enabled features onto the underlying `github.com/modelcontextprotocol/go-sdk/mcp` server and emit a single startup summary line to the log writer.
- Retrieve build version metadata via [`internal/buildinfo`](../buildinfo/README.md) (`buildinfo.Version()`).
- Manage clean teardown of active features and any opened log file via `Instance.Close()`.

## Key Exported API

- `const ServerName = "agent-skills-mcp"` — Canonical MCP implementation name.
- `const HealthzPath = "/healthz"` — Fixed HTTP liveness endpoint path.
- `func ServerInstructions(enabled map[string]bool) string` — Builds MCP `initialize` protocol gate instructions scoped to enabled features (`snippet-manager`, `cache`).
- `type Options struct` — Optional dependencies (`Registry`, `Clock`, `ErrOut`) for `New`.
- `type Instance struct` — Bundles `*mcp.Server`, `*feature.Active`, `*feature.Config`, structured logger, and managed log file handle.
- `func DefaultRegistry() (*feature.Registry, error)` — Constructs the canonical `feature.Registry` wired with all built-in MCP features.
- `func New(cfg *feature.Config, opts Options) (*Instance, error)` — Builds and validates a runnable `Instance`.
- `func (inst *Instance) NewHTTPHandler() http.Handler` — Builds the Streamable HTTP MCP handler with cross-origin and localhost DNS rebinding protection plus `GET /healthz`.
- `func (inst *Instance) ServeHTTP(ctx context.Context, addr string) error` — Listens on `addr` and serves Streamable HTTP until `ctx` cancellation.
- `func (inst *Instance) ServeListener(ctx context.Context, ln net.Listener) error` — Serves Streamable HTTP on a bound listener with graceful shutdown.
- `func (inst *Instance) Close() error` — Closes active features and any opened log file, returning the first error encountered.

## Invariants & Security Boundaries

- **Never write to `stdout`**: Startup summaries and structured logs go strictly to `errOut` (default `os.Stderr`) or `cfg.LogFile`.
- **Fail-fast cleanup**: If registry setup or feature registration fails after opening `cfg.LogFile`, `New` closes the file handle before returning the error.
- **Strict schema compliance & compact wire payload**: [`schema_test.go`](schema_test.go) enforces that no tool input schema emits untyped wildcards, wire `outputSchema` stays omitted (`nil`), and `tools/list` stays within the Invariant I10 size budget (`<= 40 KiB`).

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`server.go`](server.go) | `ServerName`, `ServerInstructions`, `Options`, `Instance`, `New`, logger setup (with `guard.CheckPathAllowed`), and default registry wiring. |
| [`http.go`](http.go) | Streamable HTTP transport handler (`NewHTTPHandler`), `GET /healthz`, cross-origin/DNS rebinding protection, and graceful listener serving (`ServeHTTP`, `ServeListener`). |
| [`http_test.go`](http_test.go) | Stateless Streamable HTTP sessions, concurrent clients, `/healthz`, `405` method checks, DNS rebinding rejection, and graceful shutdown tests. |
| [`server_test.go`](server_test.go) / [`server_logging_test.go`](server_logging_test.go) | Lifecycle, feature toggling, log level/file handling, error paths, and startup summary tests. |
| [`schema_test.go`](schema_test.go) | External (`server_test`) JSON Schema compliance and Invariant I10 `tools/list` wire-size budget tests (`<= 40 KiB`, nil `outputSchema`). |
| [`annotations_test.go`](annotations_test.go) | Verifies every registered tool defines explicit MCP `ToolAnnotations`. |
| [`naming_test.go`](naming_test.go) | Verifies registered feature (`kebab-case`) and tool (`snake_case` with allowed feature prefix) naming conventions. |

## Testing

Tests use [`internal/testutil`](../testutil/README.md) (`ConnectInMemory`, `ManualClock`) to run full end-to-end JSON-RPC tool discovery, schema inspection, and annotation verification over in-memory transports.
