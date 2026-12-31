package diagram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Supported Mermaid diagram kinds enforced across static specs and dynamic graphs.
const (
	KindFlowchart = "flowchart"
	KindStateV2   = "stateDiagram-v2"
	KindSequence  = "sequenceDiagram"
	KindClass     = "classDiagram"

	// DefaultFlowDirection is used when a flowchart spec omits its direction.
	DefaultFlowDirection = "TD"
)

// MaxSpecBytes caps the size of a single JSON diagram spec file to prevent
// unbounded allocations when reading repository fixtures.
const MaxSpecBytes = 1 << 20 // 1 MiB

// Spec is the single source of truth for a Mermaid diagram and its collapsible
// legend tables. Static diagrams load Spec from JSON; dynamic graphs construct
// it in memory.
type Spec struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	Direction  string     `json:"direction,omitempty"`
	Target     string     `json:"target,omitempty"`
	Marker     string     `json:"marker,omitempty"`
	Autonumber bool       `json:"autonumber,omitempty"`
	Nodes      []Node     `json:"nodes"`
	Subgroups  []Subgroup `json:"subgroups,omitempty"`
	Edges      []Edge     `json:"edges,omitempty"`
	Steps      []SeqStep  `json:"steps,omitempty"`
}

// Node represents a flowchart node, state, sequence participant/actor, or class.
type Node struct {
	ID          string   `json:"id"`
	Label       string   `json:"label,omitempty"`
	Description string   `json:"description"`
	Shape       string   `json:"shape,omitempty"`
	Kind        string   `json:"kind,omitempty"`       // For sequenceDiagram: "participant" (default) or "actor".
	Stereotype  string   `json:"stereotype,omitempty"` // For classDiagram: e.g. "interface".
	Members     []string `json:"members,omitempty"`    // For classDiagram: methods or tool fields.
}

// Subgroup groups flowchart nodes visually. Subgroups do not count toward the
// node budget, though edges may target or originate from a subgroup ID.
type Subgroup struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Direction   string   `json:"direction,omitempty"`
	Description string   `json:"description,omitempty"`
	Nodes       []string `json:"nodes"`
}

// Edge represents a directed connection in flowchart, stateDiagram-v2, or classDiagram.
type Edge struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Label       string `json:"label,omitempty"`
	Description string `json:"description"`
	Style       string `json:"style,omitempty"` // "solid", "dotted", "thick", "realize", "inherit", etc.
}

// SeqStep represents a message, note, or control-flow block (alt/opt) in a sequenceDiagram.
type SeqStep struct {
	Type        string      `json:"type"` // "message", "alt", "opt", "note"
	From        string      `json:"from,omitempty"`
	To          string      `json:"to,omitempty"`
	Arrow       string      `json:"arrow,omitempty"` // "->>", "-->>", "->", "-->"
	Label       string      `json:"label,omitempty"`
	Description string      `json:"description,omitempty"`
	Activate    bool        `json:"activate,omitempty"`
	Deactivate  bool        `json:"deactivate,omitempty"`
	Condition   string      `json:"condition,omitempty"`
	Steps       []SeqStep   `json:"steps,omitempty"`    // Nested steps for "opt".
	Branches    []SeqBranch `json:"branches,omitempty"` // Branches for "alt".
}

// SeqBranch is one branch (if / else) inside a sequenceDiagram alt block.
type SeqBranch struct {
	Label string    `json:"label"`
	Steps []SeqStep `json:"steps"`
}

// DecodeSpec parses a JSON diagram spec strictly, rejecting unknown fields and
// trailing tokens.
func DecodeSpec(data []byte) (*Spec, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var s Spec
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("decode diagram spec: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("decode diagram spec: unexpected trailing JSON data")
	}
	return &s, nil
}

// ReadSpecFile reads and strictly decodes a JSON spec inside root (os.OpenRoot).
func ReadSpecFile(root *os.Root, relPath string) (*Spec, error) {
	clean := filepath.Clean(filepath.FromSlash(strings.TrimSpace(relPath)))
	if !filepath.IsLocal(clean) {
		return nil, fmt.Errorf("diagram spec path %q must stay within root", relPath)
	}
	info, err := root.Stat(clean)
	if err != nil {
		return nil, fmt.Errorf("stat diagram spec %s: %w", relPath, err)
	}
	if info.Size() > MaxSpecBytes {
		return nil, fmt.Errorf("diagram spec %s exceeds max size %d bytes", relPath, MaxSpecBytes)
	}
	data, err := root.ReadFile(clean)
	if err != nil {
		return nil, fmt.Errorf("read diagram spec %s: %w", relPath, err)
	}
	spec, err := DecodeSpec(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", relPath, err)
	}
	return spec, nil
}
