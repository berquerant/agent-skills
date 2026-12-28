package worktree

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

// maxPlanTargets bounds the number of repositories planned in a single worktree_plan_commands call
// (64 covers large multi-repo workspaces while keeping approval summaries and payloads well within MCP output limits).
const maxPlanTargets = 64

func validatePlanInput(in PlanCommandsInput) (StagingMode, error) {
	if len(in.Targets) == 0 {
		return "", fmt.Errorf("at least one target is required")
	}
	if len(in.Targets) > maxPlanTargets {
		return "", fmt.Errorf("targets count (%d) exceeds max (%d)", len(in.Targets), maxPlanTargets)
	}
	if in.Skill != SkillGitWorktree && in.Skill != SkillCrossRepoWorktree {
		return "", fmt.Errorf("invalid skill %q (expected git-worktree or cross-repo-worktree)", in.Skill)
	}
	if in.Skill == SkillCrossRepoWorktree && strings.TrimSpace(in.AnchorRoot) == "" {
		return "", fmt.Errorf("anchor_root is required for cross-repo-worktree")
	}
	if err := validatePathInput("anchor_root", in.AnchorRoot); err != nil {
		return "", err
	}
	mode := in.StagingMode
	switch mode {
	case "", StagingDetach, StagingBranch, StagingLocalClone:
	default:
		return "", fmt.Errorf("invalid staging_mode %q (expected worktree_detach, worktree_branch, or local_clone)", mode)
	}
	if in.Skill == SkillGitWorktree && mode == StagingLocalClone {
		return "", fmt.Errorf("staging_mode %q is only supported for cross-repo-worktree", mode)
	}
	if in.Skill == SkillCrossRepoWorktree && mode == "" {
		mode = StagingDetach
	}
	return mode, nil
}

// PlanCommands synthesizes shell-safe commands and sandbox boundary metadata
// for git-worktree or cross-repo-worktree without executing git.
func PlanCommands(in PlanCommandsInput) (PlanCommandsOutput, error) {
	mode, err := validatePlanInput(in)
	if err != nil {
		return PlanCommandsOutput{}, err
	}

	pctx := planContext{
		skill:      in.Skill,
		action:     in.Action,
		mode:       mode,
		anchorRoot: in.AnchorRoot,
	}

	var out PlanCommandsOutput
	if pctx.skill == SkillCrossRepoWorktree && pctx.action == ActionSetup {
		qa := shellQuote(filepath.Clean(in.AnchorRoot))
		out.ExcludeSnippet = fmt.Sprintf(
			"(cd -- %s && exclude=$(git rev-parse --git-path info/exclude) && mkdir -p -- \"$(dirname \"$exclude\")\" && (grep -qxF '/.git-worktree/' \"$exclude\" 2>/dev/null || printf '\\n/.git-worktree/\\n' >> \"$exclude\"))",
			qa,
		)
	}

	for _, t := range in.Targets {
		cmds, err := pctx.planTarget(t)
		if err != nil {
			return PlanCommandsOutput{}, err
		}
		out.Commands = append(out.Commands, cmds...)
	}

	out.ApprovalSummary = pctx.approvalSummary(in.Targets)
	return out, nil
}

type planContext struct {
	skill      SkillName
	action     PlanAction
	mode       StagingMode
	anchorRoot string
}

func validateExternalMountPath(anchorRoot, mount string) error {
	cleanAnchor := filepath.Clean(strings.TrimSpace(anchorRoot))
	cleanMount := filepath.Clean(strings.TrimSpace(mount))
	extRoot := filepath.Join(cleanAnchor, ".git-worktree", "_external")
	rel, err := filepath.Rel(extRoot, cleanMount)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("mount_path %q must reside strictly inside %q", mount, extRoot)
	}
	return nil
}

func (c planContext) planTarget(t TargetSpec) ([]PlannedCommand, error) {
	target := strings.TrimSpace(t.TargetPath)
	if target == "" {
		return nil, fmt.Errorf("target_path is required")
	}
	if err := validatePathInput("target_path", target); err != nil {
		return nil, err
	}
	qt := shellQuote(filepath.Clean(target))

	switch c.action {
	case ActionPreflight:
		return c.planPreflight(qt, t)
	case ActionSetup:
		return c.planSetup(qt, t)
	case ActionTeardown:
		return c.planTeardown(qt, t)
	default:
		return nil, fmt.Errorf("invalid action %q (expected preflight, setup, or teardown)", c.action)
	}
}

func (c planContext) planPreflight(quotedTarget string, t TargetSpec) ([]PlannedCommand, error) {
	external := c.skill == SkillCrossRepoWorktree
	cmds := []PlannedCommand{
		{
			Step:               "fetch_origin",
			Command:            fmt.Sprintf("git -C %s fetch --prune origin", quotedTarget),
			TouchesExternalGit: external,
		},
		{
			Step:               "resolve_default_branch",
			Command:            fmt.Sprintf("git -C %s symbolic-ref --short refs/remotes/origin/HEAD", quotedTarget),
			TouchesExternalGit: external,
		},
	}
	if br := strings.TrimSpace(t.BranchName); br != "" {
		if err := validateSegment("branch_name", br); err != nil {
			return nil, err
		}
		cmds = append(cmds, PlannedCommand{
			Step:               "check_branch_collision",
			Command:            fmt.Sprintf("git -C %s show-ref --verify --quiet %s", quotedTarget, shellQuote("refs/heads/"+br)),
			TouchesExternalGit: external,
			Note:               "Exit code 0 means branch already exists locally.",
		}, PlannedCommand{
			Step:               "check_remote_branch_collision",
			Command:            fmt.Sprintf("git -C %s show-ref --verify --quiet %s", quotedTarget, shellQuote("refs/remotes/origin/"+br)),
			TouchesExternalGit: external,
			Note:               "Exit code 0 means branch already exists on origin (run after fetch_origin).",
		})
	}
	return cmds, nil
}

func (c planContext) planSetup(quotedTarget string, t TargetSpec) ([]PlannedCommand, error) {
	mount := strings.TrimSpace(t.MountPath)
	if mount == "" {
		return nil, fmt.Errorf("mount_path is required for setup")
	}
	if err := validatePathInput("mount_path", mount); err != nil {
		return nil, err
	}
	if c.skill == SkillCrossRepoWorktree {
		if err := validateExternalMountPath(c.anchorRoot, mount); err != nil {
			return nil, err
		}
	}
	cleanMount := filepath.Clean(mount)
	qm := shellQuote(cleanMount)
	parentDir := shellQuote(filepath.Dir(cleanMount))

	cmds := []PlannedCommand{
		{
			Step:               "mkdir_parent",
			Command:            fmt.Sprintf("mkdir -p -- %s", parentDir),
			TouchesExternalGit: false,
		},
	}

	baseRef := strings.TrimSpace(t.BaseRef)
	if baseRef == "" {
		baseRef = "HEAD"
	}
	if err := validateSegment("base_ref", baseRef); err != nil {
		return nil, err
	}

	if c.skill == SkillCrossRepoWorktree && c.mode == StagingLocalClone {
		cloneCmds, err := localCloneCommands(localCloneSpec{
			targetPath:  t.TargetPath,
			quotedMount: qm,
			baseRef:     baseRef,
			depth:       t.CloneDepth,
		})
		if err != nil {
			return nil, err
		}
		return append(cmds, cloneCmds...), nil
	}

	if c.mode == StagingDetach {
		cmds = append(cmds, PlannedCommand{
			Step:               "worktree_add_detach",
			Command:            fmt.Sprintf("git -C %s worktree add --detach %s %s", quotedTarget, qm, shellQuote(baseRef)),
			TouchesExternalGit: c.skill == SkillCrossRepoWorktree,
		})
		return cmds, nil
	}

	br := strings.TrimSpace(t.BranchName)
	if br == "" {
		return nil, fmt.Errorf("branch_name is required for branch worktree setup")
	}
	if err := validateSegment("branch_name", br); err != nil {
		return nil, err
	}
	cmds = append(cmds, PlannedCommand{
		Step:               "worktree_add_branch",
		Command:            fmt.Sprintf("git -C %s worktree add %s -b %s %s", quotedTarget, qm, shellQuote(br), shellQuote(baseRef)),
		TouchesExternalGit: c.skill == SkillCrossRepoWorktree,
	})
	return cmds, nil
}

func (c planContext) planTeardown(quotedTarget string, t TargetSpec) ([]PlannedCommand, error) {
	mount := strings.TrimSpace(t.MountPath)
	if mount == "" {
		return nil, fmt.Errorf("mount_path is required for teardown")
	}
	if err := validatePathInput("mount_path", mount); err != nil {
		return nil, err
	}
	if c.skill == SkillCrossRepoWorktree {
		if err := validateExternalMountPath(c.anchorRoot, mount); err != nil {
			return nil, err
		}
	}
	qm := shellQuote(filepath.Clean(mount))

	if c.skill == SkillCrossRepoWorktree && c.mode == StagingLocalClone {
		return []PlannedCommand{
			{
				Step:                   "remove_local_clone",
				Command:                fmt.Sprintf("rm -rf -- %s", qm),
				TouchesExternalGit:     false,
				RequiresConfirmIfDirty: true,
				Note:                   "Confirm with user before deleting local clone directory.",
			},
		}, nil
	}

	return []PlannedCommand{
		{
			Step:                   "worktree_remove",
			Command:                fmt.Sprintf("git -C %s worktree remove -- %s", quotedTarget, qm),
			TouchesExternalGit:     c.skill == SkillCrossRepoWorktree,
			RequiresConfirmIfDirty: true,
			Note:                   "Fails safely if dirty; confirm with user before passing --force.",
		},
		{
			Step:               "worktree_prune",
			Command:            fmt.Sprintf("git -C %s worktree prune", quotedTarget),
			TouchesExternalGit: c.skill == SkillCrossRepoWorktree,
		},
	}, nil
}

func (c planContext) approvalSummary(targets []TargetSpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### Worktree Plan (%s / %s", c.skill, c.action)
	if c.mode != "" {
		fmt.Fprintf(&b, " / %s", c.mode)
	}
	b.WriteString(")\n\n| Target | Mount Path | Base Ref | Branch |\n|---|---|---|---|\n")
	for _, t := range targets {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n",
			sanitizeTableCell(t.TargetPath),
			sanitizeTableCell(orDash(t.MountPath)),
			sanitizeTableCell(orDash(t.BaseRef)),
			sanitizeTableCell(orDash(t.BranchName)),
		)
	}
	return b.String()
}

type localCloneSpec struct {
	targetPath  string
	quotedMount string
	baseRef     string
	depth       int
}

// localCloneCommands builds a self-contained clone pinned to spec.baseRef.
// It fetches over file:// (plain local-path clones ignore --depth) so that
// remote-tracking refs such as origin/main resolve to the target's
// refs/remotes/origin/main rather than a possibly stale local branch.
// Other remotes (e.g. upstream/main) are left to git's ref DWIM rules.
// depth 0 fetches full history so git log/blame stay meaningful.
func localCloneCommands(spec localCloneSpec) ([]PlannedCommand, error) {
	if spec.depth < 0 {
		return nil, fmt.Errorf("clone_depth must be >= 0, got %d", spec.depth)
	}
	clean := filepath.Clean(strings.TrimSpace(spec.targetPath))
	if !filepath.IsAbs(clean) {
		return nil, fmt.Errorf("local_clone mode requires an absolute target_path, got %q", spec.targetPath)
	}
	if strings.ContainsAny(spec.baseRef, ": \t\r\n") || strings.HasPrefix(spec.baseRef, "+") {
		return nil, fmt.Errorf("invalid base_ref %q: refspec metacharacters are not allowed", spec.baseRef)
	}
	fileURL := shellQuote((&url.URL{Scheme: "file", Path: filepath.ToSlash(clean)}).String())
	refspec := spec.baseRef
	if strings.HasPrefix(spec.baseRef, "origin/") {
		refspec = "refs/remotes/" + spec.baseRef
	}
	depthArg := ""
	if spec.depth > 0 {
		depthArg = fmt.Sprintf(" --depth %d", spec.depth)
	}
	return []PlannedCommand{
		{
			Step:               "local_clone_init",
			Command:            fmt.Sprintf("git init -q -- %s", spec.quotedMount),
			TouchesExternalGit: false,
			Note:               "Ensure the mount path does not already exist; git init silently reinitializes existing repositories.",
		},
		{
			Step:               "local_clone_fetch",
			Command:            fmt.Sprintf("git -C %s fetch -q%s %s %s", spec.quotedMount, depthArg, fileURL, shellQuote(refspec)),
			TouchesExternalGit: true,
			Note:               "Reads target objects once; afterwards git history commands stay inside the anchor workspace.",
		},
		{
			Step:               "local_clone_checkout",
			Command:            fmt.Sprintf("git -C %s checkout -q --detach FETCH_HEAD", spec.quotedMount),
			TouchesExternalGit: false,
		},
	}, nil
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func sanitizeTableCell(s string) string {
	r := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "|", "\\|", "`", "'")
	return r.Replace(s)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
