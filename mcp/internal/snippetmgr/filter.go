package snippetmgr

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
)

type snippetFilterInput struct {
	Project string
	Branch  string
	Scope   Scope
	Name    string
	Status  VersionStatus
}

type snippetFilter struct {
	project string
	branch  string
	scope   Scope
	name    string
	status  VersionStatus
}

func newSnippetFilter(in snippetFilterInput) (snippetFilter, error) {
	var f snippetFilter
	var err error
	if strings.TrimSpace(in.Project) != "" {
		if f.project, err = pathutil.SanitizeSlug(in.Project); err != nil {
			return snippetFilter{}, fmt.Errorf("invalid project filter: %w", err)
		}
		if strings.EqualFold(f.project, GlobalProject) {
			f.project = GlobalProject
		}
	}
	if strings.TrimSpace(in.Branch) != "" {
		if f.branch, err = pathutil.SanitizeSlug(in.Branch); err != nil {
			return snippetFilter{}, fmt.Errorf("invalid branch filter: %w", err)
		}
		if f.project == GlobalProject {
			f.branch = GlobalBranch
		}
	}
	if strings.TrimSpace(string(in.Scope)) != "" {
		if f.scope, err = NormalizeScope(in.Scope); err != nil {
			return snippetFilter{}, err
		}
	}
	if strings.TrimSpace(in.Name) != "" {
		if f.name, err = ValidateName(in.Name); err != nil {
			return snippetFilter{}, err
		}
	}
	if f.status, err = NormalizeStatus(in.Status); err != nil {
		return snippetFilter{}, err
	}
	return f, nil
}

func (f snippetFilter) matches(meta SnippetMeta) bool {
	return f.matchesSummary(buildSnippetSummary(meta))
}

func (f snippetFilter) matchesSummary(s SnippetSummary) bool {
	if f.project != "" && s.Project != f.project {
		return false
	}
	if f.branch != "" && s.Branch != f.branch {
		return false
	}
	if f.scope != "" && s.Scope != f.scope {
		return false
	}
	if f.name != "" && s.Name != f.name {
		return false
	}
	if f.status != "" && s.LatestStatus != f.status {
		return false
	}
	return true
}

func buildSnippetSummary(meta SnippetMeta) SnippetSummary {
	s := SnippetSummary{
		Name:            meta.Name,
		Project:         meta.Project,
		Branch:          meta.Branch,
		Scope:           meta.Scope,
		Language:        meta.Language,
		Purpose:         meta.Purpose,
		Tools:           meta.Tools,
		AccessMode:      meta.AccessMode,
		Categories:      meta.Categories,
		Args:            meta.Args,
		Output:          meta.Output,
		Tags:            meta.Tags,
		LatestVersion:   meta.LatestVersion,
		InvocationCount: len(meta.Invocations),
		UpdatedAt:       meta.UpdatedAt,
	}
	if latest := selectVersion(&meta, 0); latest != nil {
		s.LatestStatus = latest.Status
		s.LatestPath = latest.Path
		s.LatestMarkdownLink = resolveVersionMarkdownLink(*latest)
		s.LatestAuditLvl = latest.AuditLevel
	}
	return s
}
