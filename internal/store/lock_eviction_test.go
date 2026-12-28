package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLockPoolEvictsIdleEntries(t *testing.T) {
	tests := []struct {
		name string
		key  string
	}{
		{name: "canonical key", key: "alpha"},
		{name: "dot-slash prefix", key: "./alpha"},
		{name: "redundant slash", key: "sub//item"},
		{name: "internal dot-dot", key: "sub/nested/../item"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := NewLockPool(t.TempDir(), time.Second)

			require.NoError(t, pool.WithLock(tt.key, func() error { return nil }))
			pool.mu.Lock()
			assert.Empty(t, pool.locks, "idle entry should be evicted after WithLock")
			pool.mu.Unlock()

			require.NoError(t, pool.WithRLock(tt.key, func() error { return nil }))
			pool.mu.Lock()
			assert.Empty(t, pool.locks, "idle entry should be evicted after WithRLock")
			pool.mu.Unlock()
		})
	}

	t.Run("pinned LockFor entry remains in pool after WithLock", func(t *testing.T) {
		pool := NewLockPool(t.TempDir(), time.Second)
		_ = pool.LockFor("./pinned")
		require.NoError(t, pool.WithLock("pinned", func() error { return nil }))

		pool.mu.Lock()
		assert.Contains(t, pool.locks, "pinned")
		pool.mu.Unlock()
	})
}
