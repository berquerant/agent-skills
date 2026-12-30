package skillinstall

import "strings"

// RewriteLintCommand adapts Markdown text from standalone skill repositories so
// references to the agent-skills-lint binary target the unified agent-skills CLI.
// Source path occurrences are replaced first so "cmd/agent-skills-lint" never
// becomes the broken path "cmd/agent-skills lint".
func RewriteLintCommand(content string) string {
	updated := strings.ReplaceAll(content, "cmd/agent-skills-lint", "cmd/agent-skills")
	return strings.ReplaceAll(updated, "agent-skills-lint", "agent-skills lint")
}
