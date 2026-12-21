package syntaxtree

// Parser parses source code into a normalized, immutable syntax tree.
// Concrete parser implementations must complete any internal resource cleanup
// before Parse returns.
type Parser interface {
	Parse(code string) (Tree, error)
}

// Tree represents a parsed, read-only, language-neutral syntax tree.
type Tree interface {
	Root() Node
	LineCounts() LineCounts
}

// Node exposes the minimal structural and semantic properties needed for snippet auditing.
type Node interface {
	Kind() NodeKind
	Span() Span
	Children() []Node
	Detail() NodeDetail
}

// LineCounts holds line totals computed with language-aware comment and string lexing.
type LineCounts struct {
	TotalLines   int
	SLOC         int
	CommentLines int
}

// Span is a 1-based inclusive source line range.
type Span struct {
	StartLine int
	EndLine   int
}

// Lines returns the inclusive 1-based line count covered by the span.
func (s Span) Lines() int {
	if s.StartLine <= 0 {
		return 0
	}
	if s.EndLine < s.StartLine {
		return 1
	}
	return s.EndLine - s.StartLine + 1
}

// NodeKind classifies normalized syntax tree nodes across supported snippet languages.
type NodeKind string

const (
	// KindRoot represents the top-level file or script root.
	KindRoot NodeKind = "root"
	// KindFunction represents a helper function, method, or closure definition.
	KindFunction NodeKind = "function"
	// KindBranchBlock represents a control-flow block that adds a branch and deepens nesting.
	KindBranchBlock NodeKind = "branch_block"
	// KindBranchArm represents a sibling branch arm (elif, else-if, case item) that adds a branch without deepening nesting.
	KindBranchArm NodeKind = "branch_arm"
	// KindBranchOp represents an inline boolean or conditional branch operator without deepening nesting.
	KindBranchOp NodeKind = "branch_op"
	// KindSubshell represents a shell subshell block that deepens nesting.
	KindSubshell NodeKind = "subshell"
	// KindAsync represents an asynchronous, background, or concurrent execution construct.
	KindAsync NodeKind = "async"
	// KindTrap represents a signal trap or handler registration.
	KindTrap NodeKind = "trap"
	// KindPipeline represents a chained command pipeline whose children are ordered stages.
	KindPipeline NodeKind = "pipeline"
	// KindCall represents a command, function, or method invocation.
	KindCall NodeKind = "call"
	// KindParamRef represents a positional CLI argument reference (e.g., $1, sys.argv[1], os.Args[1]).
	KindParamRef NodeKind = "param_ref"
	// KindConstruct represents a language-specific construct audited for hazards.
	KindConstruct NodeKind = "construct"
)

// ArgInfo represents a single normalized argument passed to a command or function call.
type ArgInfo struct {
	Value     string
	Keyword   string
	IsDynamic bool
}

// CallDetail describes a normalized command, function, or method invocation.
type CallDetail struct {
	Name            string
	Qualifier       string
	IsDynamicCallee bool
	Args            []ArgInfo
}

// ConstructKind classifies language-specific syntactic constructs inspected for hazards.
type ConstructKind string

const (
	// ConstructProcessSubst represents shell process substitution (<(...) or >(...)).
	ConstructProcessSubst ConstructKind = "process_substitution"
	// ConstructParamExpansion represents a shell parameter expansion (${var...}).
	ConstructParamExpansion ConstructKind = "param_expansion"
	// ConstructImport represents a module or package import (e.g., Go import, Python import).
	ConstructImport ConstructKind = "import"
)

// ConstructDetail holds minimal normalized metadata for language-specific constructs.
type ConstructDetail struct {
	Kind       ConstructKind
	Name       string
	Op         string
	HasReplace bool
	HasIndir   bool
}

// NodeDetail holds optional normalized semantic metadata attached to a Node.
type NodeDetail struct {
	Call       *CallDetail
	Construct  *ConstructDetail
	ParamIndex int
	PipeCount  int
}
