package main

import (
	"fmt"
	"io"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/skillinstall"
)

func printHelp(out io.Writer) error {
	_, err := fmt.Fprintf(out, `agent-skills — unified standalone CLI for agent-skills

Repository: %s

## Usage

  agent-skills help
  agent-skills version
  agent-skills prompt
  agent-skills install [--dry-run] <dir>
  agent-skills install --list
  agent-skills mcp [serve|version|help] [flags]
  agent-skills lint [flags|version|help] [path...]

## Subcommands

  install  Extract all embedded distributable skills into <dir>.
           Existing bundled skill directories are replaced atomically.
           Pre-existing non-bundled directories are left untouched.
           Markdown references to agent-skills-lint are rewritten to agent-skills lint.
           Use --list to print bundled skill names without specifying <dir>.
           Use --dry-run to preview create/replace actions without modifying disk.
  mcp      Run the agent-skills-mcp server (stdio default, or --transport=http).
           Supports the same flags and AGENT_SKILLS_MCP_* env vars as agent-skills-mcp.
  lint     Run Agent Skills Specification static checks (A-K, opt-in Check L).
  prompt   Print only the agent startup prompt below (for copy/pipe).
  version  Print version and build metadata.
  help     Show this help text.

## Agent Startup Prompt

Add this 2-line directive to your agent instructions or system prompt:

%s

## MCP Host Configuration Example

{
  "mcpServers": {
    "agent-skills": {
      "command": "agent-skills",
      "args": ["mcp"]
    }
  }
}
`, buildinfo.RepoURL, skillinstall.StartupPrompt())
	return err
}

func printInstallHelp(out io.Writer, flagUsages string) error {
	_, err := fmt.Fprintf(out, `Usage of agent-skills install:
  agent-skills install [--dry-run] <dir>
  agent-skills install --list

Repository: %s

Flags:
%s`, buildinfo.RepoURL, flagUsages)
	return err
}
