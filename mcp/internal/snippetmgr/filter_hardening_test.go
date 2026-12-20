package snippetmgr_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListRejectsRangeOperatorInExprFilter(t *testing.T) {
	mgr, err := snippetmgr.NewManager(t.TempDir())
	require.NoError(t, err)

	_, err = mgr.List(snippetmgr.ListInput{
		Filter: `all(1..1000000, # > 0)`,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "range operator")
}
