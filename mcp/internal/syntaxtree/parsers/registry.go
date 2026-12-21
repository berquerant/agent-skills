package parsers

import (
	"fmt"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/gosyntax"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/pysyntax"
	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree/shsyntax"
)

// ForLanguage returns the syntaxtree.Parser backing a canonical snippet language identifier.
func ForLanguage(lang string) (syntaxtree.Parser, error) {
	switch lang {
	case "bash", "sh", "zsh", "mksh":
		return shsyntax.New(lang), nil
	case "go":
		return gosyntax.New(), nil
	case "python":
		return pysyntax.New(), nil
	default:
		return nil, fmt.Errorf("no parser registered for language %q", lang)
	}
}
