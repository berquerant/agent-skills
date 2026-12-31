package diagram

import (
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/internal/set"
)

var htmlBreakRE = regexp.MustCompile(`(?i)<br\s*/?>`)

// nodeDisplayName returns the human-visible label rendered by Mermaid, falling back to ID.
func nodeDisplayName(n Node) string {
	if label := strings.TrimSpace(n.Label); label != "" {
		return label
	}
	return n.ID
}

// subgroupDisplayName returns the rendered subgroup title, falling back to ID.
func subgroupDisplayName(sg Subgroup) string {
	if title := strings.TrimSpace(sg.Title); title != "" {
		return title
	}
	return sg.ID
}

// buildDisplayNames maps every node/subgroup ID (and [*] for state diagrams)
// to the exact display name rendered in Mermaid output.
func buildDisplayNames(s *Spec) map[string]string {
	names := make(map[string]string, len(s.Nodes)+len(s.Subgroups)+1)
	for _, n := range s.Nodes {
		names[n.ID] = nodeDisplayName(n)
	}
	for _, sg := range s.Subgroups {
		names[sg.ID] = subgroupDisplayName(sg)
	}
	if s.Kind == KindStateV2 {
		names["[*]"] = "[*]"
	}
	return names
}

func resolveDisplayName(names map[string]string, id string) string {
	if name, ok := names[id]; ok {
		return name
	}
	return id
}

func referencedSubgroupSet(s *Spec) set.Set[string] {
	out := set.New[string]()
	if s.Kind != KindFlowchart || len(s.Subgroups) == 0 {
		return out
	}
	sgIDs := set.WithCap[string](len(s.Subgroups))
	for _, sg := range s.Subgroups {
		sgIDs.Add(sg.ID)
	}
	for _, e := range s.Edges {
		if sgIDs.Has(e.From) {
			out.Add(e.From)
		}
		if sgIDs.Has(e.To) {
			out.Add(e.To)
		}
	}
	return out
}

func normalizeLegendName(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = htmlBreakRE.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

// formatCodeCell wraps a normalized display name in a GFM code span, widening
// the backtick fence if the name itself contains backticks.
func formatCodeCell(s string) string {
	clean := escapeCell(normalizeLegendName(s))
	maxRun, run := 0, 0
	for _, r := range clean {
		if r == '`' {
			run++
			if run > maxRun {
				maxRun = run
			}
			continue
		}
		run = 0
	}
	fence := strings.Repeat("`", maxRun+1)
	if strings.HasPrefix(clean, "`") || strings.HasSuffix(clean, "`") {
		return fence + " " + clean + " " + fence
	}
	return fence + clean + fence
}
