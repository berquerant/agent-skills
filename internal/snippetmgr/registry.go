package snippetmgr

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/snippet"
	"github.com/berquerant/agent-skills/internal/store"
)

const (
	snippetFilePerm os.FileMode = 0o400 // Read-only owner mode enforcing write-once snippet immutability.
	metaFilePerm    os.FileMode = 0o600 // Owner-only read/write mode for mutable metadata ledgers.
	anyWriteBits    os.FileMode = 0o222 // Bitmask used to detect tampered write bits on saved snippets.
)

// Manager coordinates immutable snippet storage, versioning, verification, and lifecycle operations.
type Manager struct {
	rootDir string
	locks   *store.LockPool
}

// NewManager creates a Manager rooted at rootDir after validating path safety.
func NewManager(rootDir string) (*Manager, error) {
	trimmed := strings.TrimSpace(rootDir)
	if trimmed == "" {
		return nil, fmt.Errorf("snippet root directory is required")
	}
	if err := guard.CheckPathAllowed(trimmed); err != nil {
		return nil, err
	}
	absRoot, err := filepath.Abs(trimmed)
	if err != nil {
		return nil, fmt.Errorf("resolve snippet root: %w", err)
	}
	return &Manager{
		rootDir: absRoot,
		locks:   store.NewLockPool(filepath.Join(absRoot, ".locks"), store.DefaultLockTimeout),
	}, nil
}

// Create validates, audits, and saves an immutable versioned snippet under the XDG snippet root.
func (m *Manager) Create(in CreateInput, now time.Time) (CreateOutput, error) {
	target, err := resolveSnippetTarget(targetRefInput{
		Name:    in.Name,
		Scope:   in.Scope,
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return CreateOutput{}, err
	}
	langSpec, err := NormalizeLanguage(in.Language)
	if err != nil {
		return CreateOutput{}, err
	}
	if err := ValidateContent(in.Code, langSpec.Name); err != nil {
		return CreateOutput{}, err
	}
	if err := checkMetadataSecrets(in); err != nil {
		return CreateOutput{}, err
	}
	if err := validateCreateMetadata(in); err != nil {
		return CreateOutput{}, err
	}

	audit := snippet.Analyze(in.Code, langSpec.Name)
	if !audit.OK {
		return CreateOutput{}, fmt.Errorf("snippet audit failed: %s", audit.ParseError)
	}
	if audit.Level >= snippet.LevelComplex && !in.AllowComplex {
		return CreateOutput{
			Saved:          false,
			ActionRequired: "simplify_or_consult",
			Name:           target.Name,
			Project:        target.Project,
			Branch:         target.Branch,
			Scope:          target.Scope,
			Language:       langSpec.Name,
			Audit:          audit,
		}, nil
	}

	return m.saveVersionedSnippet(createParams{
		target:       target,
		langSpec:     langSpec,
		code:         in.Code,
		purpose:      strings.TrimSpace(in.Purpose),
		tools:        in.Tools,
		accessMode:   in.AccessMode,
		categories:   in.Categories,
		args:         in.Args,
		output:       strings.TrimSpace(in.Output),
		tags:         in.Tags,
		allowComplex: in.AllowComplex,
		audit:        audit,
		now:          now,
	})
}

func checkMetadataSecrets(in CreateInput) error {
	for _, field := range []struct {
		name  string
		value string
	}{
		{name: "project", value: in.Project},
		{name: "branch", value: in.Branch},
		{name: "purpose", value: in.Purpose},
		{name: "output", value: in.Output},
	} {
		if err := checkFieldNoSecret(field.name, field.value); err != nil {
			return err
		}
	}
	for i, tool := range in.Tools {
		if err := checkFieldNoSecret(fmt.Sprintf("tools[%d]", i), tool); err != nil {
			return err
		}
	}
	for i, tag := range in.Tags {
		if err := checkFieldNoSecret(fmt.Sprintf("tags[%d].key", i), tag.Key); err != nil {
			return err
		}
		if err := checkFieldNoSecret(fmt.Sprintf("tags[%d].value", i), tag.Value); err != nil {
			return err
		}
	}
	for i, a := range in.Args {
		if err := checkFieldNoSecret(fmt.Sprintf("args[%d].name", i), a.Name); err != nil {
			return err
		}
		if err := checkFieldNoSecret(fmt.Sprintf("args[%d].description", i), a.Description); err != nil {
			return err
		}
	}
	return nil
}

func checkFieldNoSecret(name, value string) error {
	if value == "" {
		return nil
	}
	if err := guard.CheckNoSecrets(value); err != nil {
		return fmt.Errorf("%s failed secret check: %w", name, err)
	}
	return nil
}

type createParams struct {
	target       snippetTarget
	langSpec     LanguageSpec
	code         string
	purpose      string
	tools        []string
	accessMode   AccessMode
	categories   []Category
	args         []ArgSpec
	output       string
	tags         []Tag
	allowComplex bool
	audit        snippet.AuditReport
	now          time.Time
}

func applyCreateMetadata(meta *SnippetMeta, p createParams) {
	if p.purpose != "" {
		meta.Purpose = p.purpose
	}
	if p.tools != nil {
		meta.Tools = p.tools
	}
	if p.accessMode != "" {
		meta.AccessMode = p.accessMode
	}
	if p.categories != nil {
		meta.Categories = p.categories
	}
	if p.args != nil {
		meta.Args = p.args
	}
	if p.output != "" {
		meta.Output = p.output
	}
	if p.tags != nil {
		meta.Tags = p.tags
	}
}

func (m *Manager) saveVersionedSnippet(p createParams) (CreateOutput, error) {
	var out CreateOutput

	err := m.locks.WithLock(p.target.lockKey(), func() error {
		loaded, err := m.loadMeta(p.target)
		if err != nil {
			return err
		}
		if loaded != nil && loaded.Language != "" && LanguageFamily(loaded.Language) != LanguageFamily(p.langSpec.Name) {
			return fmt.Errorf("cannot change snippet language family from %q to %q on existing snippet %q; create a new snippet name instead", loaded.Language, p.langSpec.Name, p.target.Name)
		}
		ts := p.now.UTC().Format(time.RFC3339)
		meta := initOrUpdateMeta(loaded, p, ts)
		if err := checkDiscoveryMetadataSize(meta.Purpose, meta.Tools, meta.AccessMode, meta.Categories, meta.Args, meta.Output, meta.Tags); err != nil {
			return err
		}

		nextVer := meta.LatestVersion + 1
		filename := fmt.Sprintf("%s_v%d%s", p.target.Name, nextVer, p.langSpec.Extension)
		relPath := filepath.Join(p.target.Project, p.target.Branch, string(p.target.Scope), filename)

		codeBytes := []byte(p.code)
		if err := m.writeImmutableFile(relPath, codeBytes); err != nil {
			return err
		}

		deprecatedVers := meta.markVersionsDeprecated(0, ts)
		digest := sha256Hex(codeBytes)
		rec := VersionRecord{
			Version:      nextVer,
			Filename:     filename,
			SHA256:       digest,
			Status:       StatusActive,
			AuditLevel:   p.audit.Level,
			AuditRating:  p.audit.Rating,
			AuditDrivers: p.audit.Drivers,
			AllowComplex: p.allowComplex,
			CreatedAt:    ts,
			Audit:        p.audit,
		}
		meta.LatestVersion = nextVer
		meta.UpdatedAt = ts
		meta.Versions = append(meta.Versions, rec)

		if err := m.saveMeta(meta); err != nil {
			_ = m.removeWithinRoot(relPath)
			return err
		}

		guidance := buildExecutionGuidance(meta, rec)
		out = CreateOutput{
			Saved:              true,
			Name:               p.target.Name,
			Project:            p.target.Project,
			Branch:             p.target.Branch,
			Scope:              p.target.Scope,
			Language:           p.langSpec.Name,
			Version:            nextVer,
			SHA256:             digest,
			DeprecatedVersions: deprecatedVers,
			Audit:              p.audit,
			TempScriptPath:     guidance.tempScriptPath,
			TempBinaryPath:     guidance.tempBinaryPath,
			BuildCommand:       guidance.buildCommand,
			VerifyCommand:      guidance.verifyCommand,
			PreExecutionNotice: guidance.preExecutionNotice,
		}
		return nil
	})
	return out, err
}

func initOrUpdateMeta(loaded *SnippetMeta, p createParams, ts string) SnippetMeta {
	var meta SnippetMeta
	if loaded == nil {
		meta = SnippetMeta{
			Name:      p.target.Name,
			Project:   p.target.Project,
			Branch:    p.target.Branch,
			Scope:     p.target.Scope,
			Language:  p.langSpec.Name,
			Extension: p.langSpec.Extension,
			CreatedAt: ts,
		}
	} else {
		meta = *loaded
		meta.Language = p.langSpec.Name
		meta.Extension = p.langSpec.Extension
	}
	applyCreateMetadata(&meta, p)
	return meta
}

// List scans managed snippets matching optional project, branch, scope, status, and expr filters.
func (m *Manager) List(in ListInput) (ListOutput, error) {
	detail := strings.ToLower(strings.TrimSpace(in.Detail))
	if detail == "" {
		detail = ListDetailCompact
	}
	if detail != ListDetailCompact && detail != ListDetailFull {
		return ListOutput{}, fmt.Errorf("invalid detail %q (expected compact or full)", in.Detail)
	}
	flt, err := newSnippetFilter(snippetFilterInput{
		Project: in.Project,
		Branch:  in.Branch,
		Scope:   in.Scope,
		Status:  in.Status,
	})
	if err != nil {
		return ListOutput{}, err
	}
	exprFlt, err := compileExprFilter(in.Filter)
	if err != nil {
		return ListOutput{}, err
	}

	limit := in.Limit
	if limit <= 0 {
		limit = DefaultListLimit
	} else if limit > MaxListLimit {
		limit = MaxListLimit
	}

	idx, err := m.loadOrRebuildIndex()
	if err != nil {
		return ListOutput{}, err
	}

	candidates := make([]indexEntry, 0, len(idx.Entries))
	for _, entry := range idx.Entries {
		if flt.matchesSummary(entry.Summary) {
			candidates = append(candidates, entry)
		}
	}
	summaries := m.filterEntriesParallel(candidates, exprFlt)

	slices.SortFunc(summaries, func(a, b SnippetSummary) int {
		if c := strings.Compare(b.UpdatedAt, a.UpdatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	total := len(summaries)
	truncated := total > limit
	if truncated {
		summaries = summaries[:limit]
	}
	if summaries == nil {
		summaries = []SnippetSummary{}
	}
	if detail == ListDetailCompact {
		for i := range summaries {
			summaries[i] = compactSnippetSummary(summaries[i])
		}
	}
	return ListOutput{Snippets: summaries, Total: total, Truncated: truncated}, nil
}

func compactSnippetSummary(s SnippetSummary) SnippetSummary {
	var argNames []string
	if len(s.Args) > 0 {
		argNames = make([]string, len(s.Args))
		for i, a := range s.Args {
			argNames[i] = a.Name
		}
	}
	branch := s.Branch
	if s.Project == GlobalProject && branch == GlobalBranch {
		branch = ""
	}
	return SnippetSummary{
		Name:            s.Name,
		Project:         s.Project,
		Branch:          branch,
		Scope:           s.Scope,
		Language:        s.Language,
		Purpose:         s.Purpose,
		ArgNames:        argNames,
		AccessMode:      s.AccessMode,
		LatestVersion:   s.LatestVersion,
		LatestStatus:    s.LatestStatus,
		LatestAuditLvl:  s.LatestAuditLvl,
		InvocationCount: s.InvocationCount,
		UpdatedAt:       s.UpdatedAt,
	}
}
