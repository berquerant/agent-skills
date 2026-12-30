package snippet

import (
	"fmt"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"github.com/berquerant/agent-skills/internal/syntaxtree/parsers"
)

type analysisResult struct {
	metrics Metrics
	hazards []Hazard
}

type treeCollector struct {
	lang    string
	metrics Metrics
	hazards []Hazard
}

func analyzeWithLanguage(code, lang string) (analysisResult, error) {
	p, err := parsers.ForLanguage(lang)
	if err != nil {
		return analysisResult{}, err
	}
	return analyzeWithParser(p, lang, code)
}

func analyzeWithParser(p syntaxtree.Parser, lang, code string) (analysisResult, error) {
	tree, err := p.Parse(code)
	if err != nil {
		return analysisResult{}, err
	}
	counts := tree.LineCounts()
	c := &treeCollector{
		lang: lang,
		metrics: Metrics{
			TotalLines:   counts.TotalLines,
			SLOC:         counts.SLOC,
			CommentLines: counts.CommentLines,
		},
	}
	c.walk(tree.Root(), 0)
	return analysisResult{
		metrics: c.metrics,
		hazards: c.hazards,
	}, nil
}

// maxASTWalkDepth caps tree traversal depth to prevent stack exhaustion on deeply nested inputs.
const maxASTWalkDepth = 256

// walk traverses the normalized syntax tree depth-first. Only KindBranchBlock
// and KindSubshell increment nextDepth; sibling arms (KindBranchArm) and inline
// boolean operators (KindBranchOp) add to BranchCount at the current depth.
func (c *treeCollector) walk(n syntaxtree.Node, depth int) {
	if n == nil {
		return
	}
	if depth > maxASTWalkDepth {
		c.addHazard(Hazard{
			Kind:    HazardUnsafeConstruct,
			Line:    n.Span().StartLine,
			Detail:  fmt.Sprintf("AST walk depth exceeded %d; subtree skipped", maxASTWalkDepth),
			HighSev: true,
		})
		return
	}
	if depth > c.metrics.MaxNestingDepth {
		c.metrics.MaxNestingDepth = depth
	}

	nextDepth := c.visitNode(n, depth)
	for _, ch := range n.Children() {
		c.walk(ch, nextDepth)
	}
}

// visitNode updates structural metrics and dispatches construct/call hazard
// checks for n, returning the nesting depth to propagate to n's children.
func (c *treeCollector) visitNode(n syntaxtree.Node, depth int) int {
	switch n.Kind() {
	case syntaxtree.KindFunction:
		c.metrics.FunctionCount++
		if span := n.Span().Lines(); span > c.metrics.MaxFunctionLines {
			c.metrics.MaxFunctionLines = span
		}
	case syntaxtree.KindBranchBlock:
		c.metrics.BranchCount++
		return c.enterDepth(depth + 1)
	case syntaxtree.KindBranchArm, syntaxtree.KindBranchOp:
		c.metrics.BranchCount++
	case syntaxtree.KindSubshell:
		c.metrics.SubshellCount++
		return c.enterDepth(depth + 1)
	case syntaxtree.KindAsync:
		c.metrics.BackgroundCount++
	case syntaxtree.KindTrap:
		c.metrics.TrapCount++
	case syntaxtree.KindPipeline:
		c.inspectPipeline(n)
	case syntaxtree.KindCall:
		c.inspectCall(n)
	case syntaxtree.KindParamRef:
		if idx := n.Detail().ParamIndex; idx > c.metrics.MaxPositionalArg {
			c.metrics.MaxPositionalArg = idx
		}
	case syntaxtree.KindConstruct:
		c.inspectConstruct(n)
	}
	return depth
}

func (c *treeCollector) enterDepth(next int) int {
	if next > c.metrics.MaxNestingDepth {
		c.metrics.MaxNestingDepth = next
	}
	return next
}

func (c *treeCollector) addHazard(h Hazard) {
	c.hazards = append(c.hazards, h)
}
