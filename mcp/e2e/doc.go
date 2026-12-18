// Package e2e provides Docker container end-to-end tests for the agent-skills-mcp
// and agent-skills-lint rootless distroless images. Tests are gated behind the e2e
// build tag and communicate with the MCP server container over stdio JSON-RPC using
// the exact hardened docker run command documented in the repository README.
package e2e
