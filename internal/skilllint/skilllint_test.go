package skilllint_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/berquerant/agent-skills/internal/skilllint"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validSkillMarkdown(name string) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("name: " + name + "\n")
	b.WriteString("description: >-\n")
	b.WriteString("  Use this skill when testing the automated skill linter across all checks A through K\n")
	b.WriteString("  to ensure repository conventions, links, and frontmatter rules are enforced.\n")
	b.WriteString("---\n\n")
	b.WriteString("# Test Skill\n\n")
	b.WriteString("See [ref.md](references/ref.md) and [run.sh](scripts/run.sh).\n\n")
	b.WriteString("## Step 1: Execute Check\n\n")
	for range 75 {
		b.WriteString("- Perform deterministic validation step.\n")
	}
	b.WriteString("\nVerify: Output matches expectations.\n\n")
	b.WriteString("## Guidelines\n\n")
	b.WriteString("- Keep rules deterministic.\n")
	return b.String()
}

func setupTestRepo(t *testing.T, skillName, skillMD string) (string, string) {
	t.Helper()
	repoRoot := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "README.md"), []byte(skillName+"\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "AGENTS.md"), []byte(skillName+"\n"), 0o600))

	skillDir := filepath.Join(repoRoot, "skills", skillName)
	require.NoError(t, os.MkdirAll(filepath.Join(skillDir, "references"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(skillDir, "scripts"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillMD), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(skillDir, "references", "ref.md"), []byte("## Shared Heading\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(skillDir, "scripts", "run.sh"), []byte("#!/bin/sh\n"), 0o700))
	return repoRoot, skillDir
}

func TestLintSkillChecks(t *testing.T) {
	tests := []struct {
		name         string
		skillName    string
		mutate       func(t *testing.T, repoRoot, skillDir string)
		wantPassed   bool
		wantCheckIDs []skilllint.CheckID
	}{
		{
			name:       "valid skill passes strict mode with zero findings",
			skillName:  "valid-skill",
			wantPassed: true,
		},
		{
			name:      "check A and B: short SKILL.md, orphan file, and mismatched frontmatter name",
			skillName: "bad-meta",
			mutate: func(t *testing.T, _, skillDir string) {
				md := "---\nname: wrong_NAME\ndescription: >-\n  Use this skill when testing short skill files with invalid frontmatter name.\n---\n# Title\n## Step 1: Go\nVerify: ok\n## Guidelines\n"
				require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(md), 0o600))
				require.NoError(t, os.WriteFile(filepath.Join(skillDir, "references", "orphan.md"), []byte("hi\n"), 0o600))
			},
			wantPassed:   false,
			wantCheckIDs: []skilllint.CheckID{skilllint.CheckA, skilllint.CheckB, skilllint.CheckC},
		},
		{
			name:      "check D and E: missing Verify, missing Guidelines, broken link, machine path",
			skillName: "bad-structure",
			mutate: func(t *testing.T, _, skillDir string) {
				md := validSkillMarkdown("bad-structure")
				md = strings.ReplaceAll(md, "Verify: Output matches expectations.", "No verify here.")
				md = strings.ReplaceAll(md, "## Guidelines", "## Other Ending")
				md += "\nBroken [missing](references/missing.md) and machine path /Users/someone/secret.\n"
				require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(md), 0o600))
			},
			wantPassed:   false,
			wantCheckIDs: []skilllint.CheckID{skilllint.CheckD, skilllint.CheckE},
		},
		{
			name:      "check E: credential pattern detected in markdown",
			skillName: "secret-skill",
			mutate: func(t *testing.T, _, skillDir string) {
				md := validSkillMarkdown("secret-skill")
				md += "\nExample token: ghp_111111111111111111111111111111111111\n"
				require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(md), 0o600))
			},
			wantPassed:   false,
			wantCheckIDs: []skilllint.CheckID{skilllint.CheckE},
		},
		{
			name:      "check F, H, K: non-executable script, unregistered repo doc, long shell command and CoT",
			skillName: "bad-hygiene",
			mutate: func(t *testing.T, repoRoot, skillDir string) {
				require.NoError(t, os.Chmod(filepath.Join(skillDir, "scripts", "run.sh"), 0o600))
				require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "README.md"), []byte("other\n"), 0o600))
				ref := "# Ref\nPlease think step by step.\n```sh\n" + strings.Repeat("echo a && ", 15) + "true\n```\n"
				require.NoError(t, os.WriteFile(filepath.Join(skillDir, "references", "ref.md"), []byte(ref), 0o600))
			},
			wantPassed:   false,
			wantCheckIDs: []skilllint.CheckID{skilllint.CheckF, skilllint.CheckH, skilllint.CheckK},
		},
		{
			name:      "check G: genuine sibling relative link warns while intra-skill parent link passes",
			skillName: "cross-link-check",
			mutate: func(t *testing.T, repoRoot, skillDir string) {
				sibDir := filepath.Join(repoRoot, "skills", "sibling-skill")
				require.NoError(t, os.MkdirAll(sibDir, 0o750))
				require.NoError(t, os.WriteFile(filepath.Join(sibDir, "SKILL.md"), []byte(validSkillMarkdown("sibling-skill")), 0o600))
				ref := "# Ref\nIntra-skill: [run](../scripts/run.sh)\n```markdown\nNext: [sibling](../../sibling-skill/SKILL.md)\n```\n"
				require.NoError(t, os.WriteFile(filepath.Join(skillDir, "references", "ref.md"), []byte(ref), 0o600))
			},
			wantPassed:   false,
			wantCheckIDs: []skilllint.CheckID{skilllint.CheckG},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoRoot, skillDir := setupTestRepo(t, tt.skillName, validSkillMarkdown(tt.skillName))
			if tt.mutate != nil {
				tt.mutate(t, repoRoot, skillDir)
			}
			rep, err := skilllint.LintSkill(skillDir, true)
			require.NoError(t, err)
			assert.Equal(t, tt.wantPassed, rep.Passed)

			var gotChecks []skilllint.CheckID
			for _, f := range rep.Findings {
				gotChecks = append(gotChecks, f.Check)
			}
			for _, wantID := range tt.wantCheckIDs {
				assert.Contains(t, gotChecks, wantID)
			}
		})
	}
}

func TestRepositorySkillsParity(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)

	batch, err := skilllint.LintTargetsWithOptions([]string{repoRoot}, skilllint.Options{
		Strict:           true,
		RegistrationDocs: []string{"skills/skill-router/references/intent-matrix.md"},
	})
	require.NoError(t, err)
	assert.True(t, batch.OK)
	assert.True(t, batch.Passed, "all repository skills should pass strict lint")
	assert.GreaterOrEqual(t, batch.TotalSkills, 25)
	assert.Equal(t, 0, batch.TotalErrors)
	assert.Equal(t, 0, batch.TotalWarnings)
}

func TestRegistrationDocsOption(t *testing.T) {
	repoRoot, skillDir := setupTestRepo(t, "custom-skill", validSkillMarkdown("custom-skill"))
	extraDoc := filepath.Join("docs", "catalog.md")
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "docs"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, extraDoc), []byte("# Catalog\n"), 0o600))

	rep, err := skilllint.LintSkillWithOptions(skillDir, skilllint.Options{
		Strict:           true,
		RegistrationDocs: []string{extraDoc},
	})
	require.NoError(t, err)
	assert.False(t, rep.Passed)
	assert.Equal(t, 1, rep.Warnings)

	// Registration doc inside the skill's own directory is skipped for that skill.
	ownDoc := filepath.Join("skills", "custom-skill", "references", "ref.md")
	repOwn, err := skilllint.LintSkillWithOptions(skillDir, skilllint.Options{
		Strict:           true,
		RegistrationDocs: []string{ownDoc},
	})
	require.NoError(t, err)
	assert.True(t, repOwn.Passed)

	// Path traversal in registration_doc is rejected.
	_, err = skilllint.LintSkillWithOptions(skillDir, skilllint.Options{
		RegistrationDocs: []string{"../outside.md"},
	})
	require.Error(t, err)
}

func TestLintTargets(t *testing.T) {
	repoRoot, skillDir1 := setupTestRepo(t, "skill-one", validSkillMarkdown("skill-one"))
	_, skillDir2 := setupTestRepo(t, "skill-two", validSkillMarkdown("skill-two"))

	t.Run("multiple distinct skill directories", func(t *testing.T) {
		batch, err := skilllint.LintTargets([]string{skillDir1, skillDir2}, true)
		require.NoError(t, err)
		assert.True(t, batch.Passed)
		assert.Equal(t, 2, batch.TotalSkills)
		assert.Equal(t, 2, batch.PassedSkills)
	})

	t.Run("deduplicate identical targets", func(t *testing.T) {
		batch, err := skilllint.LintTargets([]string{skillDir1, skillDir1}, true)
		require.NoError(t, err)
		assert.True(t, batch.Passed)
		assert.Equal(t, 1, batch.TotalSkills)
	})

	t.Run("nonexistent target returns error", func(t *testing.T) {
		_, err := skilllint.LintTargets([]string{"/nonexistent/dir/path"}, false)
		require.Error(t, err)
	})

	t.Run("empty targets defaults to current directory", func(t *testing.T) {
		t.Chdir(repoRoot)
		batch, err := skilllint.LintTargets(nil, true)
		require.NoError(t, err)
		assert.True(t, batch.Passed)
		assert.Equal(t, 1, batch.TotalSkills)
	})
}

func TestCheckELinkBoundary(t *testing.T) {
	t.Run("rejects relative links escaping skill directory", func(t *testing.T) {
		repoRoot, skillDir := setupTestRepo(t, "boundary-fail", validSkillMarkdown("boundary-fail"))
		sibDir := filepath.Join(repoRoot, "skills", "sibling")
		require.NoError(t, os.MkdirAll(sibDir, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(sibDir, "SKILL.md"), []byte("# Sibling\n"), 0o600))

		md := validSkillMarkdown("boundary-fail")
		md += "\nSee [sibling](../sibling/SKILL.md) and [root](../../README.md).\n"
		require.NoError(t, os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(md), 0o600))

		rep, err := skilllint.LintSkill(skillDir, true)
		require.NoError(t, err)
		assert.False(t, rep.Passed)
		assert.GreaterOrEqual(t, rep.Errors, 2)

		var outOfScopeCount int
		for _, f := range rep.Findings {
			if f.Check == skilllint.CheckE && f.Severity == skilllint.SeverityError && strings.Contains(f.Message, "OUT-OF-SCOPE link target") {
				outOfScopeCount++
			}
		}
		assert.Equal(t, 2, outOfScopeCount)
	})

	t.Run("rejects yaml alias bomb in frontmatter", func(t *testing.T) {
		_, skillDir := setupTestRepo(t, "alias-bomb", "---\nname: alias-bomb\ndescription: &a \"Use this skill when testing YAML anchor rejection in skill frontmatter safely.\"\nextra: *a\n---\n# Title\n## Step 1: Check\nVerify: ok\n## Guidelines\n")
		rep, err := skilllint.LintSkill(skillDir, false)
		require.NoError(t, err)
		assert.False(t, rep.Passed)
		assert.GreaterOrEqual(t, rep.Errors, 1)
	})

	t.Run("allows internal parent links and fenced code block examples", func(t *testing.T) {
		_, skillDir := setupTestRepo(t, "boundary-ok", validSkillMarkdown("boundary-ok"))
		ref := "# Ref\n\nSee [skill](../SKILL.md) and [script](../scripts/run.sh).\n\n```markdown\n[forbidden](../sibling/SKILL.md)\n```\n"
		require.NoError(t, os.WriteFile(filepath.Join(skillDir, "references", "ref.md"), []byte(ref), 0o600))

		rep, err := skilllint.LintSkill(skillDir, true)
		require.NoError(t, err)
		assert.True(t, rep.Passed)
		assert.Empty(t, rep.Findings)
	})
}
