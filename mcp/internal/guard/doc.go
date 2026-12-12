// Package guard enforces security boundaries across all MCP server features by rejecting
// access to sensitive files, system paths, private keys, and high-entropy secret patterns.
//
// All rule definitions are maintained declaratively in embedded rules.json.
// See mcp/references/security-rules.md for inclusion criteria and maintenance procedures.
package guard
