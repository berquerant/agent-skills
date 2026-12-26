package pathutil

import (
	"fmt"
	"regexp"
	"strings"
)

// maxSlugBytes caps sanitized slug lengths to match safeIDRegex (1 + 127 = 128) and stay well under 255-byte FS limits.
const maxSlugBytes = 128

var (
	unsafeSlugChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)
	// safeIDRegex requires an alphanumeric start (no hidden '.', flag '-', or leading '_') and caps length at 128 bytes.
	safeIDRegex    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	singleLineRepl = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")
)

// IsSafeID reports whether id is a safe local identifier matching ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$.
func IsSafeID(id string) bool {
	return safeIDRegex.MatchString(id)
}

// SanitizeSingleLine collapses CR/LF line breaks into single spaces and trims outer whitespace.
func SanitizeSingleLine(raw string) string {
	return strings.TrimSpace(singleLineRepl.Replace(raw))
}

// SanitizeSlug replaces characters outside [a-zA-Z0-9_-] with '-' and trims leading/trailing hyphens and underscores.
func SanitizeSlug(raw string) (string, error) {
	cleaned := unsafeSlugChars.ReplaceAllString(strings.TrimSpace(raw), "-")
	cleaned = strings.Trim(cleaned, "-_")
	if cleaned == "" {
		return "", fmt.Errorf("invalid empty identifier after sanitization from %q", raw)
	}
	if len(cleaned) > maxSlugBytes {
		cleaned = strings.TrimRight(cleaned[:maxSlugBytes], "-_")
		if cleaned == "" {
			return "", fmt.Errorf("invalid empty identifier after sanitization from %q", raw)
		}
	}
	return cleaned, nil
}

// ProjectBranchInput specifies explicit project and branch identifiers for sanitization.
type ProjectBranchInput struct {
	Project string
	Branch  string
}

// ProjectBranch holds sanitized project and branch slugs.
type ProjectBranch struct {
	Project string
	Branch  string
}

// ResolveProjectBranch validates and sanitizes explicit project and branch identifiers.
// Both Project and Branch must be provided; git-based auto-derivation is not supported.
func ResolveProjectBranch(in ProjectBranchInput) (ProjectBranch, error) {
	rawProj := strings.TrimSpace(in.Project)
	if rawProj == "" {
		return ProjectBranch{}, fmt.Errorf("project is required")
	}

	rawBranch := strings.TrimSpace(in.Branch)
	if rawBranch == "" {
		return ProjectBranch{}, fmt.Errorf("branch is required")
	}

	projSlug, err := SanitizeSlug(rawProj)
	if err != nil {
		return ProjectBranch{}, fmt.Errorf("invalid project: %w", err)
	}
	branchSlug, err := SanitizeSlug(rawBranch)
	if err != nil {
		return ProjectBranch{}, fmt.Errorf("invalid branch: %w", err)
	}
	return ProjectBranch{Project: projSlug, Branch: branchSlug}, nil
}
