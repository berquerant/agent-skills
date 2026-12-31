package skillinstall_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	agentskills "github.com/berquerant/agent-skills"
	"github.com/berquerant/agent-skills/internal/skillinstall"
	"github.com/berquerant/agent-skills/internal/skilllint"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleSkillsFS() fstest.MapFS {
	return fstest.MapFS{
		"alpha/SKILL.md": {
			Data: []byte("Run agent-skills-lint --strict.\n"),
		},
		"alpha/scripts/run.sh": {
			Data: []byte("#!/usr/bin/env bash\necho ok\n"),
		},
		"beta/SKILL.md": {
			Data: []byte("# Beta\n"),
		},
		"beta/references/guide.md": {
			Data: []byte("Use `agent-skills-lint --strict`.\n"),
		},
		"ignored-dir/notes.txt": {
			Data: []byte("not a skill because SKILL.md is absent\n"),
		},
	}
}

func TestListSkills(t *testing.T) {
	skills, err := skillinstall.ListSkills(sampleSkillsFS())
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "beta"}, skills)

	_, err = skillinstall.ListSkills(nil)
	require.Error(t, err)
}

func TestInstallCreateReplaceAndPreserve(t *testing.T) {
	target := filepath.Join(t.TempDir(), "skills")
	efs := sampleSkillsFS()

	// Dry-run against non-existent directory creates nothing.
	plan, err := skillinstall.Install(skillinstall.Options{
		SkillsFS:  efs,
		TargetDir: target,
		DryRun:    true,
	})
	require.NoError(t, err)
	assert.True(t, plan.DryRun)
	assert.Equal(t, []skillinstall.SkillResult{
		{Name: "alpha", Action: skillinstall.ActionCreate},
		{Name: "beta", Action: skillinstall.ActionCreate},
	}, plan.Skills)
	_, statErr := os.Stat(target)
	assert.True(t, os.IsNotExist(statErr))

	// Real install creates all bundled skills, rewrites lint refs, and sets +x on scripts/.
	res, err := skillinstall.Install(skillinstall.Options{
		SkillsFS:  efs,
		TargetDir: target,
	})
	require.NoError(t, err)
	assert.False(t, res.DryRun)

	alphaMD, err := os.ReadFile(filepath.Join(target, "alpha", "SKILL.md"))
	require.NoError(t, err)
	assert.Equal(t, "Run agent-skills lint --strict.\n", string(alphaMD))

	betaRef, err := os.ReadFile(filepath.Join(target, "beta", "references", "guide.md"))
	require.NoError(t, err)
	assert.Equal(t, "Use `agent-skills lint --strict`.\n", string(betaRef))

	scriptInfo, err := os.Stat(filepath.Join(target, "alpha", "scripts", "run.sh"))
	require.NoError(t, err)
	assert.NotZero(t, scriptInfo.Mode()&0o100, "scripts/ files must be executable")

	// Add stale file inside alpha, an unbundled deprecated skill, and leftover staging/backup dirs.
	stalePath := filepath.Join(target, "alpha", "stale.md")
	require.NoError(t, os.WriteFile(stalePath, []byte("old"), 0o600))
	deprecatedDir := filepath.Join(target, "deprecated-skill")
	require.NoError(t, os.MkdirAll(deprecatedDir, 0o750))
	leftoverTmp := filepath.Join(target, ".tmp-agent-skills-alpha-stale")
	leftoverBak := filepath.Join(target, ".bak-agent-skills-beta-stale")
	require.NoError(t, os.MkdirAll(leftoverTmp, 0o750))
	require.NoError(t, os.MkdirAll(leftoverBak, 0o750))

	// Re-install replaces alpha cleanly (removing stale.md), preserves deprecated-skill,
	// and reports leftover staging/backup entries without deleting them.
	res2, err := skillinstall.Install(skillinstall.Options{
		SkillsFS:  efs,
		TargetDir: target,
	})
	require.NoError(t, err)
	assert.Equal(t, []skillinstall.SkillResult{
		{Name: "alpha", Action: skillinstall.ActionReplace},
		{Name: "beta", Action: skillinstall.ActionReplace},
	}, res2.Skills)
	assert.Equal(t, []string{"deprecated-skill"}, res2.Preserved)
	require.Len(t, res2.Warnings, 2)
	assert.Contains(t, res2.Warnings[0], ".bak-agent-skills-beta-stale")
	assert.Contains(t, res2.Warnings[1], ".tmp-agent-skills-alpha-stale")

	_, staleErr := os.Stat(stalePath)
	assert.True(t, os.IsNotExist(staleErr), "replaced skill directory must not keep stale files")
	_, depErr := os.Stat(deprecatedDir)
	require.NoError(t, depErr, "unbundled skill directories must be preserved")
	_, tmpErr := os.Stat(leftoverTmp)
	require.NoError(t, tmpErr, "leftover staging dir must not be auto-deleted without locking")
	_, bakErr := os.Stat(leftoverBak)
	require.NoError(t, bakErr, "leftover backup dir must not be auto-deleted without locking")
}

func TestInstallRejectsUnsafeTargets(t *testing.T) {
	efs := sampleSkillsFS()

	fileTarget := filepath.Join(t.TempDir(), "not-a-dir")
	require.NoError(t, os.WriteFile(fileTarget, []byte("x"), 0o600))

	singleSkillDir := filepath.Join(t.TempDir(), "alpha")
	require.NoError(t, os.MkdirAll(singleSkillDir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(singleSkillDir, "SKILL.md"), []byte("# x\n"), 0o600))

	symlinkParent := filepath.Join(t.TempDir(), "with-symlink")
	require.NoError(t, os.MkdirAll(symlinkParent, 0o750))
	outsideDir := t.TempDir()
	require.NoError(t, os.Symlink(outsideDir, filepath.Join(symlinkParent, "alpha")))

	collidingFileParent := filepath.Join(t.TempDir(), "with-file")
	require.NoError(t, os.MkdirAll(collidingFileParent, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(collidingFileParent, "beta"), []byte("x"), 0o600))

	tests := []struct {
		name      string
		targetDir string
		wantErr   string
	}{
		{name: "empty target", targetDir: "  ", wantErr: "must not be empty"},
		{name: "sensitive path denied", targetDir: "/tmp/example/.ssh/skills", wantErr: "denied"},
		{name: "target is a file", targetDir: fileTarget, wantErr: "not a directory"},
		{name: "target contains SKILL.md directly", targetDir: singleSkillDir, wantErr: "parent skills directory"},
		{name: "existing entry is symlink", targetDir: symlinkParent, wantErr: "symlink"},
		{name: "existing entry is file", targetDir: collidingFileParent, wantErr: "not a directory"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := skillinstall.Install(skillinstall.Options{
				SkillsFS:  efs,
				TargetDir: tt.targetDir,
			})
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestInstallEmbeddedSkillsPassStrictLint(t *testing.T) {
	efs, err := agentskills.SkillsFS()
	require.NoError(t, err)

	target := filepath.Join(t.TempDir(), "installed")
	res, err := skillinstall.Install(skillinstall.Options{
		SkillsFS:  efs,
		TargetDir: target,
	})
	require.NoError(t, err)
	require.NotEmpty(t, res.Skills)

	// Verify zero leftover standalone linter references and zero broken paths across all extracted Markdown files.
	err = filepath.WalkDir(target, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return walkErr
		}
		raw, readErr := os.ReadFile(p)
		require.NoError(t, readErr)
		text := string(raw)
		assert.NotContains(t, text, "agent-skills-lint", "file %s still mentions agent-skills-lint", p)
		assert.NotContains(t, text, "cmd/agent-skills", "file %s leaks repo-internal path", p)
		// Scope container-image checks to skill-review because other skills (e.g. oss-evaluation)
		// legitimately mention container images as generic software artifacts.
		if strings.Contains(p, string(filepath.Separator)+"skill-review"+string(filepath.Separator)) {
			assert.NotContains(t, text, "container image", "file %s still mentions container image after extraction", p)
			assert.NotContains(t, text, "install, pull, or build", "file %s still mentions container pull after extraction", p)
		}
		return nil
	})
	require.NoError(t, err)

	batch, err := skilllint.LintTargetsWithOptions([]string{target}, skilllint.Options{
		Strict:            true,
		ProtocolRulesFile: "../../.agent/protocol-rules.json",
	})
	require.NoError(t, err)
	assert.True(t, batch.Passed, "installed skills must pass strict lint including Check L: %+v", batch)
}
