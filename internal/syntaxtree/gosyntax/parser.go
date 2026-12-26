package gosyntax

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
	"github.com/berquerant/agent-skills/internal/syntaxtree"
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

// collectImportAliases maps each local Go package identifier in file to its
// canonical import path (e.g., osexec -> "os/exec"). Blank (_) and dot (.)
// imports do not bind a qualified selector name and are skipped.
func collectImportAliases(file *ast.File) map[string]string {
	aliases := make(map[string]string, len(file.Imports))
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		localName := path.Base(importPath)
		if imp.Name != nil && imp.Name.Name != "" {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				continue
			}
			localName = imp.Name.Name
		}
		aliases[localName] = importPath
	}
	return aliases
}

// countGoLines computes TotalLines, SLOC, and CommentLines using Go AST spans.
// Precedence is blank -> comment-only -> package/import boilerplate -> SLOC so
// comments placed inside import blocks are still counted as comment lines.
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
		if commentLines.Has(lineNum) {
			comments++
			continue
		}
		if excluded.Has(lineNum) {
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
func markGoBoilerplateLines(fset *token.FileSet, file *ast.File) set.Set[int] {
	excluded := set.New[int]()
	if file.Package.IsValid() {
		excluded.Add(fset.Position(file.Package).Line)
	}
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		start := fset.Position(gd.Pos()).Line
		end := fset.Position(gd.End()).Line
		for l := start; l <= end; l++ {
			excluded.Add(l)
		}
	}
	return excluded
}

// commentLineMasker tracks per-line mutable byte buffers so multiple comments
// on a single line (e.g., `/* a */ /* b */` or `x := 1 /* inline */`) can be
// blanked out by exact token column spans before testing whether code remains.
type commentLineMasker struct {
	fset    *token.FileSet
	lines   []string
	masked  [][]byte
	touched set.Set[int]
}

// markCommentOnlyLines returns the 1-based line numbers that contain only Go
// comments and whitespace. Masking exact comment byte ranges avoids false
// positives on inline block comments and false negatives on undecorated
// multi-line block comments.
func markCommentOnlyLines(fset *token.FileSet, file *ast.File, lines []string) set.Set[int] {
	m := &commentLineMasker{
		fset:    fset,
		lines:   lines,
		masked:  make([][]byte, len(lines)),
		touched: set.New[int](),
	}
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			m.maskComment(c)
		}
	}
	commentOnly := set.WithCap[int](m.touched.Len())
	for lineNum := range m.touched {
		if strings.TrimSpace(string(m.masked[lineNum-1])) == "" {
			commentOnly.Add(lineNum)
		}
	}
	return commentOnly
}

// maskComment replaces the exact byte span of c across all lines it covers
// with ASCII spaces and records those lines as touched.
func (m *commentLineMasker) maskComment(c *ast.Comment) {
	startPos := m.fset.Position(c.Pos())
	endPos := m.fset.Position(c.End())
	for l := startPos.Line; l <= endPos.Line; l++ {
		if l < 1 || l > len(m.lines) {
			continue
		}
		buf := m.ensureMaskedLine(l - 1)
		from := 0
		if l == startPos.Line {
			from = clampByteIndex(startPos.Column-1, len(buf))
		}
		to := len(buf)
		if l == endPos.Line {
			to = clampByteIndex(endPos.Column-1, len(buf))
		}
		for i := from; i < to; i++ {
			buf[i] = ' '
		}
		m.touched.Add(l)
	}
}

func (m *commentLineMasker) ensureMaskedLine(idx int) []byte {
	if m.masked[idx] == nil {
		m.masked[idx] = []byte(m.lines[idx])
	}
	return m.masked[idx]
}

func clampByteIndex(idx, limit int) int {
	return max(0, min(idx, limit))
}
