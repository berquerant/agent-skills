package snippetmgr

import (
	"fmt"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
)

// NextActionExecuteSnippet instructs the caller to emit the notice and execute without yielding the turn.
const NextActionExecuteSnippet = "Emit pre_execution_notice in assistant text and invoke the shell execution tool (or emit pre_execution_notice together with user-notification first, then invoke the shell execution tool on the next turn) WITHOUT yielding a plain-text turn to the user."

// NoticeParams holds inputs for formatting a compact Snippet Pre-Execution Notice skeleton.
type NoticeParams struct {
	MarkdownLink string
	AbsPath      string
	Purpose      string
	AuditLevel   int
	AuditRating  string
	AccessMode   AccessMode
	Args         []ArgSpec
}

// BuildPreExecutionNotice formats the mandatory compact 5-line Pre-Execution Notice
// conforming to command-snippet conventions.
func BuildPreExecutionNotice(p NoticeParams) string {
	purposeText := strings.TrimSpace(p.Purpose)
	if purposeText == "" {
		purposeText = "<Explain what the script does and why a snippet was necessary>"
	}

	var b strings.Builder
	b.WriteString("### 📋 Snippet Pre-Execution Notice\n\n")
	fmt.Fprintf(&b, "- **Script**: %s (Audit: Level %d %s)\n", p.MarkdownLink, p.AuditLevel, p.AuditRating)
	fmt.Fprintf(&b, "- **Invocation**: `%s [arguments...]`\n", p.AbsPath)
	fmt.Fprintf(&b, "- **Purpose**: %s\n", purposeText)
	fmt.Fprintf(&b, "- **Arguments**: %s\n", formatNoticeArgs(p.Args))
	fmt.Fprintf(&b, "- **Side-Effects & Safety**: %s\n", formatNoticeSafety(p.AccessMode))
	return b.String()
}

func formatNoticeArgs(args []ArgSpec) string {
	if len(args) == 0 {
		return "None (or list positional arguments if any)"
	}
	parts := make([]string, 0, len(args))
	for i, a := range args {
		req := ""
		if a.Required {
			req = ", required"
		}
		desc := strings.TrimSpace(a.Description)
		if desc != "" {
			parts = append(parts, fmt.Sprintf("`$%d` (`%s`%s): %s", i+1, a.Name, req, desc))
		} else {
			parts = append(parts, fmt.Sprintf("`$%d` (`%s`%s)", i+1, a.Name, req))
		}
	}
	return strings.Join(parts, "; ")
}

func formatNoticeSafety(mode AccessMode) string {
	switch mode {
	case AccessModeReadOnly:
		return "Read-only (no local or remote mutations; reversible)"
	case AccessModeWrite:
		return "Write (creates or modifies state; specify affected targets & reversibility)"
	case AccessModeDestructive:
		return "Destructive (deletes or irreversibly modifies state; specify affected targets)"
	default:
		return "<Read-only / Write / Destructive; specify affected targets and reversibility>"
	}
}

func normalizeMetaMarkdownLinks(meta *SnippetMeta) {
	for i := range meta.Versions {
		meta.Versions[i].MarkdownLink = resolveVersionMarkdownLink(meta.Versions[i])
	}
}

func resolveVersionMarkdownLink(ver VersionRecord) string {
	if ver.MarkdownLink != "" {
		return ver.MarkdownLink
	}
	if ver.Path != "" {
		return pathutil.FormatMarkdownLink(ver.Path)
	}
	return ""
}
