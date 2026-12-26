package snippetmgr

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/snippet"
)

// headerScanMaxLines bounds documentation header scanning to the leading 40 lines of a snippet.
const headerScanMaxLines = 40

var (
	// validSnippetNameRe enforces lowercase snake/kebab-case names without extensions or path separators.
	validSnippetNameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	// versionSuffixRe rejects manual _vN suffixes because versioning is managed automatically by snippet_create.
	versionSuffixRe = regexp.MustCompile(`_v[0-9]+$`)
	// goPackageMainRe verifies Go snippets declare an executable main package.
	goPackageMainRe = regexp.MustCompile(`(?m)^\s*package\s+main\b`)
)

// ValidateName enforces structural and filesystem-safe snippet names
// (lowercase alphanumeric with _ or -, no path separators, no extensions, no manual _vN suffix).
// Semantic naming quality (self-descriptive action+target names) is governed by the command-snippet skill.
func ValidateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("snippet name is required")
	}
	if len(name) > MaxSnippetNameBytes {
		return "", fmt.Errorf("snippet name exceeds %d characters: %q", MaxSnippetNameBytes, name)
	}
	if strings.ContainsAny(name, `/\.`) {
		return "", fmt.Errorf("snippet name must not contain path separators or file extensions: %q", name)
	}
	if !validSnippetNameRe.MatchString(name) {
		return "", fmt.Errorf("snippet name must start with a lowercase letter and use only [a-z0-9_-]: %q", name)
	}
	if versionSuffixRe.MatchString(name) {
		return "", fmt.Errorf("snippet name must not end with a manual _vN version suffix (versioning is managed automatically): %q", name)
	}
	return name, nil
}

// NormalizeScope validates and normalizes snippet scope, defaulting to ScopeOneOff.
func NormalizeScope(raw Scope) (Scope, error) {
	s := strings.ToLower(strings.TrimSpace(string(raw)))
	if s == "" {
		return ScopeOneOff, nil
	}
	switch Scope(s) {
	case ScopeOneOff, ScopeReusable:
		return Scope(s), nil
	default:
		return "", fmt.Errorf("unsupported scope %q (expected 'one-off' or 'reusable')", raw)
	}
}

// NormalizeStatus validates and normalizes a non-empty version status filter.
func NormalizeStatus(raw VersionStatus) (VersionStatus, error) {
	s := strings.ToLower(strings.TrimSpace(string(raw)))
	if s == "" {
		return "", nil
	}
	switch VersionStatus(s) {
	case StatusActive, StatusDeprecated, StatusCleaned:
		return VersionStatus(s), nil
	default:
		return "", fmt.Errorf("unsupported status %q (expected 'active', 'deprecated', or 'cleaned')", raw)
	}
}

// LanguageSpec pairs a canonical snippet language identifier with its file extension.
type LanguageSpec struct {
	Name      string
	Extension string
}

// NormalizeLanguage validates language via snippet.NormalizeLanguage and returns its LanguageSpec.
func NormalizeLanguage(raw string) (LanguageSpec, error) {
	lang, err := snippet.NormalizeLanguage(raw)
	if err != nil {
		return LanguageSpec{}, err
	}
	switch lang {
	case "python":
		return LanguageSpec{Name: lang, Extension: ".py"}, nil
	case "go":
		return LanguageSpec{Name: lang, Extension: ".go"}, nil
	default:
		return LanguageSpec{Name: lang, Extension: ".sh"}, nil
	}
}

// LanguageFamily maps a canonical language identifier to its compatibility family
// so versions of the same snippet cannot switch across incompatible runtimes.
func LanguageFamily(lang string) string {
	switch lang {
	case "python":
		return "python"
	case "go":
		return "go"
	default:
		return "shell"
	}
}

// ValidateContent checks secret hygiene, LF line endings, documentation header,
// and language-specific entrypoint/hardening requirements.
func ValidateContent(code, lang string) error {
	if strings.TrimSpace(code) == "" {
		return fmt.Errorf("snippet code must not be empty")
	}
	if len(code) > MaxCodeBytes {
		return fmt.Errorf("snippet code exceeds %d bytes", MaxCodeBytes)
	}
	if err := guard.CheckNoSecrets(code); err != nil {
		return fmt.Errorf("snippet code failed secret check: %w", err)
	}
	if strings.Contains(code, "\r") {
		return fmt.Errorf("snippet code must use LF (Unix) line endings, not CRLF")
	}

	if err := validateLanguageHeader(code, lang); err != nil {
		return err
	}
	if err := checkDocumentationHeader(code); err != nil {
		return err
	}
	if snippet.IsShellLanguage(lang) {
		return checkShellHardening(code, lang)
	}
	return nil
}

// validateLanguageHeader enforces language-specific entry headers: Go snippets
// forbid `#!` shebangs and require `package main` so they compile cleanly with
// `go build`; Python snippets require a python shebang; shell snippets require
// a leading `#!` shebang.
func validateLanguageHeader(code, lang string) error {
	lines := strings.Split(code, "\n")
	firstLine := lines[0]
	switch lang {
	case "go":
		if strings.HasPrefix(firstLine, "#!") {
			return fmt.Errorf("go snippet must not start with a #! shebang; use standard Go syntax with 'package main'")
		}
		if !goPackageMainRe.MatchString(code) {
			return fmt.Errorf("go snippet must declare 'package main'")
		}
		return nil
	case "python":
		if !strings.HasPrefix(firstLine, "#!") || !strings.Contains(strings.ToLower(firstLine), "python") {
			return fmt.Errorf("python snippet must start with a python shebang (e.g. #!/usr/bin/env python3)")
		}
		return nil
	default:
		if !strings.HasPrefix(firstLine, "#!") {
			return fmt.Errorf("snippet must start with a shebang (e.g. #!/usr/bin/env bash)")
		}
		return nil
	}
}

func checkDocumentationHeader(code string) error {
	lines := strings.Split(code, "\n")
	limit := min(len(lines), headerScanMaxLines)
	header := strings.ToLower(strings.Join(lines[:limit], "\n"))

	hasDesc := strings.Contains(header, "description:") || strings.Contains(header, "purpose:")
	hasUsage := strings.Contains(header, "usage:")
	if !hasDesc || !hasUsage {
		return fmt.Errorf("snippet must include a documentation header with Description (or Purpose) and Usage sections")
	}
	return nil
}

// checkShellHardening requires fail-fast shell options (`set -eu` for POSIX sh,
// `set -euo pipefail` for bash/zsh/mksh) as a standalone set command line.
func checkShellHardening(code, lang string) error {
	target := "set -euo pipefail"
	if lang == "sh" {
		target = "set -eu"
	}
	for line := range strings.SplitSeq(code, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == target || strings.HasPrefix(trimmed, target+" ") || strings.HasPrefix(trimmed, target+";") || strings.HasPrefix(trimmed, target+"\t") {
			return nil
		}
	}
	if lang == "sh" {
		return fmt.Errorf("POSIX sh snippet must include 'set -eu' (or 'set -euo pipefail') for fail-fast hardening")
	}
	return fmt.Errorf("%s snippet must include 'set -euo pipefail' for fail-fast hardening", lang)
}
