# `internal/cache`

Implements the `cache` MCP feature for local, zstd-compressed, versioned, TTL-bounded caching of command and MCP tool execution results.

## Responsibilities

- Derive deterministic cache keys either from explicit identifiers (`[0-9a-zA-Z_-]{2,64}`) or canonical SHA-256 digests of invocation parameters (`type`, `name`, `dir`, `args`, `stdin`).
- Store immutable, versioned cache records compressed with `zstd` inside 256 two-character shard subdirectories (`00/`–`ff/`).
- Enforce per-entry uncompressed size caps, total compressed storage budgets with eviction, TTL bounds, and stale temporary file cleanup.
- Guard all reads and writes with `internal/guard` (secret scanning and path checks) and `internal/store` (`FileLock`, `os.OpenRoot`, atomic writes).
- Expose 6 MCP tools backing the `explore-plan-execute` skill's command caching workflow.

## File Layout

| File | Role |
|---|---|
| `doc.go` | Package documentation comment. |
| `feature.go` | `Feature` implementation (`NewFeature`, `NewFeatureWithConfig`) and MCP tool registration. |
| `models.go` | Configuration (`Config`), cache record structs, and MCP tool input/output types. |
| `key.go` | Key validation, canonical SHA-256 hashing, shard path derivation, and version selectors (`latest`, specific version, all). |
| `service.go` | High-level `Service` orchestrating validation, secret checks, and storage operations. |
| `storage.go` | `Storage` lifecycle, zstd encoder/decoder setup (with bounded decoder memory), and locked `*os.Root` access. |
| `storage_scan.go` | Initial total-size ledger scanning and shard directory inspection. |
| `storage_evict.go` | Expired-entry pruning and capacity-based eviction when exceeding `MaxTotalCompressedCacheSize`. |
| `*_test.go` | Unit and integration tests for key derivation, storage eviction, zstd limits, and service handlers. |

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `cache_get` | Read-only | Retrieve a cached record by key or invocation parameters (supports custom output allowance around `MaxCacheSize`). |
| `cache_set` | Write (non-idempotent) | Store a new immutable version of a command or tool result after secret scanning. |
| `cache_exist` | Read-only | Check whether an unexpired entry exists without decompressing payloads. |
| `cache_delete` | Destructive (idempotent) | Delete all versions, `latest`, or a specific version for a key. |
| `cache_version` | Read-only | List all non-expired versions for a key without decompressing payloads. |
| `cache_purge` | Destructive (idempotent) | Remove expired entries across all shards (or all entries when `all=true`). |

## Invariants & Security Boundaries

- **Compression bomb defense**: The `zstd` decoder enforces `WithDecoderMaxMemory(max(MaxCacheSize*2, 16 MiB))`.
- **No secret persistence**: Payloads are scanned with `guard.CheckNoSecrets` before caching.
- **Directory containment & locking**: All disk operations run inside `os.OpenRoot(cfg.Dir)` under a shared `store.FileLock` (`locks/lockfile`).
- **Offline only**: Never executes external commands or network requests.

## Testing

Table-driven tests (`key_test.go`, `storage_test.go`, `service_test.go`) use `testutil.ManualClock` to verify TTL expiration, version selection, eviction order, secret rejection, and concurrent access under `-race`.
