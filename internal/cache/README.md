# `internal/cache`

Implements the `cache` MCP feature for local, zstd-compressed, versioned, TTL-bounded caching of command and MCP tool execution results.

## Responsibilities

- Derive deterministic cache keys either from explicit identifiers (`[0-9a-zA-Z_-]{2,64}`) or canonical SHA-256 digests of invocation parameters (`type`, `name`, `dir`, `args`, `stdin`).
- Store immutable, versioned cache records compressed with `zstd` inside two-character shard subdirectories (`baseKey[:2]`, accepting `[0-9a-zA-Z_-]{2}`).
- Enforce per-entry uncompressed size caps, total compressed storage budgets with eviction, TTL bounds, and stale temporary file cleanup.
- Guard all reads and writes with [`internal/guard`](../guard/README.md) (secret scanning and path checks) and [`internal/store`](../store/README.md) (`FileLock`, `os.OpenRoot`, atomic writes).
- Expose 7 MCP tools backing the [`command-cache`](../../skills/command-cache/SKILL.md) skill's raw-source caching and bounded search workflow.

## Registered MCP Tools

| Tool | Annotation | Purpose |
|---|---|---|
| `cache_get` | Read-only | Retrieve a cached record by key or invocation parameters (supports custom output allowance around `MaxCacheSize`). |
| `cache_search` | Read-only | Search or slice cached `stdout`/`stderr` by RE2 regex or 1-based line range within bounded output limits. |
| `cache_set` | Write (non-idempotent) | Store a new immutable version of a command or tool result after secret scanning. |
| `cache_exist` | Read-only | Check whether an unexpired entry exists without decompressing payloads. |
| `cache_delete` | Destructive (idempotent) | Delete all versions, `latest`, or a specific version for a key. |
| `cache_version` | Read-only | List all non-expired versions for a key without decompressing payloads. |
| `cache_purge` | Destructive (idempotent) | Remove expired entries across all shards (or all entries when `all=true`). |

## Architecture & Storage

```text
<cache-dir>/                      # default: $XDG_CACHE_HOME/agent-skills-mcp/cache
├── locks/
│   └── lockfile                  # cross-process store.FileLock
├── <shard>/                              # two-character shard directories (baseKey[:2])
│   └── <baseKey>_<created>_<ttl>_<ver>.zst  # immutable zstd-compressed JSON record
```

## Invariants & Security Boundaries

- **Compression bomb defense**: The `zstd` decoder enforces `WithDecoderMaxMemory(max(MaxCacheSize*2, 16 MiB))`.
- **No secret persistence**: Payloads are scanned with `guard.CheckNoSecrets` before caching.
- **Directory containment & locking**: All disk operations run inside `os.OpenRoot(cfg.Dir)` under a shared `store.FileLock` (`locks/lockfile`).
- **Offline only**: Never executes external commands or network requests.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`feature.go`](feature.go) | `Feature` implementation (`NewFeature`, `NewFeatureWithConfig`) and MCP tool registration. |
| [`models.go`](models.go) | Configuration (`Config`), cache record structs, and MCP tool input/output types. |
| [`key.go`](key.go) | Key validation, canonical SHA-256 hashing, shard path derivation, and version selectors (`latest`, specific version, all). |
| [`service.go`](service.go) | High-level `Service` orchestrating validation, secret checks, and storage operations. |
| [`search.go`](search.go) | Bounded RE2 regex search and 1-based line slicing over cached `stdout`/`stderr` payloads (`cache_search`). |
| [`advisory.go`](advisory.go) | Non-blocking `detectSetAdvisory` check flagging remote-fetch pipelines piped into local filters on `cache_set`. |
| [`storage.go`](storage.go) | `Storage` lifecycle, zstd encoder/decoder setup (with bounded decoder memory), and locked `*os.Root` access. |
| [`storage_scan.go`](storage_scan.go) | Initial total-size ledger scanning and shard directory inspection. |
| [`storage_evict.go`](storage_evict.go) | Expired-entry pruning and capacity-based eviction when exceeding `MaxTotalCompressedCacheSize`. |
| [`key_test.go`](key_test.go), [`storage_test.go`](storage_test.go), [`service_test.go`](service_test.go), [`search_test.go`](search_test.go), [`advisory_test.go`](advisory_test.go), [`feature_test.go`](feature_test.go) | Unit and integration tests for key derivation, storage eviction, corrupt zstd handling, stale temp cleanup, bounded regex/slice search, fetch-filter advisories, MCP tool registration, and service handlers. |

## Testing

Table-driven tests ([`key_test.go`](key_test.go), [`storage_test.go`](storage_test.go), [`service_test.go`](service_test.go), [`search_test.go`](search_test.go), [`advisory_test.go`](advisory_test.go), [`feature_test.go`](feature_test.go)) use [`internal/testutil`](../testutil/README.md) (`ManualClock`) to verify TTL expiration, version selection, eviction order, secret rejection, corrupt zstd handling, bounded search, advisories, and concurrent access under `-race`.
