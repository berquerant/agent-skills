package syntaxtree_test

import (
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/stretchr/testify/assert"
)

func TestSpanLines(t *testing.T) {
	tests := []struct {
		name string
		span syntaxtree.Span
		want int
	}{
		{name: "zero start line", span: syntaxtree.Span{StartLine: 0, EndLine: 5}, want: 0},
		{name: "negative start line", span: syntaxtree.Span{StartLine: -1, EndLine: 3}, want: 0},
		{name: "end before start", span: syntaxtree.Span{StartLine: 4, EndLine: 2}, want: 1},
		{name: "single line", span: syntaxtree.Span{StartLine: 3, EndLine: 3}, want: 1},
		{name: "multi line inclusive", span: syntaxtree.Span{StartLine: 2, EndLine: 6}, want: 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.span.Lines())
		})
	}
}

func TestBasicNodeAndTree(t *testing.T) {
	child := syntaxtree.NewNode(
		syntaxtree.KindCall,
		syntaxtree.Span{StartLine: 2, EndLine: 2},
		syntaxtree.NodeDetail{Call: &syntaxtree.CallDetail{Name: "echo"}},
	)
	root := syntaxtree.NewNode(
		syntaxtree.KindRoot,
		syntaxtree.Span{StartLine: 1, EndLine: 3},
		syntaxtree.NodeDetail{},
		child,
	)
	counts := syntaxtree.LineCounts{TotalLines: 3, SLOC: 2, CommentLines: 1}
	tree := syntaxtree.NewTree(root, counts)

	assert.Equal(t, root, tree.Root())
	assert.Equal(t, counts, tree.LineCounts())
	assert.Equal(t, syntaxtree.KindRoot, tree.Root().Kind())
	assert.Equal(t, syntaxtree.Span{StartLine: 1, EndLine: 3}, tree.Root().Span())
	assert.Equal(t, syntaxtree.NodeDetail{}, tree.Root().Detail())
	assert.Equal(t, []syntaxtree.Node{child}, tree.Root().Children())
}
