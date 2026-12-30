package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultLockTimeout is the default timeout used when a non-positive duration is supplied (long enough for concurrent local tool calls).
	DefaultLockTimeout = 10 * time.Second
	// defaultLockPoll balances lock acquisition latency against CPU overhead during contention retries.
	defaultLockPoll = 10 * time.Millisecond
)

// ErrLockTimeout is returned when acquiring a file lock exceeds the configured timeout.
var ErrLockTimeout = errors.New("acquire file lock timed out")

// FileLock provides combined in-process and cross-process (flock)
// mutual exclusion with a configurable timeout.
type FileLock struct {
	path         string
	rootDir      string
	relPath      string
	timeout      time.Duration
	pollInterval time.Duration
	initErr      error

	mu              sync.Mutex
	readers         int
	waitingWriters  int
	isExclusive     bool
	readerAcquiring bool
	f               *os.File
}

// NewFileLock creates a FileLock on lockPath with the given timeout.
func NewFileLock(lockPath string, timeout time.Duration) *FileLock {
	if timeout <= 0 {
		timeout = DefaultLockTimeout
	}
	return &FileLock{
		path:         lockPath,
		timeout:      timeout,
		pollInterval: defaultLockPoll,
	}
}

func (l *FileLock) effectivePoll() time.Duration {
	if l.pollInterval <= 0 {
		return defaultLockPoll
	}
	return l.pollInterval
}

// Lock acquires an exclusive lock (`LOCK_EX`), blocking up to timeout.
func (l *FileLock) Lock() error {
	if l.initErr != nil {
		return l.initErr
	}
	deadline := time.Now().Add(l.timeout)
	poll := l.effectivePoll()

	// Step 1: Wait until in-process exclusivity is available.
	l.mu.Lock()
	l.waitingWriters++
	l.mu.Unlock()
	for {
		l.mu.Lock()
		if !l.isExclusive && l.readers == 0 && !l.readerAcquiring {
			l.waitingWriters--
			l.isExclusive = true
			l.mu.Unlock()
			break
		}
		if time.Now().After(deadline) {
			l.waitingWriters--
			l.mu.Unlock()
			return fmt.Errorf("%w: in-process lock on %s", ErrLockTimeout, filepath.Base(l.path))
		}
		l.mu.Unlock()
		time.Sleep(poll)
	}

	// Step 2: Acquire OS-level exclusive flock.
	f, err := l.acquireOSFlock(deadline, poll, flockExclusive)
	if err != nil {
		l.mu.Lock()
		l.isExclusive = false
		l.mu.Unlock()
		return err
	}
	l.mu.Lock()
	l.f = f
	l.mu.Unlock()
	return nil
}

// RLock acquires a shared lock (`LOCK_SH`), blocking up to timeout.
func (l *FileLock) RLock() error {
	if l.initErr != nil {
		return l.initErr
	}
	deadline := time.Now().Add(l.timeout)
	poll := l.effectivePoll()

	// Step 1: Wait until in-process shared access is available.
	for {
		l.mu.Lock()
		if !l.isExclusive && l.waitingWriters == 0 {
			if l.readers > 0 && !l.readerAcquiring {
				l.readers++
				l.mu.Unlock()
				return nil
			}
			if !l.readerAcquiring && l.readers == 0 {
				l.readerAcquiring = true
				l.mu.Unlock()
				break
			}
		}
		l.mu.Unlock()
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: in-process lock on %s", ErrLockTimeout, filepath.Base(l.path))
		}
		time.Sleep(poll)
	}

	// Step 2: First reader acquires OS-level shared flock.
	f, err := l.acquireOSFlock(deadline, poll, flockShared)
	if err != nil {
		l.mu.Lock()
		l.readerAcquiring = false
		l.mu.Unlock()
		return err
	}
	l.mu.Lock()
	l.f = f
	l.readers = 1
	l.readerAcquiring = false
	l.mu.Unlock()
	return nil
}

func unwrapPathErr(err error) error {
	if pe, ok := errors.AsType[*os.PathError](err); ok {
		return pe.Err
	}
	return err
}

func (l *FileLock) acquireOSFlock(
	deadline time.Time,
	poll time.Duration,
	flockFn func(fd int) error,
) (*os.File, error) {
	f, err := l.openLockFile()
	if err != nil {
		return nil, err
	}

	for {
		err := flockFn(int(f.Fd()))
		if err == nil {
			return f, nil
		}
		if !isWouldBlock(err) {
			_ = f.Close()
			return nil, fmt.Errorf("flock %s: %w", filepath.Base(l.path), err)
		}
		if time.Now().After(deadline) {
			_ = f.Close()
			return nil, fmt.Errorf("%w: flock on %s", ErrLockTimeout, filepath.Base(l.path))
		}
		time.Sleep(poll)
	}
}

func releaseOSFlock(f *os.File) error {
	unlockErr := flockUnlock(int(f.Fd()))
	closeErr := f.Close()
	if unlockErr != nil {
		return fmt.Errorf("flock unlock: %w", unlockErr)
	}
	return closeErr
}

// Unlock releases the held lock (exclusive or shared).
func (l *FileLock) Unlock() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.isExclusive {
		f := l.f
		l.f = nil
		l.isExclusive = false
		if f == nil {
			return errors.New("cannot unlock un-acquired FileLock")
		}
		return releaseOSFlock(f)
	}

	if l.readers > 0 {
		l.readers--
		if l.readers == 0 {
			f := l.f
			l.f = nil
			if f != nil {
				return releaseOSFlock(f)
			}
		}
		return nil
	}

	return errors.New("cannot unlock un-acquired FileLock")
}

type poolEntry struct {
	lock   *FileLock
	refs   int
	pinned bool
}

// LockPool manages a thread-safe map of per-key FileLocks rooted at baseDir.
// Idle entries acquired via WithLock/WithRLock are automatically evicted from memory
// once no goroutine holds or awaits the lock, while underlying .lock files remain intact
// so cross-process flock coordination never splits across unlinked inodes.
// Callers must pass validated, relative keys (without traversal segments).
type LockPool struct {
	baseDir string
	timeout time.Duration
	mu      sync.Mutex
	locks   map[string]*poolEntry
}

// NewLockPool creates a LockPool that stores `<key>.lock` files under baseDir.
func NewLockPool(baseDir string, timeout time.Duration) *LockPool {
	if timeout <= 0 {
		timeout = DefaultLockTimeout
	}
	return &LockPool{
		baseDir: baseDir,
		timeout: timeout,
		locks:   make(map[string]*poolEntry),
	}
}

func validateLockKey(key string) error {
	if strings.TrimSpace(key) == "" || strings.ContainsRune(key, '\x00') || !filepath.IsLocal(key) {
		return fmt.Errorf("invalid lock key %q: must be a local relative path", key)
	}
	if filepath.Clean(key) == "." {
		return fmt.Errorf("invalid lock key %q: must not resolve to current directory", key)
	}
	return nil
}

func (l *FileLock) openLockFile() (*os.File, error) {
	rootDir := l.rootDir
	relPath := l.relPath
	if rootDir == "" {
		rootDir = filepath.Dir(l.path)
		relPath = filepath.Base(l.path)
	}
	// Ensure rootDir exists without calling os.Chmod on every lock acquisition (or following symlinks).
	if _, err := os.Lstat(rootDir); os.IsNotExist(err) {
		if mkErr := EnsurePrivateDir(rootDir); mkErr != nil {
			return nil, fmt.Errorf("create lock dir for %s: %w", filepath.Base(l.path), unwrapPathErr(mkErr))
		}
	} else if err != nil {
		return nil, fmt.Errorf("stat lock dir for %s: %w", filepath.Base(l.path), unwrapPathErr(err))
	}
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return nil, fmt.Errorf("open lock root for %s: %w", filepath.Base(l.path), unwrapPathErr(err))
	}
	defer func() { _ = root.Close() }()
	subDir := filepath.Dir(relPath)
	if subDir != "." && subDir != "" {
		if err := root.MkdirAll(subDir, 0o700); err != nil {
			return nil, fmt.Errorf("create lock dir for %s: %w", filepath.Base(l.path), unwrapPathErr(err))
		}
	}
	f, err := root.OpenFile(relPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file %s: %w", filepath.Base(l.path), unwrapPathErr(err))
	}
	return f, nil
}

func newRootFileLock(rootDir, relPath string, timeout time.Duration) *FileLock {
	l := NewFileLock(filepath.Join(rootDir, relPath), timeout)
	l.rootDir = rootDir
	l.relPath = relPath
	return l
}

// LockFor returns the shared in-process FileLock instance for key and pins it in the pool.
func (p *LockPool) LockFor(key string) *FileLock {
	if err := validateLockKey(key); err != nil {
		return &FileLock{initErr: err}
	}
	key = filepath.Clean(key)
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.locks[key]; ok {
		e.pinned = true
		return e.lock
	}
	e := &poolEntry{
		lock:   newRootFileLock(p.baseDir, key+".lock", p.timeout),
		pinned: true,
	}
	p.locks[key] = e
	return e.lock
}

func (p *LockPool) acquireEntry(key string) *poolEntry {
	key = filepath.Clean(key)
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.locks[key]; ok {
		e.refs++
		return e
	}
	e := &poolEntry{
		lock: newRootFileLock(p.baseDir, key+".lock", p.timeout),
		refs: 1,
	}
	p.locks[key] = e
	return e
}

func (p *LockPool) releaseEntry(key string, e *poolEntry) {
	key = filepath.Clean(key)
	p.mu.Lock()
	defer p.mu.Unlock()
	e.refs--
	if e.refs <= 0 && !e.pinned && p.locks[key] == e {
		delete(p.locks, key)
	}
}

func (p *LockPool) withLock(key string, acquire func(*FileLock) error, fn func() error) error {
	if err := validateLockKey(key); err != nil {
		return err
	}
	cleanKey := filepath.Clean(key)
	entry := p.acquireEntry(cleanKey)
	defer p.releaseEntry(cleanKey, entry)
	if err := acquire(entry.lock); err != nil {
		return err
	}
	defer func() { _ = entry.lock.Unlock() }()
	return fn()
}

// WithLock executes fn while holding an exclusive FileLock for key.
func (p *LockPool) WithLock(key string, fn func() error) error {
	return p.withLock(key, (*FileLock).Lock, fn)
}

// WithRLock executes fn while holding a shared FileLock for key.
func (p *LockPool) WithRLock(key string, fn func() error) error {
	return p.withLock(key, (*FileLock).RLock, fn)
}
