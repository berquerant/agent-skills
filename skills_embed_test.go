package agentskills_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	agentskills "github.com/berquerant/agent-skills"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSkillsFSMatchesRepositorySkills(t *testing.T) {
	efs, err := agentskills.SkillsFS()
	require.NoError(t, err)

	embeddedEntries, err := fs.ReadDir(efs, ".")
	require.NoError(t, err)

	var embeddedSkills []string
	for _, entry := range embeddedEntries {
		if entry.IsDir() {
			embeddedSkills = append(embeddedSkills, entry.Name())
		}
	}
	slices.Sort(embeddedSkills)
	require.NotEmpty(t, embeddedSkills)

	diskEntries, err := os.ReadDir("skills")
	require.NoError(t, err)
	var diskSkills []string
	for _, entry := range diskEntries {
		if entry.IsDir() {
			if _, statErr := os.Stat(filepath.Join("skills", entry.Name(), "SKILL.md")); statErr == nil {
				diskSkills = append(diskSkills, entry.Name())
			}
		}
	}
	slices.Sort(diskSkills)

	assert.Equal(t, diskSkills, embeddedSkills)

	// Repo-local skills under .agent/skills must never be embedded in distributable binaries.
	assert.NotContains(t, embeddedSkills, "repo-health-audit")
	assert.NotContains(t, embeddedSkills, "skill-modernize")
}
