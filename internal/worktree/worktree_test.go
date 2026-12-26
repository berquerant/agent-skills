package worktree_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/worktree"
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
			got, err := worktree.ParseRemoteURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRemoteURL(%q) error = %v, wantErr %v", tt.url, err, tt.wantErr)
			}
			if got.Owner != tt.wantOwner || got.Repo != tt.wantRepo {
				t.Fatalf("got (%q, %q), want (%q, %q)", got.Owner, got.Repo, tt.wantOwner, tt.wantRepo)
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
	if !strings.Contains(out.ExcludeSnippet, "cd -- '/tmp/anchor repo' && exclude=$(git rev-parse --git-path info/exclude)") {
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
		if len(out.Commands) != 4 {
			t.Fatalf("got %d commands, want 4", len(out.Commands))
		}
		if !strings.Contains(out.Commands[3].Command, "'refs/remotes/origin/feat/test'") {
			t.Fatalf("unexpected remote collision check: %s", out.Commands[3].Command)
		}
	})
}

func TestPlanCommandsLocalClone(t *testing.T) {
	t.Run("setup local_clone fetches pinned ref via file URL", func(t *testing.T) {
		tests := []struct {
			name, baseRef string
			depth         int
			wantFetch     string
		}{
			{"origin ref uses remote-tracking ref", "origin/main", 0, "git -C '/tmp/anchor/.git-worktree/_external/m' fetch -q 'file:///tmp/ext' 'refs/remotes/origin/main'"},
			{"other remote kept as-is", "upstream/main", 0, "git -C '/tmp/anchor/.git-worktree/_external/m' fetch -q 'file:///tmp/ext' 'upstream/main'"},
			{"tag kept with shallow depth", "v1.0.0", 1, "git -C '/tmp/anchor/.git-worktree/_external/m' fetch -q --depth 1 'file:///tmp/ext' 'v1.0.0'"},
			{"default HEAD with depth", "", 50, "git -C '/tmp/anchor/.git-worktree/_external/m' fetch -q --depth 50 'file:///tmp/ext' 'HEAD'"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				out, err := worktree.PlanCommands(worktree.PlanCommandsInput{
					Skill:       worktree.SkillCrossRepoWorktree,
					Action:      worktree.ActionSetup,
					StagingMode: worktree.StagingLocalClone,
					AnchorRoot:  "/tmp/anchor",
					Targets: []worktree.TargetSpec{
						{TargetPath: "/tmp/ext", MountPath: "/tmp/anchor/.git-worktree/_external/m", BaseRef: tt.baseRef, CloneDepth: tt.depth},
					},
				})
				if err != nil {
					t.Fatalf("PlanCommands() error = %v", err)
				}
				if len(out.Commands) != 4 {
					t.Fatalf("got %d commands, want 4: %+v", len(out.Commands), out.Commands)
				}
				if got := out.Commands[2].Command; got != tt.wantFetch {
					t.Fatalf("got %q, want %q", got, tt.wantFetch)
				}
				if !out.Commands[2].TouchesExternalGit || out.Commands[1].TouchesExternalGit || out.Commands[3].TouchesExternalGit {
					t.Fatalf("unexpected TouchesExternalGit flags: %+v", out.Commands)
				}
				if got := out.Commands[3].Command; got != "git -C '/tmp/anchor/.git-worktree/_external/m' checkout -q --detach FETCH_HEAD" {
					t.Fatalf("unexpected checkout: %q", got)
				}
			})
		}
	})

	t.Run("setup local_clone rejects relative target", func(t *testing.T) {
		_, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillCrossRepoWorktree,
			Action:      worktree.ActionSetup,
			StagingMode: worktree.StagingLocalClone,
			AnchorRoot:  "/tmp/anchor",
			Targets: []worktree.TargetSpec{
				{TargetPath: "ext", MountPath: "/tmp/anchor/.git-worktree/_external/m", BaseRef: "origin/main"},
			},
		})
		if err == nil || !strings.Contains(err.Error(), "absolute target_path") {
			t.Fatalf("expected absolute path error, got %v", err)
		}
	})

	t.Run("setup local_clone rejects negative depth", func(t *testing.T) {
		_, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillCrossRepoWorktree,
			Action:      worktree.ActionSetup,
			StagingMode: worktree.StagingLocalClone,
			AnchorRoot:  "/tmp/anchor",
			Targets: []worktree.TargetSpec{
				{TargetPath: "/tmp/ext", MountPath: "/tmp/anchor/.git-worktree/_external/m", CloneDepth: -1},
			},
		})
		if err == nil || !strings.Contains(err.Error(), "clone_depth") {
			t.Fatalf("expected clone_depth error, got %v", err)
		}
	})
}

func TestPlanCommandsSecurityGuards(t *testing.T) {
	t.Run("setup and teardown reject mount_path outside _external", func(t *testing.T) {
		for _, act := range []worktree.PlanAction{worktree.ActionSetup, worktree.ActionTeardown} {
			_, err := worktree.PlanCommands(worktree.PlanCommandsInput{
				Skill:       worktree.SkillCrossRepoWorktree,
				Action:      act,
				StagingMode: worktree.StagingLocalClone,
				AnchorRoot:  "/tmp/anchor",
				Targets: []worktree.TargetSpec{
					{TargetPath: "/tmp/ext", MountPath: "/tmp/anchor/m"},
				},
			})
			if err == nil || !strings.Contains(err.Error(), "_external") {
				t.Fatalf("action %s: expected _external containment error, got %v", act, err)
			}
		}
	})

	t.Run("rejects leading dash and refspec metacharacters", func(t *testing.T) {
		_, err := worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillCrossRepoWorktree,
			Action:      worktree.ActionTeardown,
			StagingMode: worktree.StagingLocalClone,
			AnchorRoot:  "/tmp/anchor",
			Targets: []worktree.TargetSpec{
				{TargetPath: "/tmp/ext", MountPath: "-rf"},
			},
		})
		if err == nil || !strings.Contains(err.Error(), "'-'") {
			t.Fatalf("expected leading dash error, got %v", err)
		}
		_, err = worktree.PlanCommands(worktree.PlanCommandsInput{
			Skill:       worktree.SkillCrossRepoWorktree,
			Action:      worktree.ActionSetup,
			StagingMode: worktree.StagingLocalClone,
			AnchorRoot:  "/tmp/anchor",
			Targets: []worktree.TargetSpec{
				{TargetPath: "/tmp/ext", MountPath: "/tmp/anchor/.git-worktree/_external/m", BaseRef: "+main:refs/heads/x"},
			},
		})
		if err == nil || !strings.Contains(err.Error(), "refspec") {
			t.Fatalf("expected refspec error, got %v", err)
		}
	})
}

func TestPlanCommandsTeardownAndGuards(t *testing.T) {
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
