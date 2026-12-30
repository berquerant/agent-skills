package skillinstall

import (
	_ "embed"
	"strings"
)

//go:embed startup_prompt.txt
var startupPromptRaw string

// StartupPrompt returns the canonical agent startup directive displayed in CLI help
// and printed by the prompt subcommand (without trailing newline).
func StartupPrompt() string {
	return strings.TrimRight(startupPromptRaw, "\r\n")
}
