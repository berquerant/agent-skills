package store_test

import (
	"testing"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/store"
	"github.com/stretchr/testify/require"
)

func TestLockPoolRejectsTraversalKeys(t *testing.T) {
	pool := store.NewLockPool(t.TempDir(), time.Second)

	badKeys := []string{
		"",
		"   ",
		".",
		"..",
		"../escape",
		"sub/../../escape",
		"/abs/path",
		"bad\x00key",
	}

	for _, key := range badKeys {
		t.Run("key="+key, func(t *testing.T) {
			require.Error(t, pool.WithLock(key, func() error { return nil }))
			require.Error(t, pool.WithRLock(key, func() error { return nil }))
			fl := pool.LockFor(key)
			require.Error(t, fl.Lock())
			require.Error(t, fl.RLock())
		})
	}
}
