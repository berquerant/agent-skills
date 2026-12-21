package snippetmgr

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

type targetRefInput struct {
	Name    string
	Scope   Scope
	Project string
	Branch  string
}

type snippetTarget struct {
	Name    string
	Scope   Scope
	Project string
	Branch  string
}

func (t snippetTarget) lockKey() string {
	return fmt.Sprintf("%s__%s__%s__%s", t.Project, t.Branch, t.Scope, t.Name)
}

func (t snippetTarget) metaRelPath() string {
	return filepath.Join(t.Project, t.Branch, string(t.Scope), t.Name+".meta.json")
}

type targetVersionResult struct {
	Meta    SnippetMeta
	Version *VersionRecord
}

func (meta SnippetMeta) target() snippetTarget {
	return snippetTarget{
		Name:    meta.Name,
		Scope:   meta.Scope,
		Project: meta.Project,
		Branch:  meta.Branch,
	}
}

type executionGuidance struct {
	tempScriptPath     string
	tempBinaryPath     string
	buildCommand       string
	verifyCommand      string
	preExecutionNotice string
	nextAction         string
}

// buildExecutionGuidance derives the host staging path, Pre-Execution Notice,
// and next-action instructions for a verified snippet version. For Go snippets
// (.go), TempScriptPath points to the viewable .go source while InvocationPath
// strips .go so execution targets the compiled fixed-prefix binary directly,
// paired with reproducible build_command and buildid verify_command.
func buildExecutionGuidance(meta SnippetMeta, ver VersionRecord) executionGuidance {
	ext := filepath.Ext(ver.Filename)
	if ext == "" {
		ext = meta.Extension
	}
	if ext == "" {
		ext = ".sh"
	}
	tempPath := FormatTempScriptPath(TempScriptPathParams{
		Project:   meta.Project,
		Branch:    meta.Branch,
		Scope:     meta.Scope,
		Name:      meta.Name,
		Version:   ver.Version,
		SHA256:    ver.SHA256,
		Extension: ext,
	})
	invocationPath := FormatTempBinaryPath(tempPath)
	nextAction := NextActionExecuteSnippet
	var tempBinaryPath, buildCmd, verifyCmd, sourceSHA string
	if ext == ".go" {
		tempBinaryPath = invocationPath
		buildCmd = FormatGoBuildCommand(tempPath, invocationPath, ver.SHA256)
		verifyCmd = FormatGoVerifyCommand(invocationPath)
		nextAction = NextActionExecuteGoSnippet
		sourceSHA = ver.SHA256
	}
	scriptLabel := fmt.Sprintf("%s/%s/%s/%s v%d", meta.Project, meta.Branch, meta.Scope, meta.Name, ver.Version)
	return executionGuidance{
		tempScriptPath: tempPath,
		tempBinaryPath: tempBinaryPath,
		buildCommand:   buildCmd,
		verifyCommand:  verifyCmd,
		preExecutionNotice: BuildPreExecutionNotice(NoticeParams{
			ScriptLabel:    scriptLabel,
			TempScriptPath: tempPath,
			InvocationPath: invocationPath,
			SourceSHA256:   sourceSHA,
			Purpose:        meta.Purpose,
			AuditLevel:     ver.AuditLevel,
			AuditRating:    ver.AuditRating,
			AccessMode:     meta.AccessMode,
			Args:           meta.Args,
		}),
		nextAction: nextAction,
	}
}

func (m *Manager) withRoot(fn func(root *os.Root) error) error {
	return store.WithRoot(m.rootDir, fn)
}

func (m *Manager) findMetaFiles() ([]string, error) {
	var paths []string
	err := m.withRoot(func(root *os.Root) error {
		return fs.WalkDir(root.FS(), ".", func(relPath string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				if os.IsNotExist(walkErr) {
					return nil
				}
				return walkErr
			}
			if d.IsDir() {
				if d.Name() == ".locks" {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), ".meta.json") {
				paths = append(paths, relPath)
			}
			return nil
		})
	})
	if os.IsNotExist(err) {
		return nil, nil
	}
	return paths, err
}

// markVersionsDeprecated marks matching active versions (targetVersion == 0 means all active)
// as deprecated in meta and returns the newly deprecated version numbers.
func (meta *SnippetMeta) markVersionsDeprecated(targetVersion int, ts string) []int {
	var deprecated []int
	for i := range meta.Versions {
		v := &meta.Versions[i]
		if targetVersion > 0 && v.Version != targetVersion {
			continue
		}
		if v.Status != StatusActive {
			continue
		}
		v.Status = StatusDeprecated
		v.DeprecatedAt = ts
		deprecated = append(deprecated, v.Version)
	}
	return deprecated
}

func (m *Manager) writeImmutableFile(relPath string, data []byte) error {
	if err := store.WriteAtomicRoot(m.rootDir, relPath, data, snippetFilePerm); err != nil {
		return fmt.Errorf("write immutable snippet %s: %w", relPath, err)
	}
	return nil
}

func (m *Manager) removeWithinRoot(relPath string) error {
	err := m.withRoot(func(root *os.Root) error {
		if rmErr := root.Remove(relPath); rmErr != nil && !os.IsNotExist(rmErr) {
			return fmt.Errorf("remove snippet %s: %w", relPath, rmErr)
		}
		return nil
	})
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (m *Manager) loadMeta(t snippetTarget) (*SnippetMeta, error) {
	meta, err := store.ReadJSONRoot[SnippetMeta](m.rootDir, t.metaRelPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return &meta, nil
}

func (m *Manager) loadTargetVersion(t snippetTarget, version int) (targetVersionResult, error) {
	loaded, err := m.loadMeta(t)
	if err != nil {
		return targetVersionResult{}, err
	}
	if loaded == nil {
		return targetVersionResult{}, fmt.Errorf("snippet %q not found under %s/%s/%s", t.Name, t.Project, t.Branch, t.Scope)
	}
	ver := selectVersion(loaded, version)
	if ver == nil {
		return targetVersionResult{}, fmt.Errorf("snippet %q version %d not found", t.Name, version)
	}
	return targetVersionResult{Meta: *loaded, Version: ver}, nil
}

func (m *Manager) saveMeta(meta SnippetMeta) error {
	relPath := meta.target().metaRelPath()
	if err := store.WriteJSONAtomicRoot(m.rootDir, relPath, meta, metaFilePerm); err != nil {
		return err
	}
	m.upsertIndexEntry(meta)
	return nil
}

const (
	// GlobalProject is the reserved project slug for cross-repository shared snippets.
	GlobalProject = "global"
	// GlobalBranch is the canonical branch slug enforced whenever Project is GlobalProject.
	GlobalBranch = "main"
)

func resolveSnippetTarget(in targetRefInput) (snippetTarget, error) {
	name, err := ValidateName(in.Name)
	if err != nil {
		return snippetTarget{}, err
	}
	scope, err := NormalizeScope(in.Scope)
	if err != nil {
		return snippetTarget{}, err
	}
	project := in.Project
	branch := in.Branch
	if strings.EqualFold(strings.TrimSpace(project), GlobalProject) {
		project = GlobalProject
		branch = GlobalBranch
	}
	pb, err := pathutil.ResolveProjectBranch(pathutil.ProjectBranchInput{
		Project: project,
		Branch:  branch,
	})
	if err != nil {
		return snippetTarget{}, err
	}
	if strings.EqualFold(pb.Project, GlobalProject) {
		pb.Project = GlobalProject
		pb.Branch = GlobalBranch
	}
	return snippetTarget{
		Name:    name,
		Scope:   scope,
		Project: pb.Project,
		Branch:  pb.Branch,
	}, nil
}

func selectVersion(meta *SnippetMeta, version int) *VersionRecord {
	if len(meta.Versions) == 0 {
		return nil
	}
	target := version
	if target <= 0 {
		target = meta.LatestVersion
	}
	for i := range meta.Versions {
		if meta.Versions[i].Version == target {
			return &meta.Versions[i]
		}
	}
	return nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
