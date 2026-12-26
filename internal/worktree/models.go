package worktree

// PathMode identifies the worktree directory layout convention.
type PathMode string

const (
	ModeShared   PathMode = "shared"   // <WORKTREE_ROOT>/<owner>/<repo>/<branch>
	ModeLocal    PathMode = "local"    // <anchor>/.git-worktree/<branch>
	ModeExternal PathMode = "external" // <anchor>/.git-worktree/_external/<repo>/<branch>
)

// SkillName identifies which worktree skill is requesting command synthesis.
type SkillName string

const (
	SkillGitWorktree       SkillName = "git-worktree"
	SkillCrossRepoWorktree SkillName = "cross-repo-worktree"
)

// PlanAction identifies the lifecycle phase for command synthesis.
type PlanAction string

const (
	ActionPreflight PlanAction = "preflight"
	ActionSetup     PlanAction = "setup"
	ActionTeardown  PlanAction = "teardown"
)

// StagingMode identifies how an external repository is staged in cross-repo-worktree.
type StagingMode string

const (
	StagingDetach     StagingMode = "worktree_detach" // Detached git worktree sharing the target object store.
	StagingBranch     StagingMode = "worktree_branch" // New-branch git worktree sharing the target object store.
	StagingLocalClone StagingMode = "local_clone"     // Isolated local clone fetched via file:// URL.
)

// ResolvePathInput specifies parameters for worktree_resolve_path.
type ResolvePathInput struct {
	Mode        PathMode `json:"mode" jsonschema:"Path layout mode: shared, local, or external"`
	RootDir     string   `json:"root_dir" jsonschema:"WORKTREE_ROOT (shared) or anchor repository root (local/external)"`
	RemoteURL   string   `json:"remote_url,omitempty" jsonschema:"Optional git remote URL (SSH or HTTPS) to extract owner/repo"`
	Owner       string   `json:"owner,omitempty" jsonschema:"Optional repository owner/group override"`
	Repo        string   `json:"repo,omitempty" jsonschema:"Optional repository name override"`
	BranchOrRef string   `json:"branch_or_ref" jsonschema:"Branch name or detached ref"`
}

// ResolvePathOutput holds the deterministic worktree path and normalized metadata.
type ResolvePathOutput struct {
	Path            string   `json:"path"`
	Owner           string   `json:"owner,omitempty"`
	Repo            string   `json:"repo,omitempty"`
	SanitizedBranch string   `json:"sanitized_branch"`
	Warnings        []string `json:"warnings,omitempty"`
}

// TargetSpec describes one repository target for command planning.
type TargetSpec struct {
	TargetPath string `json:"target_path" jsonschema:"Path to the source git repository"`
	MountPath  string `json:"mount_path,omitempty" jsonschema:"Target worktree or clone mount path (required for setup/teardown)"`
	BaseRef    string `json:"base_ref,omitempty" jsonschema:"Base ref (e.g. origin/main) for setup"`
	BranchName string `json:"branch_name,omitempty" jsonschema:"New branch name (for worktree_branch or git-worktree setup)"`
	CloneDepth int    `json:"clone_depth,omitempty" jsonschema:"History depth for local_clone setup: 0 (default) fetches full history for git log/blame, N>0 fetches a shallow clone of N commits"`
}

// PlanCommandsInput specifies parameters for worktree_plan_commands.
type PlanCommandsInput struct {
	Skill       SkillName    `json:"skill" jsonschema:"Target skill: git-worktree or cross-repo-worktree"`
	Action      PlanAction   `json:"action" jsonschema:"Lifecycle action: preflight, setup, or teardown"`
	StagingMode StagingMode  `json:"staging_mode,omitempty" jsonschema:"Staging mode for cross-repo-worktree: worktree_detach, worktree_branch, or local_clone"`
	AnchorRoot  string       `json:"anchor_root,omitempty" jsonschema:"Anchor repository R root path (required for cross-repo-worktree)"`
	Targets     []TargetSpec `json:"targets" jsonschema:"Target repositories to plan commands for"`
}

// PlannedCommand represents a single shell-safe command with sandbox boundary metadata.
type PlannedCommand struct {
	Step                   string `json:"step"`
	Command                string `json:"command"`
	WorkingDir             string `json:"working_dir,omitempty"`
	TouchesExternalGit     bool   `json:"touches_external_git"`
	RequiresConfirmIfDirty bool   `json:"requires_confirmation_if_dirty,omitempty"`
	Note                   string `json:"note,omitempty"`
}

// PlanCommandsOutput holds synthesized commands and an approval summary.
type PlanCommandsOutput struct {
	ExcludeSnippet  string           `json:"exclude_snippet,omitempty"`
	Commands        []PlannedCommand `json:"commands"`
	ApprovalSummary string           `json:"approval_summary"`
}
