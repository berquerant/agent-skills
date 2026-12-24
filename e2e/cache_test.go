//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/cache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runCacheE2E exercises all 7 cache tools:
//   - Write v1 and v2 for a temporary key, then verify exist, version listing, get, search, delete, and purge.
//   - Write a separate key left intact for the cross-restart persistence check.
func runCacheE2E(t *testing.T, h *mcpHarness) string {
	t.Helper()

	baseQuery := map[string]any{
		"type": "command",
		"name": "git",
		"dir":  "/workspace/sample",
		"args": []string{"status", "--short"},
	}

	// Step 1: Store two versions under the same key to verify versioning and latest-read behavior.
	set1 := callToolJSON[cache.SetOutput](t, h, "cache_set", map[string]any{
		"type":    "command",
		"name":    "git",
		"dir":     "/workspace/sample",
		"args":    []string{"status", "--short"},
		"ttl":     300,
		"stdout":  "v1-output",
		"stderr":  "",
		"success": true,
	})
	require.True(t, set1.Success)
	require.NotNil(t, set1.Key)
	require.NotNil(t, set1.Version)
	assert.Equal(t, 1, *set1.Version)

	set2 := callToolJSON[cache.SetOutput](t, h, "cache_set", map[string]any{
		"type":    "command",
		"name":    "git",
		"dir":     "/workspace/sample",
		"args":    []string{"status", "--short"},
		"ttl":     300,
		"stdout":  "v2-output",
		"stderr":  "",
		"success": true,
	})
	require.True(t, set2.Success)
	require.NotNil(t, set2.Version)
	assert.Equal(t, 2, *set2.Version)

	// Step 2: Verify existence, version metadata, and latest payload retrieval.
	existOut := callToolJSON[cache.ExistOutput](t, h, "cache_exist", baseQuery)
	assert.True(t, existOut.Hit)

	verOut := callToolJSON[cache.VersionOutput](t, h, "cache_version", baseQuery)
	assert.True(t, verOut.Hit)
	assert.Len(t, verOut.Versions, 2)

	getOut := callToolJSON[cache.GetOutput](t, h, "cache_get", baseQuery)
	assert.True(t, getOut.Hit)
	require.NotNil(t, getOut.Data)
	assert.Equal(t, "v2-output", getOut.Data.Stdout)

	searchOut := callToolJSON[cache.SearchOutput](t, h, "cache_search", map[string]any{
		"type":    "command",
		"name":    "git",
		"dir":     "/workspace/sample",
		"args":    []string{"status", "--short"},
		"pattern": "v2-",
	})
	assert.True(t, searchOut.Hit)
	assert.Equal(t, 1, searchOut.MatchedCount)
	require.Len(t, searchOut.Matches, 1)
	assert.Equal(t, "v2-output", searchOut.Matches[0].Line)

	// Step 3: Delete the temporary key and verify it no longer exists.
	delOut := callToolJSON[cache.DeleteOutput](t, h, "cache_delete", baseQuery)
	assert.True(t, delOut.Hit)
	assert.True(t, delOut.Deleted)
	assert.Equal(t, 2, delOut.DeletedCount)

	afterDelExist := callToolJSON[cache.ExistOutput](t, h, "cache_exist", baseQuery)
	assert.False(t, afterDelExist.Hit)

	// Step 4: Write a disposable entry and verify cache_purge actually deletes files and frees bytes.
	verifyCachePurge(t, h)

	// Step 5: Leave one entry persisted in /data/cache for container restart verification.
	persistOut := callToolJSON[cache.SetOutput](t, h, "cache_set", map[string]any{
		"type":    "command",
		"name":    "echo",
		"dir":     "/workspace/sample",
		"args":    []string{"persist"},
		"ttl":     600,
		"stdout":  "persisted-across-restart",
		"stderr":  "",
		"success": true,
	})
	require.True(t, persistOut.Success)
	require.NotNil(t, persistOut.Key)
	return *persistOut.Key
}

func verifyCachePurge(t *testing.T, h *mcpHarness) {
	t.Helper()

	purgeQuery := map[string]any{
		"type": "command",
		"name": "echo",
		"dir":  "/workspace/sample",
		"args": []string{"purge-target"},
	}
	setOut := callToolJSON[cache.SetOutput](t, h, "cache_set", map[string]any{
		"type":    "command",
		"name":    "echo",
		"dir":     "/workspace/sample",
		"args":    []string{"purge-target"},
		"ttl":     300,
		"stdout":  "to-be-purged",
		"stderr":  "",
		"success": true,
	})
	require.True(t, setOut.Success)

	purgeOut := callToolJSON[cache.PurgeOutput](t, h, "cache_purge", map[string]any{
		"all": true,
	})
	assert.True(t, purgeOut.Success)
	assert.GreaterOrEqual(t, purgeOut.DeletedCount, 1)
	assert.Greater(t, purgeOut.FreedBytes, int64(0))

	afterPurgeExist := callToolJSON[cache.ExistOutput](t, h, "cache_exist", purgeQuery)
	assert.False(t, afterPurgeExist.Hit)
}
