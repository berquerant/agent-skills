package shsyntax

import (
	"strings"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"mvdan.cc/sh/v3/syntax"
)

// Parser parses POSIX/Bash/Zsh/mksh shell scripts via mvdan.cc/sh/v3 into syntaxtree.Tree values.
type Parser struct {
	variant syntax.LangVariant
}

// New constructs a shell syntaxtree.Parser configured for the given shell dialect.
func New(dialect string) *Parser {
	return &Parser{
		variant: resolveVariant(dialect),
	}
}

func resolveVariant(dialect string) syntax.LangVariant {
	switch strings.ToLower(strings.TrimSpace(dialect)) {
	case "sh", "posix":
		return syntax.LangPOSIX
	case "mksh":
		return syntax.LangMirBSDKorn
	// mvdan.cc/sh has no native Zsh dialect; default to LangBash (best-effort; Zsh-only syntax fails closed).
	default:
		return syntax.LangBash
	}
}

// Parse parses shell source code and projects the concrete AST into an immutable syntaxtree.Tree.
func (p *Parser) Parse(code string) (syntaxtree.Tree, error) {
	parser := syntax.NewParser(syntax.KeepComments(true), syntax.Variant(p.variant))
	file, err := parser.Parse(strings.NewReader(code), "snippet")
	if err != nil {
		return nil, err
	}

	counts := countShellLines(code)
	children := projectStmts(file.Stmts)
	root := syntaxtree.NewNode(
		syntaxtree.KindRoot,
		syntaxtree.Span{StartLine: 1, EndLine: max(1, counts.TotalLines)},
		syntaxtree.NodeDetail{},
		children...,
	)
	return syntaxtree.NewTree(root, counts), nil
}

func countShellLines(code string) syntaxtree.LineCounts {
	normalized := strings.ReplaceAll(code, "\r\n", "\n")
	trimmed := strings.TrimRight(normalized, "\n")
	if strings.TrimSpace(trimmed) == "" {
		return syntaxtree.LineCounts{}
	}
	lines := strings.Split(trimmed, "\n")
	sloc := 0
	comments := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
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
