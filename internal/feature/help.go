package feature

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
	"text/template"

	"github.com/berquerant/agent-skills/internal/buildinfo"
)

//go:embed help.tmpl
var helpTemplateSource string

var (
	helpTmplOnce sync.Once
	helpTmpl     *template.Template
)

type helpTemplateData struct {
	RepoURL string
}

func getHelpTemplate() *template.Template {
	helpTmplOnce.Do(func() {
		helpTmpl = template.Must(template.New("help").Parse(helpTemplateSource))
	})
	return helpTmpl
}

// HelpMarkdown returns the markdown help body rendered from help.tmpl.
func HelpMarkdown() string {
	var sb strings.Builder
	_ = getHelpTemplate().Execute(&sb, helpTemplateData{
		RepoURL: buildinfo.RepoURL,
	})
	return sb.String()
}

// Usage returns the complete CLI usage and flags markdown block.
func Usage() string {
	return fmt.Sprintf("%s\n```text\n%s\n```", HelpMarkdown(), FlagUsages())
}
