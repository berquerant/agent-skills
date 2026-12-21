package pysyntax

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/set"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/odvcencio/gotreesitter"
	pygrammar "github.com/odvcencio/gotreesitter/grammars/python"
)

// Parser parses Python source code via gotreesitter/grammars/python into syntaxtree.Tree values.
type Parser struct{}

// New constructs a Python syntaxtree.Parser backed by gotreesitter.
func New() *Parser {
	return &Parser{}
}

// Parse parses Python source code into an immutable syntaxtree.Tree.
// Any parse error or CST ERROR/MISSING node returns an error immediately, and all
// underlying gotreesitter tree memory is released before Parse returns.
func (p *Parser) Parse(code string) (syntaxtree.Tree, error) {
	lang := pygrammar.Language()
	src := []byte(code)
	parser := gotreesitter.NewParser(lang)
	tree, err := parser.Parse(src)
	if err != nil {
		return nil, err
	}
	defer tree.Release()

	root := tree.RootNode()
	if root == nil {
		return nil, fmt.Errorf("python parser returned empty syntax tree")
	}
	if root.HasErrorOrMissing() {
		line := findFirstErrorLine(root)
		return nil, fmt.Errorf("python syntax error at line %d", line)
	}

	counts := countPythonLines(root, lang, code)
	proj := &projector{
		lang:          lang,
		src:           src,
		moduleAliases: map[string]string{},
		symbolAliases: map[string]qualifiedSymbol{},
	}
	proj.collectImports(root)
	children := proj.projectTopLevel(root)
	stRoot := syntaxtree.NewNode(
		syntaxtree.KindRoot,
		syntaxtree.Span{StartLine: 1, EndLine: max(1, counts.TotalLines)},
		syntaxtree.NodeDetail{},
		children...,
	)
	return syntaxtree.NewTree(stRoot, counts), nil
}

// findFirstErrorLine descends into the CST to locate the earliest ERROR or
// MISSING node and returns its 1-based source line number.
func findFirstErrorLine(n *gotreesitter.Node) int {
	if n == nil {
		return 1
	}
	if n.IsError() || n.IsMissing() {
		return int(n.StartPoint().Row) + 1
	}
	for _, ch := range n.Children() {
		if ch != nil && ch.HasErrorOrMissing() {
			return findFirstErrorLine(ch)
		}
	}
	return int(n.StartPoint().Row) + 1
}

// countPythonLines computes TotalLines, SLOC, and CommentLines using the parsed
// Python CST so '#' inside multi-line strings stays SLOC while comment-only
// lines and standalone docstrings count as CommentLines.
func countPythonLines(root *gotreesitter.Node, lang *gotreesitter.Language, code string) syntaxtree.LineCounts {
	normalized := strings.ReplaceAll(code, "\r\n", "\n")
	trimmed := strings.TrimRight(normalized, "\n")
	if strings.TrimSpace(trimmed) == "" {
		return syntaxtree.LineCounts{}
	}
	lines := strings.Split(trimmed, "\n")
	commentRows := set.New[int]()
	collectPythonCommentRows(root, lang, lines, commentRows)

	sloc := 0
	comments := 0
	for row, raw := range lines {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if commentRows.Has(row) {
			comments++
			continue
		}
		sloc++
	}
	return syntaxtree.LineCounts{
		TotalLines:   len(lines),
		SLOC:         sloc,
		CommentLines: comments,
	}
}

// collectPythonCommentRows records 0-based row indices occupied solely by CST
// comment nodes (verified by whitespace-only prefix before StartPoint().Column)
// or standalone docstring string nodes.
func collectPythonCommentRows(n *gotreesitter.Node, lang *gotreesitter.Language, lines []string, commentRows set.Set[int]) {
	if n == nil {
		return
	}
	switch n.Type(lang) {
	case "comment":
		row := int(n.StartPoint().Row)
		col := int(n.StartPoint().Column)
		if row >= 0 && row < len(lines) {
			prefixEnd := max(0, min(col, len(lines[row])))
			if strings.TrimSpace(lines[row][:prefixEnd]) == "" {
				commentRows.Add(row)
			}
		}
		return
	case "string":
		if isStandaloneDocstring(n, lang) {
			startRow := int(n.StartPoint().Row)
			endRow := int(n.EndPoint().Row)
			for r := startRow; r <= endRow && r < len(lines); r++ {
				if r >= 0 {
					commentRows.Add(r)
				}
			}
			return
		}
	}
	for _, ch := range n.Children() {
		collectPythonCommentRows(ch, lang, lines, commentRows)
	}
}

// isStandaloneDocstring reports whether a string node acts as a standalone
// docstring statement. gotreesitter/grammars/python elides expression_statement
// and places bare string literals directly under module or block; checking
// expression_statement as well preserves compatibility across grammar updates.
func isStandaloneDocstring(n *gotreesitter.Node, lang *gotreesitter.Language) bool {
	parent := n.Parent()
	if parent == nil {
		return false
	}
	switch parent.Type(lang) {
	case "module", "block":
		return true
	case "expression_statement":
		return parent.NamedChildCount() == 1
	default:
		return false
	}
}
