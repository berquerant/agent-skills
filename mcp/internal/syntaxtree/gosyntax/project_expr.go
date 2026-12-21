package gosyntax

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
)

func (p *projector) projectExprSlice(exprs []ast.Expr) []syntaxtree.Node {
	var out []syntaxtree.Node
	for _, e := range exprs {
		out = append(out, p.projectExpr(e)...)
	}
	return out
}

// projectExpr projects an AST expression into normalized syntaxtree nodes.
// Composite and wrapper expressions are split into helpers to keep cyclomatic
// complexity bounded while ensuring nested calls and hazards cannot hide inside
// dereferences, type assertions, parentheses, or generic index lists.
func (p *projector) projectExpr(expr ast.Expr) []syntaxtree.Node {
	if expr == nil {
		return nil
	}
	if nodes, ok := p.projectCompositeExpr(expr); ok {
		return nodes
	}
	return p.projectWrapperExpr(expr)
}

func (p *projector) projectCompositeExpr(expr ast.Expr) ([]syntaxtree.Node, bool) {
	switch e := expr.(type) {
	case *ast.FuncLit:
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindFunction, p.spanOf(e), syntaxtree.NodeDetail{}, p.projectStmt(e.Body)...),
		}, true
	case *ast.BinaryExpr:
		children := append(p.projectExpr(e.X), p.projectExpr(e.Y)...)
		if e.Op == token.LAND || e.Op == token.LOR {
			return []syntaxtree.Node{
				syntaxtree.NewNode(syntaxtree.KindBranchOp, p.spanOf(e), syntaxtree.NodeDetail{}, children...),
			}, true
		}
		return children, true
	case *ast.CallExpr:
		return p.projectCallExpr(e), true
	case *ast.IndexExpr:
		return p.projectIndexExpr(e), true
	case *ast.IndexListExpr:
		return append(p.projectExpr(e.X), p.projectExprSlice(e.Indices)...), true
	case *ast.CompositeLit:
		return p.projectExprSlice(e.Elts), true
	case *ast.KeyValueExpr:
		return append(p.projectExpr(e.Key), p.projectExpr(e.Value)...), true
	case *ast.SliceExpr:
		out := append(p.projectExpr(e.X), p.projectExpr(e.Low)...)
		out = append(out, p.projectExpr(e.High)...)
		return append(out, p.projectExpr(e.Max)...), true
	default:
		return nil, false
	}
}

func (p *projector) projectWrapperExpr(expr ast.Expr) []syntaxtree.Node {
	switch e := expr.(type) {
	case *ast.UnaryExpr:
		return p.projectExpr(e.X)
	case *ast.ParenExpr:
		return p.projectExpr(e.X)
	case *ast.StarExpr:
		return p.projectExpr(e.X)
	case *ast.TypeAssertExpr:
		return p.projectExpr(e.X)
	case *ast.SelectorExpr:
		return p.projectExpr(e.X)
	default:
		return nil
	}
}

// projectIndexExpr detects 1-based CLI argument references via os.Args[N]
// (ignoring index 0, which holds the program path) and recurses into X and Index.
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

// projectCallExpr normalizes a Go call expression, projects all arguments and
// non-identifier callees (so IIFEs like func(){...}() and chained method calls
// are audited), and maps 0-based flag.Arg(N) calls to 1-based KindParamRef.
func (p *projector) projectCallExpr(call *ast.CallExpr) []syntaxtree.Node {
	qualifier, name, isDyn := p.resolveCallee(call.Fun)
	args := make([]syntaxtree.ArgInfo, 0, len(call.Args))
	var children []syntaxtree.Node
	for _, a := range call.Args {
		args = append(args, extractGoArg(a))
		children = append(children, p.projectExpr(a)...)
	}
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		// Identifier callee has no nested sub-expressions.
	case *ast.SelectorExpr:
		if _, isPkg := fn.X.(*ast.Ident); !isPkg {
			children = append(children, p.projectExpr(fn.X)...)
		}
	default:
		children = append(children, p.projectExpr(call.Fun)...)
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

// resolveCallee extracts (qualifier, name, isDynamic) for call.Fun, resolving
// local package aliases onto their canonical import paths when present.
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

// extractGoArg classifies a Go call argument as static (string/numeric literals
// and predeclared true/false/nil) or dynamic (variables and arbitrary expressions).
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
