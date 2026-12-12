// Package main provides the command-line entry point for the agent-skills-mcp server.
// It exposes subcommands to run the stdio JSON-RPC MCP server ("serve"), execute
// standalone skill conformance checks ("skill-lint"), inspect the build version ("version"),
// or display configuration flags and environment variables ("help").
//
// Stdio Transport Invariant:
// When running in "serve" mode, stdout is strictly reserved for JSON-RPC MCP protocol
// frames. All diagnostic logs and errors must be written to stderr or an explicit log file.
package main
