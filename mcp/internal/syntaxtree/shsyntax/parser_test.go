package shsyntax_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/shsyntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParserParse(t *testing.T) {
	tests := []struct {
		name       string
		dialect    string
		code       string
		wantCounts syntaxtree.LineCounts
		wantErr    bool
	}{
		{
			name:       "empty script",
			dialect:    "bash",
			code:       "\n\n",
			wantCounts: syntaxtree.LineCounts{},
		},
		{
			name:    "comment and command",
			dialect: "sh",
			code:    "# header\necho hello\n",
			wantCounts: syntaxtree.LineCounts{
				TotalLines:   2,
				SLOC:         1,
				CommentLines: 1,
			},
		},
		{
			name:    "mksh dialect valid script",
			dialect: "mksh",
			code:    "if true; then\n  echo ok\nfi\n",
			wantCounts: syntaxtree.LineCounts{
				TotalLines: 3,
				SLOC:       3,
			},
		},
		{
			name:    "syntax error fails closed",
			dialect: "bash",
			code:    "if true; then\n  echo unclosed\n",
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := shsyntax.New(tc.dialect).Parse(tc.code)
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
