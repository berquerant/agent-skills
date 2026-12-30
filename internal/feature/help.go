package feature

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
	"text/template"

	"github.com/berquerant/agent-skills/internal/buildinfo"
)

// defaultCLIName is the standalone MCP binary name rendered when callers omit a custom CLI name.
const defaultCLIName = "agent-skills-mcp"

//go:embed help.tmpl
var helpTemplateSource string

var (
	helpTmplOnce sync.Once
	helpTmpl     *template.Template
)

type helpTemplateData struct {
	CLIName string
	RepoURL string
}

func getHelpTemplate() *template.Template {
	helpTmplOnce.Do(func() {
		helpTmpl = template.Must(template.New("help").Parse(helpTemplateSource))
	})
	return helpTmpl
}

// HelpMarkdown returns the markdown help body rendered from help.tmpl using the default CLI name.
func HelpMarkdown() string {
	return HelpMarkdownFor(defaultCLIName)
}

// HelpMarkdownFor returns the markdown help body rendered from help.tmpl using cliName
// in usage examples (falling back to defaultCLIName when cliName is empty).
func HelpMarkdownFor(cliName string) string {
	name := strings.TrimSpace(cliName)
	if name == "" {
		name = defaultCLIName
	}
	var sb strings.Builder
	_ = getHelpTemplate().Execute(&sb, helpTemplateData{
		CLIName: name,
		RepoURL: buildinfo.RepoURL,
	})
	return sb.String()
}

// Usage returns the complete CLI usage and flags markdown block using the default CLI name.
func Usage() string {
	return UsageFor(defaultCLIName)
}

// UsageFor returns the complete CLI usage and flags markdown block using cliName in usage examples.
func UsageFor(cliName string) string {
	return fmt.Sprintf("%s\n```text\n%s\n```", HelpMarkdownFor(cliName), FlagUsages())
}
