package snippetmgr

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/store"
)

const maxInvocationHistoryEntries = 200

// Get retrieves metadata, verifies integrity (status, read-only immutability, SHA-256),
// and by default returns the snippet body with a fixed-prefix temp_script_path.
func (m *Manager) Get(in GetInput) (GetOutput, error) {
	target, err := resolveSnippetTarget(targetRefInput{
		Name:    in.Name,
		Scope:   in.Scope,
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return GetOutput{}, err
	}

	var out GetOutput
	err = m.locks.WithRLock(target.lockKey(), func() error {
		res, err := m.loadTargetVersion(target, in.Version)
		if err != nil {
			return err
		}
		out = m.buildVerifiedGetOutput(res.Meta, *res.Version, in.ExcludeBody)
		return nil
	})
	return out, err
}

func (m *Manager) buildVerifiedGetOutput(meta SnippetMeta, ver VersionRecord, excludeBody bool) GetOutput {
	verCopy := ver
	out := GetOutput{
		Meta:            meta,
		SelectedVersion: &verCopy,
		ExpectedSHA256:  ver.SHA256,
		Issues:          []string{},
	}
	if _, langErr := NormalizeLanguage(meta.Language); langErr != nil {
		out.Issues = append(out.Issues, fmt.Sprintf("unsupported language %q (only shell snippets are supported)", meta.Language))
	}
	if ver.Status != StatusActive {
		out.Issues = append(out.Issues, fmt.Sprintf("version %d status is %q (expected active)", ver.Version, ver.Status))
	}

	if ver.Status != StatusCleaned {
		m.verifyStoredSnippetFile(&out, meta, ver, excludeBody)
	}

	out.Valid = len(out.Issues) == 0
	if out.Valid {
		tempPath := FormatTempScriptPath(TempScriptPathParams{
			Project: meta.Project,
			Branch:  meta.Branch,
			Scope:   meta.Scope,
			Name:    meta.Name,
			Version: ver.Version,
			SHA256:  ver.SHA256,
		})
		out.TempScriptPath = tempPath
		scriptLabel := fmt.Sprintf("%s/%s/%s/%s v%d", meta.Project, meta.Branch, meta.Scope, meta.Name, ver.Version)
		out.PreExecutionNotice = BuildPreExecutionNotice(NoticeParams{
			ScriptLabel:    scriptLabel,
			TempScriptPath: tempPath,
			Purpose:        meta.Purpose,
			AuditLevel:     ver.AuditLevel,
			AuditRating:    ver.AuditRating,
			AccessMode:     meta.AccessMode,
			Args:           meta.Args,
		})
		out.NextAction = NextActionExecuteSnippet
	}
	return out
}

func (m *Manager) verifyStoredSnippetFile(out *GetOutput, meta SnippetMeta, ver VersionRecord, excludeBody bool) {
	relPath := filepath.Join(meta.Project, meta.Branch, string(meta.Scope), filepath.Base(ver.Filename))
	err := m.withRoot(func(root *os.Root) error {
		info, statErr := root.Lstat(relPath)
		if statErr != nil {
			out.Issues = append(out.Issues, "snippet file missing or unreadable")
			return nil
		}
		if !info.Mode().IsRegular() {
			out.Issues = append(out.Issues, "snippet file is not a regular file")
			return nil
		}
		integrityOK := true
		if mode := info.Mode().Perm(); mode&anyWriteBits != 0 {
			integrityOK = false
			out.Issues = append(out.Issues, fmt.Sprintf("snippet file is writable (mode %04o; expected read-only 0400)", mode))
		}
		raw, readErr := root.ReadFile(relPath)
		if readErr != nil {
			out.Issues = append(out.Issues, "read snippet file failed")
			return nil
		}
		out.ActualSHA256 = sha256Hex(raw)
		if out.ActualSHA256 != ver.SHA256 {
			integrityOK = false
			out.Issues = append(out.Issues, "SHA-256 digest mismatch (file modified outside snippet-manager)")
		}
		if integrityOK {
			out.BodyAvailable = true
			if !excludeBody {
				out.Body = string(raw)
			}
		}
		return nil
	})
	if err != nil {
		out.Issues = append(out.Issues, "open snippet root failed")
	}
}

// RecordInvocation appends an execution record to the snippet metadata ledger.
func (m *Manager) RecordInvocation(in RecordInvocationInput, now time.Time) (RecordInvocationOutput, error) {
	if in.DurationMs < 0 {
		return RecordInvocationOutput{}, fmt.Errorf("duration_ms must be >= 0 (got %d)", in.DurationMs)
	}
	target, err := resolveSnippetTarget(targetRefInput{
		Name:    in.Name,
		Scope:   in.Scope,
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return RecordInvocationOutput{}, err
	}
	for _, a := range in.Args {
		if err := guard.CheckNoSecrets(a); err != nil {
			return RecordInvocationOutput{}, fmt.Errorf("invocation arg failed secret check: %w", err)
		}
	}
	if in.Note != "" {
		if err := guard.CheckNoSecrets(in.Note); err != nil {
			return RecordInvocationOutput{}, fmt.Errorf("invocation note failed secret check: %w", err)
		}
	}

	var out RecordInvocationOutput
	err = m.locks.WithLock(target.lockKey(), func() error {
		res, err := m.loadTargetVersion(target, in.Version)
		if err != nil {
			return err
		}
		meta := res.Meta
		ver := res.Version
		ts := now.UTC().Format(time.RFC3339)
		rec := InvocationRecord{
			Version:    ver.Version,
			ExecutedAt: ts,
			Args:       slices.Clone(in.Args),
			ExitCode:   in.ExitCode,
			DurationMs: in.DurationMs,
			Note:       strings.TrimSpace(in.Note),
		}
		meta.Invocations = append(meta.Invocations, rec)
		if len(meta.Invocations) > maxInvocationHistoryEntries {
			meta.Invocations = meta.Invocations[len(meta.Invocations)-maxInvocationHistoryEntries:]
		}
		meta.UpdatedAt = ts
		if err := m.saveMeta(meta); err != nil {
			return err
		}
		out = RecordInvocationOutput{
			Recorded:       true,
			Name:           meta.Name,
			Version:        ver.Version,
			TotalRecorded:  len(meta.Invocations),
			LastInvocation: rec,
		}
		return nil
	})
	return out, err
}

// Deprecate marks one or all active versions of a snippet as deprecated in opaque read-only (0400) storage.
func (m *Manager) Deprecate(in DeprecateInput, now time.Time) (DeprecateOutput, error) {
	target, err := resolveSnippetTarget(targetRefInput{
		Name:    in.Name,
		Scope:   in.Scope,
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return DeprecateOutput{}, err
	}

	var out DeprecateOutput
	err = m.locks.WithLock(target.lockKey(), func() error {
		loaded, err := m.loadMeta(target)
		if err != nil {
			return err
		}
		if loaded == nil {
			return fmt.Errorf("snippet %q not found under %s/%s/%s", target.Name, target.Project, target.Branch, target.Scope)
		}
		meta := *loaded
		ts := now.UTC().Format(time.RFC3339)
		deprecated := meta.markVersionsDeprecated(in.Version, ts)
		if in.Version > 0 && len(deprecated) == 0 {
			return fmt.Errorf("active version %d not found for snippet %q", in.Version, target.Name)
		}
		if len(deprecated) > 0 {
			meta.UpdatedAt = ts
			if err := m.saveMeta(meta); err != nil {
				return err
			}
		}
		if deprecated == nil {
			deprecated = []int{}
		}
		out = DeprecateOutput{
			Name:               target.Name,
			DeprecatedVersions: deprecated,
		}
		return nil
	})
	return out, err
}

// Cleanup removes deprecated snippet files (and optionally active one-off files) while preserving metadata history.
func (m *Manager) Cleanup(in CleanupInput, now time.Time) (CleanupOutput, error) {
	proj := strings.TrimSpace(in.Project)
	if in.AllProjects && proj != "" {
		return CleanupOutput{}, fmt.Errorf("project cannot be specified when all_projects is true")
	}
	if !in.AllProjects && proj == "" {
		return CleanupOutput{}, fmt.Errorf("project is required unless all_projects is true")
	}
	flt, err := newSnippetFilter(snippetFilterInput{
		Project: proj,
		Branch:  in.Branch,
		Scope:   in.Scope,
		Name:    in.Name,
	})
	if err != nil {
		return CleanupOutput{}, err
	}

	metaRelPaths, err := m.findMetaFiles()
	if err != nil {
		return CleanupOutput{}, err
	}

	opts := cleanupOpts{
		IncludeActiveOneOff: in.IncludeActiveOneOff,
		DryRun:              in.DryRun,
		Timestamp:           now.UTC().Format(time.RFC3339),
	}
	var removed []string
	for _, relMeta := range metaRelPaths {
		meta, readErr := store.ReadJSONRoot[SnippetMeta](m.rootDir, relMeta)
		if readErr != nil || !flt.matches(meta) {
			continue
		}
		cleaned, err := m.cleanupSingleSnippet(meta, opts)
		if err != nil {
			return CleanupOutput{}, err
		}
		removed = append(removed, cleaned...)
	}

	if removed == nil {
		removed = []string{}
	}
	return CleanupOutput{
		DryRun:       in.DryRun,
		RemovedFiles: removed,
		RemovedCount: len(removed),
	}, nil
}

type cleanupOpts struct {
	IncludeActiveOneOff bool
	DryRun              bool
	Timestamp           string
}

func (m *Manager) cleanupSingleSnippet(meta SnippetMeta, opts cleanupOpts) ([]string, error) {
	target := snippetTarget{
		Name:    meta.Name,
		Scope:   meta.Scope,
		Project: meta.Project,
		Branch:  meta.Branch,
	}
	var removed []string
	err := m.locks.WithLock(target.lockKey(), func() error {
		loaded, err := m.loadMeta(target)
		if err != nil || loaded == nil {
			return err
		}
		cur := *loaded
		changed := false
		for i := range cur.Versions {
			v := &cur.Versions[i]
			shouldRemove := v.Status == StatusDeprecated || (opts.IncludeActiveOneOff && cur.Scope == ScopeOneOff && v.Status == StatusActive)
			if !shouldRemove {
				continue
			}
			relPath := filepath.Join(cur.Project, cur.Branch, string(cur.Scope), filepath.Base(v.Filename))
			removed = append(removed, filepath.ToSlash(relPath))
			if opts.DryRun {
				continue
			}
			if err := m.removeWithinRoot(relPath); err != nil {
				return err
			}
			v.Status = StatusCleaned
			v.CleanedAt = opts.Timestamp
			changed = true
		}
		if changed {
			cur.UpdatedAt = opts.Timestamp
			return m.saveMeta(cur)
		}
		return nil
	})
	return removed, err
}
