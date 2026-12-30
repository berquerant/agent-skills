// Package guard enforces security boundaries across all MCP server features by rejecting
// access to sensitive files, system paths, private keys, and declarative RE2 secret patterns.
//
// All rule definitions are maintained declaratively in embedded rules.json.
// See docs/security-rules.md for inclusion criteria and maintenance procedures.
package guard
