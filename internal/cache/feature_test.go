package cache_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/cache"
	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheFeatureMCPTools(t *testing.T) {
	ctx := t.Context()
	tmp := t.TempDir()
	clock := testutil.NewManualClock(time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))

	f := cache.NewFeature()
	assert.Equal(t, "cache", f.Name())
	assert.Len(t, f.Tools(), 7)

	srv := mcp.NewServer(&mcp.Implementation{Name: "cache-test", Version: "0.0.1"}, nil)
	env := feature.Env{
		Clock:             clock,
		CacheDir:          filepath.Join(tmp, "cache"),
		MaxOutputSize:     feature.DefaultMaxOutputBytes,
		CacheMaxTTL:       600,
		CacheMaxEntrySize: 1024 * 1024,
		CacheMaxTotalSize: 10 * 1024 * 1024,
	}
	require.NoError(t, f.Register(srv, env))
	t.Cleanup(func() { _ = f.Close() })

	session := testutil.ConnectInMemory(t, srv)

	setRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "cache_set",
		Arguments: map[string]any{
			"key":     "demo_key_1",
			"type":    "command",
			"name":    "git",
			"dir":     tmp,
			"ttl":     120,
			"stdout":  "hello",
			"stderr":  "",
			"success": true,
		},
	})
	require.NoError(t, err)
	assert.False(t, setRes.IsError)
	assert.Contains(t, testutil.FirstTextContent(t, setRes), `"success":true`)

	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{tool: "cache_exist", args: map[string]any{"key": "demo_key_1"}, want: `"hit":true`},
		{tool: "cache_get", args: map[string]any{"key": "demo_key_1"}, want: `"hello"`},
		{tool: "cache_search", args: map[string]any{"key": "demo_key_1", "pattern": "hel"}, want: `"matched_count":1`},
		{tool: "cache_version", args: map[string]any{"key": "demo_key_1"}, want: `"version":1`},
		{tool: "cache_delete", args: map[string]any{"key": "demo_key_1"}, want: `"deleted":true`},
		{tool: "cache_purge", args: map[string]any{"all": true}, want: `"success":true`},
	} {
		res, callErr := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
		require.NoError(t, callErr)
		assert.False(t, res.IsError)
		assert.Contains(t, testutil.FirstTextContent(t, res), tc.want)
	}
}

func TestCacheEdgeCasesAndHardening(t *testing.T) {
	t.Run("NewStorage rejects empty and sensitive dirs", func(t *testing.T) {
		_, err := cache.NewStorage(cache.Config{Dir: ""})
		require.Error(t, err)
		_, err = cache.NewStorage(cache.Config{Dir: filepath.Join(t.TempDir(), ".ssh", "cache")})
		require.Error(t, err)
	})

	t.Run("corrupt zst file and stale tmp cleanup", func(t *testing.T) {
		tmp := t.TempDir()
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		clock := testutil.NewManualClock(now)

		shardDir := filepath.Join(tmp, "ab")
		require.NoError(t, os.MkdirAll(shardDir, 0o700))
		staleTmp := filepath.Join(shardDir, ".tmp_123_old.zst")
		require.NoError(t, os.WriteFile(staleTmp, []byte("partial"), 0o600))
		oldTime := now.Add(-5 * time.Minute)
		require.NoError(t, os.Chtimes(staleTmp, oldTime, oldTime))

		corruptPath := filepath.Join(shardDir, "abcdef_1000_9999999999_1.zst")
		require.NoError(t, os.WriteFile(corruptPath, []byte("not-valid-zstd"), 0o600))

		svc, err := cache.NewService(cache.Config{
			Dir:                         tmp,
			MaxTTL:                      3600,
			MaxCacheSize:                1024 * 1024,
			MaxTotalCompressedCacheSize: 10 * 1024 * 1024,
			Clock:                       clock,
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = svc.Close() })

		_, statErr := os.Stat(staleTmp)
		assert.True(t, os.IsNotExist(statErr), "stale tmp file should be removed during init scan")

		getOut := svc.Get(cache.QueryInput{Key: "abcdef"})
		assert.False(t, getOut.Hit)
		assert.Contains(t, getOut.Reason, "corrupt:")
	})

	t.Run("relative dir and secret rejection in Set and Get", func(t *testing.T) {
		tmp := t.TempDir()
		svc, err := cache.NewService(cache.Config{
			Dir:                         tmp,
			MaxTTL:                      3600,
			MaxCacheSize:                1024 * 1024,
			MaxTotalCompressedCacheSize: 10 * 1024 * 1024,
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = svc.Close() })

		getRel := svc.Get(cache.QueryInput{Type: "command", Name: "ls", Dir: "relative/path"})
		assert.False(t, getRel.Hit)
		assert.Equal(t, "relative_dir", getRel.Reason)

		setRel := svc.Set(cache.SetInput{Type: "command", Name: "ls", Dir: "relative/path", TTL: 60})
		assert.False(t, setRel.Success)

		secret := "ghp_1234567890abcdefghijklmnopqrstuvwxyz12"
		setSec := svc.Set(cache.SetInput{
			Key:         "sec_key_1",
			Type:        "command",
			Name:        "cmd",
			Dir:         tmp,
			TTL:         60,
			Description: &secret,
		})
		assert.False(t, setSec.Success)
	})
}
