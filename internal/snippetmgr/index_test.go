package snippetmgr_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/snippetmgr"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnippetIndexLifecycleAndRebuild(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)

	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	// Create two snippets before index exists.
	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:     "alpha_status",
		Scope:    snippetmgr.ScopeReusable,
		Language: "bash",
		Project:  "demo",
		Branch:   "main",
		Purpose:  "Check alpha status",
		Code:     sampleBashV1,
	}, now)
	require.NoError(t, err)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:     "beta_branch",
		Scope:    snippetmgr.ScopeOneOff,
		Language: "bash",
		Project:  "demo",
		Branch:   "main",
		Purpose:  "Check beta branch",
		Code:     sampleBashV2,
	}, now.Add(time.Minute))
	require.NoError(t, err)

	indexPath := filepath.Join(root, "index.json.zst")
	_, statErr := os.Stat(indexPath)
	assert.ErrorIs(t, statErr, os.ErrNotExist)

	// First List builds index.json.zst.
	out, err := mgr.List(snippetmgr.ListInput{Project: "demo", Detail: snippetmgr.ListDetailFull})
	require.NoError(t, err)
	assert.Equal(t, 2, out.Total)
	_, statErr = os.Stat(indexPath)
	require.NoError(t, statErr)

	// Subsequent mutations update the persisted index in place.
	_, err = mgr.RecordInvocation(snippetmgr.RecordInvocationInput{
		Name:     "alpha_status",
		Scope:    snippetmgr.ScopeReusable,
		Project:  "demo",
		Branch:   "main",
		ExitCode: 0,
	}, now.Add(2*time.Minute))
	require.NoError(t, err)

	_, err = mgr.Deprecate(snippetmgr.DeprecateInput{
		Name:    "beta_branch",
		Scope:   snippetmgr.ScopeOneOff,
		Project: "demo",
		Branch:  "main",
	}, now.Add(3*time.Minute))
	require.NoError(t, err)

	out, err = mgr.List(snippetmgr.ListInput{
		Project: "demo",
		Filter:  `invocation_count == 1 && latest_status == "active"`,
	})
	require.NoError(t, err)
	require.Len(t, out.Snippets, 1)
	assert.Equal(t, "alpha_status", out.Snippets[0].Name)

	// Cleanup updates status to cleaned in index.
	_, err = mgr.Cleanup(snippetmgr.CleanupInput{
		Project: "demo",
		Branch:  "main",
		Name:    "beta_branch",
		Scope:   snippetmgr.ScopeOneOff,
	}, now.Add(4*time.Minute))
	require.NoError(t, err)

	out, err = mgr.List(snippetmgr.ListInput{
		Project: "demo",
		Status:  snippetmgr.StatusCleaned,
	})
	require.NoError(t, err)
	require.Len(t, out.Snippets, 1)
	assert.Equal(t, "beta_branch", out.Snippets[0].Name)
}

func TestSnippetIndexBodyFilterAndCorruptRebuild(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "alpha_status", Scope: snippetmgr.ScopeReusable, Language: "bash",
		Project: "demo", Branch: "main", Purpose: "Check alpha status", Code: sampleBashV1,
	}, now)
	require.NoError(t, err)
	_, err = mgr.Create(snippetmgr.CreateInput{
		Name: "beta_branch", Scope: snippetmgr.ScopeOneOff, Language: "bash",
		Project: "demo", Branch: "main", Purpose: "Check beta branch", Code: sampleBashV2,
	}, now.Add(time.Minute))
	require.NoError(t, err)

	out, err := mgr.List(snippetmgr.ListInput{
		Project: "demo",
		Filter:  `body contains "git branch"`,
	})
	require.NoError(t, err)
	require.Len(t, out.Snippets, 1)
	assert.Equal(t, "beta_branch", out.Snippets[0].Name)

	indexPath := filepath.Join(root, "index.json.zst")
	require.NoError(t, os.WriteFile(indexPath, []byte("corrupted-zstd-payload"), 0o600))
	out, err = mgr.List(snippetmgr.ListInput{Project: "demo"})
	require.NoError(t, err)
	assert.Equal(t, 2, out.Total)
}

func TestSnippetIndexVersionUpgradeRebuild(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	_, err = mgr.Create(snippetmgr.CreateInput{
		Name:     "alpha_status",
		Scope:    snippetmgr.ScopeReusable,
		Language: "bash",
		Project:  "demo",
		Branch:   "main",
		Purpose:  "Check alpha status",
		Code:     sampleBashV1,
	}, now)
	require.NoError(t, err)

	// Legacy v2 index (with latest_markdown_link) triggers rebuild to v3.
	enc, err := zstd.NewWriter(nil)
	require.NoError(t, err)
	v2Payload := enc.EncodeAll([]byte(`{"version":2,"entries":{"demo/main/reusable/alpha_status":{"summary":{"name":"alpha_status","project":"demo","branch":"main","scope":"reusable","latest_markdown_link":"[a](file:///a)"}}}}`), nil)
	require.NoError(t, enc.Close())
	require.NoError(t, os.WriteFile(filepath.Join(root, "index.json.zst"), v2Payload, 0o600))

	out, err := mgr.List(snippetmgr.ListInput{Project: "demo", Detail: snippetmgr.ListDetailFull})
	require.NoError(t, err)
	require.Len(t, out.Snippets, 1)
	assert.Equal(t, "alpha_status_v1.sh", out.Snippets[0].LatestFilename)
}

func TestSnippetIndexConcurrentReadWrite(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mgr, err := snippetmgr.NewManager(root)
	require.NoError(t, err)

	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	const workers = 6

	var wg sync.WaitGroup
	wg.Add(workers * 2)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			_, createErr := mgr.Create(snippetmgr.CreateInput{
				Name:     fmt.Sprintf("worker_snip_%d", idx),
				Scope:    snippetmgr.ScopeReusable,
				Language: "bash",
				Project:  "concurrent",
				Branch:   "main",
				Code:     sampleBashV1,
			}, now.Add(time.Duration(idx)*time.Second))
			assert.NoError(t, createErr)
		}(i)

		go func() {
			defer wg.Done()
			_, listErr := mgr.List(snippetmgr.ListInput{Project: "concurrent"})
			assert.NoError(t, listErr)
		}()
	}
	wg.Wait()

	out, err := mgr.List(snippetmgr.ListInput{Project: "concurrent"})
	require.NoError(t, err)
	assert.Equal(t, workers, out.Total)
}
