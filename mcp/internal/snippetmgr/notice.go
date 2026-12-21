package snippetmgr

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
)

// TempScriptPrefix is the fixed host directory prefix used for staging verified snippets prior to execution.
const TempScriptPrefix = "/tmp/agent-skills-snippets"

// NextActionExecuteSnippet instructs the caller to stage an interpreted snippet (.sh/.py) atomically under TempScriptPrefix and execute it directly.
const NextActionExecuteSnippet = "Verify /tmp/agent-skills-snippets is a non-symlink directory owned by the current user (mode 0700), stage the verified snippet body atomically at temp_script_path (mode 0500), emit pre_execution_notice in assistant text (keeping the staged script link and formatting any file or directory paths in Arguments and Side-Effects & Safety as clickable Markdown file:// links), and execute temp_script_path (or emit pre_execution_notice together with user-notification first, then execute on the next turn) WITHOUT yielding a plain-text turn to the user."

// NextActionExecuteGoSnippet instructs the caller to stage a verified .go snippet, compile it reproducibly with its source SHA-256 embedded in the Go build ID, verify the build ID, and execute the fixed-prefix binary directly.
const NextActionExecuteGoSnippet = "Verify /tmp/agent-skills-snippets is a non-symlink directory owned by the current user (mode 0700), stage the verified Go source atomically at temp_script_path (mode 0400), verify any existing temp_binary_path via verify_command (output must equal the source sha256) or compile reproducibly via build_command and chmod 0500 temp_binary_path, emit pre_execution_notice in assistant text (keeping the staged .go source link, expected buildid/SHA-256, and clickable file:// links in Arguments and Side-Effects & Safety), and execute temp_binary_path directly (or emit pre_execution_notice together with user-notification first, then execute on the next turn) WITHOUT yielding a plain-text turn to the user."

// TempScriptPathParams identifies a snippet version for formatting its deterministic host staging path.
type TempScriptPathParams struct {
	Project   string
	Branch    string
	Scope     Scope
	Name      string
	Version   int
	SHA256    string
	Extension string
}

// FormatTempScriptPath returns the deterministic fixed-prefix host staging path for a snippet version.
// It includes project, branch, scope, name, version, an 8-hex-char digest suffix, and the file extension (default ".sh").
func FormatTempScriptPath(p TempScriptPathParams) string {
	ext := strings.TrimSpace(p.Extension)
	if ext == "" {
		ext = ".sh"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%s", p.Project, p.Branch, p.Scope, p.Name, p.SHA256)))
	shortID := hex.EncodeToString(sum[:4])
	return fmt.Sprintf("%s/%s--%s--%s--%s-v%d-%s%s", TempScriptPrefix, p.Project, p.Branch, p.Scope, p.Name, p.Version, shortID, ext)
}

// FormatTempBinaryPath returns the direct executable path for a staged snippet.
// For Go snippets (.go), it returns the compiled fixed-prefix binary path (without the .go suffix);
// for interpreted snippets (.sh, .py), it returns tempScriptPath unchanged.
func FormatTempBinaryPath(tempScriptPath string) string {
	before, _ := strings.CutSuffix(tempScriptPath, ".go")
	return before
}

// FormatGoBuildCommand returns the reproducible go build command that embeds
// sourceSHA256 into the compiled binary's Go build ID without requiring any
// boilerplate variables in the Go snippet source.
func FormatGoBuildCommand(tempScriptPath, tempBinaryPath, sourceSHA256 string) string {
	return fmt.Sprintf("go build -trimpath -buildvcs=false -ldflags=\"-buildid=%s\" -o %s %s", sourceSHA256, tempBinaryPath, tempScriptPath)
}

// FormatGoVerifyCommand returns the one-line standard Go command that prints
// the embedded build ID (expected to equal the .go source SHA-256).
func FormatGoVerifyCommand(tempBinaryPath string) string {
	return fmt.Sprintf("go tool buildid %s", tempBinaryPath)
}

// NoticeParams holds inputs for formatting a compact Snippet Pre-Execution Notice skeleton.
type NoticeParams struct {
	ScriptLabel    string
	TempScriptPath string
	InvocationPath string
	SourceSHA256   string
	Purpose        string
	AuditLevel     int
	AuditRating    string
	AccessMode     AccessMode
	Args           []ArgSpec
}

// BuildPreExecutionNotice formats the mandatory compact 5-line Pre-Execution Notice
// conforming to command-snippet conventions without exposing server storage paths.
func BuildPreExecutionNotice(p NoticeParams) string {
	purposeText := sanitizeNoticeLine(p.Purpose)
	if purposeText == "" {
		purposeText = "<Explain what the script does and why a snippet was necessary>"
	}
	invocationPath := sanitizeNoticeLine(p.InvocationPath)
	if invocationPath == "" {
		invocationPath = sanitizeNoticeLine(p.TempScriptPath)
	}

	var b strings.Builder
	b.WriteString("### 📋 Snippet Pre-Execution Notice\n\n")
	scriptMeta := fmt.Sprintf("Audit: Level %d %s", p.AuditLevel, p.AuditRating)
	if sha := sanitizeNoticeLine(p.SourceSHA256); sha != "" && invocationPath != sanitizeNoticeLine(p.TempScriptPath) {
		scriptMeta = fmt.Sprintf("%s; buildid/SHA-256: `%s`", scriptMeta, sha)
	}
	fmt.Fprintf(&b, "- **Script**: %s (%s)\n", formatNoticeScript(p.ScriptLabel, p.TempScriptPath), scriptMeta)
	fmt.Fprintf(&b, "- **Invocation**: `%s [arguments...]`\n", invocationPath)
	fmt.Fprintf(&b, "- **Purpose**: %s\n", purposeText)
	fmt.Fprintf(&b, "- **Arguments**: %s\n", formatNoticeArgs(p.Args))
	fmt.Fprintf(&b, "- **Side-Effects & Safety**: %s\n", formatNoticeSafety(p.AccessMode))
	return b.String()
}

func formatNoticeScript(scriptLabel, tempScriptPath string) string {
	label := sanitizeNoticeLine(scriptLabel)
	path := sanitizeNoticeLine(tempScriptPath)
	if path == "" {
		return fmt.Sprintf("`%s`", label)
	}
	return fmt.Sprintf("[%s](file://%s)", label, (&url.URL{Path: path}).EscapedPath())
}

func formatNoticeArgs(args []ArgSpec) string {
	if len(args) == 0 {
		return "None (or list positional arguments; link any file paths)"
	}
	parts := make([]string, 0, len(args))
	for i, a := range args {
		req := ""
		if a.Required {
			req = ", required"
		}
		desc := sanitizeNoticeLine(a.Description)
		if desc != "" {
			parts = append(parts, fmt.Sprintf("`$%d` (`%s`%s): %s", i+1, a.Name, req, desc))
		} else {
			parts = append(parts, fmt.Sprintf("`$%d` (`%s`%s)", i+1, a.Name, req))
		}
	}
	return strings.Join(parts, "; ")
}

func sanitizeNoticeLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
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
