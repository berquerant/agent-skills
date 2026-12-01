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

// eval evaluates the compiled filter against snippet metadata, lazily loading
// the snippet body only when the expression references `body`.
func (f *exprFilter) eval(meta SnippetMeta, bodyLoader func() string) (bool, error) {
	if f == nil {
		return true, nil
	}
	summary := buildSnippetSummary(meta)

	args := make([]EvalArgSpec, len(meta.Args))
	for i, a := range meta.Args {
		args[i] = EvalArgSpec(a)
	}
	tags := make([]EvalTag, len(meta.Tags))
	for i, t := range meta.Tags {
		tags[i] = EvalTag(t)
	}
	tools := meta.Tools
	if tools == nil {
		tools = []string{}
	}
	categories := make([]string, len(meta.Categories))
	for i, c := range meta.Categories {
		categories[i] = string(c)
	}

	var body string
	if f.usesBody && bodyLoader != nil {
		body = bodyLoader()
	}

	env := EvalEnv{
		Name:            meta.Name,
		Project:         meta.Project,
		Branch:          meta.Branch,
		Scope:           string(meta.Scope),
		Language:        meta.Language,
		Extension:       meta.Extension,
		Purpose:         meta.Purpose,
		Tools:           tools,
		AccessMode:      string(meta.AccessMode),
		Categories:      categories,
		Args:            args,
		Output:          meta.Output,
		Tags:            tags,
		LatestVersion:   meta.LatestVersion,
		LatestStatus:    string(summary.LatestStatus),
		LatestAuditLvl:  summary.LatestAuditLvl,
		InvocationCount: summary.InvocationCount,
		CreatedAt:       meta.CreatedAt,
		UpdatedAt:       meta.UpdatedAt,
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
