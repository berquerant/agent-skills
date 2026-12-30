package skillinstall

import "strings"

// lintCommandReplacer adapts standalone agent-skills-lint references and container-image
// phrasing for the unified binary-only agent-skills CLI in a single deterministic pass.
var lintCommandReplacer = strings.NewReplacer(
	" (via either the standalone binary or container image)", "",
	" (either the standalone binary or container image)", "",
	"install, pull, or build `agent-skills-lint`", "install or build `agent-skills lint`",
	"agent-skills-lint", "agent-skills lint",
)

// RewriteLintCommand adapts Markdown text from standalone skill repositories so
// references to the agent-skills-lint binary target the unified agent-skills CLI.
func RewriteLintCommand(content string) string {
	return lintCommandReplacer.Replace(content)
}
