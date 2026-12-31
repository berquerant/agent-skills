package skillinstall

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingReadFS struct {
	base fs.FS
	fail string
	err  error
}

func (f failingReadFS) Open(name string) (fs.File, error) {
	if name == f.fail {
		return nil, f.err
	}
	return f.base.Open(name)
}

func (f failingReadFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(f.base, name)
}

func (f failingReadFS) ReadFile(name string) ([]byte, error) {
	if name == f.fail {
		return nil, f.err
	}
	return fs.ReadFile(f.base, name)
}

func openTestRoot(t *testing.T, dir string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })
	return root
}

func baseSkillsFS() fstest.MapFS {
	return fstest.MapFS{
		"alpha/SKILL.md": {Data: []byte("new alpha\n")},
	}
}

func assertNoPrefixEntries(t *testing.T, dir string, prefixes ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		for _, prefix := range prefixes {
			assert.False(t, strings.HasPrefix(entry.Name(), prefix), "unexpected leftover entry %q", entry.Name())
		}
	}
}

func setupExistingSkill(t *testing.T, content string) (string, *os.Root) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "alpha"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "alpha", "SKILL.md"), []byte(content), 0o600))
	return dir, openTestRoot(t, dir)
}

func TestDeploySkillStageAndCreateFailures(t *testing.T) {
	t.Run("stage failure cleans up temporary directory", func(t *testing.T) {
		dir := t.TempDir()
		root := openTestRoot(t, dir)
		efs := failingReadFS{
			base: baseSkillsFS(),
			fail: "alpha/SKILL.md",
			err:  errors.New("injected read error"),
		}
		err := deploySkillWithOps(root, efs, SkillResult{Name: "alpha", Action: ActionCreate}, defaultDeployOps(root))
		require.ErrorContains(t, err, "stage skill")
		require.ErrorContains(t, err, "injected read error")
		assertNoPrefixEntries(t, dir, tmpPrefix, bakPrefix)
	})

	t.Run("create rename failure cleans up staging directory", func(t *testing.T) {
		dir := t.TempDir()
		root := openTestRoot(t, dir)
		ops := deployOps{
			rename:    func(_, _ string) error { return errors.New("rename failed") },
			removeAll: root.RemoveAll,
		}
		err := deploySkillWithOps(root, baseSkillsFS(), SkillResult{Name: "alpha", Action: ActionCreate}, ops)
		require.ErrorContains(t, err, "install skill")
		require.ErrorContains(t, err, "rename failed")
		assertNoPrefixEntries(t, dir, tmpPrefix, bakPrefix)
	})
}

func TestDeploySkillReplaceRollbackPaths(t *testing.T) {
	t.Run("replace backup rename failure preserves existing skill and cleans stage", func(t *testing.T) {
		dir, root := setupExistingSkill(t, "old alpha\n")
		ops := deployOps{
			rename:    func(_, _ string) error { return errors.New("backup failed") },
			removeAll: root.RemoveAll,
		}
		err := deploySkillWithOps(root, baseSkillsFS(), SkillResult{Name: "alpha", Action: ActionReplace}, ops)
		require.ErrorContains(t, err, "backup existing skill")
		require.ErrorContains(t, err, "backup failed")
		assertNoPrefixEntries(t, dir, tmpPrefix, bakPrefix)
		raw, readErr := os.ReadFile(filepath.Join(dir, "alpha", "SKILL.md"))
		require.NoError(t, readErr)
		assert.Equal(t, "old alpha\n", string(raw))
	})

	t.Run("replace swap failure rolls back original skill cleanly", func(t *testing.T) {
		dir, root := setupExistingSkill(t, "old alpha\n")
		calls := 0
		ops := deployOps{
			rename: func(oldname, newname string) error {
				calls++
				if calls == 2 {
					return errors.New("swap failed")
				}
				return root.Rename(oldname, newname)
			},
			removeAll: root.RemoveAll,
		}
		err := deploySkillWithOps(root, baseSkillsFS(), SkillResult{Name: "alpha", Action: ActionReplace}, ops)
		require.ErrorContains(t, err, "replace skill")
		require.ErrorContains(t, err, "swap failed")
		assertNoPrefixEntries(t, dir, tmpPrefix, bakPrefix)
		raw, readErr := os.ReadFile(filepath.Join(dir, "alpha", "SKILL.md"))
		require.NoError(t, readErr)
		assert.Equal(t, "old alpha\n", string(raw))
	})

	t.Run("replace swap and rollback failure surfaces backup name", func(t *testing.T) {
		_, root := setupExistingSkill(t, "old alpha\n")
		calls := 0
		ops := deployOps{
			rename: func(oldname, newname string) error {
				calls++
				if calls == 2 {
					return errors.New("swap failed")
				}
				if calls == 3 {
					return errors.New("rollback failed")
				}
				return root.Rename(oldname, newname)
			},
			removeAll: root.RemoveAll,
		}
		err := deploySkillWithOps(root, baseSkillsFS(), SkillResult{Name: "alpha", Action: ActionReplace}, ops)
		require.ErrorContains(t, err, "swap failed")
		require.ErrorContains(t, err, "rollback from")
		require.ErrorContains(t, err, bakPrefix+"alpha-")
		require.ErrorContains(t, err, "rollback failed")
	})

	t.Run("backup removal failure surfaces backup name after swap", func(t *testing.T) {
		dir, root := setupExistingSkill(t, "old alpha\n")
		ops := deployOps{
			rename: root.Rename,
			removeAll: func(name string) error {
				if strings.HasPrefix(name, bakPrefix) {
					return errors.New("cleanup denied")
				}
				return root.RemoveAll(name)
			},
		}
		err := deploySkillWithOps(root, baseSkillsFS(), SkillResult{Name: "alpha", Action: ActionReplace}, ops)
		require.ErrorContains(t, err, "remove backup for skill")
		require.ErrorContains(t, err, bakPrefix+"alpha-")
		require.ErrorContains(t, err, "cleanup denied")
		raw, readErr := os.ReadFile(filepath.Join(dir, "alpha", "SKILL.md"))
		require.NoError(t, readErr)
		assert.Equal(t, "new alpha\n", string(raw))
	})
}
