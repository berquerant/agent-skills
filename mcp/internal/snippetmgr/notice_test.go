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
				DualPath:    "[check_v1.sh](file:///path/to/check_v1.sh) (/path/to/check_v1.sh)",
				AbsPath:     "/path/to/check_v1.sh",
				Purpose:     "Inspect pull request checks",
				AuditLevel:  1,
				AuditRating: "Transparent",
				AccessMode:  snippetmgr.AccessModeReadOnly,
				Args: []snippetmgr.ArgSpec{
					{Name: "pr_num", Description: "Pull request number", Required: true},
					{Name: "repo_dir", Description: "Target repository"},
				},
			},
			wantContains: []string{
				"### 📋 Snippet Pre-Execution Notice",
				"- **Script**: [check_v1.sh](file:///path/to/check_v1.sh) (/path/to/check_v1.sh) (Audit: Level 1 Transparent)",
				"- **Invocation**: `/path/to/check_v1.sh [arguments...]`",
				"- **Purpose**: Inspect pull request checks",
				"- **Arguments**: `$1` (`pr_num`, required): Pull request number; `$2` (`repo_dir`): Target repository",
				"- **Side-Effects & Safety**: Read-only (no local or remote mutations; reversible)",
			},
		},
		{
			name: "write without args",
			params: snippetmgr.NoticeParams{
				DualPath:    "[update_v1.sh](file:///path/to/update_v1.sh) (/path/to/update_v1.sh)",
				AbsPath:     "/path/to/update_v1.sh",
				Purpose:     "Update config",
				AuditLevel:  2,
				AuditRating: "Moderate",
				AccessMode:  snippetmgr.AccessModeWrite,
			},
			wantContains: []string{
				"- **Arguments**: None (or list positional arguments if any)",
				"- **Side-Effects & Safety**: Write (creates or modifies state; specify affected targets & reversibility)",
			},
		},
		{
			name: "destructive and empty defaults",
			params: snippetmgr.NoticeParams{
				DualPath:    "[clean_v1.sh](file:///path/to/clean_v1.sh) (/path/to/clean_v1.sh)",
				AbsPath:     "/path/to/clean_v1.sh",
				AuditLevel:  1,
				AuditRating: "Transparent",
				AccessMode:  snippetmgr.AccessModeDestructive,
			},
			wantContains: []string{
				"- **Purpose**: <Explain what the script does and why a snippet was necessary>",
				"- **Side-Effects & Safety**: Destructive (deletes or irreversibly modifies state; specify affected targets)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := snippetmgr.BuildPreExecutionNotice(tt.params)
			for _, want := range tt.wantContains {
				assert.Contains(t, got, want)
			}
			// Verify compact 5-bullet flat format (no nested sub-bullets).
			assert.Equal(t, 5, strings.Count(got, "\n- **"))
		})
	}
}
