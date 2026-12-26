package syntaxtree

import "slices"

// BasicNode is an immutable, value-backed implementation of Node used by parser adapters.
type BasicNode struct {
	kind     NodeKind
	span     Span
	children []Node
	detail   NodeDetail
}

// NewNode constructs an immutable BasicNode with the provided properties.
func NewNode(kind NodeKind, span Span, detail NodeDetail, children ...Node) *BasicNode {
	return &BasicNode{
		kind:     kind,
		span:     span,
		children: children,
		detail:   detail,
	}
}

// Kind returns the normalized NodeKind.
func (n *BasicNode) Kind() NodeKind { return n.kind }

// Span returns the 1-based inclusive line span.
func (n *BasicNode) Span() Span { return n.span }

// Children returns a defensive copy of the ordered child nodes.
func (n *BasicNode) Children() []Node { return slices.Clone(n.children) }

// Detail returns the optional semantic payload.
func (n *BasicNode) Detail() NodeDetail { return n.detail }

// BasicTree is an immutable implementation of Tree used by parser adapters.
type BasicTree struct {
	root   Node
	counts LineCounts
}

// NewTree constructs an immutable BasicTree from a root node and precomputed line counts.
func NewTree(root Node, counts LineCounts) *BasicTree {
	return &BasicTree{
		root:   root,
		counts: counts,
	}
}

// Root returns the top-level root node.
func (t *BasicTree) Root() Node { return t.root }

// LineCounts returns the language-aware line metrics.
func (t *BasicTree) LineCounts() LineCounts { return t.counts }
