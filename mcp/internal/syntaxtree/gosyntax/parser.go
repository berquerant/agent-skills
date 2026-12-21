package gosyntax

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
)

// Parser parses Go source files using the Go standard library into syntaxtree.Tree values.
type Parser struct{}

// New constructs a Go syntaxtree.Parser backed by go/parser and go/ast.
func New() *Parser {
	return &Parser{}
}

// Parse parses Go source code and projects the AST into an immutable syntaxtree.Tree.
// Any syntax error returns an error immediately without heuristic fallback.
func (p *Parser) Parse(code string) (syntaxtree.Tree, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "snippet.go", code, parser.ParseComments|parser.AllErrors)
	if err != nil {
		return nil, err
	}

	counts := countGoLines(fset, file, code)
	proj := &projector{
		fset:          fset,
		importAliases: collectImportAliases(file),
	}
	children := proj.projectFile(file)
	root := syntaxtree.NewNode(
		syntaxtree.KindRoot,
		syntaxtree.Span{StartLine: 1, EndLine: max(1, counts.TotalLines)},
		syntaxtree.NodeDetail{},
		children...,
	)
	return syntaxtree.NewTree(root, counts), nil
}

func collectImportAliases(file *ast.File) map[string]string {
	aliases := make(map[string]string, len(file.Imports))
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		localName := path.Base(importPath)
		if imp.Name != nil && imp.Name.Name != "" && imp.Name.Name != "_" && imp.Name.Name != "." {
			localName = imp.Name.Name
		}
		aliases[localName] = importPath
	}
	return aliases
}

func countGoLines(fset *token.FileSet, file *ast.File, code string) syntaxtree.LineCounts {
	normalized := strings.ReplaceAll(code, "\r\n", "\n")
	trimmed := strings.TrimRight(normalized, "\n")
	if strings.TrimSpace(trimmed) == "" {
		return syntaxtree.LineCounts{}
	}
	lines := strings.Split(trimmed, "\n")
	excluded := markGoBoilerplateLines(fset, file)
	commentLines := markCommentOnlyLines(fset, file, lines)

	sloc := 0
	comments := 0
	for idx, raw := range lines {
		lineNum := idx + 1
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if commentLines[lineNum] {
			comments++
			continue
		}
		if excluded[lineNum] {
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

// markGoBoilerplateLines marks package and import declaration lines excluded from logical SLOC.
func markGoBoilerplateLines(fset *token.FileSet, file *ast.File) map[int]bool {
	excluded := make(map[int]bool)
	if file.Package.IsValid() {
		excluded[fset.Position(file.Package).Line] = true
	}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		start := fset.Position(gd.Pos()).Line
		end := fset.Position(gd.End()).Line
		for l := start; l <= end; l++ {
			excluded[l] = true
		}
	}
	return excluded
}

func markCommentOnlyLines(fset *token.FileSet, file *ast.File, lines []string) map[int]bool {
	commentOnly := make(map[int]bool)
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			start := fset.Position(c.Pos()).Line
			end := fset.Position(c.End()).Line
			for l := start; l <= end; l++ {
				if l < 1 || l > len(lines) {
					continue
				}
				trimmed := strings.TrimSpace(lines[l-1])
				if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") || strings.HasSuffix(trimmed, "*/") {
					commentOnly[l] = true
				}
			}
		}
	}
	return commentOnly
}
