# `internal/testutil`

Shared test doubles and in-memory MCP transport utilities used by unit and integration tests across `mcp/internal/*`.

## Responsibilities

- Provide a thread-safe deterministic `feature.Clock` implementation (`ManualClock`) for testing TTL expiration, pacing windows, and timestamps without `time.Sleep`.
- Connect an `*mcp.Server` to an `*mcp.ClientSession` over `mcp.NewInMemoryTransports()` with automatic `t.Cleanup` teardown.
- Extract text content cleanly from `*mcp.CallToolResult` responses in test assertions.

## File Layout

| File | Role |
|---|---|
| `doc.go` | Package documentation comment. |
| `testutil.go` | `ManualClock`, `ConnectInMemory`, and `FirstTextContent`. |
| `testutil_test.go` | Self-tests verifying clock concurrency/advancement and in-memory MCP round-trips. |

## Key Exported API

- `type ManualClock struct` — Mutex-guarded deterministic clock implementing `Now() time.Time` and `Advance(d time.Duration)`.
- `func NewManualClock(t time.Time) *ManualClock` / `func NewManualClockUnix(unixSec int64) *ManualClock` — Constructors for fixed start times.
- `func ConnectInMemory(t testing.TB, srv *mcp.Server) *mcp.ClientSession` — Starts `srv` in a goroutine bound to `t.Context()`, connects a test client, and waits for clean server exit on test cleanup.
- `func FirstTextContent(t testing.TB, res *mcp.CallToolResult) string` — Asserts non-empty `*mcp.TextContent` at index `0` and returns its text payload.

## Testing

`testutil_test.go` verifies `ManualClock` time progression and `ConnectInMemory` lifecycle management under `-race`.
