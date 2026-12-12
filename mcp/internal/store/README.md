# `internal/store`

Foundational local persistence primitives providing OS-contained atomic file writes, JSON read/write helpers, hybrid in-process and cross-process file locking, and stale temporary file cleanup.

## Responsibilities

- Perform crash-safe atomic file replacement (`WriteAtomic`) inside an `os.OpenRoot`-contained directory.
- Provide typed JSON persistence helpers (`ReadJSONRoot`, `WriteJSONAtomic`) enforcing directory containment.
- Coordinate concurrent access across both goroutines and separate OS processes using `FileLock` and per-key `LockPool`.
- Sweep abandoned `.tmp_*` files older than a configured age via `CleanStaleTmpFiles`.
- Generate cryptographically random 128-bit hex identifiers (`GenerateID`).

## Key Exported API

- `func GenerateID() (string, error)` — Returns 32 lowercase hex characters from `crypto/rand`.
- `func WriteAtomic(targetPath string, data []byte, perm os.FileMode) error` — Writes `.tmp_<pid>_<id><ext>`, calls `Sync()`, closes, and renames over `targetPath` via `*os.Root`.
- `func CleanStaleTmpFiles(rootDir string, now time.Time, maxAge time.Duration) (int, error)` — Removes `.tmp_*` files older than `maxAge` using `os.OpenRoot`.
- `func ReadJSONRoot[T any](rootDir, relPath string) (T, error)` / `func WriteJSONAtomic[T any](targetPath string, v T, perm os.FileMode) error` — Contained JSON read and atomic indented JSON write.
- `type FileLock` / `func NewFileLock(lockPath string, timeout time.Duration) *FileLock` — Exclusive (`Lock`) and shared (`RLock`) locking with timeout (`ErrLockTimeout`, default 10s, 10ms poll).
- `type LockPool` / `func NewLockPool(baseDir string, timeout time.Duration) *LockPool` — Thread-safe map of per-key `<key>.lock` instances.

## Invariants & Security Boundaries

- **Directory containment**: `WriteAtomic`, `ReadJSONRoot`, and `CleanStaleTmpFiles` open the target directory with `os.OpenRoot` to prevent symlink traversal and TOCTOU escapes.
- **No partial reads**: Readers observe either the previous file or the complete new file because writes use `O_CREATE|O_EXCL`, `Sync()`, and atomic `Rename()`.
- **Two-level locking**: `FileLock` coordinates in-process goroutines with a `sync.Mutex` state machine before acquiring non-blocking POSIX `flock` (`LOCK_EX` / `LOCK_SH`) for cross-process safety.
- **Caller key hygiene**: Callers of `LockPool` must supply validated relative keys without path traversal segments.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`store.go`](store.go) | `GenerateID`, `WriteAtomic`, and `CleanStaleTmpFiles`. |
| [`json.go`](json.go) | Generic `ReadJSONRoot[T]` and `WriteJSONAtomic[T]` helpers. |
| [`lock.go`](lock.go) | `ErrLockTimeout`, `FileLock` (`Lock`, `RLock`, `Unlock`), and `LockPool` (`LockFor`, `WithLock`, `WithRLock`, `DeleteLock`). |
| [`flock.go`](flock.go) | Low-level non-blocking `syscall.Flock` wrappers (`LOCK_EX`, `LOCK_SH`, `LOCK_UN`) and `EWOULDBLOCK`/`EAGAIN` detection. |
| [`store_test.go`](store_test.go) | Unit and concurrency tests for atomic writes, stale temp cleanup, JSON helpers, and lock contention/timeouts. |

## Testing

[`store_test.go`](store_test.go) validates atomic replacement, cleanup age thresholds, JSON round-trips, shared/exclusive lock semantics, and timeout errors under `-race`.
