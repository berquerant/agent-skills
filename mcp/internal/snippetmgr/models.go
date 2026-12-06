// Package snippetmgr manages the full lifecycle of command-snippet scripts:
// inline-command extraction checks, self-descriptive naming and header validation,
// write-once immutable versioning with executable permissions (0500), integrated
// AST intelligibility auditing, SHA-256 integrity verification, invocation logging,
// and deprecation/cleanup under an XDG-compliant root directory.
package snippetmgr

import (
	"github.com/berquerant/agent-skills/mcp/internal/snippet"
)

// Scope categorizes snippet longevity.
type Scope string

const (
	ScopeOneOff   Scope = "one-off"
	ScopeReusable Scope = "reusable"
)

// VersionStatus tracks the lifecycle state of a snippet version.
type VersionStatus string

const (
	StatusActive     VersionStatus = "active"
	StatusDeprecated VersionStatus = "deprecated"
	StatusCleaned    VersionStatus = "cleaned"
)

// CheckInlineInput defines parameters for snippet_check_inline.
type CheckInlineInput struct {
	Command  string `json:"command" jsonschema:"Inline shell or interpreter command string to evaluate against command-snippet extraction thresholds"`
	Language string `json:"language,omitempty" jsonschema:"Language for AST complexity analysis ('bash', 'sh', 'zsh', 'mksh', 'python'; default 'bash')"`
}

// CheckInlineOutput reports whether an inline command should be extracted into a snippet file.
type CheckInlineOutput struct {
	ShouldExtract     bool                `json:"should_extract"`
	Reasons           []string            `json:"reasons"`
	CharCount         int                 `json:"char_count"`
	LineCount         int                 `json:"line_count"`
	ChainedCommands   int                 `json:"chained_commands"`
	SuggestedLanguage string              `json:"suggested_language"`
	Audit             snippet.AuditReport `json:"audit"`
	LightweightHint   string              `json:"lightweight_hint,omitempty"`
}

// VersionRecord captures immutable metadata for a single saved snippet version.
type VersionRecord struct {
	Version      int                 `json:"version"`
	Filename     string              `json:"filename"`
	Path         string              `json:"path"`
	DualPath     string              `json:"dual_path"`
	SHA256       string              `json:"sha256"`
	Inode        uint64              `json:"inode,omitempty"`
	Status       VersionStatus       `json:"status"`
	AuditLevel   int                 `json:"audit_level"`
	AuditRating  string              `json:"audit_rating"`
	AuditDrivers []string            `json:"audit_drivers"`
	AllowComplex bool                `json:"allow_complex,omitempty"`
	CreatedAt    string              `json:"created_at"`
	DeprecatedAt string              `json:"deprecated_at,omitempty"`
	CleanedAt    string              `json:"cleaned_at,omitempty"`
	Audit        snippet.AuditReport `json:"audit"`
}

// InvocationRecord logs a host-side execution of a managed snippet version.
type InvocationRecord struct {
	Version    int      `json:"version"`
	ExecutedAt string   `json:"executed_at"`
	Args       []string `json:"args,omitempty"`
	ExitCode   int      `json:"exit_code"`
	DurationMs int64    `json:"duration_ms,omitempty"`
	Note       string   `json:"note,omitempty"`
}

// AccessMode classifies whether a snippet is read-only, mutating, or destructive.
type AccessMode string

const (
	// AccessModeReadOnly indicates the snippet only queries state without modifying local or remote resources.
	AccessModeReadOnly AccessMode = "readonly"
	// AccessModeWrite indicates the snippet creates or mutates state in a controlled, non-destructive manner.
	AccessModeWrite AccessMode = "write"
	// AccessModeDestructive indicates the snippet deletes data, force-overwrites, or performs irreversible changes.
	AccessModeDestructive AccessMode = "destructive"
)

// Category classifies the domain of a snippet.
type Category string

const (
	// CategoryVCS covers version control and code hosting operations (e.g., git, gh).
	CategoryVCS Category = "vcs"
	// CategoryCI covers continuous integration pipelines, checks, and workflow logs.
	CategoryCI Category = "ci"
	// CategoryContainer covers container runtimes and orchestration (e.g., docker, kubectl).
	CategoryContainer Category = "container"
	// CategoryCloud covers cloud provider CLIs and infrastructure (e.g., aws, gcloud).
	CategoryCloud Category = "cloud"
	// CategoryFS covers local filesystem inspection and file manipulation.
	CategoryFS Category = "fs"
	// CategoryBuild covers build tools, test runners, and task runners (e.g., make, mise, cargo).
	CategoryBuild Category = "build"
	// CategoryPkg covers package and dependency management (e.g., uv, npm, go).
	CategoryPkg Category = "pkg"
	// CategoryNet covers network diagnostics and HTTP requests (e.g., curl).
	CategoryNet Category = "net"
	// CategorySys covers OS, environment, and process inspection (e.g., printenv, which, chmod).
	CategorySys Category = "sys"
	// CategoryText covers text search, filtering, and structured data transformation (e.g., grep, rg, jq).
	CategoryText Category = "text"
	// CategoryOther covers snippets that do not fit any specific domain category.
	CategoryOther Category = "other"
)

// ArgSpec describes a single positional argument accepted by a snippet.
type ArgSpec struct {
	// Name is the identifier of the positional argument (e.g., "pr_number").
	Name string `json:"name"`
	// Description explains the expected format or semantics of the argument.
	Description string `json:"description,omitempty"`
	// Required indicates whether the snippet fails if this argument is omitted.
	Required bool `json:"required,omitempty"`
}

// Tag is a key-value metadata pair for flexible snippet classification beyond fixed enums.
type Tag struct {
	// Key is the attribute name (e.g., "subcommand"); must not contain regex metacharacters.
	Key string `json:"key"`
	// Value is the attribute value (e.g., "pr-view"); must not contain regex metacharacters.
	Value string `json:"value"`
}

// SnippetMeta is the persisted JSON ledger for a named snippet across versions.
type SnippetMeta struct {
	Name          string             `json:"name"`
	Project       string             `json:"project"`
	Branch        string             `json:"branch"`
	Scope         Scope              `json:"scope"`
	Language      string             `json:"language"`
	Extension     string             `json:"extension"`
	Purpose       string             `json:"purpose,omitempty"`
	Tools         []string           `json:"tools,omitempty"`
	AccessMode    AccessMode         `json:"access_mode,omitempty"`
	Categories    []Category         `json:"categories,omitempty"`
	Args          []ArgSpec          `json:"args,omitempty"`
	Output        string             `json:"output,omitempty"`
	Tags          []Tag              `json:"tags,omitempty"`
	LatestVersion int                `json:"latest_version"`
	CreatedAt     string             `json:"created_at"`
	UpdatedAt     string             `json:"updated_at"`
	Versions      []VersionRecord    `json:"versions"`
	Invocations   []InvocationRecord `json:"invocations,omitempty"`
}

// CreateInput defines parameters for snippet_create.
// When creating a new version of an existing snippet, omitted or empty metadata fields
// inherit values from the prior version; pass an empty slice (e.g., []) to clear list fields.
type CreateInput struct {
	Name         string     `json:"name" jsonschema:"Self-descriptive snippet name (lowercase alphanumeric with _ or -, no extension or _vN suffix)"`
	Code         string     `json:"code" jsonschema:"Complete snippet source code including shebang, documentation header, and shell safety flags"`
	Language     string     `json:"language,omitempty" jsonschema:"Snippet language ('bash', 'sh', 'zsh', 'mksh', 'python'; default 'bash')"`
	Scope        Scope      `json:"scope,omitempty" jsonschema:"Snippet scope ('one-off' or 'reusable'; default 'one-off')"`
	Purpose      string     `json:"purpose,omitempty" jsonschema:"Concise human-readable purpose used in metadata and the Pre-Execution Notice"`
	Tools        []string   `json:"tools,omitempty" jsonschema:"CLI binaries or tools invoked by this snippet (e.g. ['gh', 'jq']; allowed chars: [a-zA-Z0-9_:/-])"`
	AccessMode   AccessMode `json:"access_mode,omitempty" jsonschema:"Side-effect nature: 'readonly' (queries state only), 'write' (creates or mutates state), or 'destructive' (deletes or irreversible changes)"`
	Categories   []Category `json:"categories,omitempty" jsonschema:"Domain categories: 'vcs' (git/gh), 'ci', 'container', 'cloud', 'fs', 'build' (make/mise/test), 'pkg', 'net', 'sys', 'text' (grep/jq), or 'other'"`
	Args         []ArgSpec  `json:"args,omitempty" jsonschema:"Positional argument specifications accepted by the snippet (name must match [a-zA-Z0-9_:/-])"`
	Output       string     `json:"output,omitempty" jsonschema:"Description of the snippet output format or content (max 1024 bytes)"`
	Tags         []Tag      `json:"tags,omitempty" jsonschema:"Key-value tag pairs for flexible classification (e.g. {key:'subcommand', value:'pr-view'}; allowed chars: [a-zA-Z0-9_:/-])"`
	Project      string     `json:"project,omitempty" jsonschema:"Project slug (auto-derived from git top-level directory if omitted; use 'global' for cross-repository shared snippets)"`
	Branch       string     `json:"branch,omitempty" jsonschema:"Branch slug (auto-derived from git branch or HEAD SHA if omitted; forced to 'main' when project is 'global')"`
	WorkDir      string     `json:"work_dir,omitempty" jsonschema:"Working directory used for git project/branch auto-derivation"`
	AllowComplex bool       `json:"allow_complex,omitempty" jsonschema:"Set true only after explicit user consultation to allow saving Level 3/4 snippets"`
}

// CreateOutput reports the result of snippet_create.
type CreateOutput struct {
	Saved                bool                `json:"saved"`
	ActionRequired       string              `json:"action_required,omitempty"`
	Name                 string              `json:"name"`
	Project              string              `json:"project"`
	Branch               string              `json:"branch"`
	Scope                Scope               `json:"scope"`
	Language             string              `json:"language"`
	Version              int                 `json:"version,omitempty"`
	Path                 string              `json:"path,omitempty"`
	DualPath             string              `json:"dual_path,omitempty"`
	SHA256               string              `json:"sha256,omitempty"`
	Inode                uint64              `json:"inode,omitempty"`
	DeprecatedVersions   []int               `json:"deprecated_versions,omitempty"`
	Audit                snippet.AuditReport `json:"audit"`
	PreExecutionNotice   string              `json:"pre_execution_notice,omitempty"`
	DirectInvocationHint string              `json:"direct_invocation_hint,omitempty"`
	NextAction           string              `json:"next_action,omitempty"`
}

// GetInput defines parameters for snippet_get.
type GetInput struct {
	Name        string `json:"name" jsonschema:"Snippet name"`
	Scope       Scope  `json:"scope,omitempty" jsonschema:"Snippet scope ('one-off' or 'reusable'; default 'one-off')"`
	Version     int    `json:"version,omitempty" jsonschema:"Optional version number to inspect (defaults to latest version)"`
	Project     string `json:"project,omitempty" jsonschema:"Project slug (auto-derived from git if omitted; use 'global' for shared snippets)"`
	Branch      string `json:"branch,omitempty" jsonschema:"Branch slug (auto-derived from git if omitted; forced to 'main' when project is 'global')"`
	WorkDir     string `json:"work_dir,omitempty" jsonschema:"Working directory for git auto-derivation"`
	ExcludeBody bool   `json:"exclude_body,omitempty" jsonschema:"Omit snippet source code body from the response (default false)"`
}

// GetOutput returns metadata, the selected version record, and the snippet source code body.
type GetOutput struct {
	Meta            SnippetMeta    `json:"meta"`
	SelectedVersion *VersionRecord `json:"selected_version,omitempty"`
	Body            string         `json:"body,omitempty"`
	BodyAvailable   bool           `json:"body_available"`
}

// ListInput defines parameters for snippet_list.
type ListInput struct {
	Project string        `json:"project,omitempty" jsonschema:"Filter by project slug (empty lists all projects; use 'global' for shared snippets)"`
	Branch  string        `json:"branch,omitempty" jsonschema:"Filter by branch slug (empty lists all branches; forced to 'main' when project is 'global' and branch is non-empty)"`
	Scope   Scope         `json:"scope,omitempty" jsonschema:"Filter by scope ('one-off' or 'reusable')"`
	Status  VersionStatus `json:"status,omitempty" jsonschema:"Filter by latest version status ('active', 'deprecated', 'cleaned')"`
	Filter  string        `json:"filter,omitempty" jsonschema:"Optional expr-lang boolean expression (max 1024 bytes). Available fields: name, project, branch, scope, language, extension, purpose, tools, access_mode, categories, args (name, description, required), output, tags (key, value), latest_version, latest_status, latest_audit_level, invocation_count, created_at, updated_at, body."`
	Limit   int           `json:"limit,omitempty" jsonschema:"Maximum number of snippets to return (default 10, max 50)"`
}

// SnippetSummary is a compact entry returned by snippet_list.
type SnippetSummary struct {
	Name            string        `json:"name"`
	Project         string        `json:"project"`
	Branch          string        `json:"branch"`
	Scope           Scope         `json:"scope"`
	Language        string        `json:"language"`
	Purpose         string        `json:"purpose,omitempty"`
	Tools           []string      `json:"tools,omitempty"`
	AccessMode      AccessMode    `json:"access_mode,omitempty"`
	Categories      []Category    `json:"categories,omitempty"`
	Args            []ArgSpec     `json:"args,omitempty"`
	Output          string        `json:"output,omitempty"`
	Tags            []Tag         `json:"tags,omitempty"`
	LatestVersion   int           `json:"latest_version"`
	LatestStatus    VersionStatus `json:"latest_status"`
	LatestPath      string        `json:"latest_path"`
	LatestDualPath  string        `json:"latest_dual_path"`
	LatestAuditLvl  int           `json:"latest_audit_level"`
	InvocationCount int           `json:"invocation_count"`
	UpdatedAt       string        `json:"updated_at"`
}

// ListOutput returns matching managed snippets.
// Total is the total count of matched snippets before Limit is applied;
// Truncated is true when Total exceeds the applied Limit.
type ListOutput struct {
	Snippets  []SnippetSummary `json:"snippets"`
	Total     int              `json:"total"`
	Truncated bool             `json:"truncated,omitempty"`
}

// VerifyInput defines parameters for snippet_verify.
type VerifyInput struct {
	Name    string `json:"name" jsonschema:"Snippet name"`
	Scope   Scope  `json:"scope,omitempty" jsonschema:"Snippet scope ('one-off' or 'reusable'; default 'one-off')"`
	Version int    `json:"version,omitempty" jsonschema:"Version number to verify (defaults to latest version)"`
	Project string `json:"project,omitempty" jsonschema:"Project slug (auto-derived from git if omitted; use 'global' for shared snippets)"`
	Branch  string `json:"branch,omitempty" jsonschema:"Branch slug (auto-derived from git if omitted; forced to 'main' when project is 'global')"`
	WorkDir string `json:"work_dir,omitempty" jsonschema:"Working directory for git auto-derivation"`
}

// VerifyOutput reports integrity and executability status prior to host execution.
type VerifyOutput struct {
	Valid                bool          `json:"valid"`
	Name                 string        `json:"name"`
	Version              int           `json:"version"`
	Status               VersionStatus `json:"status"`
	Path                 string        `json:"path"`
	DualPath             string        `json:"dual_path"`
	ExpectedSHA256       string        `json:"expected_sha256"`
	ActualSHA256         string        `json:"actual_sha256,omitempty"`
	ExpectedInode        uint64        `json:"expected_inode,omitempty"`
	ActualInode          uint64        `json:"actual_inode,omitempty"`
	Executable           bool          `json:"executable"`
	Immutable            bool          `json:"immutable"`
	Issues               []string      `json:"issues"`
	PreExecutionNotice   string        `json:"pre_execution_notice,omitempty"`
	DirectInvocationHint string        `json:"direct_invocation_hint,omitempty"`
	NextAction           string        `json:"next_action,omitempty"`
}

// RecordInvocationInput defines parameters for snippet_record_invocation.
type RecordInvocationInput struct {
	Name       string   `json:"name" jsonschema:"Snippet name"`
	Scope      Scope    `json:"scope,omitempty" jsonschema:"Snippet scope ('one-off' or 'reusable'; default 'one-off')"`
	Version    int      `json:"version,omitempty" jsonschema:"Executed version number (defaults to latest version)"`
	Args       []string `json:"args,omitempty" jsonschema:"CLI arguments passed to the snippet"`
	ExitCode   int      `json:"exit_code" jsonschema:"Process exit code returned by host execution"`
	DurationMs int64    `json:"duration_ms,omitempty" jsonschema:"Execution duration in milliseconds"`
	Note       string   `json:"note,omitempty" jsonschema:"Optional concise outcome note"`
	Project    string   `json:"project,omitempty" jsonschema:"Project slug (auto-derived from git if omitted; use 'global' for shared snippets)"`
	Branch     string   `json:"branch,omitempty" jsonschema:"Branch slug (auto-derived from git if omitted; forced to 'main' when project is 'global')"`
	WorkDir    string   `json:"work_dir,omitempty" jsonschema:"Working directory for git auto-derivation"`
}

// RecordInvocationOutput confirms an invocation entry was recorded.
type RecordInvocationOutput struct {
	Recorded        bool             `json:"recorded"`
	Name            string           `json:"name"`
	Version         int              `json:"version"`
	TotalRecorded   int              `json:"total_recorded"`
	LastInvocation  InvocationRecord `json:"last_invocation"`
	MetaStoragePath string           `json:"meta_storage_path"`
}

// DeprecateInput defines parameters for snippet_deprecate.
type DeprecateInput struct {
	Name    string `json:"name" jsonschema:"Snippet name"`
	Scope   Scope  `json:"scope,omitempty" jsonschema:"Snippet scope ('one-off' or 'reusable'; default 'one-off')"`
	Version int    `json:"version,omitempty" jsonschema:"Version number to deprecate (0 deprecates all active versions)"`
	Project string `json:"project,omitempty" jsonschema:"Project slug (auto-derived from git if omitted; use 'global' for shared snippets)"`
	Branch  string `json:"branch,omitempty" jsonschema:"Branch slug (auto-derived from git if omitted; forced to 'main' when project is 'global')"`
	WorkDir string `json:"work_dir,omitempty" jsonschema:"Working directory for git auto-derivation"`
}

// DeprecateOutput reports which versions were marked deprecated and stripped of execute permission.
type DeprecateOutput struct {
	Name               string `json:"name"`
	DeprecatedVersions []int  `json:"deprecated_versions"`
}

// CleanupInput defines parameters for snippet_cleanup.
type CleanupInput struct {
	Project             string `json:"project,omitempty" jsonschema:"Filter by project slug (auto-derived if empty and all_projects is false; use 'global' for shared snippets)"`
	Branch              string `json:"branch,omitempty" jsonschema:"Filter by branch slug (empty cleans all branches in project; forced to 'main' when project is 'global' and branch is non-empty)"`
	Scope               Scope  `json:"scope,omitempty" jsonschema:"Filter by scope ('one-off' or 'reusable')"`
	Name                string `json:"name,omitempty" jsonschema:"Optional specific snippet name to clean"`
	IncludeActiveOneOff bool   `json:"include_active_one_off,omitempty" jsonschema:"When true, also remove active one-off snippet files (reusable active files are never removed)"`
	DryRun              bool   `json:"dry_run,omitempty" jsonschema:"When true, report files that would be removed without deleting them"`
	AllProjects         bool   `json:"all_projects,omitempty" jsonschema:"When true, clean across all projects under snippet root"`
	WorkDir             string `json:"work_dir,omitempty" jsonschema:"Working directory for git auto-derivation"`
}

// CleanupOutput reports files removed (or slated for removal in dry_run mode).
type CleanupOutput struct {
	DryRun       bool     `json:"dry_run"`
	RemovedFiles []string `json:"removed_files"`
	RemovedCount int      `json:"removed_count"`
}
