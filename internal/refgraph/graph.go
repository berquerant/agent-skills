package refgraph

import (
	"fmt"
	"slices"

	"github.com/berquerant/agent-skills/internal/set"
)

// Graph-shaping heuristics that keep generated Mermaid diagrams readable by separating
// cross-cutting hub skills from normal skill clusters and splitting large categories.
const (
	hubMinOutDegree    = 10 // Minimum outgoing refs to classify a skill as a hub.
	hubMaxInDegree     = 2  // Maximum incoming refs for a hub (distinguishes routers/auditors from core leaves).
	maxSkillsPerGraph  = 5  // Maximum skills per category diagram before splitting into balanced parts.
	highFanInFeatureAt = 6  // Fan-in threshold highlighting heavily depended-on features in dev impact docs.
)

// Adjacency maps a node name to its set of outgoing neighbor names.
type Adjacency map[string]set.Set[string]

// Add inserts a directed edge src -> dst.
func (a Adjacency) Add(src, dst string) {
	if a[src] == nil {
		a[src] = set.New[string]()
	}
	a[src].Add(dst)
}

// AddSet inserts edges from src to every node in dsts.
func (a Adjacency) AddSet(src string, dsts set.Set[string]) {
	if dsts.Len() == 0 {
		return
	}
	if a[src] == nil {
		a[src] = set.WithCap[string](dsts.Len())
	}
	for dst := range dsts {
		a[src].Add(dst)
	}
}

// Invert builds the reverse adjacency map restricted to nodes in allowed.
func (a Adjacency) Invert(allowed set.Set[string]) Adjacency {
	rev := make(Adjacency, allowed.Len())
	for src, targets := range a {
		if !allowed.Has(src) {
			continue
		}
		for dst := range targets {
			if allowed.Has(dst) {
				rev.Add(dst, src)
			}
		}
	}
	return rev
}

// TwoHopQuery configures a hub-excluding 2-hop neighbor lookup.
type TwoHopQuery struct {
	Direct      set.Set[string]
	Allowed     set.Set[string]
	Hubs        set.Set[string]
	ExcludeSelf string
}

// TwoHop returns sorted 2-hop neighbors reachable from q.Direct via non-hub nodes.
func (a Adjacency) TwoHop(q TwoHopQuery) []string {
	out := set.New[string]()
	for mid := range q.Direct {
		if q.Hubs.Has(mid) {
			continue
		}
		for dst := range a[mid] {
			if q.Allowed.Has(dst) {
				out.Add(dst)
			}
		}
	}
	for d := range q.Direct {
		out.Delete(d)
	}
	if q.ExcludeSelf != "" {
		out.Delete(q.ExcludeSelf)
	}
	return set.Sorted(out)
}

// DomainChunk represents a single readable Mermaid diagram slice of a skill category.
type DomainChunk struct {
	Title   string
	Members []string
}

// FeatureGraphGroup bundles one or more MCP features into a single Mermaid diagram.
type FeatureGraphGroup struct {
	Title    string
	Features []string
}

// analysis holds precomputed scope sets, hub classification, and reverse edges.
type analysis struct {
	graph      *Graph
	distSkills set.Set[string]
	repoSkills set.Set[string]
	allSkills  set.Set[string]
	hubs       set.Set[string]
	revAll     Adjacency
}

func analyze(g *Graph) *analysis {
	dist := skillsByScope(g, ScopeDistributable)
	repo := skillsByScope(g, ScopeRepoLocal)
	all := skillsByScope(g, "")
	return &analysis{
		graph:      g,
		distSkills: dist,
		repoSkills: repo,
		allSkills:  all,
		hubs:       detectHubSkills(g, dist),
		revAll:     g.SkillToSkills.Invert(all),
	}
}

func skillsByScope(g *Graph, scope string) set.Set[string] {
	out := set.New[string]()
	for name, info := range g.Skills {
		if scope == "" || info.Scope == scope {
			out.Add(name)
		}
	}
	return out
}

func detectHubSkills(g *Graph, distSkills set.Set[string]) set.Set[string] {
	rev := g.SkillToSkills.Invert(distSkills)
	hubs := set.New[string]()
	for s := range distSkills {
		outDeg := g.SkillToSkills[s].Intersect(distSkills).Len()
		inDeg := rev[s].Len()
		if outDeg >= hubMinOutDegree && inDeg <= hubMaxInDegree {
			hubs.Add(s)
		}
	}
	return hubs
}

func (a *analysis) domainChunks() []DomainChunk {
	assigned := set.WithCap[string](a.distSkills.Len())
	for h := range a.hubs {
		assigned.Add(h)
	}

	var chunks []DomainChunk
	for _, cat := range a.graph.Categories {
		var present []string
		for _, s := range cat.Skills {
			if !a.distSkills.Has(s) || assigned.Has(s) {
				continue
			}
			present = append(present, s)
			assigned.Add(s)
		}
		chunks = append(chunks, splitCategory(cat.Name, present)...)
	}

	var leftover []string
	for s := range a.distSkills {
		if !assigned.Has(s) {
			leftover = append(leftover, s)
		}
	}
	slices.Sort(leftover)
	chunks = append(chunks, splitCategory("Other Distributable Skills", leftover)...)
	return chunks
}

func splitCategory(name string, members []string) []DomainChunk {
	if len(members) == 0 {
		return nil
	}
	if len(members) <= maxSkillsPerGraph {
		return []DomainChunk{{Title: name, Members: members}}
	}
	numChunks := (len(members) + maxSkillsPerGraph - 1) / maxSkillsPerGraph
	chunkSize := (len(members) + numChunks - 1) / numChunks
	chunks := make([]DomainChunk, 0, numChunks)
	for i := 0; i < len(members); i += chunkSize {
		end := min(i+chunkSize, len(members))
		chunks = append(chunks, DomainChunk{
			Title:   fmt.Sprintf("%s (%d/%d)", name, len(chunks)+1, numChunks),
			Members: members[i:end],
		})
	}
	return chunks
}

func (a *analysis) featureGroups(skillSubset set.Set[string]) []FeatureGraphGroup {
	var groups []FeatureGraphGroup
	var dedicated []string
	for _, feat := range a.graph.Features {
		toolSet := set.New(feat.Tools...)
		refCount := 0
		for s := range skillSubset {
			if a.graph.SkillToTools[s].Intersect(toolSet).Len() > 0 {
				refCount++
			}
		}
		if refCount >= highFanInFeatureAt {
			groups = append(groups, FeatureGraphGroup{
				Title:    fmt.Sprintf("`%s` Tools", feat.Name),
				Features: []string{feat.Name},
			})
		} else {
			dedicated = append(dedicated, feat.Name)
		}
	}
	if len(dedicated) > 0 {
		groups = append(groups, FeatureGraphGroup{
			Title:    "Dedicated Feature Tools & Standalone CLI",
			Features: dedicated,
		})
	}
	return groups
}

func (a *analysis) indirectTools(directSkills, directTools set.Set[string]) []string {
	out := set.New[string]()
	for dep := range directSkills {
		if a.hubs.Has(dep) {
			continue
		}
		for tool := range a.graph.SkillToTools[dep] {
			if !directTools.Has(tool) {
				out.Add(tool)
			}
		}
	}
	return set.Sorted(out)
}

func (a *analysis) skillsUsingTool(tool string) set.Set[string] {
	out := set.New[string]()
	for s := range a.allSkills {
		if a.graph.SkillToTools[s].Has(tool) {
			out.Add(s)
		}
	}
	return out
}
