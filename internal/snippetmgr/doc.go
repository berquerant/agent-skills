// Package snippetmgr manages the full lifecycle of command-snippet scripts (Shell, Go, and Python):
// inline-command extraction checks, self-descriptive naming and header validation,
// write-once immutable read-only storage (0400), integrated AST intelligibility
// auditing, SHA-256 integrity verification on retrieval, invocation logging, and
// deprecation/cleanup under an opaque server-managed root directory.
package snippetmgr
