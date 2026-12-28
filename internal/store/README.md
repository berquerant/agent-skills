# `internal/store`

Foundational local persistence primitives providing OS-contained atomic file writes, JSON read/write helpers, hybrid in-process and cross-process file locking, and stale temporary file cleanup.

## Responsibilities

- Perform crash-safe atomic file replacement (`WriteAtomic`, `WriteAtomicRoot`) inside an `os.OpenRoot`-contained directory tree.
- Provide typed JSON persistence helpers (`ReadJSONRoot`, `WriteJSONAtomic`, `WriteJSONAtomicRoot`) enforcing directory containment.
- Coordinate concurrent access across both goroutines and separate OS processes using `FileLock` and per-key `LockPool`.
- Sweep abandoned `.tmp_*` files older than a configured age via `CleanStaleTmpFiles`.
- Generate time-ordered unique UUIDv7 identifiers (`GenerateID`).

## Key Exported API

- `func GenerateID() string` — Returns an RFC 9562 UUIDv7 string from the Go standard library `uuid` package.
- `func WithRoot(rootDir string, fn func(root *os.Root) error) error` — Opens `rootDir` with `os.OpenRoot`, invokes `fn`, and guarantees closure.
- `func WriteAtomic(targetPath string, data []byte, perm os.FileMode) error` / `func WriteAtomicRoot(rootDir, relPath string, data []byte, perm os.FileMode) error` / `func WriteAtomicInRoot(root *os.Root, relPath string, data []byte, perm os.FileMode) error` — Writes `.tmp_<pid>_<id><ext>`, calls `Sync()`, closes, and renames over the target via `*os.Root` (`WriteAtomicRoot` and `WriteAtomicInRoot` confine intermediate directory creation via `root.MkdirAll` as well).
- `func CleanStaleTmpFiles(rootDir string, now time.Time, maxAge time.Duration) (int, error)` — Removes `.tmp_*` files older than `maxAge` using `os.OpenRoot`.
- `func ReadJSONRoot[T any](rootDir, relPath string) (T, error)` / `func WriteJSONAtomic[T any](targetPath string, v T, perm os.FileMode) error` / `func WriteJSONAtomicRoot[T any](rootDir, relPath string, v T, perm os.FileMode) error` — Contained JSON read and atomic indented JSON write.
- `const DefaultLockTimeout` / `type FileLock` / `func NewFileLock(lockPath string, timeout time.Duration) *FileLock` — Exclusive (`Lock`) and shared (`RLock`) locking with timeout (`ErrLockTimeout`, default 10s, 10ms poll).
- `type LockPool` / `func NewLockPool(baseDir string, timeout time.Duration) *LockPool` — Thread-safe, reference-counted map of per-key `<key>.lock` instances that validates keys with `filepath.IsLocal` and evicts idle entries automatically without unlinking active `.lock` files.

## Invariants & Security Boundaries

- **Directory containment**: `WithRoot`, `WriteAtomic`, `WriteAtomicRoot`, `WriteAtomicInRoot`, `ReadJSONRoot`, `WriteJSONAtomicRoot`, and `CleanStaleTmpFiles` operate inside `os.OpenRoot` to prevent symlink traversal and TOCTOU escapes.
- **No partial reads**: Readers observe either the previous file or the complete new file because writes use `O_CREATE|O_EXCL`, `Sync()`, and atomic `Rename()`.
- **Two-level locking**: `FileLock` coordinates in-process goroutines with a `sync.Mutex` state machine before acquiring non-blocking POSIX `flock` (`LOCK_EX` / `LOCK_SH`) for cross-process safety.
- **Enforced key containment**: `LockPool` rejects empty, absolute, null-byte, and traversal (`..`) keys via `filepath.IsLocal`.

## File Layout

| File | Role |
|---|---|
| [`doc.go`](doc.go) | Package documentation comment. |
| [`store.go`](store.go) | `GenerateID`, `WithRoot`, `WriteAtomic`, `WriteAtomicRoot`, `WriteAtomicInRoot`, and `CleanStaleTmpFiles`. |
| [`json.go`](json.go) | Generic `ReadJSONRoot[T]`, `WriteJSONAtomic[T]`, and `WriteJSONAtomicRoot[T]` helpers. |
| [`lock.go`](lock.go) | `DefaultLockTimeout`, `ErrLockTimeout`, `FileLock` (`Lock`, `RLock`, `Unlock`), and reference-counted `LockPool` (`LockFor`, `WithLock`, `WithRLock`). |
| [`flock.go`](flock.go) | Low-level non-blocking `syscall.Flock` wrappers (`LOCK_EX`, `LOCK_SH`, `LOCK_UN`) and `EWOULDBLOCK`/`EAGAIN` detection. |
| [`store_test.go`](store_test.go) / [`lock_hardening_test.go`](lock_hardening_test.go) / [`lock_eviction_test.go`](lock_eviction_test.go) | Unit, concurrency, idle-eviction, and traversal-rejection tests for atomic writes, stale temp cleanup, JSON helpers, and lock contention/timeouts. |

## Testing

[`store_test.go`](store_test.go) validates atomic replacement, cleanup age thresholds, JSON round-trips, shared/exclusive lock semantics, and timeout errors under `-race`.
