package snippetmgr

import (
	"fmt"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/vm"
)

// EvalArgSpec exposes ArgSpec fields to expr-lang expressions.
type EvalArgSpec struct {
	Name        string `expr:"name"`
	Description string `expr:"description"`
	Required    bool   `expr:"required"`
}

// EvalTag exposes Tag fields to expr-lang expressions.
type EvalTag struct {
	Key   string `expr:"key"`
	Value string `expr:"value"`
}

// EvalEnv defines the evaluation environment for snippet_list expr filters.
type EvalEnv struct {
	Name            string        `expr:"name"`
	Project         string        `expr:"project"`
	Branch          string        `expr:"branch"`
	Scope           string        `expr:"scope"`
	Language        string        `expr:"language"`
	Extension       string        `expr:"extension"`
	Purpose         string        `expr:"purpose"`
	Tools           []string      `expr:"tools"`
	AccessMode      string        `expr:"access_mode"`
	Categories      []string      `expr:"categories"`
	Args            []EvalArgSpec `expr:"args"`
	Output          string        `expr:"output"`
	Tags            []EvalTag     `expr:"tags"`
	LatestVersion   int           `expr:"latest_version"`
	LatestStatus    string        `expr:"latest_status"`
	LatestAuditLvl  int           `expr:"latest_audit_level"`
	InvocationCount int           `expr:"invocation_count"`
	CreatedAt       string        `expr:"created_at"`
	UpdatedAt       string        `expr:"updated_at"`
	Body            string        `expr:"body"`
}

type exprFilter struct {
	program  *vm.Program
	usesBody bool
}

type bodyRefVisitor struct {
	found bool
}

func (v *bodyRefVisitor) Visit(node *ast.Node) {
	if v.found || node == nil {
		return
	}
	if id, ok := (*node).(*ast.IdentifierNode); ok && id.Value == "body" {
		v.found = true
	}
}

// compileExprFilter compiles an expr-lang boolean filter and detects whether
// the expression references `body` so file I/O can be skipped when unused.
func compileExprFilter(raw string) (*exprFilter, error) {
	if raw == "" {
		return nil, nil
	}
	if len(raw) > MaxFilterBytes {
		return nil, fmt.Errorf("filter exceeds max length %d bytes", MaxFilterBytes)
	}
	program, err := expr.Compile(raw, expr.Env(EvalEnv{}), expr.AsBool())
	if err != nil {
		return nil, fmt.Errorf("invalid filter expression: %w", err)
	}
	visitor := &bodyRefVisitor{}
	n := program.Node()
	ast.Walk(&n, visitor)
	return &exprFilter{
		program:  program,
		usesBody: visitor.found,
	}, nil
}

// evalEntry evaluates the compiled filter against an index entry, lazily loading
// the snippet body only when the expression references `body`.
func (f *exprFilter) evalEntry(entry indexEntry, bodyLoader func() string) (bool, error) {
	if f == nil {
		return true, nil
	}
	s := entry.Summary

	args := make([]EvalArgSpec, len(s.Args))
	for i, a := range s.Args {
		args[i] = EvalArgSpec(a)
	}
	tags := make([]EvalTag, len(s.Tags))
	for i, t := range s.Tags {
		tags[i] = EvalTag(t)
	}
	tools := s.Tools
	if tools == nil {
		tools = []string{}
	}
	categories := make([]string, len(s.Categories))
	for i, c := range s.Categories {
		categories[i] = string(c)
	}

	var body string
	if f.usesBody && bodyLoader != nil {
		body = bodyLoader()
	}

	env := EvalEnv{
		Name:            s.Name,
		Project:         s.Project,
		Branch:          s.Branch,
		Scope:           string(s.Scope),
		Language:        s.Language,
		Extension:       entry.Extension,
		Purpose:         s.Purpose,
		Tools:           tools,
		AccessMode:      string(s.AccessMode),
		Categories:      categories,
		Args:            args,
		Output:          s.Output,
		Tags:            tags,
		LatestVersion:   s.LatestVersion,
		LatestStatus:    string(s.LatestStatus),
		LatestAuditLvl:  s.LatestAuditLvl,
		InvocationCount: s.InvocationCount,
		CreatedAt:       entry.CreatedAt,
		UpdatedAt:       s.UpdatedAt,
		Body:            body,
	}

	res, err := expr.Run(f.program, env)
	if err != nil {
		return false, fmt.Errorf("evaluate filter expression: %w", err)
	}
	matched, ok := res.(bool)
	if !ok {
		return false, fmt.Errorf("filter expression did not return bool")
	}
	return matched, nil
}
