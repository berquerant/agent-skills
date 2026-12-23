package pysyntax_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"github.com/berquerant/agent-skills/internal/syntaxtree/pysyntax"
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

func TestProjectControlFlowImportsAndAliases(t *testing.T) {
	code := `import sys as s
import subprocess as sp
from os import system as run_sys

def worker(x):
    if x > 0 and x < 10:
        return [i for i in range(x)]
    elif x == 0:
        return {i: i for i in range(1)}
    else:
        return "ok" if x else "no"

async def fetch():
    try:
        for i in range(2):
            while False:
                pass
    except ValueError:
        pass
    match s.argv[1]:
        case "a":
            run_sys("echo hi")

if __name__ == "__main__":
    f = lambda v: v + 1
    _ = s.argv[0]
    _ = s.argv[2]
    sp.run(["git", "status"], check=True)
    sp.run(args=("ls", f"-{s.argv[1]}"))
`
	tree, err := pysyntax.New().Parse(code)
	require.NoError(t, err)

	nodes := collectNodes(tree.Root())
	counts := countByKind(nodes)

	assert.Equal(t, 3, counts[syntaxtree.KindFunction], "worker + async fetch + lambda")
	assert.Equal(t, 1, counts[syntaxtree.KindAsync], "async def fetch")
	assert.Equal(t, 7, counts[syntaxtree.KindBranchBlock], "if, list comp, dict comp, try, for, while, match (main guard unwrapped)")
	assert.Equal(t, 3, counts[syntaxtree.KindBranchArm], "elif, except, case")
	assert.Equal(t, 2, counts[syntaxtree.KindBranchOp], "and + conditional expr")

	var imports []string
	var paramRefs []int
	var calls []syntaxtree.CallDetail
	for _, n := range nodes {
		if n.Kind() == syntaxtree.KindConstruct && n.Detail().Construct != nil {
			imports = append(imports, n.Detail().Construct.Name)
		}
		if n.Kind() == syntaxtree.KindParamRef {
			paramRefs = append(paramRefs, n.Detail().ParamIndex)
		}
		if n.Kind() == syntaxtree.KindCall && n.Detail().Call != nil {
			calls = append(calls, *n.Detail().Call)
		}
	}

	assert.Equal(t, []string{"sys", "subprocess", "os"}, imports)
	assert.Equal(t, []int{1, 2, 1}, paramRefs, "s.argv[1], s.argv[2], s.argv[1] ignoring s.argv[0]")

	var spRuns []syntaxtree.CallDetail
	var osSys *syntaxtree.CallDetail
	for i := range calls {
		c := calls[i]
		if c.Qualifier == "subprocess" && c.Name == "run" {
			spRuns = append(spRuns, c)
		}
		if c.Qualifier == "os" && c.Name == "system" {
			osSys = &c
		}
	}

	require.NotNil(t, osSys)
	assert.Equal(t, []syntaxtree.ArgInfo{{Value: "echo hi", IsDynamic: false}}, osSys.Args)

	require.Len(t, spRuns, 2)
	assert.Equal(t, []syntaxtree.ArgInfo{
		{Value: "git", IsDynamic: false},
		{Value: "status", IsDynamic: false},
		{Value: "True", Keyword: "check", IsDynamic: false},
	}, spRuns[0].Args)
	require.Len(t, spRuns[1].Args, 2)
	assert.Equal(t, syntaxtree.ArgInfo{Value: "ls", IsDynamic: false}, spRuns[1].Args[0])
	assert.True(t, spRuns[1].Args[1].IsDynamic, "f-string with interpolation should be dynamic")
}

func TestProjectMainGuardWithElseAndDynamicCallee(t *testing.T) {
	tests := []struct {
		name             string
		code             string
		wantBranchBlocks int
		wantDynCallee    bool
	}{
		{
			name:             "top-level main guard without else is unwrapped",
			code:             "if '__main__' == __name__:\n    print(r'''raw''')\n",
			wantBranchBlocks: 0,
		},
		{
			name:             "top-level main guard with else keeps branch block",
			code:             "if __name__ == '__main__':\n    print(1)\nelse:\n    print(2)\n",
			wantBranchBlocks: 1,
		},
		{
			name:             "lambda IIFE produces dynamic callee",
			code:             "(lambda x: x)(1.5)\n",
			wantBranchBlocks: 0,
			wantDynCallee:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := pysyntax.New().Parse(tc.code)
			require.NoError(t, err)
			nodes := collectNodes(tree.Root())
			counts := countByKind(nodes)
			assert.Equal(t, tc.wantBranchBlocks, counts[syntaxtree.KindBranchBlock])

			gotDyn := false
			for _, n := range nodes {
				if n.Kind() == syntaxtree.KindCall && n.Detail().Call != nil && n.Detail().Call.IsDynamicCallee {
					gotDyn = true
				}
			}
			assert.Equal(t, tc.wantDynCallee, gotDyn)
		})
	}
}
