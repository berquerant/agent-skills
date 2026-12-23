package guard

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// IsSensitivePath checks whether filePath matches a sensitive filename, extension, or directory pattern.
// It returns true and the matched rule description if the path is sensitive.
func IsSensitivePath(filePath string) (bool, string) {
	trimmed := strings.TrimSpace(filePath)
	if trimmed == "" {
		return false, ""
	}
	if strings.HasPrefix(trimmed, "-") {
		if _, val, ok := strings.Cut(trimmed, "="); ok && val != "" {
			trimmed = val
		}
	}
	normalized := strings.ReplaceAll(filepath.Clean(trimmed), `\`, "/")
	baseLower := strings.ToLower(filepath.Base(normalized))

	if SensitiveFilenames.Has(baseLower) {
		return true, formatRuleReason(fmt.Sprintf("sensitive filename %q", baseLower), sensitiveFilenamesReason)
	}
	if strings.HasPrefix(baseLower, ".env.") {
		return true, formatRuleReason(fmt.Sprintf("dotenv file %q", baseLower), sensitiveFilenamesReason)
	}
	ext := filepath.Ext(baseLower)
	if SensitiveExtensions.Has(ext) {
		return true, formatRuleReason(fmt.Sprintf("sensitive extension %q", ext), sensitiveExtensionsReason)
	}
	for _, rule := range sensitivePathPatterns {
		if rule.pattern.MatchString(normalized) {
			return true, formatRuleReason(rule.name, rule.reason)
		}
	}
	return false, ""
}

// CheckPathAllowed returns an error if filePath or its resolved symlink target matches any sensitive path rule.
func CheckPathAllowed(filePath string) error {
	if sensitive, reason := IsSensitivePath(filePath); sensitive {
		return fmt.Errorf("access to sensitive path %q is denied (%s)", filePath, reason)
	}
	if resolved := resolveSymlinksBestEffort(filePath); resolved != "" && resolved != filePath {
		if sensitive, reason := IsSensitivePath(resolved); sensitive {
			return fmt.Errorf("access to sensitive symlink target %q is denied (%s)", filePath, reason)
		}
	}
	return nil
}

func resolveSymlinksBestEffort(filePath string) string {
	trimmed := strings.TrimSpace(filePath)
	if trimmed == "" {
		return ""
	}
	curr := filepath.Clean(trimmed)
	var suffix []string
	for {
		if resolved, err := filepath.EvalSymlinks(curr); err == nil {
			for _, s := range slices.Backward(suffix) {
				resolved = filepath.Join(resolved, s)
			}
			return resolved
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			return ""
		}
		suffix = append(suffix, filepath.Base(curr))
		curr = parent
	}
}
