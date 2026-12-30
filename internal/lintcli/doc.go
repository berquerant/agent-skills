// Package lintcli implements the reusable command-line runner for Agent Skills Specification linting.
//
// It intentionally depends only on internal/buildinfo and internal/skilllint so standalone
// cmd/agent-skills-lint builds remain decoupled from agent-skills-mcp server packages and
// embedded skill assets.
package lintcli
