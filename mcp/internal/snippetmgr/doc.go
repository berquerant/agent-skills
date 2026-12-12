// Package snippetmgr manages the full lifecycle of command-snippet scripts:
// inline-command extraction checks, self-descriptive naming and header validation,
// write-once immutable versioning with executable permissions (0500), integrated
// AST intelligibility auditing, SHA-256 integrity verification, invocation logging,
// and deprecation/cleanup under an XDG-compliant root directory.
package snippetmgr
