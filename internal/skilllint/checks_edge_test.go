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
