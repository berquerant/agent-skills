package snippet

// Intelligibility complexity tiers defined by the 4-level snippet-review rubric.
const (
	LevelTransparent = 1 // Low complexity; auto-cleared without consultation.
	LevelModerate    = 2 // Moderate complexity; auto-cleared with standard review notice.
	LevelComplex     = 3 // High complexity; simplify or consult user before running.
	LevelOpaque      = 4 // Opaque or high-severity hazard; mandatory user consultation.
)

// Confidence indicates the parsing confidence level of extracted snippet metrics.
type Confidence string

const (
	// ConfidenceAST indicates metrics were extracted from a real syntax tree (fail-closed, no heuristic fallback).
	ConfidenceAST Confidence = "ast"
)

// HazardKind categorizes a shell or language construct that degrades snippet intelligibility or safety.
type HazardKind string

const (
	HazardEval                  HazardKind = "eval"                    // Dynamic code evaluation (e.g. eval, exec).
	HazardSource                HazardKind = "source"                  // Sourcing external scripts into current scope.
	HazardProcessSubstitution   HazardKind = "process_substitution"    // Process substitution (<(...) / >(...)).
	HazardInlineInterpreter     HazardKind = "inline_interpreter"      // Complex inline -c/-e interpreter script.
	HazardPipeToShell           HazardKind = "pipe_to_shell"           // Piping command output directly into a shell.
	HazardDenseTextEngine       HazardKind = "dense_text_engine"       // Long inline awk/sed/perl transformation.
	HazardObscureParamExpansion HazardKind = "obscure_param_expansion" // Indirect/replacement parameter expansion.
	HazardDynamicCommand        HazardKind = "dynamic_command"         // Unpinned or dynamically dispatched command/verb.
	HazardUnsafeConstruct       HazardKind = "unsafe_construct"        // Language-specific unsafe API/construct from catalog.
)

// Hazard represents a specific construct detected in the snippet with its 1-based line number.
type Hazard struct {
	Kind    HazardKind `json:"kind"`
	Line    int        `json:"line"`
	Detail  string     `json:"detail"`
	Reason  string     `json:"reason,omitempty"`
	HighSev bool       `json:"high_severity"`
}

// Metrics holds the 5 evaluation dimensions defined in the snippet intelligibility rubric.
type Metrics struct {
	TotalLines        int `json:"total_lines"`
	SLOC              int `json:"sloc"`
	CommentLines      int `json:"comment_lines"`
	FunctionCount     int `json:"function_count"`
	MaxFunctionLines  int `json:"max_function_lines"`
	MaxPositionalArg  int `json:"max_positional_arg"`
	BranchCount       int `json:"branch_count"`
	MaxNestingDepth   int `json:"max_nesting_depth"`
	BackgroundCount   int `json:"background_count"`
	SubshellCount     int `json:"subshell_count"`
	TrapCount         int `json:"trap_count"`
	MaxPipelineLength int `json:"max_pipeline_length"`
	CommandCount      int `json:"command_count,omitempty"`
}

// AuditReport holds the complete snippet intelligibility evaluation result.
type AuditReport struct {
	OK         bool       `json:"ok"`
	Level      int        `json:"level"`
	Rating     string     `json:"rating"`
	Status     string     `json:"status"`
	Language   string     `json:"language"`
	Confidence Confidence `json:"confidence"`
	ParseError string     `json:"parse_error,omitempty"`
	Metrics    Metrics    `json:"metrics"`
	Hazards    []Hazard   `json:"hazards"`
	Drivers    []string   `json:"drivers"`
}

// AuditInput defines MCP tool parameters for snippet_audit.
type AuditInput struct {
	Code     string `json:"code" jsonschema:"Inline snippet source code to audit"`
	Language string `json:"language,omitempty" jsonschema:"Snippet language ('bash', 'sh', 'zsh', 'mksh', 'go', 'python'; default 'bash')"`
}
