package shsyntax

import (
	"strconv"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"mvdan.cc/sh/v3/syntax"
)

func spanOf(n syntax.Node) syntaxtree.Span {
	if n == nil {
		return syntaxtree.Span{}
	}
	return syntaxtree.Span{
		StartLine: int(n.Pos().Line()),
		EndLine:   int(n.End().Line()),
	}
}

func projectStmts(stmts []*syntax.Stmt) []syntaxtree.Node {
	var out []syntaxtree.Node
	for _, s := range stmts {
		out = append(out, projectStmt(s)...)
	}
	return out
}

func projectStmt(s *syntax.Stmt) []syntaxtree.Node {
	if s == nil {
		return nil
	}
	var children []syntaxtree.Node
	if s.Cmd != nil {
		children = append(children, projectCommand(s.Cmd)...)
	}
	for _, r := range s.Redirs {
		children = append(children, projectSubExpressions(r)...)
	}
	if s.Background {
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindAsync, spanOf(s), syntaxtree.NodeDetail{}, children...),
		}
	}
	return children
}

func projectCommand(cmd syntax.Command) []syntaxtree.Node {
	switch x := cmd.(type) {
	case *syntax.FuncDecl:
		return []syntaxtree.Node{projectFuncDecl(x)}
	case *syntax.IfClause:
		return []syntaxtree.Node{projectIfClause(x)}
	case *syntax.ForClause:
		return []syntaxtree.Node{projectForClause(x)}
	case *syntax.WhileClause:
		return []syntaxtree.Node{projectWhileClause(x)}
	case *syntax.CaseClause:
		return []syntaxtree.Node{projectCaseClause(x)}
	case *syntax.TimeClause:
		return projectStmt(x.Stmt)
	case *syntax.Subshell:
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindSubshell, spanOf(x), syntaxtree.NodeDetail{}, projectStmts(x.Stmts)...),
		}
	case *syntax.CoprocClause:
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindAsync, spanOf(x), syntaxtree.NodeDetail{}, projectStmt(x.Stmt)...),
		}
	case *syntax.BinaryCmd:
		return []syntaxtree.Node{projectBinaryCmd(x)}
	case *syntax.CallExpr:
		return projectCallExpr(x)
	case *syntax.Block:
		return projectStmts(x.Stmts)
	default:
		return projectSubExpressions(cmd)
	}
}

func projectFuncDecl(fn *syntax.FuncDecl) syntaxtree.Node {
	return syntaxtree.NewNode(
		syntaxtree.KindFunction,
		spanOf(fn),
		syntaxtree.NodeDetail{},
		projectStmt(fn.Body)...,
	)
}

// projectIfClause projects an if/elif/else chain with each elif as a sibling
// KindBranchArm so chained conditions add branches without deepening nesting.
func projectIfClause(ic *syntax.IfClause) syntaxtree.Node {
	var children []syntaxtree.Node
	children = append(children, projectStmts(ic.Cond)...)
	children = append(children, projectStmts(ic.Then)...)
	for el := ic.Else; el != nil; el = el.Else {
		if len(el.Cond) > 0 {
			armChildren := append(projectStmts(el.Cond), projectStmts(el.Then)...)
			children = append(children, syntaxtree.NewNode(syntaxtree.KindBranchArm, spanOf(el), syntaxtree.NodeDetail{}, armChildren...))
		} else {
			children = append(children, projectStmts(el.Then)...)
		}
	}
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, spanOf(ic), syntaxtree.NodeDetail{}, children...)
}

func projectForClause(fc *syntax.ForClause) syntaxtree.Node {
	var children []syntaxtree.Node
	if fc.Loop != nil {
		children = append(children, projectSubExpressions(fc.Loop)...)
	}
	children = append(children, projectStmts(fc.Do)...)
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, spanOf(fc), syntaxtree.NodeDetail{}, children...)
}

func projectWhileClause(wc *syntax.WhileClause) syntaxtree.Node {
	children := append(projectStmts(wc.Cond), projectStmts(wc.Do)...)
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, spanOf(wc), syntaxtree.NodeDetail{}, children...)
}

func projectCaseClause(cc *syntax.CaseClause) syntaxtree.Node {
	var children []syntaxtree.Node
	if cc.Word != nil {
		children = append(children, projectSubExpressions(cc.Word)...)
	}
	for _, item := range cc.Items {
		var armChildren []syntaxtree.Node
		for _, pat := range item.Patterns {
			armChildren = append(armChildren, projectSubExpressions(pat)...)
		}
		armChildren = append(armChildren, projectStmts(item.Stmts)...)
		children = append(children, syntaxtree.NewNode(
			syntaxtree.KindBranchArm,
			spanOf(item),
			syntaxtree.NodeDetail{},
			armChildren...,
		))
	}
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, spanOf(cc), syntaxtree.NodeDetail{}, children...)
}

// projectBinaryCmd flattens chained pipelines (`a | b | c`) into a single
// KindPipeline node with ordered stages, and maps `&&`/`||` to KindBranchOp.
func projectBinaryCmd(b *syntax.BinaryCmd) syntaxtree.Node {
	if b.Op == syntax.Pipe || b.Op == syntax.PipeAll {
		stages := flattenPipelineStages(b)
		stageNodes := make([]syntaxtree.Node, 0, len(stages))
		for _, st := range stages {
			projected := projectStmt(st)
			if len(projected) == 1 {
				stageNodes = append(stageNodes, projected[0])
			} else {
				stageNodes = append(stageNodes, syntaxtree.NewNode(syntaxtree.KindRoot, spanOf(st), syntaxtree.NodeDetail{}, projected...))
			}
		}
		return syntaxtree.NewNode(
			syntaxtree.KindPipeline,
			spanOf(b),
			syntaxtree.NodeDetail{PipeCount: len(stages) - 1},
			stageNodes...,
		)
	}

	children := append(projectStmt(b.X), projectStmt(b.Y)...)
	if b.Op == syntax.AndStmt || b.Op == syntax.OrStmt {
		return syntaxtree.NewNode(syntaxtree.KindBranchOp, spanOf(b), syntaxtree.NodeDetail{}, children...)
	}
	return syntaxtree.NewNode(syntaxtree.KindRoot, spanOf(b), syntaxtree.NodeDetail{}, children...)
}

// flattenPipelineStages unwinds mvdan.cc/sh's left-associative BinaryCmd pipe
// tree into left-to-right stage order.
func flattenPipelineStages(b *syntax.BinaryCmd) []*syntax.Stmt {
	var rev []*syntax.Stmt
	curr := b
	for {
		rev = append(rev, curr.Y)
		if curr.X != nil {
			if leftBin, ok := curr.X.Cmd.(*syntax.BinaryCmd); ok && (leftBin.Op == syntax.Pipe || leftBin.Op == syntax.PipeAll) {
				curr = leftBin
				continue
			}
		}
		rev = append(rev, curr.X)
		break
	}
	stages := make([]*syntax.Stmt, len(rev))
	for i := range rev {
		stages[i] = rev[len(rev)-1-i]
	}
	return stages
}

func projectCallExpr(call *syntax.CallExpr) []syntaxtree.Node {
	var sub []syntaxtree.Node
	for _, a := range call.Assigns {
		sub = append(sub, projectSubExpressions(a)...)
	}
	if len(call.Args) == 0 {
		return sub
	}
	args := make([]syntaxtree.ArgInfo, 0, len(call.Args)-1)
	for i, w := range call.Args {
		sub = append(sub, projectSubExpressions(w)...)
		if i > 0 {
			args = append(args, syntaxtree.ArgInfo{
				Value:     wordToString(w),
				IsDynamic: wordHasDynamicExpansion(w),
			})
		}
	}
	callNode := syntaxtree.NewNode(
		syntaxtree.KindCall,
		spanOf(call),
		syntaxtree.NodeDetail{
			Call: &syntaxtree.CallDetail{
				Name:            wordToString(call.Args[0]),
				IsDynamicCallee: wordHasDynamicExpansion(call.Args[0]),
				Args:            args,
			},
		},
		sub...,
	)
	return []syntaxtree.Node{callNode}
}

// projectSubExpressions walks embedded shell expansions inside words,
// assignments, and redirections. It returns false at ProcSubst, CmdSubst, and
// ParamExp boundaries and delegates projection explicitly to avoid visiting
// nested constructs twice.
func projectSubExpressions(root syntax.Node) []syntaxtree.Node {
	if root == nil {
		return nil
	}
	var out []syntaxtree.Node
	syntax.Walk(root, func(n syntax.Node) bool {
		if n == nil || n == root {
			return true
		}
		switch x := n.(type) {
		case *syntax.ProcSubst:
			out = append(out, syntaxtree.NewNode(
				syntaxtree.KindConstruct,
				spanOf(x),
				syntaxtree.NodeDetail{
					Construct: &syntaxtree.ConstructDetail{Kind: syntaxtree.ConstructProcessSubst},
				},
				projectStmts(x.Stmts)...,
			))
			return false
		case *syntax.CmdSubst:
			out = append(out, projectStmts(x.Stmts)...)
			return false
		case *syntax.ParamExp:
			out = append(out, projectParamExp(x)...)
			return false
		}
		return true
	})
	return out
}

func projectParamExp(pe *syntax.ParamExp) []syntaxtree.Node {
	if pe.Param == nil {
		return nil
	}
	var out []syntaxtree.Node
	if n, err := strconv.Atoi(pe.Param.Value); err == nil && n > 0 {
		out = append(out, syntaxtree.NewNode(
			syntaxtree.KindParamRef,
			spanOf(pe),
			syntaxtree.NodeDetail{ParamIndex: n},
		))
	}
	if pe.Repl != nil || pe.Excl || pe.Exp != nil {
		op := ""
		if pe.Exp != nil {
			op = pe.Exp.Op.String()
		}
		out = append(out, syntaxtree.NewNode(
			syntaxtree.KindConstruct,
			spanOf(pe),
			syntaxtree.NodeDetail{
				Construct: &syntaxtree.ConstructDetail{
					Kind:       syntaxtree.ConstructParamExpansion,
					Name:       pe.Param.Value,
					Op:         op,
					HasReplace: pe.Repl != nil,
					HasIndir:   pe.Excl,
				},
			},
		))
	}
	out = append(out, projectParamExpSubExprs(pe)...)
	return out
}

func projectParamExpSubExprs(pe *syntax.ParamExp) []syntaxtree.Node {
	var out []syntaxtree.Node
	if pe.Exp != nil && pe.Exp.Word != nil {
		out = append(out, projectSubExpressions(pe.Exp.Word)...)
	}
	if pe.Index != nil {
		out = append(out, projectSubExpressions(pe.Index)...)
	}
	if pe.Repl != nil {
		if pe.Repl.Orig != nil {
			out = append(out, projectSubExpressions(pe.Repl.Orig)...)
		}
		if pe.Repl.With != nil {
			out = append(out, projectSubExpressions(pe.Repl.With)...)
		}
	}
	if pe.Slice != nil {
		if pe.Slice.Offset != nil {
			out = append(out, projectSubExpressions(pe.Slice.Offset)...)
		}
		if pe.Slice.Length != nil {
			out = append(out, projectSubExpressions(pe.Slice.Length)...)
		}
	}
	return out
}

func wordHasDynamicExpansion(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(node syntax.Node) bool {
		if found {
			return false
		}
		switch node.(type) {
		case *syntax.ParamExp, *syntax.CmdSubst, *syntax.ArithmExp, *syntax.ProcSubst:
			found = true
			return false
		}
		return true
	})
	return found
}
