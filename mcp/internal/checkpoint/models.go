package checkpoint

// LogStatus represents the overall status in the checkpoint log header.
type LogStatus string

const (
	LogStatusInProgress LogStatus = "IN_PROGRESS"
	LogStatusCompleted  LogStatus = "COMPLETED"
	LogStatusAborted    LogStatus = "ABORTED"
)

// StepStatus represents the status of an individual milestone step entry.
type StepStatus string

const (
	StepStatusCompleted StepStatus = "COMPLETED"
	StepStatusFailed    StepStatus = "FAILED"
	StepStatusBlocked   StepStatus = "BLOCKED"
	StepStatusAdjusted  StepStatus = "ADJUSTED"
)

// DocType classifies the artifact document type under the checkpoint ledger.
type DocType string

const (
	DocTypeCheckpoint DocType = "checkpoint"
	DocTypeRunbook    DocType = "runbook"
	DocTypeReport     DocType = "report"
)

// Header holds metadata parsed from the top of a checkpoint log entry.
type Header struct {
	CheckpointID string    `json:"checkpoint_id"`
	DocType      DocType   `json:"doc_type"`
	Title        string    `json:"title"`
	Created      string    `json:"created"`
	Project      string    `json:"project"`
	Branch       string    `json:"branch"`
	Context      string    `json:"context"`
	Objective    string    `json:"objective"`
	Status       LogStatus `json:"status"`
}

// StepEntry holds a parsed milestone checkpoint entry.
type StepEntry struct {
	Step      int        `json:"step"`
	Timestamp string     `json:"timestamp"`
	Title     string     `json:"title"`
	Status    StepStatus `json:"status"`
	Actions   []string   `json:"actions"`
	Findings  []string   `json:"findings"`
	Decisions []string   `json:"decisions"`
	NextSteps []string   `json:"next_steps"`
}

// InitInput defines parameters for checkpoint_init.
type InitInput struct {
	Project   string  `json:"project" jsonschema:"Project/repository name"`
	Branch    string  `json:"branch" jsonschema:"Active branch name"`
	Context   string  `json:"context" jsonschema:"Short kebab-case task context slug (e.g. 'refactor-parser')"`
	DocType   DocType `json:"doc_type,omitempty" jsonschema:"Document type ('checkpoint', 'runbook', or 'report'; default 'checkpoint')"`
	Title     string  `json:"title" jsonschema:"Short task title for the log header"`
	Objective string  `json:"objective" jsonschema:"One-sentence summary of the task objective"`
}

// InitOutput holds the result of checkpoint_init.
type InitOutput struct {
	OK                   bool   `json:"ok"`
	CheckpointID         string `json:"checkpoint_id"`
	Project              string `json:"project"`
	Branch               string `json:"branch"`
	Context              string `json:"context"`
	DocType              string `json:"doc_type"`
	Created              bool   `json:"created"`
	PreviousCheckpointID string `json:"previous_checkpoint_id,omitempty"`
}

// AppendInput defines parameters for checkpoint_append.
type AppendInput struct {
	CheckpointID string     `json:"checkpoint_id" jsonschema:"UUIDv7 checkpoint identifier returned by checkpoint_init or checkpoint_list"`
	Step         int        `json:"step,omitempty" jsonschema:"Optional step number (auto-incremented from existing entries if 0)"`
	Title        string     `json:"title" jsonschema:"Milestone or step title"`
	Status       StepStatus `json:"status" jsonschema:"Step outcome ('COMPLETED', 'FAILED', 'BLOCKED', or 'ADJUSTED')"`
	Actions      []string   `json:"actions" jsonschema:"Executed actions, files edited, or commands run"`
	Findings     []string   `json:"findings" jsonschema:"Verified outcomes, exit codes, or observed facts"`
	Decisions    []string   `json:"decisions" jsonschema:"Decisions made and rationale"`
	NextSteps    []string   `json:"next_steps" jsonschema:"Immediate next step or approval gate"`
}

// AppendOutput holds the result of checkpoint_append.
type AppendOutput struct {
	OK           bool       `json:"ok"`
	CheckpointID string     `json:"checkpoint_id"`
	Step         int        `json:"step"`
	Timestamp    string     `json:"timestamp"`
	Status       StepStatus `json:"status"`
}

// ReadInput defines parameters for checkpoint_read.
type ReadInput struct {
	CheckpointID string `json:"checkpoint_id" jsonschema:"UUIDv7 checkpoint identifier returned by checkpoint_init or checkpoint_list"`
}

// ReadOutput holds the full Markdown body and parsed header of a checkpoint log.
type ReadOutput struct {
	OK           bool   `json:"ok"`
	CheckpointID string `json:"checkpoint_id"`
	Header       Header `json:"header"`
	Body         string `json:"body"`
}

// ResumeInput defines parameters for checkpoint_resume.
type ResumeInput struct {
	CheckpointID   string  `json:"checkpoint_id,omitempty" jsonschema:"Explicit UUIDv7 checkpoint identifier (if omitted, resolves latest for project/branch/context)"`
	Project        string  `json:"project,omitempty" jsonschema:"Project name (required when checkpoint_id is omitted)"`
	Branch         string  `json:"branch,omitempty" jsonschema:"Branch name (required when checkpoint_id is omitted)"`
	Context        string  `json:"context,omitempty" jsonschema:"Task context slug (required when checkpoint_id is omitted)"`
	DocType        DocType `json:"doc_type,omitempty" jsonschema:"Document type ('checkpoint', 'runbook', or 'report'; default 'checkpoint')"`
	IncludeEntries bool    `json:"include_entries,omitempty" jsonschema:"Include all parsed milestone step entries in the response (default false)"`
	IncludeBody    bool    `json:"include_body,omitempty" jsonschema:"Include raw Markdown log body in the response (default false)"`
}

// ResumeOutput holds the structured context recovery summary from checkpoint_resume.
type ResumeOutput struct {
	OK               bool        `json:"ok"`
	CheckpointID     string      `json:"checkpoint_id"`
	Header           Header      `json:"header"`
	TotalSteps       int         `json:"total_steps"`
	CompletedSteps   []string    `json:"completed_steps"`
	UnresolvedSteps  []StepEntry `json:"unresolved_steps"`
	LastCompleted    *StepEntry  `json:"last_completed,omitempty"`
	LatestEntry      *StepEntry  `json:"latest_entry,omitempty"`
	CurrentNextSteps []string    `json:"current_next_steps"`
	ParseWarnings    []string    `json:"parse_warnings"`
	Entries          []StepEntry `json:"entries,omitempty"`
	Body             string      `json:"body,omitempty"`
}

// SetStatusInput defines parameters for checkpoint_set_status.
type SetStatusInput struct {
	CheckpointID string    `json:"checkpoint_id" jsonschema:"UUIDv7 checkpoint identifier"`
	Status       LogStatus `json:"status" jsonschema:"New overall task status ('IN_PROGRESS', 'COMPLETED', or 'ABORTED')"`
}

// SetStatusOutput holds the result of checkpoint_set_status.
type SetStatusOutput struct {
	OK           bool      `json:"ok"`
	CheckpointID string    `json:"checkpoint_id"`
	Status       LogStatus `json:"status"`
}

// ListInput defines optional filters for checkpoint_list.
type ListInput struct {
	Project string  `json:"project,omitempty" jsonschema:"Filter by project name"`
	Branch  string  `json:"branch,omitempty" jsonschema:"Filter by branch name"`
	Context string  `json:"context,omitempty" jsonschema:"Filter by context slug"`
	DocType DocType `json:"doc_type,omitempty" jsonschema:"Filter by document type"`
	Limit   int     `json:"limit,omitempty" jsonschema:"Maximum number of logs to return (default 20, max 100)"`
}

// LogSummary describes a single checkpoint log in checkpoint_list.
type LogSummary struct {
	CheckpointID string    `json:"checkpoint_id"`
	DocType      DocType   `json:"doc_type"`
	Project      string    `json:"project"`
	Branch       string    `json:"branch"`
	Context      string    `json:"context"`
	Title        string    `json:"title"`
	Status       LogStatus `json:"status"`
	StepCount    int       `json:"step_count"`
	UpdatedAt    string    `json:"updated_at"`
}

// ListOutput holds the list of discovered checkpoint logs.
type ListOutput struct {
	OK        bool         `json:"ok"`
	Logs      []LogSummary `json:"logs"`
	Total     int          `json:"total"`
	Truncated bool         `json:"truncated"`
}
