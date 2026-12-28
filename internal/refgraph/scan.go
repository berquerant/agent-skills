package refgraph

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

const (
	// ScopeDistributable marks user-facing skills under skills/.
	ScopeDistributable = "distributable"
	// ScopeRepoLocal marks repository-maintenance skills under .agent/skills/.
	ScopeRepoLocal = "repo-local"

	docsDir          = "docs"
	defaultOutDirRel = "docs/reference-graph"
)

var (
	frontmatterRE   = regexp.MustCompile(`(?s)\A---\n.*?\n---\n`)
	fencedBlockRE   = regexp.MustCompile("(?s)```.*?```")
	backtickTokenRE = regexp.MustCompile("`([a-z0-9][a-z0-9_-]*)`")
	mdLinkRE        = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`)
	categoryRowRE   = regexp.MustCompile(`^\|\s*\*\*([^*]+)\*\*\s*\|([^|]+)\|`)
)

// FeatureSpec describes an MCP feature (or standalone CLI) and its tool names.
type FeatureSpec struct {
	Name  string
	Tools []string
}

// SkillInfo describes a discovered skill and its local reference files.
type SkillInfo struct {
	Name       string
	RelPath    string
	Scope      string
	References []string
}

// CategoryGroup holds a skill category parsed from AGENTS.md.
type CategoryGroup struct {
	Name   string
	Skills []string
}

// Graph holds the complete scanned reference relationships for a repository.
type Graph struct {
	Skills        map[string]SkillInfo
	Categories    []CategoryGroup
	Features      []FeatureSpec
	ToolToFeature map[string]string
	AllReferences []string
	SkillToSkills Adjacency
	SkillToTools  Adjacency
	SkillToRefs   Adjacency
	RefInbound    Adjacency
	DocToSkills   Adjacency
	DocToTools    Adjacency
}

// ScanOptions configures repository scanning.
type ScanOptions struct {
	RepoRoot       string
	Features       []FeatureSpec
	ExcludeDocsDir string
}

// Scan inspects opts.RepoRoot using opts.Features and returns a Graph.
func Scan(opts ScanOptions) (*Graph, error) {
	absRoot, err := filepath.Abs(opts.RepoRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve repo root: %w", err)
	}
	root, err := os.OpenRoot(absRoot)
	if err != nil {
		return nil, fmt.Errorf("open repo root: %w", err)
	}
	defer func() { _ = root.Close() }()

	skills, err := discoverSkills(root)
	if err != nil {
		return nil, err
	}
	categories, err := parseAgentsCategories(root)
	if err != nil {
		return nil, err
	}

	excludeDir := opts.ExcludeDocsDir
	if excludeDir == "" {
		excludeDir = defaultOutDirRel
	}
	excludePrefix := strings.TrimSuffix(filepath.ToSlash(filepath.Clean(excludeDir)), "/") + "/"

	g := newGraph(skills, categories, opts.Features)
	sc := &scanner{
		root:          root,
		excludePrefix: excludePrefix,
		graph:         g,
		refSet:        set.New(g.AllReferences...),
		toolPatterns:  compileToolPatterns(g.ToolToFeature),
	}
	if err := sc.scanSkills(); err != nil {
		return nil, err
	}
	if err := sc.scanRepoDocs(); err != nil {
		return nil, err
	}
	return g, nil
}

type scanner struct {
	root          *os.Root
	excludePrefix string
	graph         *Graph
	refSet        set.Set[string]
	toolPatterns  map[string]*regexp.Regexp
}

func newGraph(skills map[string]SkillInfo, categories []CategoryGroup, features []FeatureSpec) *Graph {
	toolToFeat := make(map[string]string)
	sortedFeats := make([]FeatureSpec, len(features))
	for i, f := range features {
		tools := slices.Clone(f.Tools)
		slices.Sort(tools)
		sortedFeats[i] = FeatureSpec{Name: f.Name, Tools: tools}
		for _, t := range tools {
			toolToFeat[t] = f.Name
		}
	}
	slices.SortFunc(sortedFeats, func(a, b FeatureSpec) int {
		return strings.Compare(a.Name, b.Name)
	})

	var allRefs []string
	for _, info := range skills {
		allRefs = append(allRefs, info.References...)
	}
	slices.Sort(allRefs)

	return &Graph{
		Skills:        skills,
		Categories:    categories,
		Features:      sortedFeats,
		ToolToFeature: toolToFeat,
		AllReferences: allRefs,
		SkillToSkills: make(Adjacency, len(skills)),
		SkillToTools:  make(Adjacency, len(skills)),
		SkillToRefs:   make(Adjacency, len(skills)),
		RefInbound:    make(Adjacency, len(allRefs)),
		DocToSkills:   make(Adjacency),
		DocToTools:    make(Adjacency),
	}
}

func (sc *scanner) scanSkills() error {
	for name, info := range sc.graph.Skills {
		files := make([]string, 0, 1+len(info.References))
		files = append(files, info.RelPath)
		files = append(files, info.References...)
		for _, relPath := range files {
			if err := sc.scanSkillFile(name, relPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func (sc *scanner) scanSkillFile(skillName, relPath string) error {
	body, err := sc.readBody(relPath)
	if err != nil {
		return err
	}
	links := sc.resolveMDLinks(relPath, body)
	sc.graph.SkillToSkills.AddSet(skillName, sc.extractSkillMentions(body, links, skillName))
	sc.graph.SkillToTools.AddSet(skillName, sc.extractToolMentions(body))
	for target := range links.Intersect(sc.refSet) {
		if target != relPath {
			sc.graph.SkillToRefs.Add(skillName, target)
			sc.graph.RefInbound.Add(target, relPath)
		}
	}
	return nil
}

func (sc *scanner) scanRepoDocs() error {
	docs, err := discoverRepoDocs(sc.root, sc.excludePrefix)
	if err != nil {
		return err
	}
	for _, docRel := range docs {
		body, err := sc.readBody(docRel)
		if err != nil {
			return err
		}
		links := sc.resolveMDLinks(docRel, body)
		sc.graph.DocToSkills[docRel] = sc.extractSkillMentions(body, links, "")
		sc.graph.DocToTools[docRel] = sc.extractToolMentions(body)
		for target := range links.Intersect(sc.refSet) {
			if target != docRel {
				sc.graph.RefInbound.Add(target, docRel)
			}
		}
	}
	return nil
}

func (sc *scanner) readBody(relPath string) (string, error) {
	raw, err := sc.root.ReadFile(filepath.FromSlash(relPath))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", relPath, err)
	}
	return frontmatterRE.ReplaceAllString(string(raw), ""), nil
}

func (sc *scanner) resolveMDLinks(sourceRel, body string) set.Set[string] {
	resolved := set.New[string]()
	sourceDir := path.Dir(sourceRel)
	for _, m := range mdLinkRE.FindAllStringSubmatch(body, -1) {
		target := strings.TrimSpace(strings.SplitN(m[1], "#", 2)[0])
		if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		normalized := strings.ReplaceAll(target, `\`, "/")
		if path.IsAbs(normalized) {
			continue
		}
		rel := path.Clean(path.Join(sourceDir, normalized))
		relFS := filepath.FromSlash(rel)
		if rel == "." || !filepath.IsLocal(relFS) {
			continue
		}
		if info, err := sc.root.Stat(relFS); err == nil && !info.IsDir() {
			resolved.Add(rel)
		}
	}
	return resolved
}

func (sc *scanner) extractSkillMentions(body string, links set.Set[string], selfSkill string) set.Set[string] {
	prose := fencedBlockRE.ReplaceAllString(body, "")
	out := set.New[string]()
	for _, m := range backtickTokenRE.FindAllStringSubmatch(prose, -1) {
		if _, ok := sc.graph.Skills[m[1]]; ok {
			out.Add(m[1])
		}
	}
	for rel := range links {
		parts := strings.Split(rel, "/")
		if len(parts) >= 3 && parts[len(parts)-1] == "SKILL.md" {
			candidate := parts[len(parts)-2]
			if _, ok := sc.graph.Skills[candidate]; ok {
				out.Add(candidate)
			}
		}
	}
	if selfSkill != "" {
		out.Delete(selfSkill)
	}
	return out
}

func (sc *scanner) extractToolMentions(body string) set.Set[string] {
	out := set.New[string]()
	for tool, pat := range sc.toolPatterns {
		if pat.MatchString(body) {
			out.Add(tool)
		}
	}
	return out
}

func compileToolPatterns(toolToFeature map[string]string) map[string]*regexp.Regexp {
	out := make(map[string]*regexp.Regexp, len(toolToFeature))
	for tool := range toolToFeature {
		out[tool] = regexp.MustCompile(`(?:^|[^a-z0-9_-])` + regexp.QuoteMeta(tool) + `(?:$|[^a-z0-9_-])`)
	}
	return out
}
