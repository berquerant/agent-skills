package snippetmgr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/berquerant/agent-skills/internal/store"
	"github.com/klauspost/compress/zstd"
)

// Lock ordering invariant: callers holding a per-snippet lock (target.lockKey())
// may acquire indexLockKey, never the reverse. List and rebuild paths only acquire
// indexLockKey, preventing lock-order deadlocks.
const (
	indexFileName          = "index.json.zst" // Compressed snippet metadata index file name.
	indexLockKey           = "__index__"      // Dedicated LockPool key serializing index writes.
	indexSchemaVersion     = 3                // Bumped whenever indexEntry layout changes to trigger rebuild.
	maxIndexDecodeMemBytes = 64 * 1024 * 1024 // 64 MiB zstd decoder cap preventing decompression bombs.
)

type indexEntry struct {
	Summary   SnippetSummary `json:"summary"`
	Extension string         `json:"extension"`
	CreatedAt string         `json:"created_at"`
}

type snippetIndex struct {
	Version int                   `json:"version"`
	Entries map[string]indexEntry `json:"entries"`
}

func metaToIndexEntry(meta SnippetMeta) indexEntry {
	return indexEntry{
		Summary:   buildSnippetSummary(meta),
		Extension: meta.Extension,
		CreatedAt: meta.CreatedAt,
	}
}

func encodeIndex(idx snippetIndex) ([]byte, error) {
	raw, err := json.Marshal(idx)
	if err != nil {
		return nil, fmt.Errorf("marshal snippet index: %w", err)
	}
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil {
		return nil, fmt.Errorf("create zstd encoder: %w", err)
	}
	defer func() { _ = enc.Close() }()
	return enc.EncodeAll(raw, nil), nil
}

func decodeIndex(compressed []byte) (snippetIndex, error) {
	dec, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(maxIndexDecodeMemBytes))
	if err != nil {
		return snippetIndex{}, fmt.Errorf("create zstd decoder: %w", err)
	}
	defer dec.Close()

	raw, err := dec.DecodeAll(compressed, nil)
	if err != nil {
		return snippetIndex{}, fmt.Errorf("decompress snippet index: %w", err)
	}
	var idx snippetIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		return snippetIndex{}, fmt.Errorf("unmarshal snippet index: %w", err)
	}
	if idx.Version != indexSchemaVersion {
		return snippetIndex{}, fmt.Errorf("unsupported snippet index version: %d", idx.Version)
	}
	if idx.Entries == nil {
		idx.Entries = make(map[string]indexEntry)
	}
	return idx, nil
}

func (m *Manager) loadIndex() (snippetIndex, error) {
	var data []byte
	err := m.withRoot(func(root *os.Root) error {
		b, readErr := root.ReadFile(indexFileName)
		if readErr != nil {
			return readErr
		}
		data = b
		return nil
	})
	if err != nil {
		return snippetIndex{}, err
	}
	return decodeIndex(data)
}

func (m *Manager) saveIndex(idx snippetIndex) error {
	if idx.Version == 0 {
		idx.Version = indexSchemaVersion
	}
	if idx.Entries == nil {
		idx.Entries = make(map[string]indexEntry)
	}
	compressed, err := encodeIndex(idx)
	if err != nil {
		return err
	}
	return store.WriteAtomicRoot(m.rootDir, indexFileName, compressed, metaFilePerm)
}

func (m *Manager) removeIndex() {
	_ = m.withRoot(func(root *os.Root) error {
		return root.Remove(indexFileName)
	})
}

func (m *Manager) loadOrRebuildIndex() (snippetIndex, error) {
	var (
		idx snippetIndex
		ok  bool
	)
	err := m.locks.WithRLock(indexLockKey, func() error {
		loaded, loadErr := m.loadIndex()
		if loadErr == nil {
			idx = loaded
			ok = true
		}
		return nil
	})
	if err != nil {
		return snippetIndex{}, err
	}
	if ok {
		return idx, nil
	}

	err = m.locks.WithLock(indexLockKey, func() error {
		// Re-check under write lock in case another caller rebuilt it concurrently.
		if loaded, loadErr := m.loadIndex(); loadErr == nil {
			idx = loaded
			return nil
		}
		rebuilt, buildErr := m.rebuildIndexUnlocked()
		if buildErr != nil {
			return buildErr
		}
		idx = rebuilt
		return nil
	})
	return idx, err
}

func (m *Manager) rebuildIndexUnlocked() (snippetIndex, error) {
	metaRelPaths, err := m.findMetaFiles()
	if err != nil {
		return snippetIndex{}, err
	}
	entries := m.readMetaEntriesParallel(metaRelPaths)
	idx := snippetIndex{
		Version: indexSchemaVersion,
		Entries: entries,
	}
	if err := m.saveIndex(idx); err != nil {
		m.removeIndex()
		return snippetIndex{}, err
	}
	return idx, nil
}

func (m *Manager) readMetaEntriesParallel(metaRelPaths []string) map[string]indexEntry {
	entries := make(map[string]indexEntry, len(metaRelPaths))
	if len(metaRelPaths) == 0 {
		return entries
	}
	root, err := os.OpenRoot(m.rootDir)
	if err != nil {
		return entries
	}
	defer func() { _ = root.Close() }()

	workers := min(max(runtime.GOMAXPROCS(0), 1), len(metaRelPaths))
	jobs := make(chan string, len(metaRelPaths))
	for _, p := range metaRelPaths {
		jobs <- p
	}
	close(jobs)

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for relPath := range jobs {
				raw, readErr := root.ReadFile(relPath)
				if readErr != nil {
					continue
				}
				var meta SnippetMeta
				if json.Unmarshal(raw, &meta) != nil {
					continue
				}
				entry := metaToIndexEntry(meta)
				mu.Lock()
				entries[relPath] = entry
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return entries
}

// upsertIndexEntry updates a single snippet entry in the persisted index when an index already exists.
// If no index exists or it cannot be decoded, it leaves rebuild to the next List call.
func (m *Manager) upsertIndexEntry(meta SnippetMeta) {
	relPath := (snippetTarget{
		Name:    meta.Name,
		Scope:   meta.Scope,
		Project: meta.Project,
		Branch:  meta.Branch,
	}).metaRelPath()

	_ = m.locks.WithLock(indexLockKey, func() error {
		idx, err := m.loadIndex()
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				m.removeIndex()
			}
			return nil
		}
		idx.Entries[relPath] = metaToIndexEntry(meta)
		if err := m.saveIndex(idx); err != nil {
			m.removeIndex()
		}
		return nil
	})
}

func (m *Manager) filterEntriesParallel(entries []indexEntry, exprFlt *exprFilter) []SnippetSummary {
	if len(entries) == 0 {
		return nil
	}
	// Per-entry runtime eval errors (e.g. args[0] on a snippet with zero args) intentionally
	// skip the non-matching entry instead of aborting the entire list query.
	if exprFlt == nil || !exprFlt.usesBody {
		var summaries []SnippetSummary
		for _, entry := range entries {
			if matched, err := exprFlt.evalEntry(entry, nil); err == nil && matched {
				summaries = append(summaries, entry.Summary)
			}
		}
		return summaries
	}

	root, openErr := os.OpenRoot(m.rootDir)
	if openErr != nil {
		return nil
	}
	defer func() { _ = root.Close() }()

	workers := min(max(runtime.GOMAXPROCS(0), 1), len(entries))
	jobs := make(chan indexEntry, len(entries))
	for _, entry := range entries {
		jobs <- entry
	}
	close(jobs)

	var (
		mu        sync.Mutex
		wg        sync.WaitGroup
		summaries []SnippetSummary
	)
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for entry := range jobs {
				matched, err := exprFlt.evalEntry(entry, func() string {
					return readEntryBodyFromRoot(root, entry.Summary)
				})
				if err != nil || !matched {
					continue
				}
				mu.Lock()
				summaries = append(summaries, entry.Summary)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return summaries
}

func readEntryBodyFromRoot(root *os.Root, s SnippetSummary) string {
	if s.LatestFilename == "" {
		return ""
	}
	relPath := filepath.Join(s.Project, s.Branch, string(s.Scope), filepath.Base(s.LatestFilename))
	info, err := root.Lstat(relPath)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	data, err := root.ReadFile(relPath)
	if err != nil {
		return ""
	}
	return string(data)
}
