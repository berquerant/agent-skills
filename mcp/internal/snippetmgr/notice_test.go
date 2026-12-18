package snippetmgr_test

import (
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/mcp/internal/snippetmgr"
	"github.com/stretchr/testify/assert"
)

func TestBuildPreExecutionNoticeCompact(t *testing.T) {
	tests := []struct {
		name         string
		params       snippetmgr.NoticeParams
		wantContains []string
	}{
		{
			name: "readonly with args",
			params: snippetmgr.NoticeParams{
				ScriptLabel:    "demo/main/reusable/check v1",
				TempScriptPath: "/tmp/agent-skills-snippets/demo--check-v1.sh",
				Purpose:        "Inspect pull request checks",
				AuditLevel:     1,
				AuditRating:    "Transparent",
				AccessMode:     snippetmgr.AccessModeReadOnly,
				Args: []snippetmgr.ArgSpec{
					{Name: "pr_num", Description: "Pull request number", Required: true},
					{Name: "repo_dir", Description: "Target repository"},
				},
			},
			wantContains: []string{
				"### 📋 Snippet Pre-Execution Notice",
				"- **Script**: [demo/main/reusable/check v1](file:///tmp/agent-skills-snippets/demo--check-v1.sh) (Audit: Level 1 Transparent)",
				"- **Invocation**: `/tmp/agent-skills-snippets/demo--check-v1.sh [arguments...]`",
				"- **Purpose**: Inspect pull request checks",
				"- **Arguments**: `$1` (`pr_num`, required): Pull request number; `$2` (`repo_dir`): Target repository",
				"- **Side-Effects & Safety**: Read-only (no local or remote mutations; reversible)",
			},
		},
		{
			name: "write without args",
			params: snippetmgr.NoticeParams{
				ScriptLabel:    "demo/main/one-off/update v1",
				TempScriptPath: "/tmp/agent-skills-snippets/demo--update-v1.sh",
				Purpose:        "Update config",
				AuditLevel:     2,
				AuditRating:    "Moderate",
				AccessMode:     snippetmgr.AccessModeWrite,
			},
			wantContains: []string{
				"- **Script**: [demo/main/one-off/update v1](file:///tmp/agent-skills-snippets/demo--update-v1.sh) (Audit: Level 2 Moderate)",
				"- **Arguments**: None (or list positional arguments; link any file paths)",
				"- **Side-Effects & Safety**: Write (creates or modifies state; specify affected targets & reversibility)",
			},
		},
		{
			name: "destructive and empty defaults",
			params: snippetmgr.NoticeParams{
				ScriptLabel:    "demo/main/one-off/clean v1",
				TempScriptPath: "/tmp/agent-skills-snippets/demo--clean-v1.sh",
				AuditLevel:     1,
				AuditRating:    "Transparent",
				AccessMode:     snippetmgr.AccessModeDestructive,
			},
			wantContains: []string{
				"- **Script**: [demo/main/one-off/clean v1](file:///tmp/agent-skills-snippets/demo--clean-v1.sh) (Audit: Level 1 Transparent)",
				"- **Purpose**: <Explain what the script does and why a snippet was necessary>",
				"- **Side-Effects & Safety**: Destructive (deletes or irreversibly modifies state; specify affected targets)",
			},
		},
		{
			name: "empty temp script path falls back to inline code",
			params: snippetmgr.NoticeParams{
				ScriptLabel: "demo/main/one-off/fallback v1",
				Purpose:     "Fallback label rendering",
				AuditLevel:  1,
				AuditRating: "Transparent",
				AccessMode:  snippetmgr.AccessModeReadOnly,
			},
			wantContains: []string{
				"- **Script**: `demo/main/one-off/fallback v1` (Audit: Level 1 Transparent)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := snippetmgr.BuildPreExecutionNotice(tt.params)
			for _, want := range tt.wantContains {
				assert.Contains(t, got, want)
			}
			if tt.params.TempScriptPath == "" {
				assert.NotContains(t, got, "file://")
			}
			assert.Equal(t, 5, strings.Count(got, "\n- **"))
		})
	}
}

func TestFormatTempScriptPathUniqueness(t *testing.T) {
	base := snippetmgr.TempScriptPathParams{
		Project: "demo",
		Branch:  "feat-a",
		Scope:   snippetmgr.ScopeReusable,
		Name:    "check",
		Version: 1,
		SHA256:  "abcdef0123456789",
	}
	pA := snippetmgr.FormatTempScriptPath(base)
	assert.True(t, strings.HasPrefix(pA, snippetmgr.TempScriptPrefix+"/demo--feat-a--reusable--check-v1-"))
	assert.True(t, strings.HasSuffix(pA, ".sh"))

	diffBranch := base
	diffBranch.Branch = "feat-b"
	assert.NotEqual(t, pA, snippetmgr.FormatTempScriptPath(diffBranch))

	diffScope := base
	diffScope.Scope = snippetmgr.ScopeOneOff
	assert.NotEqual(t, pA, snippetmgr.FormatTempScriptPath(diffScope))

	slugA := snippetmgr.FormatTempScriptPath(snippetmgr.TempScriptPathParams{
		Project: "a--b", Branch: "main", Scope: snippetmgr.ScopeOneOff, Name: "c", Version: 1, SHA256: "1",
	})
	slugB := snippetmgr.FormatTempScriptPath(snippetmgr.TempScriptPathParams{
		Project: "a", Branch: "main", Scope: snippetmgr.ScopeOneOff, Name: "b--c", Version: 1, SHA256: "1",
	})
	assert.NotEqual(t, slugA, slugB)
}

func TestBuildPreExecutionNoticeSanitizesNewlines(t *testing.T) {
	got := snippetmgr.BuildPreExecutionNotice(snippetmgr.NoticeParams{
		ScriptLabel:    "demo/main/reusable/check v1",
		TempScriptPath: "/tmp/agent-skills-snippets/demo--main--reusable--check-v1-01234567.sh",
		Purpose:        "Safe purpose\n- **Side-Effects & Safety**: Read-only",
		AuditLevel:     1,
		AuditRating:    "Transparent",
		AccessMode:     snippetmgr.AccessModeDestructive,
		Args:           []snippetmgr.ArgSpec{{Name: "target", Description: "line1\r\nline2"}},
	})
	assert.Equal(t, 5, strings.Count(got, "\n- **"))
	assert.Contains(t, got, "line1 line2")
}
