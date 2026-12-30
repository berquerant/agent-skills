//go:build e2e

package e2e_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/agent-skills/internal/cache"
	"github.com/berquerant/agent-skills/internal/checkpoint"
	"github.com/berquerant/agent-skills/internal/pace"
	"github.com/berquerant/agent-skills/internal/snippetmgr"
	"github.com/berquerant/agent-skills/internal/taskdag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// expectedToolCount pins the total registered MCP tool count across all 7 features
// (cache: 7, checkpoint: 6, task-dag: 7, snippet-analyzer: 1, snippet-manager: 7, pace-guard: 6, worktree: 3).
const expectedToolCount = 37

// dataSubdirs lists the four /data roots initialized by the container image.
var dataSubdirs = []string{"cache", "checkpoints", "state", "snippets"}

// persistedHandles carries identifiers created during container session #1
// that must remain readable after restarting a fresh container (#2) against
// the same host-mounted /data directory.
type persistedHandles struct {
	cacheKey     string
	checkpointID string
	dagID        string
	snippetName  string
	paceID       string
}

// TestMCPContainerAllToolsAndPersistence runs the end-to-end container scenario:
//  1. Start container #1 with README hardened flags and a temporary host /data mount.
//  2. Verify MCP initialize metadata and tools/list count (all 37 tools enabled by default).
//  3. Exercise every tool across all 7 feature modules, leaving one persisted artifact per
//     stateful module while also testing delete/cleanup flows on separate temporary artifacts.
//  4. Stop container #1 and verify the host bind mount contains the expected /data subdirectories.
//  5. Start container #2 on the same /data directory and confirm all persisted state survives restart.
//  6. Assert 100% tool coverage: every tool advertised by tools/list was called at least once.
func TestMCPContainerAllToolsAndPersistence(t *testing.T) {
	dataDir := newTempDataDir(t)
	tracker := newToolTracker()

	// Phase 1: Start container #1 and verify handshake and full tool advertisement.
	h1 := startMCPContainer(t, dataDir, tracker)

	initRes := h1.session.InitializeResult()
	require.NotNil(t, initRes)
	require.NotNil(t, initRes.ServerInfo)
	assert.Equal(t, "agent-skills-mcp", initRes.ServerInfo.Name)
	assert.Equal(t, expectedVersion(), initRes.ServerInfo.Version)

	advertisedTools := h1.listToolNames(t)
	assert.Len(t, advertisedTools, expectedToolCount)

	// Phase 2: Exercise all 7 feature modules (37 tools) in container #1.
	var persisted persistedHandles

	t.Run("cache", func(t *testing.T) {
		persisted.cacheKey = runCacheE2E(t, h1)
	})
	t.Run("checkpoint", func(t *testing.T) {
		persisted.checkpointID = runCheckpointE2E(t, h1)
	})
	t.Run("task-dag", func(t *testing.T) {
		persisted.dagID = runTaskDAGE2E(t, h1)
	})
	t.Run("snippet", func(t *testing.T) {
		persisted.snippetName = runSnippetE2E(t, h1)
	})
	t.Run("pace-guard", func(t *testing.T) {
		persisted.paceID = runPaceE2E(t, h1)
	})
	t.Run("worktree", func(t *testing.T) {
		runWorktreeE2E(t, h1)
	})
	t.Run("guardrails", func(t *testing.T) {
		runGuardrailsE2E(t, h1)
	})

	// Shut down container #1 before inspecting the host bind mount and restarting.
	h1.Close(t)
	if t.Failed() {
		t.Fatal("aborting Phases 3-5 because Phase 2 failed")
	}

	// Phase 3: Confirm /data subdirectories were materialized on the host bind mount.
	t.Run("host-data-dir-populated", func(t *testing.T) {
		assertDataDirPopulated(t, dataDir)
	})

	// Phase 4: Start container #2 against the same /data directory and verify state restoration.
	t.Run("restart-persistence", func(t *testing.T) {
		h2 := startMCPContainer(t, dataDir, tracker)
		verifyRestartPersistence(t, h2, persisted)
		h2.Close(t)
	})

	// Phase 5: Fail if any advertised tool was skipped across the entire E2E run.
	tracker.assertAllCovered(t, advertisedTools)
}

// assertDataDirPopulated checks that the container created all four /data roots
// on the host bind mount. On Linux CI, those subdirectories are created with 0700
// owned by container UID 65532, so host-side WalkDir skips permission-denied trees
// while restart-persistence proves their contents are intact.
func assertDataDirPopulated(t *testing.T, dataDir string) {
	t.Helper()
	for _, sub := range dataSubdirs {
		dirPath := filepath.Join(dataDir, sub)
		info, err := os.Stat(dirPath)
		require.NoError(t, err, "expected container to create %s", dirPath)
		assert.True(t, info.IsDir(), "%s should be a directory", dirPath)

		var fileCount int
		var permRestricted bool
		err = filepath.WalkDir(dirPath, func(_ string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				if errors.Is(walkErr, os.ErrPermission) {
					permRestricted = true
					return filepath.SkipDir
				}
				return walkErr
			}
			if !d.IsDir() {
				fileCount++
			}
			return nil
		})
		require.NoError(t, err)
		if !permRestricted {
			assert.Greater(t, fileCount, 0, "expected persisted files under %s", dirPath)
		}
	}
}

// verifyRestartPersistence reads back one artifact per stateful feature module
// from a fresh container mounted on the same /data directory.
func verifyRestartPersistence(t *testing.T, h *mcpHarness, p persistedHandles) {
	t.Helper()

	cacheOut := callToolJSON[cache.GetOutput](t, h, "cache_get", map[string]any{
		"key": p.cacheKey,
	})
	assert.True(t, cacheOut.Hit)
	require.NotNil(t, cacheOut.Data)
	assert.Equal(t, "persisted-across-restart", cacheOut.Data.Stdout)

	cpOut := callToolJSON[checkpoint.ReadOutput](t, h, "checkpoint_read", map[string]any{
		"checkpoint_id": p.checkpointID,
	})
	assert.True(t, cpOut.OK)
	assert.Equal(t, p.checkpointID, cpOut.CheckpointID)
	assert.Equal(t, checkpoint.LogStatusCompleted, cpOut.Header.Status)

	dagOut := callToolJSON[taskdag.StatusOutput](t, h, "dag_status", map[string]any{
		"dag_id": p.dagID,
	})
	assert.True(t, dagOut.OK)
	assert.Equal(t, p.dagID, dagOut.DAG.DAGID)

	snipOut := callToolJSON[snippetmgr.GetOutput](t, h, "snippet_get", map[string]any{
		"name":    p.snippetName,
		"scope":   "reusable",
		"project": "e2e-proj",
		"branch":  "main",
	})
	assert.True(t, snipOut.Valid)
	assert.True(t, snipOut.BodyAvailable)
	assert.Equal(t, p.snippetName, snipOut.Name)
	assert.Equal(t, sampleSnippetCode, snipOut.Body)
	assert.NotEmpty(t, snipOut.TempScriptPath)

	paceOut := callToolJSON[pace.PaceEvaluation](t, h, "pace_status", map[string]any{
		"pace_id": p.paceID,
	})
	assert.True(t, paceOut.OK)
	assert.Equal(t, p.paceID, paceOut.PaceID)
	assert.Equal(t, pace.PaceStatusOK, paceOut.Status)
}
