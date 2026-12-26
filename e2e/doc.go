// Package e2e provides Docker container end-to-end tests for the agent-skills-mcp
// and agent-skills-lint rootless distroless images. Tests are gated behind the e2e
// build tag and exercise both stdio JSON-RPC (with --network=none) and Streamable HTTP
// (--transport=http, loopback-published port) container modes.
package e2e
