package snippet

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type astCollector struct {
	metrics Metrics
	hazards []Hazard
}

func analyzeAST(in shellAnalyzeInput) (analysisResult, error) {
	variant := resolveLangVariant(in.lang)
	parser := syntax.NewParser(syntax.KeepComments(true), syntax.Variant(variant))
	file, err := parser.Parse(strings.NewReader(in.code), "snippet")
	if err != nil {
		return analysisResult{}, err
	}

	c := &astCollector{
		metrics: Metrics{
			TotalLines:   in.counts.total,
			SLOC:         in.counts.sloc,
			CommentLines: in.counts.comments,
		},
	}
	c.walkFile(file, 0)
	return analysisResult{
		metrics: c.metrics,
		hazards: c.hazards,
	}, nil
}

func resolveLangVariant(lang string) syntax.LangVariant {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "sh", "posix":
		return syntax.LangPOSIX
	case "mksh":
		return syntax.LangMirBSDKorn
	default:
		return syntax.LangBash
	}
}

func (c *astCollector) walkFile(node syntax.Node, depth int) {
	if node == nil {
		return
	}
	if depth > c.metrics.MaxNestingDepth {
		c.metrics.MaxNestingDepth = depth
	}

	syntax.Walk(node, func(n syntax.Node) bool {
		if n == nil || n == node {
			return true
		}
		return c.inspectNode(n, depth)
	})
}

func (c *astCollector) inspectNode(n syntax.Node, depth int) bool {
	switch x := n.(type) {
	case *syntax.Stmt:
		if x.Background {
			c.metrics.BackgroundCount++
		}
	case *syntax.FuncDecl:
		c.recordFunction(x, depth)
		return false
	case *syntax.IfClause:
		c.recordIfClause(x, depth)
		return false
	case *syntax.ForClause, *syntax.WhileClause, *syntax.CaseClause:
		c.metrics.BranchCount++
		c.walkChildrenAtDepth(x, depth+1)
		return false
	case *syntax.Subshell:
		c.metrics.SubshellCount++
		c.walkChildrenAtDepth(x, depth+1)
		return false
	case *syntax.CoprocClause:
		c.metrics.BackgroundCount++
		c.walkChildrenAtDepth(x, depth+1)
		return false
	case *syntax.BinaryCmd:
		return c.inspectBinaryCmd(x, depth)
	case *syntax.CallExpr:
		c.inspectCallExpr(x)
	case *syntax.ProcSubst:
		c.addHazard(Hazard{
			Kind:   HazardProcessSubstitution,
			Line:   int(x.Pos().Line()),
			Detail: "process substitution <(...) or >(...)",
		})
	case *syntax.ParamExp:
		c.inspectParamExp(x)
	}
	return true
}

func (c *astCollector) walkChildrenAtDepth(compound syntax.Node, nextDepth int) {
	if nextDepth > c.metrics.MaxNestingDepth {
		c.metrics.MaxNestingDepth = nextDepth
	}
	switch x := compound.(type) {
	case *syntax.ForClause:
		for _, s := range x.Do {
			c.walkFile(s, nextDepth)
		}
	case *syntax.WhileClause:
		for _, s := range x.Do {
			c.walkFile(s, nextDepth)
		}
	case *syntax.CaseClause:
		for _, item := range x.Items {
			c.metrics.BranchCount++
			for _, s := range item.Stmts {
				c.walkFile(s, nextDepth)
			}
		}
	case *syntax.Subshell:
		for _, s := range x.Stmts {
			c.walkFile(s, nextDepth)
		}
	case *syntax.CoprocClause:
		c.walkFile(x.Stmt, nextDepth)
	}
}

func (c *astCollector) recordFunction(fn *syntax.FuncDecl, depth int) {
	c.metrics.FunctionCount++
	span := int(fn.End().Line()) - int(fn.Pos().Line()) + 1
	if span > c.metrics.MaxFunctionLines {
		c.metrics.MaxFunctionLines = span
	}
	c.walkFile(fn.Body, depth)
}

func (c *astCollector) recordIfClause(ic *syntax.IfClause, depth int) {
	c.metrics.BranchCount++
	nextDepth := depth + 1
	if nextDepth > c.metrics.MaxNestingDepth {
		c.metrics.MaxNestingDepth = nextDepth
	}
	for _, s := range ic.Cond {
		c.walkFile(s, depth)
	}
	for _, s := range ic.Then {
		c.walkFile(s, nextDepth)
	}
	if ic.Else != nil {
		if len(ic.Else.Cond) > 0 {
			c.recordIfClause(ic.Else, depth)
		} else {
			for _, s := range ic.Else.Then {
				c.walkFile(s, nextDepth)
			}
		}
	}
}

func (c *astCollector) addHazard(h Hazard) {
	c.hazards = append(c.hazards, h)
}
