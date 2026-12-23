package gosyntax_test

import (
	"testing"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"github.com/berquerant/agent-skills/internal/syntaxtree/gosyntax"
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

func TestProjectControlFlowAndDeclarations(t *testing.T) {
	code := `package main

import (
	"flag"
	"os"
	ex "os/exec"
)

var globalVal = helper("init")

func helper(arg string) string {
	return arg
}

func main() {
	ch := make(chan int, 1)
	if len(os.Args) > 1 && os.Args[1] != "" {
		ch <- 1
	} else if len(os.Args) == 0 || false {
		_ = flag.Arg(0)
	} else {
		defer helper("done")
	}
	for i := 0; i < 1; i++ {
		_ = i
	}
	for range []int{1} {
		break
	}
	switch x := 1; x {
	case 1:
		_ = ex.Command("echo", "ok")
	default:
	}
	var anyVal any = 1
	switch v := anyVal.(type) {
	case int:
		_ = v
	}
	select {
	case v := <-ch:
		_ = v
	default:
	}
	go func() {
		_ = helper("async")
	}()
	_ = os.Args[0]
}
`
	tree, err := gosyntax.New().Parse(code)
	require.NoError(t, err)

	nodes := collectNodes(tree.Root())
	counts := countByKind(nodes)

	assert.Equal(t, 2, counts[syntaxtree.KindFunction], "helper + func lit (main excluded)")
	assert.Equal(t, 1, counts[syntaxtree.KindAsync], "go stmt")
	assert.Equal(t, 6, counts[syntaxtree.KindBranchBlock], "if, for, range, switch, type switch, select")
	assert.Equal(t, 6, counts[syntaxtree.KindBranchArm], "else-if, 2 switch cases, 1 type case, 2 select cases")
	assert.Equal(t, 2, counts[syntaxtree.KindBranchOp], "&& and ||")

	var imports []string
	var paramRefs []int
	var execCalls []syntaxtree.CallDetail
	for _, n := range nodes {
		if n.Kind() == syntaxtree.KindConstruct && n.Detail().Construct != nil {
			imports = append(imports, n.Detail().Construct.Name)
		}
		if n.Kind() == syntaxtree.KindParamRef {
			paramRefs = append(paramRefs, n.Detail().ParamIndex)
		}
		if n.Kind() == syntaxtree.KindCall && n.Detail().Call != nil && n.Detail().Call.Qualifier == "os/exec" {
			execCalls = append(execCalls, *n.Detail().Call)
		}
	}

	assert.Equal(t, []string{"flag", "os", "os/exec"}, imports)
	assert.Equal(t, []int{1, 1}, paramRefs, "os.Args[1] and flag.Arg(0), ignoring os.Args[0]")
	require.Len(t, execCalls, 1)
	assert.Equal(t, "Command", execCalls[0].Name)
	assert.False(t, execCalls[0].IsDynamicCallee)
	assert.Equal(t, []syntaxtree.ArgInfo{
		{Value: "echo", IsDynamic: false},
		{Value: "ok", IsDynamic: false},
	}, execCalls[0].Args)
}

func TestProjectExpressionsAndCallDetails(t *testing.T) {
	code := `package main

func generic[T any](x T) T { return x }

func main() {
	xs := []int{1, 2, 3}
	_ = xs[0:2:3]
	m := map[string]int{"k": 1}
	_ = m["k"]
	p := &xs
	_ = (*p)
	var a any = 1
	_ = a.(int)
	_ = generic[int](1)
	fn := func(s string) int { return len(s) }
	_ = fn("lit")
	_ = (func() int { return 1 })()
	_ = make([]int, 1, 2)
	var v string
	_ = helper2("a", 42, true, nil, v, 1+2)
}

func helper2(a string, b int, c bool, d any, e string, f int) int { return b + f }
`
	tree, err := gosyntax.New().Parse(code)
	require.NoError(t, err)

	nodes := collectNodes(tree.Root())
	var helper2Call *syntaxtree.CallDetail
	hasDynCallee := false
	for _, n := range nodes {
		if n.Kind() != syntaxtree.KindCall || n.Detail().Call == nil {
			continue
		}
		c := n.Detail().Call
		if c.IsDynamicCallee {
			hasDynCallee = true
		}
		if c.Name == "helper2" {
			copied := *c
			helper2Call = &copied
		}
	}

	assert.True(t, hasDynCallee, "IIFE callee should be marked dynamic")
	require.NotNil(t, helper2Call)
	require.Len(t, helper2Call.Args, 6)
	assert.Equal(t, syntaxtree.ArgInfo{Value: "a", IsDynamic: false}, helper2Call.Args[0])
	assert.Equal(t, syntaxtree.ArgInfo{Value: "42", IsDynamic: false}, helper2Call.Args[1])
	assert.Equal(t, syntaxtree.ArgInfo{Value: "true", IsDynamic: false}, helper2Call.Args[2])
	assert.Equal(t, syntaxtree.ArgInfo{Value: "nil", IsDynamic: false}, helper2Call.Args[3])
	assert.True(t, helper2Call.Args[4].IsDynamic)
	assert.True(t, helper2Call.Args[5].IsDynamic)
}
