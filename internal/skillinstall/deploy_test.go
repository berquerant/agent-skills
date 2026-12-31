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

func setupExistingSkill(t *testing.T, content string) (string, *os.Root) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "alpha"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "alpha", "SKILL.md"), []byte(content), 0o600))
	return dir, openTestRoot(t, dir)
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

func failRenameOps(failAt map[int]error) func(root *os.Root) deployOps {
	return func(root *os.Root) deployOps {
		calls := 0
		return deployOps{
			rename: func(oldname, newname string) error {
				calls++
				if err, ok := failAt[calls]; ok {
					return err
				}
				return root.Rename(oldname, newname)
			},
			removeAll: root.RemoveAll,
		}
	}
}

func TestDeploySkillFailureAndRollbackPaths(t *testing.T) {
	tests := []struct {
		name           string
		action         string
		skillsFS       fs.FS
		buildOps       func(root *os.Root) deployOps
		wantErrContain []string
		wantNoLeftover bool
		wantContent    string
	}{
		{
			name:           "stage failure cleans up temporary directory",
			action:         ActionCreate,
			skillsFS:       failingReadFS{base: baseSkillsFS(), fail: "alpha/SKILL.md", err: errors.New("injected read error")},
			buildOps:       defaultDeployOps,
			wantErrContain: []string{"stage skill", "injected read error"},
			wantNoLeftover: true,
		},
		{
			name:           "create rename failure cleans up staging directory",
			action:         ActionCreate,
			buildOps:       failRenameOps(map[int]error{1: errors.New("rename failed")}),
			wantErrContain: []string{"install skill", "rename failed"},
			wantNoLeftover: true,
		},
		{
			name:           "replace backup rename failure preserves existing skill",
			action:         ActionReplace,
			buildOps:       failRenameOps(map[int]error{1: errors.New("backup failed")}),
			wantErrContain: []string{"backup existing skill", "backup failed"},
			wantNoLeftover: true,
			wantContent:    "old alpha\n",
		},
		{
			name:           "replace swap failure rolls back original skill cleanly",
			action:         ActionReplace,
			buildOps:       failRenameOps(map[int]error{2: errors.New("swap failed")}),
			wantErrContain: []string{"replace skill", "swap failed"},
			wantNoLeftover: true,
			wantContent:    "old alpha\n",
		},
		{
			name:           "replace swap and rollback failure surfaces backup name",
			action:         ActionReplace,
			buildOps:       failRenameOps(map[int]error{2: errors.New("swap failed"), 3: errors.New("rollback failed")}),
			wantErrContain: []string{"swap failed", "rollback from", bakPrefix + "alpha-", "rollback failed"},
		},
		{
			name:   "backup removal failure surfaces backup name after swap",
			action: ActionReplace,
			buildOps: func(root *os.Root) deployOps {
				return deployOps{
					rename: root.Rename,
					removeAll: func(name string) error {
						if strings.HasPrefix(name, bakPrefix) {
							return errors.New("cleanup denied")
						}
						return root.RemoveAll(name)
					},
				}
			},
			wantErrContain: []string{"remove backup for skill", bakPrefix + "alpha-", "cleanup denied"},
			wantContent:    "new alpha\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				dir  string
				root *os.Root
			)
			if tt.action == ActionReplace {
				dir, root = setupExistingSkill(t, "old alpha\n")
			} else {
				dir = t.TempDir()
				root = openTestRoot(t, dir)
			}
			efs := tt.skillsFS
			if efs == nil {
				efs = baseSkillsFS()
			}
			err := deploySkillWithOps(root, efs, SkillResult{Name: "alpha", Action: tt.action}, tt.buildOps(root))
			for _, sub := range tt.wantErrContain {
				require.ErrorContains(t, err, sub)
			}
			if tt.wantNoLeftover {
				assertNoPrefixEntries(t, dir, tmpPrefix, bakPrefix)
			}
			if tt.wantContent != "" {
				raw, readErr := os.ReadFile(filepath.Join(dir, "alpha", "SKILL.md"))
				require.NoError(t, readErr)
				assert.Equal(t, tt.wantContent, string(raw))
			}
		})
	}
}
