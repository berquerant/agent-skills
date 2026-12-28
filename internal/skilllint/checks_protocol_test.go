package skilllint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type checkLTestCase struct {
	name         string
	skillName    string
	body         string
	rulesFile    string
	wantCheckL   bool
	wantMsgMatch string
}

func checkLTestCases(rulesPath string) []checkLTestCase {
	return []checkLTestCase{
		{
			name:       "skips Check L when protocol rules file is omitted (external skill)",
			skillName:  "external-skill",
			body:       "Run `gh pr list --state open`, `curl -sSL https://example.com`, and keep commands under ≥120 chars per `command-snippet`.",
			rulesFile:  "",
			wantCheckL: false,
		},
		{
			name:         "flags duplicated 120 char threshold in prose",
			skillName:    "sample-skill",
			body:         "Convert commands over ≥120 chars into snippets.",
			rulesFile:    rulesPath,
			wantCheckL:   true,
			wantMsgMatch: "duplicated inline shell threshold",
		},
		{
			name:       "allows 120 char threshold in command-snippet",
			skillName:  "command-snippet",
			body:       "Convert commands over ≥120 chars into snippets.",
			rulesFile:  rulesPath,
			wantCheckL: false,
		},
		{
			name:         "flags remote CLI fetch without cache_get",
			skillName:    "remote-audit",
			body:         "Run `gh pr list --state open` to inspect pull requests.",
			rulesFile:    rulesPath,
			wantCheckL:   true,
			wantMsgMatch: "cache_get / command-cache gate",
		},
		{
			name:         "flags flag-prefixed curl fetch without cache_get",
			skillName:    "remote-curl",
			body:         "Run `curl -sSL https://example.com/api` to fetch metadata.",
			rulesFile:    rulesPath,
			wantCheckL:   true,
			wantMsgMatch: "cache_get / command-cache gate",
		},
		{
			name:       "passes remote CLI fetch with cache_get gate",
			skillName:  "remote-audit",
			body:       "Call `cache_get` per `command-cache` before running `gh pr list --state open`.",
			rulesFile:  rulesPath,
			wantCheckL: false,
		},
		{
			name:         "flags command-snippet reference without snippet_check_inline",
			skillName:    "shell-audit",
			body:         "Follow `command-snippet` when running shell commands.",
			rulesFile:    rulesPath,
			wantCheckL:   true,
			wantMsgMatch: "snippet_check_inline gate",
		},
		{
			name:       "passes command-snippet reference with snippet_check_inline gate",
			skillName:  "shell-audit",
			body:       "Call `snippet_check_inline` and follow `command-snippet` when extraction applies.",
			rulesFile:  rulesPath,
			wantCheckL: false,
		},
	}
}

func TestCheckLProtocolGatesAndThresholds(t *testing.T) {
	rulesPath := filepath.Join("..", "..", ".agent", "protocol-rules.json")
	baseSkill := func(name, body string) string {
		return "---\nname: " + name + "\ndescription: >-\n  Use this skill when testing protocol gate lint checks to ensure consistent enforcement across skills and avoid duplicated inline thresholds.\nlicense: MIT\n---\n\n# Test Skill\n\n## Step 1: Run Action\n\n" + body + "\n\nVerify: Action completed cleanly.\n\n## Guidelines\n\n- Keep checks deterministic.\n"
	}

	for _, tt := range checkLTestCases(rulesPath) {
		t.Run(tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			skillDir := filepath.Join(tmp, "skills", tt.skillName)
			require.NoError(t, os.MkdirAll(skillDir, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(baseSkill(tt.skillName, tt.body)), 0o644))

			rep, err := LintSkillWithOptions(skillDir, Options{ProtocolRulesFile: tt.rulesFile})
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
				assert.Contains(t, checkLFindings[0].Message, "(reason: ")
				if checkLFindings[0].Line > 0 {
					assert.NotContains(t, checkLFindings[0].Message, "SKILL.md:")
				}
			} else {
				assert.Empty(t, checkLFindings, "unexpected Check L finding: %+v", checkLFindings)
			}
		})
	}
}

func TestLoadProtocolRulesErrors(t *testing.T) {
	tmp := t.TempDir()
	skillDir := filepath.Join(tmp, "skills", "sample-skill")
	require.NoError(t, os.MkdirAll(skillDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: sample-skill\ndescription: >-\n  Use this skill when validating protocol rules error handling.\n---\n\n# Sample\n\n## Step 1: Run\n\nVerify: Done.\n\n## Guidelines\n\n- Keep clean.\n"), 0o644))

	badJSON := filepath.Join(tmp, "bad.json")
	require.NoError(t, os.WriteFile(badJSON, []byte("{not-json"), 0o644))

	badRegex := filepath.Join(tmp, "bad-regex.json")
	require.NoError(t, os.WriteFile(badRegex, []byte(`{"prose_forbidden_patterns":[{"name":"x","pattern":"[invalid","message":"m","reason":"r"}]}`), 0o644))

	missingProseReason := filepath.Join(tmp, "missing-prose-reason.json")
	require.NoError(t, os.WriteFile(missingProseReason, []byte(`{"prose_forbidden_patterns":[{"name":"x","pattern":"foo","message":"m"}]}`), 0o644))

	missingGateReason := filepath.Join(tmp, "missing-gate-reason.json")
	require.NoError(t, os.WriteFile(missingGateReason, []byte(`{"gate_requirements":[{"name":"g","trigger_pattern":"foo","required_substring":"bar","message":"m"}]}`), 0o644))

	tests := []struct {
		name    string
		path    string
		wantErr string
	}{
		{name: "missing file", path: filepath.Join(tmp, "missing.json"), wantErr: "read protocol_rules"},
		{name: "invalid json", path: badJSON, wantErr: "decode protocol_rules"},
		{name: "invalid regex", path: badRegex, wantErr: "compile pattern"},
		{name: "missing prose reason", path: missingProseReason, wantErr: "prose_forbidden_patterns[0] (x): reason"},
		{name: "missing gate reason", path: missingGateReason, wantErr: "gate_requirements[0] (g): reason"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LintSkillWithOptions(skillDir, Options{ProtocolRulesFile: tt.path})
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestCheckLGateScope(t *testing.T) {
	tmp := t.TempDir()
	rulesPath := filepath.Join(tmp, "rules.json")
	rulesJSON := `{
		"gate_requirements": [
			{"name":"prose-only","trigger_pattern":"changelog","required_substring":"untrusted data","scope":"prose","message":"missing boundary","reason":"prompt injection"},
			{"name":"body-code","trigger_pattern":"gh pr list","required_substring":"cache_get","scope":"body","message":"missing cache gate","reason":"rate limits"}
		]
	}`
	require.NoError(t, os.WriteFile(rulesPath, []byte(rulesJSON), 0o600))

	tests := []struct {
		name      string
		skillBody string
		wantMsgs  []string
	}{
		{
			name:      "prose ignores code fence and frontmatter",
			skillBody: "```sh\n# changelog\n```\n",
			wantMsgs:  nil,
		},
		{
			name:      "body inspects code fence",
			skillBody: "```sh\ngh pr list\n```\n",
			wantMsgs:  []string{"missing cache gate"},
		},
		{
			name:      "prose catches prose trigger",
			skillBody: "Read the changelog carefully.\n",
			wantMsgs:  []string{"missing boundary"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skillDir := filepath.Join(tmp, "skills", "demo-skill")
			require.NoError(t, os.MkdirAll(skillDir, 0o755))
			content := "---\nname: demo-skill\ndescription: >-\n  Use this skill when verifying Check L scope behavior against changelog entries and gh pr commands.\n---\n\n# Demo\n\n## Step 1: Run\n\n" + tt.skillBody + "\nVerify: Done.\n\n## Guidelines\n\n- Keep clean.\n"
			require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o600))

			rep, err := LintSkillWithOptions(skillDir, Options{ProtocolRulesFile: rulesPath})
			require.NoError(t, err)
			var got []string
			for _, f := range rep.Findings {
				if f.Check == CheckL {
					got = append(got, f.Message)
				}
			}
			assert.Len(t, got, len(tt.wantMsgs))
			for i, want := range tt.wantMsgs {
				assert.Contains(t, got[i], want)
			}
		})
	}
}
