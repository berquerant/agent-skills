// Package mcpcli implements the reusable command-line runner for the agent-skills-mcp server.
//
// It binds CLI subcommand parsing, configuration loading, graceful transport execution,
// and build-info/help rendering so both cmd/agent-skills-mcp and cmd/agent-skills share
// identical server invocation semantics.
package mcpcli
