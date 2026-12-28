package taskdag

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateAbortsBeforeSnapshotWhenJournalFull(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStorage(dir)
	require.NoError(t, err)

	orig := DAG{
		DAGID: "dag-test",
		Name:  "original",
		Tasks: []Task{{ID: "a", Title: "A", State: StateReady}},
	}
	require.NoError(t, s.Create(orig))

	// Fill journal right up to maxJournalFileBytes so the next entry exceeds the cap.
	jPath := filepath.Join(dir, journalFile("dag-test"))
	require.NoError(t, os.WriteFile(jPath, []byte(strings.Repeat("x", int(maxJournalFileBytes)-10)), 0o600))

	_, err = s.Update("dag-test", func(d *DAG) (*JournalEntry, error) {
		d.Name = "mutated"
		return &JournalEntry{Timestamp: "2026-01-01T00:01:00Z", TaskID: "a", From: StateReady, To: StateRunning}, nil
	})
	require.ErrorContains(t, err, "exceeds max size")

	loaded, loadErr := s.Load("dag-test")
	require.NoError(t, loadErr)
	assert.Equal(t, "original", loaded.Name, "snapshot must not advance when journal append would fail")
}
