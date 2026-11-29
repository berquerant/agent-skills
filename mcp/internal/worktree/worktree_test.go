package worktree_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/worktree"
)

func TestParseRemoteURL(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		wantOwner string
		wantRepo  string
		wantErr   bool
	}{
		{
			name:      "ssh scp",
			url:       "git@github.com:example-org/sample-repo.git",
			wantOwner: "example-org",
			wantRepo:  "sample-repo",
		},
		{
			name:      "https",
			url:       "https://github.com/example-org/sample-repo.git",
			wantOwner: "example-org",
			wantRepo:  "sample-repo",
		},
		{
			name:      "gitlab subgroup",
			url:       "https://gitlab.example.com/group/subgroup/service",
			wantOwner: "group/subgroup",
			wantRepo:  "service",
		},
		{
			name:    "invalid",
			url:     "not-a-url",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := worktree.ParseRemoteURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRemoteURL(%q) error = %v, wantErr %v", tt.url, err, tt.wantErr)
			}
			if owner != tt.wantOwner || repo != tt.wantRepo {
				t.Fatalf("got (%q, %q), want (%q, %q)", owner, repo, tt.wantOwner, tt.wantRepo)
			}
		})
	}
}

func TestResolvePath(t *testing.T) {
	tests := []struct {
		name     string
		input    worktree.ResolvePathInput
		wantPath string
		wantErr  bool
	}{
		{
			name: "shared from remote_url",
			input: worktree.ResolvePathInput{
				Mode:        worktree.ModeShared,
				RootDir:     "/tmp/worktrees",
				RemoteURL:   "git@github.com:example-org/app.git",
				BranchOrRef: "feat/add-login",
			},
			wantPath: filepath.FromSlash("/tmp/worktrees/example-org/app/feat-add-login"),
		},
		{
			name: "local",
			input: worktree.ResolvePathInput{
				Mode:        worktree.ModeLocal,
				RootDir:     "/tmp/anchor",
				BranchOrRef: "fix/bug_1",
			},
			wantPath: filepath.FromSlash("/tmp/anchor/.git-worktree/fix-bug_1"),
		},
		{
			name: "external",
			input: worktree.ResolvePathInput{
				Mode:        worktree.ModeExternal,
				RootDir:     "/tmp/anchor",
				RemoteURL:   "https://github.com/example-org/shared-lib.git",
				BranchOrRef: "origin/main",
			},
			wantPath: filepath.FromSlash("/tmp/anchor/.git-worktree/_external/shared-lib/origin-main"),
		},
		{
			name: "reject traversal",
			input: worktree.ResolvePathInput{
				Mode:        worktree.ModeLocal,
				RootDir:     "/tmp/anchor",
				BranchOrRef: "../../etc/passwd",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := worktree.ResolvePath(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ResolvePath() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && out.Path != tt.wantPath {
				t.Fatalf("got path %q, want %q", out.Path, tt.wantPath)
			}
		})
	}
}

func TestPlanCommands(t *testing.T) {
	out, err := worktree.PlanCommands(worktree.PlanCommandsInput{
		Skill:       worktree.SkillCrossRepoWorktree,
		Action:      worktree.ActionSetup,
		StagingMode: worktree.StagingBranch,
		AnchorRoot:  "/tmp/anchor repo",
		Targets: []worktree.TargetSpec{
			{
				TargetPath: "/tmp/external-repo",
				MountPath:  "/tmp/anchor repo/.git-worktree/_external/external-repo/feat-x",
				BaseRef:    "origin/main",
				BranchName: "feat/x",
			},
		},
	})
	if err != nil {
		t.Fatalf("PlanCommands() error = %v", err)
	}
	if !strings.Contains(out.ExcludeSnippet, "'/tmp/anchor repo/.git/info/exclude'") {
		t.Fatalf("unexpected exclude snippet: %s", out.ExcludeSnippet)
	}
	if len(out.Commands) != 2 {
		t.Fatalf("got %d commands, want 2", len(out.Commands))
	}
	if !out.Commands[1].TouchesExternalGit {
		t.Fatalf("expected worktree_add_branch to mark TouchesExternalGit=true")
	}
	if !strings.Contains(out.Commands[1].Command, "worktree add") {
		t.Fatalf("unexpected command: %s", out.Commands[1].Command)
	}
}

func TestFeatureMetadata(t *testing.T) {
	f := worktree.NewFeature()
	if f.Name() != "worktree" {
		t.Fatalf("got Name() = %q, want worktree", f.Name())
	}
	if len(f.Tools()) != 3 {
		t.Fatalf("got %d tools, want 3", len(f.Tools()))
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestPlanCommandsLifecycleAndGuards(t *testing.T) {
	t.Run("preflight with branch check", func(t *testing.T) {
		out, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:      worktree.SkillCrossRepoWorktree,
			Action:     worktree.ActionPreflight,
			AnchorRoot: "/tmp/anchor",
			Targets: []worktree.TargetSpec{
				{TargetPath: "/tmp/ext", BranchName: "feat/test"},
			},
		})
		if err != nil {
			t.Fatalf("PlanCommands() error = %v", err)
		}
		if len(out.Commands) != 3 {
			t.Fatalf("got %d commands, want 3", len(out.Commands))
		}
	})

	t.Run("teardown worktree and local_clone", func(t *testing.T) {
		wtOut, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillGitWorktree,
			Action:      worktree.ActionTeardown,
			StagingMode: worktree.StagingBranch,
			Targets: []worktree.TargetSpec{
				{TargetPath: "/tmp/repo", MountPath: "/tmp/repo/.git-worktree/feat-x"},
			},
		})
		if err != nil || len(wtOut.Commands) != 2 || !wtOut.Commands[0].RequiresConfirmIfDirty {
			t.Fatalf("unexpected teardown output: %+v, err=%v", wtOut, err)
		}

		cloneOut, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillCrossRepoWorktree,
			Action:      worktree.ActionTeardown,
			StagingMode: worktree.StagingLocalClone,
			AnchorRoot:  "/tmp/anchor",
			Targets: []worktree.TargetSpec{
				{TargetPath: "/tmp/ext", MountPath: "/tmp/anchor/.git-worktree/_external/ext/main"},
			},
		})
		if err != nil || len(cloneOut.Commands) != 1 || cloneOut.Commands[0].TouchesExternalGit {
			t.Fatalf("unexpected local_clone teardown: %+v, err=%v", cloneOut, err)
		}
	})

	t.Run("reject sensitive path via guard", func(t *testing.T) {
		_, err := worktree.ResolvePath(worktree.ResolvePathInput{
			Mode:        worktree.ModeLocal,
			RootDir:     "/path/to/home/.ssh/config",
			BranchOrRef: "main",
		})
		if err == nil {
			t.Fatalf("expected guard error for sensitive path")
		}
	})
}

func TestParseWorktreeList(t *testing.T) {
	porcelain := strings.Join([]string{
		"worktree /tmp/ext",
		"HEAD 1111111111111111111111111111111111111111",
		"branch refs/heads/main",
		"",
		"worktree /tmp/anchor/.git-worktree/_external/ext/main",
		"HEAD 2222222222222222222222222222222222222222",
		"detached",
		"",
		"worktree /tmp/stale",
		"HEAD 3333333333333333333333333333333333333333",
		"branch refs/heads/old",
		"prunable gitdir file points to non-existent location",
		"",
	}, "\n")

	out, err := worktree.ParseWorktreeList(worktree.ParseListInput{
		PorcelainOutput: porcelain,
		AnchorRoot:      "/tmp/anchor",
	})
	if err != nil {
		t.Fatalf("ParseWorktreeList() error = %v", err)
	}
	if len(out.Entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(out.Entries))
	}
	if out.Entries[0].Branch != "main" {
		t.Fatalf("got branch %q, want main", out.Entries[0].Branch)
	}
	if !out.Entries[1].Detached || !out.Entries[1].IsExternalStaged {
		t.Fatalf("expected entry 1 to be detached and external staged: %+v", out.Entries[1])
	}
	if !out.Entries[2].Prunable || out.StaleCount != 1 || out.ExternalStagedCount != 1 {
		t.Fatalf("unexpected counts/prunable: %+v", out)
	}
}
