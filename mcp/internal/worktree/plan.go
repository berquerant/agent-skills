package worktree

import (
	"fmt"
	"path/filepath"
	"strings"
)

// PlanCommands synthesizes shell-safe commands and sandbox boundary metadata
// for git-worktree or cross-repo-worktree without executing git.
func PlanCommands(in PlanCommandsInput) (PlanCommandsOutput, error) {
	if len(in.Targets) == 0 {
		return PlanCommandsOutput{}, fmt.Errorf("at least one target is required")
	}
	if in.Skill != SkillGitWorktree && in.Skill != SkillCrossRepoWorktree {
		return PlanCommandsOutput{}, fmt.Errorf("invalid skill %q (expected git-worktree or cross-repo-worktree)", in.Skill)
	}
	if in.Skill == SkillCrossRepoWorktree && strings.TrimSpace(in.AnchorRoot) == "" {
		return PlanCommandsOutput{}, fmt.Errorf("anchor_root is required for cross-repo-worktree")
	}
	if err := validatePathInput("anchor_root", in.AnchorRoot); err != nil {
		return PlanCommandsOutput{}, err
	}

	mode := in.StagingMode
	if in.Skill == SkillCrossRepoWorktree && mode == "" {
		mode = StagingDetach
	}

	var out PlanCommandsOutput
	if in.Skill == SkillCrossRepoWorktree && in.Action == ActionSetup {
		qa := shellQuote(filepath.Clean(in.AnchorRoot))
		out.ExcludeSnippet = fmt.Sprintf(
			"exclude=$(git -C %s rev-parse --git-path info/exclude) && mkdir -p \"$(dirname \"$exclude\")\" && (grep -qxF '/.git-worktree/' \"$exclude\" 2>/dev/null || printf '\\n/.git-worktree/\\n' >> \"$exclude\")",
			qa,
		)
	}

	for _, t := range in.Targets {
		cmds, err := planTargetCommands(in.Skill, in.Action, mode, t)
		if err != nil {
			return PlanCommandsOutput{}, err
		}
		out.Commands = append(out.Commands, cmds...)
	}

	out.ApprovalSummary = buildApprovalSummary(in.Skill, in.Action, mode, in.Targets)
	return out, nil
}

func planTargetCommands(skill SkillName, action PlanAction, mode StagingMode, t TargetSpec) ([]PlannedCommand, error) {
	target := strings.TrimSpace(t.TargetPath)
	if target == "" {
		return nil, fmt.Errorf("target_path is required")
	}
	if err := validatePathInput("target_path", target); err != nil {
		return nil, err
	}
	qt := shellQuote(filepath.Clean(target))

	switch action {
	case ActionPreflight:
		cmds := []PlannedCommand{
			{
				Step:               "fetch_origin",
				Command:            fmt.Sprintf("git -C %s fetch --prune origin", qt),
				TouchesExternalGit: skill == SkillCrossRepoWorktree,
			},
			{
				Step:               "resolve_default_branch",
				Command:            fmt.Sprintf("git -C %s symbolic-ref --short refs/remotes/origin/HEAD", qt),
				TouchesExternalGit: skill == SkillCrossRepoWorktree,
			},
		}
		if br := strings.TrimSpace(t.BranchName); br != "" {
			if err := validateSegment("branch_name", br); err != nil {
				return nil, err
			}
			cmds = append(cmds, PlannedCommand{
				Step:               "check_branch_collision",
				Command:            fmt.Sprintf("git -C %s show-ref --verify --quiet %s", qt, shellQuote("refs/heads/"+br)),
				TouchesExternalGit: skill == SkillCrossRepoWorktree,
				Note:               "Exit code 0 means branch already exists locally.",
			}, PlannedCommand{
				Step:               "check_remote_branch_collision",
				Command:            fmt.Sprintf("git -C %s show-ref --verify --quiet %s", qt, shellQuote("refs/remotes/origin/"+br)),
				TouchesExternalGit: skill == SkillCrossRepoWorktree,
				Note:               "Exit code 0 means branch already exists on origin (run after fetch_origin).",
			})
		}
		return cmds, nil

	case ActionSetup:
		return planSetupCommands(skill, mode, qt, t)

	case ActionTeardown:
		return planTeardownCommands(skill, mode, qt, t)

	default:
		return nil, fmt.Errorf("invalid action %q (expected preflight, setup, or teardown)", action)
	}
}

func planSetupCommands(skill SkillName, mode StagingMode, quotedTarget string, t TargetSpec) ([]PlannedCommand, error) {
	mount := strings.TrimSpace(t.MountPath)
	if mount == "" {
		return nil, fmt.Errorf("mount_path is required for setup")
	}
	if err := validatePathInput("mount_path", mount); err != nil {
		return nil, err
	}
	cleanMount := filepath.Clean(mount)
	qm := shellQuote(cleanMount)
	parentDir := shellQuote(filepath.Dir(cleanMount))

	cmds := []PlannedCommand{
		{
			Step:               "mkdir_parent",
			Command:            fmt.Sprintf("mkdir -p %s", parentDir),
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

	if skill == SkillCrossRepoWorktree && mode == StagingLocalClone {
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

	if mode == StagingDetach {
		cmds = append(cmds, PlannedCommand{
			Step:               "worktree_add_detach",
			Command:            fmt.Sprintf("git -C %s worktree add --detach %s %s", quotedTarget, qm, shellQuote(baseRef)),
			TouchesExternalGit: skill == SkillCrossRepoWorktree,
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
		TouchesExternalGit: skill == SkillCrossRepoWorktree,
	})
	return cmds, nil
}

func planTeardownCommands(skill SkillName, mode StagingMode, quotedTarget string, t TargetSpec) ([]PlannedCommand, error) {
	mount := strings.TrimSpace(t.MountPath)
	if mount == "" {
		return nil, fmt.Errorf("mount_path is required for teardown")
	}
	if err := validatePathInput("mount_path", mount); err != nil {
		return nil, err
	}
	qm := shellQuote(filepath.Clean(mount))

	if skill == SkillCrossRepoWorktree && mode == StagingLocalClone {
		return []PlannedCommand{
			{
				Step:                   "remove_local_clone",
				Command:                fmt.Sprintf("rm -rf %s", qm),
				TouchesExternalGit:     false,
				RequiresConfirmIfDirty: true,
				Note:                   "Confirm with user before deleting local clone directory.",
			},
		}, nil
	}

	return []PlannedCommand{
		{
			Step:                   "worktree_remove",
			Command:                fmt.Sprintf("git -C %s worktree remove %s", quotedTarget, qm),
			TouchesExternalGit:     skill == SkillCrossRepoWorktree,
			RequiresConfirmIfDirty: true,
			Note:                   "Fails safely if dirty; confirm with user before passing --force.",
		},
		{
			Step:               "worktree_prune",
			Command:            fmt.Sprintf("git -C %s worktree prune", quotedTarget),
			TouchesExternalGit: skill == SkillCrossRepoWorktree,
		},
	}, nil
}

func buildApprovalSummary(skill SkillName, action PlanAction, mode StagingMode, targets []TargetSpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### Worktree Plan (%s / %s", skill, action)
	if mode != "" {
		fmt.Fprintf(&b, " / %s", mode)
	}
	b.WriteString(")\n\n| Target | Mount Path | Base Ref | Branch |\n|---|---|---|---|\n")
	for _, t := range targets {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n",
			t.TargetPath,
			orDash(t.MountPath),
			orDash(t.BaseRef),
			orDash(t.BranchName),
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
	fileURL := shellQuote("file://" + filepath.ToSlash(clean))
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
			Command:            fmt.Sprintf("git init -q %s", spec.quotedMount),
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

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
