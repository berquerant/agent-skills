package shsyntax_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"github.com/berquerant/agent-skills/internal/syntaxtree/shsyntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func collectNodes(root syntaxtree.Node) []syntaxtree.Node {
	var out []syntaxtree.Node
	var walk func(n syntaxtree.Node)
	walk = func(n syntaxtree.Node) {
		out = append(out, n)
		for _, ch := range n.Children() {
			walk(ch)
		}
	}
	walk(root)
	return out
}

func countByKind(nodes []syntaxtree.Node) map[syntaxtree.NodeKind]int {
	counts := make(map[syntaxtree.NodeKind]int)
	for _, n := range nodes {
		counts[n.Kind()]++
	}
	return counts
}

func TestProjectControlFlowPipelinesAndAsync(t *testing.T) {
	code := `helper() {
  echo "$1"
}

if true; then
  echo a | grep a | wc -l
elif false; then
  (echo subshell)
else
  { echo block; }
fi

for x in 1 2; do
  echo "$x"
done

while false; do
  sleep 1
done

case "$1" in
  a) echo A ;;
  *) echo other ;;
esac

true && echo yes || echo no
sleep 1 &
coproc { echo bg; }
`
	tree, err := shsyntax.New("bash").Parse(code)
	require.NoError(t, err)

	nodes := collectNodes(tree.Root())
	counts := countByKind(nodes)

	assert.Equal(t, 1, counts[syntaxtree.KindFunction], "helper()")
	assert.Equal(t, 1, counts[syntaxtree.KindSubshell], "(echo subshell)")
	assert.Equal(t, 2, counts[syntaxtree.KindAsync], "background & and coproc")
	assert.Equal(t, 4, counts[syntaxtree.KindBranchBlock], "if, for, while, case")
	assert.Equal(t, 3, counts[syntaxtree.KindBranchArm], "1 elif + 2 case items")
	assert.Equal(t, 2, counts[syntaxtree.KindBranchOp], "&& and ||")
	assert.Equal(t, 1, counts[syntaxtree.KindPipeline], "a | b | c flattened into one pipeline")

	var pipeCount int
	var stageNames []string
	for _, n := range nodes {
		if n.Kind() == syntaxtree.KindPipeline {
			pipeCount = n.Detail().PipeCount
			for _, st := range n.Children() {
				if st.Kind() == syntaxtree.KindCall && st.Detail().Call != nil {
					stageNames = append(stageNames, st.Detail().Call.Name)
				}
			}
		}
	}
	assert.Equal(t, 2, pipeCount)
	assert.Equal(t, []string{"echo", "grep", "wc"}, stageNames)
}

func TestProjectExpansionsSubExprsAndDynamicCalls(t *testing.T) {
	code := `val="$(printf '%s' "$2")"
diff <(echo a) <(echo b)
echo "${val//a/b}" "${!ref}" "${val:-$(echo fallback)}"
"$cmd" "static" "$arg"
`
	tree, err := shsyntax.New("bash").Parse(code)
	require.NoError(t, err)

	nodes := collectNodes(tree.Root())

	var paramRefs []int
	var procSubstCount int
	var paramExps []syntaxtree.ConstructDetail
	var dynCall *syntaxtree.CallDetail

	for _, n := range nodes {
		switch n.Kind() {
		case syntaxtree.KindParamRef:
			paramRefs = append(paramRefs, n.Detail().ParamIndex)
		case syntaxtree.KindConstruct:
			c := n.Detail().Construct
			if c == nil {
				continue
			}
			switch c.Kind {
			case syntaxtree.ConstructProcessSubst:
				procSubstCount++
			case syntaxtree.ConstructParamExpansion:
				paramExps = append(paramExps, *c)
			}
		case syntaxtree.KindCall:
			c := n.Detail().Call
			if c != nil && c.IsDynamicCallee {
				copied := *c
				dynCall = &copied
			}
		}
	}

	assert.Equal(t, []int{2}, paramRefs)
	assert.Equal(t, 2, procSubstCount, "two process substitutions <(...)")
	require.Len(t, paramExps, 3)
	assert.True(t, paramExps[0].HasReplace, "${val//a/b}")
	assert.True(t, paramExps[1].HasIndir, "${!ref}")
	assert.Equal(t, ":-", paramExps[2].Op, "${val:-$(echo fallback)}")

	require.NotNil(t, dynCall)
	require.Len(t, dynCall.Args, 2)
	assert.Equal(t, syntaxtree.ArgInfo{Value: "static", IsDynamic: false}, dynCall.Args[0])
	assert.True(t, dynCall.Args[1].IsDynamic)
}
