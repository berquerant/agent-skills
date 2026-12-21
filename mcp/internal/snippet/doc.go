// Package snippet performs static syntax-tree analysis, complexity scoring, and hazard detection
// on execution snippets and inline command scripts for the snippet-review skill.
//
// Analysis Capabilities:
//   - Normalized Syntax Tree Inspection: Parses snippets through the language-neutral
//     internal/syntaxtree contract to compute exact SLOC, nesting depth, branch count,
//     pipeline length, and max positional arguments, failing closed on syntax errors.
//   - Hazard Detection: Detects high-risk constructs (e.g. eval, source, obscure parameter expansion,
//     pipe-to-shell, inline interpreter execution, dynamic command dispatch) and flags their line numbers.
//   - Tier Classification: Maps metrics against the 4-level Intelligibility Rubric (Level 1 to 4).
package snippet
