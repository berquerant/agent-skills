package gosyntax

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
)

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
		return p.projectExprSlice(s.Rhs)
	case *ast.ReturnStmt:
		return p.projectExprSlice(s.Results)
	case *ast.DeclStmt:
		return p.projectDecl(s.Decl)
	case *ast.LabeledStmt:
		return p.projectStmt(s.Stmt)
	case *ast.SendStmt:
		return append(p.projectExpr(s.Chan), p.projectExpr(s.Value)...)
	default:
		return nil
	}
}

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
	children := append(p.projectExpr(rs.X), p.projectStmt(rs.Body)...)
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

func (p *projector) projectExprSlice(exprs []ast.Expr) []syntaxtree.Node {
	var out []syntaxtree.Node
	for _, e := range exprs {
		out = append(out, p.projectExpr(e)...)
	}
	return out
}

func (p *projector) projectExpr(expr ast.Expr) []syntaxtree.Node {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.FuncLit:
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindFunction, p.spanOf(e), syntaxtree.NodeDetail{}, p.projectStmt(e.Body)...),
		}
	case *ast.BinaryExpr:
		children := append(p.projectExpr(e.X), p.projectExpr(e.Y)...)
		if e.Op == token.LAND || e.Op == token.LOR {
			return []syntaxtree.Node{
				syntaxtree.NewNode(syntaxtree.KindBranchOp, p.spanOf(e), syntaxtree.NodeDetail{}, children...),
			}
		}
		return children
	case *ast.CallExpr:
		return p.projectCallExpr(e)
	case *ast.IndexExpr:
		return p.projectIndexExpr(e)
	case *ast.UnaryExpr:
		return p.projectExpr(e.X)
	case *ast.ParenExpr:
		return p.projectExpr(e.X)
	case *ast.CompositeLit:
		return p.projectExprSlice(e.Elts)
	case *ast.KeyValueExpr:
		return append(p.projectExpr(e.Key), p.projectExpr(e.Value)...)
	case *ast.SliceExpr:
		return append(append(p.projectExpr(e.X), p.projectExpr(e.Low)...), p.projectExpr(e.High)...)
	case *ast.SelectorExpr:
		return p.projectExpr(e.X)
	default:
		return nil
	}
}

func (p *projector) projectIndexExpr(ix *ast.IndexExpr) []syntaxtree.Node {
	var out []syntaxtree.Node
	if sel, ok := ix.X.(*ast.SelectorExpr); ok {
		if pkgIdent, ok := sel.X.(*ast.Ident); ok && p.importAliases[pkgIdent.Name] == "os" && sel.Sel.Name == "Args" {
			if idx, ok := parseIntLit(ix.Index); ok && idx > 0 {
				out = append(out, syntaxtree.NewNode(syntaxtree.KindParamRef, p.spanOf(ix), syntaxtree.NodeDetail{ParamIndex: idx}))
			}
		}
	}
	out = append(out, p.projectExpr(ix.X)...)
	out = append(out, p.projectExpr(ix.Index)...)
	return out
}

func (p *projector) projectCallExpr(call *ast.CallExpr) []syntaxtree.Node {
	qualifier, name, isDyn := p.resolveCallee(call.Fun)
	args := make([]syntaxtree.ArgInfo, 0, len(call.Args))
	var children []syntaxtree.Node
	for _, a := range call.Args {
		args = append(args, extractGoArg(a))
		children = append(children, p.projectExpr(a)...)
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if _, isPkg := sel.X.(*ast.Ident); !isPkg {
			children = append(children, p.projectExpr(sel.X)...)
		}
	}

	if qualifier == "flag" && name == "Arg" && len(call.Args) == 1 {
		if idx, ok := parseIntLit(call.Args[0]); ok && idx >= 0 {
			children = append(children, syntaxtree.NewNode(syntaxtree.KindParamRef, p.spanOf(call), syntaxtree.NodeDetail{ParamIndex: idx + 1}))
		}
	}

	callNode := syntaxtree.NewNode(
		syntaxtree.KindCall,
		p.spanOf(call),
		syntaxtree.NodeDetail{
			Call: &syntaxtree.CallDetail{
				Name:            name,
				Qualifier:       qualifier,
				IsDynamicCallee: isDyn,
				Args:            args,
			},
		},
		children...,
	)
	return []syntaxtree.Node{callNode}
}

func (p *projector) resolveCallee(fun ast.Expr) (string, string, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		return "", f.Name, false
	case *ast.SelectorExpr:
		if ident, ok := f.X.(*ast.Ident); ok {
			if importPath, ok := p.importAliases[ident.Name]; ok {
				return importPath, f.Sel.Name, false
			}
			return ident.Name, f.Sel.Name, false
		}
		return "", f.Sel.Name, false
	default:
		return "", fmt.Sprintf("%T", fun), true
	}
}

func extractGoArg(expr ast.Expr) syntaxtree.ArgInfo {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			if unquoted, err := strconv.Unquote(e.Value); err == nil {
				return syntaxtree.ArgInfo{Value: unquoted, IsDynamic: false}
			}
		}
		return syntaxtree.ArgInfo{Value: e.Value, IsDynamic: false}
	case *ast.Ident:
		if e.Name == "true" || e.Name == "false" || e.Name == "nil" {
			return syntaxtree.ArgInfo{Value: e.Name, IsDynamic: false}
		}
		return syntaxtree.ArgInfo{Value: e.Name, IsDynamic: true}
	default:
		return syntaxtree.ArgInfo{Value: fmt.Sprintf("<%T>", expr), IsDynamic: true}
	}
}

func parseIntLit(expr ast.Expr) (int, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	n, err := strconv.Atoi(lit.Value)
	if err != nil {
		return 0, false
	}
	return n, true
}
