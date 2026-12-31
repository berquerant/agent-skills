package skilllint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHasYAMLAliasOrAnchor(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "plain frontmatter", raw: "name: demo\ndescription: \"a &b *c value\"\n", want: false},
		{name: "standard anchor", raw: "name: &a demo\ndescription: *a\n", want: true},
		{name: "flow mapping alias", raw: "meta: {k: *a}\n", want: true},
		{name: "flow sequence anchor", raw: "tags: [&a]\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, hasYAMLAliasOrAnchor(tt.raw))
		})
	}
}

func TestCheckBEmptyNameOmitsLengthWarn(t *testing.T) {
	findings := checkBFrontmatterName("", "demo-skill")
	for _, f := range findings {
		assert.NotContains(t, f.Message, "name length: WARN")
	}
}

func TestCheckKIgnorePragmaAndRuneCount(t *testing.T) {
	longASCII := strings.Repeat("a", 125)
	longCJK := strings.Repeat("あ", 110) // 330 bytes, 110 runes (< 120)

	assert.Empty(t, checkKCommandAndPromptHygiene(map[string]string{
		"references/doc.md": "<!-- lint:ignore-check K -->\n```sh\n" + longASCII + "\n```\n",
	}))
	assert.Empty(t, checkKCommandAndPromptHygiene(map[string]string{
		"references/cjk.md": "```sh\n" + longCJK + "\n```\n",
	}))
	assert.Len(t, checkKCommandAndPromptHygiene(map[string]string{
		"references/bad.md": "```sh\n" + longASCII + "\n```\n",
	}), 1)
}

func TestCheckHUsesWordBoundary(t *testing.T) {
	tmp := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "README.md"), []byte("This refactoring guide helps developers.\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "AGENTS.md"), []byte("Skill list: `refactor`.\n"), 0o600))

	findings := checkHRepoRegistration(repoRegCheckInput{
		repoRoot:    tmp,
		skillDirAbs: filepath.Join(tmp, "skills", "refactor"),
		skillName:   "refactor",
	})
	require.Len(t, findings, 1)
	assert.Equal(t, "README.md", findings[0].File)
}

func TestCheckBFrontmatterSchemaValidation(t *testing.T) {
	fm := func(extra ...string) string {
		lines := append([]string{"---", "name: demo-skill", "description: Use this skill when testing frontmatter schema validation."}, extra...)
		return strings.Join(append(lines, "---"), "\n")
	}
	tests := []struct {
		name        string
		frontmatter string
		wantErrors  int
		wantSubstr  string
	}{
		{
			name:        "all six spec fields valid",
			frontmatter: fm("license: MIT", "compatibility: Go 1.27+", "metadata:", "  author: example-org", "  version: \"1.0\"", "allowed-tools: Read Grep"),
			wantErrors:  0,
		},
		{
			name:        "unrecognized vendor key fails",
			frontmatter: fm("disable-model-invocation: true"),
			wantErrors:  1,
			wantSubstr:  `unrecognized key "disable-model-invocation"`,
		},
		{
			name:        "compatibility exceeding 500 runes fails",
			frontmatter: fm("compatibility: " + strings.Repeat("a", 501)),
			wantErrors:  1,
			wantSubstr:  "compatibility: FAIL (exceeds 500 chars: 501)",
		},
		{
			name:        "compatibility at exactly 500 runes passes",
			frontmatter: fm("compatibility: " + strings.Repeat("あ", 500)),
			wantErrors:  0,
		},
		{
			name:        "metadata non-string value fails",
			frontmatter: fm("metadata:", "  count: 42"),
			wantErrors:  1,
			wantSubstr:  "metadata.count must be a string",
		},
		{
			name:        "non-string allowed-tools fails",
			frontmatter: fm("allowed-tools:", "  - Read"),
			wantErrors:  1,
			wantSubstr:  "allowed-tools must be a string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := parseFrontmatter(splitLines(tt.frontmatter))
			require.NoError(t, err)
			var errMsgs []string
			for _, f := range checkBFrontmatter(data, "demo-skill") {
				if f.Severity == SeverityError {
					errMsgs = append(errMsgs, f.Message)
				}
			}
			assert.Len(t, errMsgs, tt.wantErrors)
			if tt.wantSubstr != "" && len(errMsgs) > 0 {
				assert.Contains(t, errMsgs[0], tt.wantSubstr)
			}
		})
	}
}

func TestCheckKCoerciveShouting(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantCount int
	}{
		{name: "hyperbolic critical directive warns", content: "CRITICAL: YOU MUST run this tool first.\n", wantCount: 1},
		{name: "never ever warns", content: "NEVER EVER skip tests.\n", wantCount: 1},
		{name: "strictly forbidden warns", content: "Custom crypto is STRICTLY FORBIDDEN.\n", wantCount: 1},
		{name: "calm lowercase wording passes", content: "Custom crypto is strictly forbidden; use standard libraries.\n", wantCount: 0},
		{name: "inline code example ignored", content: "Avoid phrases like `NEVER EVER` or `CRITICAL: YOU MUST`.\n", wantCount: 0},
		{name: "ignore pragma skips check", content: "<!-- lint:ignore-check K -->\nNEVER EVER skip tests.\n", wantCount: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := checkKCommandAndPromptHygiene(map[string]string{"SKILL.md": tt.content})
			assert.Len(t, findings, tt.wantCount)
		})
	}
}

func TestDiscoverSkillDirsSupportsDotAgentsAndSymlinkDedup(t *testing.T) {
	tmp := t.TempDir()
	skillA := filepath.Join(tmp, "skills", "skill-a")
	skillB := filepath.Join(tmp, ".agents", "skills", "skill-b")
	require.NoError(t, os.MkdirAll(skillA, 0o750))
	require.NoError(t, os.MkdirAll(skillB, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(skillA, "SKILL.md"), []byte("# A\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(skillB, "SKILL.md"), []byte("# B\n"), 0o600))

	dirs, err := discoverSkillDirs(tmp)
	require.NoError(t, err)
	assert.Len(t, dirs, 2)

	// Symlinked .agents/skills -> skills should deduplicate cleanly.
	tmpLink := t.TempDir()
	realSkill := filepath.Join(tmpLink, "skills", "skill-one")
	require.NoError(t, os.MkdirAll(realSkill, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(realSkill, "SKILL.md"), []byte("# One\n"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(tmpLink, ".agents"), 0o750))
	require.NoError(t, os.Symlink(filepath.Join(tmpLink, "skills"), filepath.Join(tmpLink, ".agents", "skills")))

	deduped, err := discoverSkillDirs(tmpLink)
	require.NoError(t, err)
	assert.Len(t, deduped, 1)
}
