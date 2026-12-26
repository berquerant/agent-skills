package gosyntax

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
)

// projector walks a parsed go/ast.File and emits immutable syntaxtree.Node
// trees with import aliases resolved to canonical package paths.
type projector struct {
	fset          *token.FileSet
	importAliases map[string]string
}

func (p *projector) spanOf(n ast.Node) syntaxtree.Span {
	if n == nil || !n.Pos().IsValid() {
		return syntaxtree.Span{}
	}
	return syntaxtree.Span{
		StartLine: p.fset.Position(n.Pos()).Line,
		EndLine:   p.fset.Position(n.End()).Line,
	}
}

// projectFile emits ConstructImport nodes for all imports before walking
// top-level declarations so unsafe/CGo/plugin imports are audited regardless
// of whether any symbol from them is referenced.
func (p *projector) projectFile(file *ast.File) []syntaxtree.Node {
	var out []syntaxtree.Node
	for _, imp := range file.Imports {
		if pathStr, err := strconv.Unquote(imp.Path.Value); err == nil {
			out = append(out, syntaxtree.NewNode(
				syntaxtree.KindConstruct,
				p.spanOf(imp),
				syntaxtree.NodeDetail{
					Construct: &syntaxtree.ConstructDetail{
						Kind: syntaxtree.ConstructImport,
						Name: pathStr,
					},
				},
			))
		}
	}
	for _, decl := range file.Decls {
		out = append(out, p.projectDecl(decl)...)
	}
	return out
}

func (p *projector) projectDecl(decl ast.Decl) []syntaxtree.Node {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return p.projectFuncDecl(d)
	case *ast.GenDecl:
		return p.projectGenDecl(d)
	default:
		return nil
	}
}

func (p *projector) projectFuncDecl(fn *ast.FuncDecl) []syntaxtree.Node {
	if fn.Body == nil {
		return nil
	}
	bodyNodes := p.projectStmts(fn.Body.List)
	// Treat func main() as the mandatory Go top-level entrypoint rather than a helper function.
	if fn.Recv == nil && fn.Name != nil && fn.Name.Name == "main" {
		return bodyNodes
	}
	return []syntaxtree.Node{
		syntaxtree.NewNode(syntaxtree.KindFunction, p.spanOf(fn), syntaxtree.NodeDetail{}, bodyNodes...),
	}
}

func (p *projector) projectGenDecl(gd *ast.GenDecl) []syntaxtree.Node {
	if gd.Tok == token.IMPORT {
		return nil
	}
	var out []syntaxtree.Node
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, v := range vs.Values {
			out = append(out, p.projectExpr(v)...)
		}
	}
	return out
}

func (p *projector) projectStmts(stmts []ast.Stmt) []syntaxtree.Node {
	var out []syntaxtree.Node
	for _, s := range stmts {
		out = append(out, p.projectStmt(s)...)
	}
	return out
}

func (p *projector) projectStmt(stmt ast.Stmt) []syntaxtree.Node {
	if stmt == nil {
		return nil
	}
	if nodes, ok := p.projectControlStmt(stmt); ok {
		return nodes
	}
	return p.projectSimpleStmt(stmt)
}

func (p *projector) projectControlStmt(stmt ast.Stmt) ([]syntaxtree.Node, bool) {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		return p.projectStmts(s.List), true
	case *ast.IfStmt:
		return []syntaxtree.Node{p.projectIfStmt(s)}, true
	case *ast.ForStmt:
		return []syntaxtree.Node{p.projectForStmt(s)}, true
	case *ast.RangeStmt:
		return []syntaxtree.Node{p.projectRangeStmt(s)}, true
	case *ast.SwitchStmt:
		return []syntaxtree.Node{p.projectSwitchStmt(s)}, true
	case *ast.TypeSwitchStmt:
		return []syntaxtree.Node{p.projectTypeSwitchStmt(s)}, true
	case *ast.SelectStmt:
		return []syntaxtree.Node{p.projectSelectStmt(s)}, true
	case *ast.GoStmt:
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindAsync, p.spanOf(s), syntaxtree.NodeDetail{}, p.projectExpr(s.Call)...),
		}, true
	default:
		return nil, false
	}
}

func (p *projector) projectSimpleStmt(stmt ast.Stmt) []syntaxtree.Node {
	switch s := stmt.(type) {
	case *ast.DeferStmt:
		return p.projectExpr(s.Call)
	case *ast.ExprStmt:
		return p.projectExpr(s.X)
	case *ast.AssignStmt:
		return append(p.projectExprSlice(s.Lhs), p.projectExprSlice(s.Rhs)...)
	case *ast.ReturnStmt:
		return p.projectExprSlice(s.Results)
	case *ast.DeclStmt:
		return p.projectDecl(s.Decl)
	case *ast.LabeledStmt:
		return p.projectStmt(s.Stmt)
	case *ast.SendStmt:
		return append(p.projectExpr(s.Chan), p.projectExpr(s.Value)...)
	case *ast.IncDecStmt:
		return p.projectExpr(s.X)
	default:
		return nil
	}
}

// projectIfStmt flattens else-if chains into KindBranchArm siblings under the
// root KindBranchBlock so chained conditions add branches without artificially
// deepening nesting depth.
func (p *projector) projectIfStmt(is *ast.IfStmt) syntaxtree.Node {
	var children []syntaxtree.Node
	children = append(children, p.projectStmt(is.Init)...)
	children = append(children, p.projectExpr(is.Cond)...)
	children = append(children, p.projectStmt(is.Body)...)
	for el := is.Else; el != nil; {
		switch next := el.(type) {
		case *ast.IfStmt:
			var arm []syntaxtree.Node
			arm = append(arm, p.projectStmt(next.Init)...)
			arm = append(arm, p.projectExpr(next.Cond)...)
			arm = append(arm, p.projectStmt(next.Body)...)
			children = append(children, syntaxtree.NewNode(syntaxtree.KindBranchArm, p.spanOf(next), syntaxtree.NodeDetail{}, arm...))
			el = next.Else
		default:
			children = append(children, p.projectStmt(next)...)
			el = nil
		}
	}
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(is), syntaxtree.NodeDetail{}, children...)
}

func (p *projector) projectForStmt(fs *ast.ForStmt) syntaxtree.Node {
	var children []syntaxtree.Node
	children = append(children, p.projectStmt(fs.Init)...)
	children = append(children, p.projectExpr(fs.Cond)...)
	children = append(children, p.projectStmt(fs.Post)...)
	children = append(children, p.projectStmt(fs.Body)...)
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(fs), syntaxtree.NodeDetail{}, children...)
}

func (p *projector) projectRangeStmt(rs *ast.RangeStmt) syntaxtree.Node {
	var children []syntaxtree.Node
	children = append(children, p.projectExpr(rs.Key)...)
	children = append(children, p.projectExpr(rs.Value)...)
	children = append(children, p.projectExpr(rs.X)...)
	children = append(children, p.projectStmt(rs.Body)...)
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(rs), syntaxtree.NodeDetail{}, children...)
}

func (p *projector) projectSwitchStmt(ss *ast.SwitchStmt) syntaxtree.Node {
	var children []syntaxtree.Node
	children = append(children, p.projectStmt(ss.Init)...)
	children = append(children, p.projectExpr(ss.Tag)...)
	children = append(children, p.projectCaseBody(ss.Body)...)
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(ss), syntaxtree.NodeDetail{}, children...)
}

func (p *projector) projectTypeSwitchStmt(ts *ast.TypeSwitchStmt) syntaxtree.Node {
	var children []syntaxtree.Node
	children = append(children, p.projectStmt(ts.Init)...)
	children = append(children, p.projectStmt(ts.Assign)...)
	children = append(children, p.projectCaseBody(ts.Body)...)
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(ts), syntaxtree.NodeDetail{}, children...)
}

// projectSelectStmt projects each communication clause as a sibling
// KindBranchArm under a single KindBranchBlock.
func (p *projector) projectSelectStmt(ss *ast.SelectStmt) syntaxtree.Node {
	var children []syntaxtree.Node
	if ss.Body != nil {
		for _, stmt := range ss.Body.List {
			cc, ok := stmt.(*ast.CommClause)
			if !ok {
				continue
			}
			arm := append(p.projectStmt(cc.Comm), p.projectStmts(cc.Body)...)
			children = append(children, syntaxtree.NewNode(syntaxtree.KindBranchArm, p.spanOf(cc), syntaxtree.NodeDetail{}, arm...))
		}
	}
	return syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(ss), syntaxtree.NodeDetail{}, children...)
}

func (p *projector) projectCaseBody(body *ast.BlockStmt) []syntaxtree.Node {
	if body == nil {
		return nil
	}
	var out []syntaxtree.Node
	for _, stmt := range body.List {
		cc, ok := stmt.(*ast.CaseClause)
		if !ok {
			continue
		}
		arm := append(p.projectExprSlice(cc.List), p.projectStmts(cc.Body)...)
		out = append(out, syntaxtree.NewNode(syntaxtree.KindBranchArm, p.spanOf(cc), syntaxtree.NodeDetail{}, arm...))
	}
	return out
}
