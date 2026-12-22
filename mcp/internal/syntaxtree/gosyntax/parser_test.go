package gosyntax_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/gosyntax"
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
			name: "valid file with comment and import",
			code: "package main\n\nimport \"fmt\"\n\n// greet prints a message.\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n",
			wantCounts: syntaxtree.LineCounts{
				TotalLines:   8,
				SLOC:         3,
				CommentLines: 1,
			},
		},
		{
			name:    "syntax error fails closed",
			code:    "package main\nfunc main( {\n",
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := gosyntax.New().Parse(tc.code)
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
