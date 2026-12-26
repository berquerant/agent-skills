package cache

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/store"
	"github.com/klauspost/compress/zstd"
)

const (
	// staleTmpAgeSec avoids removing in-flight .tmp_ writes while reclaiming orphaned files quickly.
	staleTmpAgeSec = 60
	// minDecoderMaxMemoryBytes gives zstd decoder headroom for small MaxCacheSize configs while capping bomb attacks.
	minDecoderMaxMemoryBytes = 16 * 1024 * 1024
)

// Storage manages zstd-compressed immutable cache files on disk.
type Storage struct {
	config              Config
	lock                *store.FileLock
	totalCompressedSize int64 // In-memory ledger of tracked .zst file bytes; guarded by lock.
	enc                 *zstd.Encoder
	dec                 *zstd.Decoder
}

// NewStorage creates a Storage instance and initializes the in-memory compressed size ledger.
func NewStorage(cfg Config) (*Storage, error) {
	dir := strings.TrimSpace(cfg.Dir)
	if dir == "" {
		return nil, fmt.Errorf("cache dir is required")
	}
	if err := guard.CheckPathAllowed(dir); err != nil {
		return nil, fmt.Errorf("cache dir: %w", err)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve cache dir: %w", err)
	}
	cfg.Dir = absDir

	if err := store.EnsurePrivateDir(cfg.Dir); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil {
		return nil, fmt.Errorf("create zstd encoder: %w", err)
	}
	// Cap zstd decoder memory consumption to prevent decompression bomb attacks (zip bombs)
	// from consuming unbounded host memory.
	maxDecodeMem := uint64(max(cfg.MaxCacheSize*2, minDecoderMaxMemoryBytes)) //nolint:gosec // G115: max() guarantees positive int64
	dec, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(maxDecodeMem))
	if err != nil {
		_ = enc.Close()
		return nil, fmt.Errorf("create zstd decoder: %w", err)
	}

	s := &Storage{
		config: cfg,
		lock:   store.NewFileLock(filepath.Join(cfg.Dir, "locks", "lockfile"), store.DefaultLockTimeout),
		enc:    enc,
		dec:    dec,
	}
	s.initScanTotalSize()
	return s, nil
}

// Close releases encoder and decoder resources.
func (s *Storage) Close() error {
	if s.dec != nil {
		s.dec.Close()
	}
	if s.enc != nil {
		return s.enc.Close()
	}
	return nil
}

// TotalCompressedSize returns the tracked total compressed size in bytes.
func (s *Storage) TotalCompressedSize() int64 {
	var total int64
	_ = s.withLockedRoot(func(_ *os.Root) {
		total = s.totalCompressedSize
	})
	return total
}

func (s *Storage) withLockedRoot(fn func(root *os.Root)) error {
	if err := s.lock.Lock(); err != nil {
		return err
	}
	defer func() { _ = s.lock.Unlock() }()

	return store.WithRoot(s.config.Dir, func(root *os.Root) error {
		fn(root)
		return nil
	})
}

func (s *Storage) unlinkAndDeduct(root *os.Root, relPath string, size int64) bool {
	if err := root.Remove(relPath); err != nil && !os.IsNotExist(err) {
		return false
	}
	s.totalCompressedSize = max(0, s.totalCompressedSize-size)
	return true
}

func (s *Storage) readAndDecompress(root *os.Root, relPath, resolvedKey string, resolvedVer int) GetResult {
	v := resolvedVer
	compressed, err := root.ReadFile(relPath)
	if err != nil {
		return GetResult{
			Hit:     false,
			Key:     resolvedKey,
			Version: &v,
			Reason:  fmt.Sprintf("io_error: %v", err),
		}
	}
	decompressed, err := s.dec.DecodeAll(compressed, nil)
	if err != nil {
		return GetResult{
			Hit:     false,
			Key:     resolvedKey,
			Version: &v,
			Reason:  fmt.Sprintf("corrupt: %v", err),
		}
	}
	var entry CacheEntry
	if err := json.Unmarshal(decompressed, &entry); err != nil {
		return GetResult{
			Hit:     false,
			Key:     resolvedKey,
			Version: &v,
			Reason:  fmt.Sprintf("corrupt: %v", err),
		}
	}
	entry.Normalize()
	return GetResult{
		Hit:     true,
		Key:     resolvedKey,
		Version: &v,
		Data:    &entry,
	}
}

// Get retrieves and decompresses a cached record by key and optional version.
func (s *Storage) Get(key string, version *int) (GetResult, error) {
	baseKey, keyVer, ok := ParseVersionedKey(key)
	if !ok {
		return GetResult{Hit: false, Key: key, Reason: "invalid_key"}, nil
	}
	targetVer, ok := ResolveVersionTarget(version, keyVer)
	if !ok {
		return GetResult{Hit: false, Key: key, Reason: "invalid_version"}, nil
	}

	var out GetResult
	err := s.withLockedRoot(func(root *os.Root) {
		now := s.config.nowUnix()
		scanned := s.findAndCleanFiles(root, baseKey, now)
		if len(scanned.valid) == 0 && len(scanned.expired) == 0 {
			out = GetResult{
				Hit:     false,
				Key:     FormatVersionedKey(baseKey, targetVer),
				Version: targetVer.IntPtr(),
				Reason:  "miss",
			}
			return
		}
		targetFile, reason := findTargetFile(targetVer, scanned)
		if targetFile == nil {
			out = GetResult{
				Hit:     false,
				Key:     FormatVersionedKey(baseKey, targetVer),
				Version: targetVer.IntPtr(),
				Reason:  reason,
			}
			return
		}
		resolvedKey := FormatVersionedKeyNumber(baseKey, targetFile.version)
		out = s.readAndDecompress(root, targetFile.relPath, resolvedKey, targetFile.version)
	})
	return out, err
}

// Exist checks whether a non-expired cache entry exists for key and version without decompressing payload.
func (s *Storage) Exist(key string, version *int) (bool, error) {
	baseKey, keyVer, ok := ParseVersionedKey(key)
	if !ok {
		return false, nil
	}
	targetVer, ok := ResolveVersionTarget(version, keyVer)
	if !ok {
		return false, nil
	}

	var found bool
	err := s.withLockedRoot(func(root *os.Root) {
		scanned := s.findAndCleanFiles(root, baseKey, s.config.nowUnix())
		if targetVer.Kind == VersionNone || targetVer.Kind == VersionLatest {
			found = len(scanned.valid) > 0
			return
		}
		for _, f := range scanned.valid {
			if f.version == targetVer.Number {
				found = true
				return
			}
		}
	})
	return found, err
}

// Version lists all valid, non-expired versions for key sorted ascending by version.
func (s *Storage) Version(key string) (VersionResult, error) {
	baseKey, _, ok := ParseVersionedKey(key)
	if !ok {
		return VersionResult{
			Hit:      false,
			Key:      key,
			Versions: []VersionInfo{},
			Reason:   "invalid_key",
		}, nil
	}

	var out VersionResult
	err := s.withLockedRoot(func(root *os.Root) {
		scanned := s.findAndCleanFiles(root, baseKey, s.config.nowUnix())
		slices.SortFunc(scanned.valid, func(a, b cacheFileRecord) int {
			return cmp.Compare(a.version, b.version)
		})

		versions := make([]VersionInfo, 0, len(scanned.valid))
		for _, f := range scanned.valid {
			versions = append(versions, VersionInfo{
				Version:          f.version,
				Key:              FormatVersionedKeyNumber(baseKey, f.version),
				CreatedTimestamp: f.createdTS,
				TTLTimestamp:     f.ttlTS,
				Expired:          false,
			})
		}
		out = VersionResult{
			Hit:      len(versions) > 0,
			Key:      baseKey,
			Versions: versions,
		}
	})
	return out, err
}

// Set compresses and writes a new immutable version of entry for key.
func (s *Storage) Set(key string, entry CacheEntry) (StorageResult, error) {
	baseKey, keyVer, ok := ParseVersionedKey(key)
	if !ok {
		msg := fmt.Sprintf("Invalid cache key format: %s", key)
		return StorageResult{Success: false, Key: &key, Message: &msg}, nil
	}
	if keyVer.Kind != VersionNone {
		msg := fmt.Sprintf("Cache key must not include a @version suffix on set: %s", key)
		return StorageResult{Success: false, Key: &key, Message: &msg}, nil
	}

	entry.Normalize()
	rawJSON, err := json.Marshal(entry)
	if err != nil {
		msg := fmt.Sprintf("Failed to serialize entry: %v", err)
		return StorageResult{Success: false, Key: &key, Message: &msg}, nil
	}

	if int64(len(rawJSON)) > s.config.MaxCacheSize {
		msg := fmt.Sprintf("Exceeds max_cache_size (%d > %d)", len(rawJSON), s.config.MaxCacheSize)
		return StorageResult{Success: false, Key: &key, Message: &msg}, nil
	}

	compressed := s.enc.EncodeAll(rawJSON, nil)
	newSize := int64(len(compressed))

	var out StorageResult
	err = s.withLockedRoot(func(root *os.Root) {
		now := s.config.nowUnix()
		newVersion := 1
		for _, f := range s.findFilesByKey(root, baseKey) {
			if f.version >= newVersion {
				newVersion = f.version + 1
			}
		}

		s.findAndCleanFiles(root, baseKey, now)

		if !s.ensureCapacity(root, newSize, now) {
			msg := "Storage quota exceeded (max_total_compressed_cache_size)"
			out = StorageResult{
				Success: false,
				Key:     &baseKey,
				Version: &newVersion,
				Message: &msg,
			}
			return
		}
		out = s.writeEntryFile(entryWriteRequest{
			root:       root,
			baseKey:    baseKey,
			entry:      entry,
			newVersion: newVersion,
			compressed: compressed,
			newSize:    newSize,
		})
	})
	return out, err
}

type entryWriteRequest struct {
	root       *os.Root
	baseKey    string
	entry      CacheEntry
	newVersion int
	compressed []byte
	newSize    int64
}

func (s *Storage) writeEntryFile(req entryWriteRequest) StorageResult {
	fileName := fmt.Sprintf("%s_%d_%d_%d.zst", req.baseKey, req.entry.CreatedTimestamp, req.entry.TTLTimestamp, req.newVersion)
	relPath := filepath.Join(req.baseKey[:2], fileName)
	if err := store.WriteAtomicInRoot(req.root, relPath, req.compressed, 0o600); err != nil {
		msg := fmt.Sprintf("Failed to write file: %v", err)
		return StorageResult{Success: false, Key: &req.baseKey, Version: &req.newVersion, Message: &msg}
	}

	s.totalCompressedSize += req.newSize
	versionedKey := FormatVersionedKeyNumber(req.baseKey, req.newVersion)
	return StorageResult{
		Success: true,
		Key:     &versionedKey,
		Version: &req.newVersion,
	}
}
