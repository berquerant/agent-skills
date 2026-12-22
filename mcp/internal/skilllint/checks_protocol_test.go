package skilllint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckLProtocolGatesAndThresholds(t *testing.T) {
	baseSkill := func(name, body string) string {
		return "---\nname: " + name + "\ndescription: >-\n  Use this skill when testing protocol gate lint checks to ensure consistent enforcement across skills and avoid duplicated inline thresholds.\nlicense: MIT\n---\n\n# Test Skill\n\n## Step 1: Run Action\n\n" + body + "\n\nVerify: Action completed cleanly.\n\n## Guidelines\n\n- Keep checks deterministic.\n"
	}

	tests := []struct {
		name         string
		skillName    string
		body         string
		wantCheckL   bool
		wantMsgMatch string
	}{
		{
			name:         "flags duplicated 120 char threshold in prose",
			skillName:    "sample-skill",
			body:         "Convert commands over ≥120 chars into snippets.",
			wantCheckL:   true,
			wantMsgMatch: "duplicated inline shell threshold",
		},
		{
			name:       "allows 120 char threshold in command-snippet",
			skillName:  "command-snippet",
			body:       "Convert commands over ≥120 chars into snippets.",
			wantCheckL: false,
		},
		{
			name:         "flags remote CLI fetch without cache_get",
			skillName:    "remote-audit",
			body:         "Run `gh pr list --state open` to inspect pull requests.",
			wantCheckL:   true,
			wantMsgMatch: "cache_get / command-cache gate",
		},
		{
			name:       "passes remote CLI fetch with cache_get gate",
			skillName:  "remote-audit",
			body:       "Call `cache_get` per `command-cache` before running `gh pr list --state open`.",
			wantCheckL: false,
		},
		{
			name:         "flags command-snippet reference without snippet_check_inline",
			skillName:    "shell-audit",
			body:         "Follow `command-snippet` when running shell commands.",
			wantCheckL:   true,
			wantMsgMatch: "snippet_check_inline gate",
		},
		{
			name:       "passes command-snippet reference with snippet_check_inline gate",
			skillName:  "shell-audit",
			body:       "Call `snippet_check_inline` and follow `command-snippet` when extraction applies.",
			wantCheckL: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			skillDir := filepath.Join(tmp, "skills", tt.skillName)
			require.NoError(t, os.MkdirAll(skillDir, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(baseSkill(tt.skillName, tt.body)), 0o644))

			rep, err := LintSkill(skillDir, false)
			require.NoError(t, err)

			var checkLFindings []Finding
			for _, f := range rep.Findings {
				if f.Check == CheckL {
					checkLFindings = append(checkLFindings, f)
				}
			}

			if tt.wantCheckL {
				require.NotEmpty(t, checkLFindings, "expected Check L finding")
				assert.Equal(t, SeverityWarning, checkLFindings[0].Severity)
				assert.Contains(t, checkLFindings[0].Message, tt.wantMsgMatch)
			} else {
				assert.Empty(t, checkLFindings, "unexpected Check L finding: %+v", checkLFindings)
			}
		})
	}
}
