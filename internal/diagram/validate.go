package diagram

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Diagram size and edge-label budget constants aligned with docs/diagram-guidelines.md.
// Hard limits fail CI so diagrams remain readable at a glance without forcing prose
// inside visual connectors.
const (
	MaxNodesCount                    = 15 // Hard cap on leaf nodes (subgraphs and [*] excluded).
	RecommendedNodesCount            = 12 // Target leaf node count for readability.
	MaxEdgesCount                    = 20 // Hard cap on edges, transitions, messages, or relations.
	RecommendedEdgesCount            = 15 // Target edge count for readability.
	MaxFlowLabeledEdgesCount         = 10 // Hard cap on labeled edges in flowchart/classDiagram.
	RecommendedFlowLabeledEdgesCount = 6  // Target labeled edge count in flowchart/classDiagram.
	MaxFlowEdgeLabelChars            = 24 // Hard cap on runes per flowchart/classDiagram edge label.
	RecommendedFlowEdgeLabelChars    = 20 // Target runes per flowchart/classDiagram edge label.
	MaxStateEdgeLabelChars           = 48 // Hard cap on runes per stateDiagram-v2 transition trigger.
	RecommendedStateEdgeLabelChars   = 30 // Target runes per stateDiagram-v2 transition trigger.
	MaxSeqEdgeLabelChars             = 64 // Hard cap on runes per sequenceDiagram message label.
	RecommendedSeqEdgeLabelChars     = 48 // Target runes per sequenceDiagram message label.
)

var validDirections = []string{"TD", "TB", "LR", "RL", "BT"}

// Validate verifies structural integrity, node/edge budgets, and edge-label
// budgets for a single Spec. All violations are joined into the returned error.
func Validate(s *Spec) error {
	if s == nil {
		return errors.New("diagram spec is nil")
	}
	var errs []error
	if strings.TrimSpace(s.ID) == "" {
		errs = append(errs, errors.New("id is required"))
	}
	if !isValidKind(s.Kind) {
		errs = append(errs, fmt.Errorf("unsupported diagram kind %q", s.Kind))
		return prefixErrors(s.ID, errs)
	}
	if s.Kind == KindFlowchart && s.Direction != "" && !slices.Contains(validDirections, s.Direction) {
		errs = append(errs, fmt.Errorf("invalid flowchart direction %q", s.Direction))
	}

	nodeSet, subgroupSet, idErrs := validateNodesAndSubgroups(s)
	errs = append(errs, idErrs...)

	if len(s.Nodes) > MaxNodesCount {
		errs = append(errs, fmt.Errorf("node count %d exceeds max %d", len(s.Nodes), MaxNodesCount))
	}

	if s.Kind == KindSequence {
		errs = append(errs, validateSequenceSteps(s, nodeSet)...)
	} else {
		if len(s.Steps) > 0 {
			errs = append(errs, fmt.Errorf("steps are only valid for %s", KindSequence))
		}
		errs = append(errs, validateEdges(s, nodeSet, subgroupSet)...)
	}
	errs = append(errs, validateSubgroupEdgeDescriptions(s)...)
	errs = append(errs, validateUniqueLegendDisplayNames(s)...)
	return prefixErrors(s.ID, errs)
}

func isValidKind(kind string) bool {
	switch kind {
	case KindFlowchart, KindStateV2, KindSequence, KindClass:
		return true
	default:
		return false
	}
}

func validateNodesAndSubgroups(s *Spec) (map[string]struct{}, map[string]struct{}, []error) {
	nodeSet, nodeErrs := validateNodes(s)
	subgroupSet, sgErrs := validateSubgroups(s, nodeSet)
	return nodeSet, subgroupSet, append(nodeErrs, sgErrs...)
}

func validateNodes(s *Spec) (map[string]struct{}, []error) {
	var errs []error
	nodeSet := make(map[string]struct{}, len(s.Nodes))
	for _, n := range s.Nodes {
		id := strings.TrimSpace(n.ID)
		if id == "" {
			errs = append(errs, errors.New("node id is required"))
			continue
		}
		if _, dup := nodeSet[id]; dup {
			errs = append(errs, fmt.Errorf("duplicate node id %q", id))
		}
		nodeSet[id] = struct{}{}
		if strings.TrimSpace(n.Description) == "" {
			errs = append(errs, fmt.Errorf("node %q description is required", id))
		}
		if s.Kind == KindSequence && n.Kind != "" && n.Kind != "participant" && n.Kind != "actor" {
			errs = append(errs, fmt.Errorf("participant %q has invalid kind %q", id, n.Kind))
		}
	}
	return nodeSet, errs
}

func validateSubgroups(s *Spec, nodeSet map[string]struct{}) (map[string]struct{}, []error) {
	var errs []error
	subgroupSet := make(map[string]struct{}, len(s.Subgroups))
	if len(s.Subgroups) > 0 && s.Kind != KindFlowchart {
		errs = append(errs, fmt.Errorf("subgroups are only valid for %s", KindFlowchart))
	}
	for _, sg := range s.Subgroups {
		sgID := strings.TrimSpace(sg.ID)
		if sgID == "" {
			errs = append(errs, errors.New("subgroup id is required"))
			continue
		}
		if _, exists := nodeSet[sgID]; exists {
			errs = append(errs, fmt.Errorf("subgroup id %q collides with node id", sgID))
		}
		if _, dup := subgroupSet[sgID]; dup {
			errs = append(errs, fmt.Errorf("duplicate subgroup id %q", sgID))
		}
		subgroupSet[sgID] = struct{}{}
		if strings.TrimSpace(sg.Title) == "" {
			errs = append(errs, fmt.Errorf("subgroup %q title is required", sgID))
		}
		for _, member := range sg.Nodes {
			if _, ok := nodeSet[member]; !ok {
				errs = append(errs, fmt.Errorf("subgroup %q references unknown node %q", sgID, member))
			}
		}
	}
	return subgroupSet, errs
}

func validateEdges(s *Spec, nodeSet, subgroupSet map[string]struct{}) []error {
	var errs []error
	if len(s.Edges) > MaxEdgesCount {
		errs = append(errs, fmt.Errorf("edge count %d exceeds max %d", len(s.Edges), MaxEdgesCount))
	}
	labeledCount := 0
	maxChars := MaxFlowEdgeLabelChars
	if s.Kind == KindStateV2 {
		maxChars = MaxStateEdgeLabelChars
	}
	for i, e := range s.Edges {
		if !isKnownEndpoint(s.Kind, e.From, nodeSet, subgroupSet) {
			errs = append(errs, fmt.Errorf("edge[%d] unknown source %q", i, e.From))
		}
		if !isKnownEndpoint(s.Kind, e.To, nodeSet, subgroupSet) {
			errs = append(errs, fmt.Errorf("edge[%d] unknown destination %q", i, e.To))
		}
		if strings.TrimSpace(e.Description) == "" {
			errs = append(errs, fmt.Errorf("edge[%d] (%s -> %s) description is required", i, e.From, e.To))
		}
		if e.Label != "" {
			labeledCount++
			errs = append(errs, validateEdgeLabel(fmt.Sprintf("edge[%d]", i), e.Label, maxChars)...)
		}
	}
	if (s.Kind == KindFlowchart || s.Kind == KindClass) && labeledCount > MaxFlowLabeledEdgesCount {
		errs = append(errs, fmt.Errorf("labeled edge count %d exceeds max %d", labeledCount, MaxFlowLabeledEdgesCount))
	}
	return errs
}

func isKnownEndpoint(kind, id string, nodeSet, subgroupSet map[string]struct{}) bool {
	if _, ok := nodeSet[id]; ok {
		return true
	}
	if kind == KindFlowchart {
		_, ok := subgroupSet[id]
		return ok
	}
	if kind == KindStateV2 && id == "[*]" {
		return true
	}
	return false
}

func validateSequenceSteps(s *Spec, nodeSet map[string]struct{}) []error {
	if len(s.Edges) > 0 {
		return []error{fmt.Errorf("edges are not valid for %s; use steps", KindSequence)}
	}
	var errs []error
	msgCount := 0
	walkSequenceSteps(s.Steps, func(step SeqStep, path string) {
		switch step.Type {
		case "message":
			msgCount++
			if _, ok := nodeSet[step.From]; !ok {
				errs = append(errs, fmt.Errorf("%s unknown source %q", path, step.From))
			}
			if _, ok := nodeSet[step.To]; !ok {
				errs = append(errs, fmt.Errorf("%s unknown destination %q", path, step.To))
			}
			if strings.TrimSpace(step.Label) == "" {
				errs = append(errs, fmt.Errorf("%s message label is required", path))
			} else {
				errs = append(errs, validateEdgeLabel(path, step.Label, MaxSeqEdgeLabelChars)...)
			}
			if strings.TrimSpace(step.Description) == "" {
				errs = append(errs, fmt.Errorf("%s message description is required", path))
			}
		case "alt":
			if len(step.Branches) == 0 {
				errs = append(errs, fmt.Errorf("%s alt block requires branches", path))
			}
		case "opt":
			if strings.TrimSpace(step.Condition) == "" {
				errs = append(errs, fmt.Errorf("%s opt block requires condition", path))
			}
		default:
			errs = append(errs, fmt.Errorf("%s unsupported step type %q", path, step.Type))
		}
	})
	if msgCount > MaxEdgesCount {
		errs = append(errs, fmt.Errorf("sequence message count %d exceeds max %d", msgCount, MaxEdgesCount))
	}
	return errs
}

func walkSequenceSteps(steps []SeqStep, visit func(SeqStep, string)) {
	var walk func(list []SeqStep, prefix string)
	walk = func(list []SeqStep, prefix string) {
		for i, st := range list {
			path := fmt.Sprintf("%sstep[%d]", prefix, i)
			visit(st, path)
			if st.Type == "opt" {
				walk(st.Steps, path+".")
			}
			if st.Type == "alt" {
				for bi, br := range st.Branches {
					walk(br.Steps, fmt.Sprintf("%s.branch[%d].", path, bi))
				}
			}
		}
	}
	walk(steps, "")
}

func validateEdgeLabel(where, label string, maxChars int) []error {
	var errs []error
	lower := strings.ToLower(label)
	if strings.Contains(lower, "<br") {
		errs = append(errs, fmt.Errorf("%s edge label must not contain <br/> line breaks: %q", where, label))
	}
	if n := utf8.RuneCountInString(label); n > maxChars {
		errs = append(errs, fmt.Errorf("%s edge label length %d exceeds max %d: %q", where, n, maxChars, label))
	}
	return errs
}

func validateSubgroupEdgeDescriptions(s *Spec) []error {
	referenced := referencedSubgroupSet(s)
	if len(referenced) == 0 {
		return nil
	}
	var errs []error
	for _, sg := range s.Subgroups {
		if _, ok := referenced[sg.ID]; ok && strings.TrimSpace(sg.Description) == "" {
			errs = append(errs, fmt.Errorf("subgroup %q is referenced by an edge and requires a description", sg.ID))
		}
	}
	return errs
}

func validateUniqueLegendDisplayNames(s *Spec) []error {
	referenced := referencedSubgroupSet(s)
	seen := make(map[string]string, len(s.Nodes)+len(s.Subgroups))
	var errs []error
	check := func(kind, id, display string) {
		norm := normalizeLegendName(display)
		if norm == "" {
			return
		}
		if s.Kind == KindStateV2 && norm == "[*]" {
			errs = append(errs, fmt.Errorf("%s %q display name %q conflicts with state terminal marker", kind, id, norm))
			return
		}
		label := fmt.Sprintf("%s %q", kind, id)
		if prev, dup := seen[norm]; dup {
			errs = append(errs, fmt.Errorf("duplicate legend display name %q for %s and %s", norm, prev, label))
			return
		}
		seen[norm] = label
	}
	for _, n := range s.Nodes {
		if strings.TrimSpace(n.ID) != "" {
			check("node", n.ID, nodeDisplayName(n))
		}
	}
	for _, sg := range s.Subgroups {
		if strings.TrimSpace(sg.ID) == "" {
			continue
		}
		_, isRef := referenced[sg.ID]
		if strings.TrimSpace(sg.Description) != "" || isRef {
			check("subgroup", sg.ID, subgroupDisplayName(sg))
		}
	}
	return errs
}

func prefixErrors(id string, errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	joined := errors.Join(errs...)
	if id == "" {
		return joined
	}
	return fmt.Errorf("diagram %q: %w", id, joined)
}
