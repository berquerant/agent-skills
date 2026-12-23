package set_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/set"
	"github.com/stretchr/testify/assert"
)

func TestSetOperations(t *testing.T) {
	t.Run("New and membership", func(t *testing.T) {
		s := set.New("b", "a", "b")
		assert.Equal(t, 2, s.Len())
		assert.True(t, s.Has("a"))
		assert.True(t, s.Has("b"))
		assert.False(t, s.Has("c"))
		assert.Equal(t, []string{"a", "b"}, set.Sorted(s))
	})

	t.Run("WithCap Add Delete Slice", func(t *testing.T) {
		s := set.WithCap[int](4)
		assert.Equal(t, 0, s.Len())
		s.Add(3, 1, 2, 1)
		assert.Equal(t, 3, s.Len())
		assert.Equal(t, []int{1, 2, 3}, set.Sorted(s))

		s.Delete(2, 99)
		assert.Equal(t, 2, s.Len())
		assert.False(t, s.Has(2))
		assert.ElementsMatch(t, []int{1, 3}, s.Slice())
	})

	t.Run("nil set read operations", func(t *testing.T) {
		var s set.Set[string]
		assert.Equal(t, 0, s.Len())
		assert.False(t, s.Has("x"))
		assert.Empty(t, s.Slice())
		assert.Empty(t, set.Sorted(s))
		assert.Equal(t, 0, s.Intersect(set.New("x")).Len())
	})

	t.Run("Intersect", func(t *testing.T) {
		a := set.New("a", "b", "c")
		b := set.New("b", "c", "d", "e")
		assert.Equal(t, []string{"b", "c"}, set.Sorted(a.Intersect(b)))
		assert.Equal(t, []string{"b", "c"}, set.Sorted(b.Intersect(a)))
		assert.Empty(t, set.Sorted(a.Intersect(set.New("z"))))
	})
}
