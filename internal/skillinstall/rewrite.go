package skillinstall

import "strings"

// RewriteLintCommand adapts Markdown text from standalone skill repositories so
// references to the agent-skills-lint binary target the unified agent-skills CLI.
func RewriteLintCommand(content string) string {
	return strings.ReplaceAll(content, "agent-skills-lint", "agent-skills lint")
}
