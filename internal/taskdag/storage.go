package taskdag

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/pathutil"
	"github.com/berquerant/agent-skills/internal/store"
)

// Storage manages persistent DAG snapshots and append-only journals under baseDir.
type Storage struct {
	baseDir string
	locks   *store.LockPool
}

// NewStorage creates a task-dag Storage rooted at baseDir.
func NewStorage(baseDir string) (*Storage, error) {
	dir := strings.TrimSpace(baseDir)
	if dir == "" {
		return nil, fmt.Errorf("task-dag dir is required")
	}
	if err := guard.CheckPathAllowed(dir); err != nil {
		return nil, fmt.Errorf("task-dag dir: %w", err)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve task-dag dir: %w", err)
	}
	if err := store.EnsurePrivateDir(absDir); err != nil {
		return nil, fmt.Errorf("create task-dag dir: %w", err)
	}
	return &Storage{
		baseDir: absDir,
		locks:   store.NewLockPool(absDir, store.DefaultLockTimeout),
	}, nil
}

func validateDAGID(dagID string) error {
	if !pathutil.IsSafeID(dagID) {
		return fmt.Errorf("invalid dag_id %q", dagID)
	}
	return nil
}

func snapshotFile(dagID string) string { return dagID + ".json" }
func journalFile(dagID string) string  { return dagID + ".journal.jsonl" }

func (s *Storage) withDAGLock(dagID string, fn func() error) error {
	if err := validateDAGID(dagID); err != nil {
		return err
	}
	return s.locks.WithLock(dagID, fn)
}

func (s *Storage) withDAGRLock(dagID string, fn func() error) error {
	if err := validateDAGID(dagID); err != nil {
		return err
	}
	return s.locks.WithRLock(dagID, fn)
}

// Create stores a newly validated DAG and writes its initial snapshot, rejecting duplicate dag_id values.
func (s *Storage) Create(dag DAG) error {
	if err := s.withDAGLock(dag.DAGID, func() error {
		if _, err := s.readSnapshotUnlocked(dag.DAGID); err == nil {
			return fmt.Errorf("dag %q already exists", dag.DAGID)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return s.writeSnapshotUnlocked(dag)
	}); err != nil {
		return err
	}
	return nil
}

// Load reads a DAG snapshot from disk under a shared file lock.
func (s *Storage) Load(dagID string) (DAG, error) {
	var dag DAG
	err := s.withDAGRLock(dagID, func() error {
		var readErr error
		dag, readErr = s.readSnapshotUnlocked(dagID)
		return readErr
	})
	return dag, err
}

// Update atomically loads, mutates, saves the DAG snapshot, and optionally appends a journal entry under an exclusive lock.
func (s *Storage) Update(dagID string, fn func(dag *DAG) (*JournalEntry, error)) (DAG, error) {
	var dag DAG
	err := s.withDAGLock(dagID, func() error {
		var readErr error
		dag, readErr = s.readSnapshotUnlocked(dagID)
		if readErr != nil {
			return readErr
		}
		entry, fnErr := fn(&dag)
		if fnErr != nil {
			return fnErr
		}
		var journalLine []byte
		if entry != nil {
			var prepErr error
			journalLine, prepErr = s.prepareJournalLine(dagID, *entry)
			if prepErr != nil {
				return prepErr
			}
		}
		if writeErr := s.writeSnapshotUnlocked(dag); writeErr != nil {
			return writeErr
		}
		if len(journalLine) > 0 {
			if jErr := s.appendJournalLineUnlocked(dagID, journalLine); jErr != nil {
				return jErr
			}
		}
		return nil
	})
	if err != nil {
		return DAG{}, err
	}
	return dag, nil
}

// List returns summaries of all stored DAGs sorted by DAGID.
func (s *Storage) List() ([]DAGSummary, error) {
	root, err := os.OpenRoot(s.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []DAGSummary{}, nil
		}
		return nil, err
	}
	defer func() { _ = root.Close() }()

	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, err
	}

	summaries := []DAGSummary{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || strings.HasPrefix(e.Name(), ".tmp_") {
			continue
		}
		raw, err := root.ReadFile(e.Name())
		if err != nil {
			continue
		}
		var d DAG
		if err := json.Unmarshal(raw, &d); err != nil {
			continue
		}
		counts := CountStates(d.Tasks)
		summaries = append(summaries, DAGSummary{
			DAGID:          d.DAGID,
			Name:           d.Name,
			TotalTasks:     len(d.Tasks),
			CompletedTasks: counts[StateCompleted],
			PipelineStatus: SummarizePipelineStatus(d.Tasks),
			UpdatedAt:      d.UpdatedAt,
		})
	}
	slices.SortFunc(summaries, func(a, b DAGSummary) int {
		return strings.Compare(a.DAGID, b.DAGID)
	})
	return summaries, nil
}

// Delete removes a DAG snapshot and its journal file under an exclusive lock.
func (s *Storage) Delete(dagID string) (bool, error) {
	var deleted bool
	err := s.withDAGLock(dagID, func() error {
		root, err := os.OpenRoot(s.baseDir)
		if err != nil {
			return err
		}
		defer func() { _ = root.Close() }()

		err = root.Remove(snapshotFile(dagID))
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		_ = root.Remove(journalFile(dagID))
		deleted = true
		return nil
	})
	return deleted, err
}

func (s *Storage) readSnapshotUnlocked(dagID string) (DAG, error) {
	dag, err := store.ReadJSONRoot[DAG](s.baseDir, snapshotFile(dagID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DAG{}, fmt.Errorf("dag %q not found: %w", dagID, os.ErrNotExist)
		}
		return DAG{}, fmt.Errorf("load dag %q: %w", dagID, err)
	}
	return dag, nil
}

func (s *Storage) writeSnapshotUnlocked(dag DAG) error {
	if err := store.WriteJSONAtomicRoot(s.baseDir, snapshotFile(dag.DAGID), dag, 0o600); err != nil {
		return fmt.Errorf("write dag %q: %w", dag.DAGID, err)
	}
	return nil
}

// maxJournalFileBytes caps each DAG append-only journal file at 256 KiB (matching checkpoint log bounds).
const maxJournalFileBytes int64 = 256 * 1024

func (s *Storage) prepareJournalLine(dagID string, entry JournalEntry) ([]byte, error) {
	line, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}
	line = append(line, '\n')
	root, err := os.OpenRoot(s.baseDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	if info, statErr := root.Stat(journalFile(dagID)); statErr == nil {
		if info.Size()+int64(len(line)) > maxJournalFileBytes {
			return nil, fmt.Errorf("journal for dag %q exceeds max size (%d bytes)", dagID, maxJournalFileBytes)
		}
	}
	return line, nil
}

func (s *Storage) appendJournalLineUnlocked(dagID string, line []byte) error {
	root, err := os.OpenRoot(s.baseDir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	f, err := root.OpenFile(journalFile(dagID), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(line)
	syncErr := f.Sync()
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}
