package pysyntax_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/pysyntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParserParse(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		wantCounts syntaxtree.LineCounts
		wantErr    bool
	}{
		{
			name:       "empty script",
			code:       "\n",
			wantCounts: syntaxtree.LineCounts{},
		},
		{
			name: "comment docstring and statement",
			code: "# header\n\"\"\"module doc\"\"\"\nprint('hi')\n",
			wantCounts: syntaxtree.LineCounts{
				TotalLines:   3,
				SLOC:         1,
				CommentLines: 2,
			},
		},
		{
			name:    "syntax error fails closed",
			code:    "def broken(:\n    pass\n",
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := pysyntax.New().Parse(tc.code)
			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, tree)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, tree)
			assert.Equal(t, syntaxtree.KindRoot, tree.Root().Kind())
			assert.Equal(t, tc.wantCounts, tree.LineCounts())
		})
	}
}
