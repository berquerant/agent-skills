package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const maxSymlinkHops = 16

func stripFlagPrefix(filePath string) string {
	trimmed := strings.TrimSpace(filePath)
	if strings.HasPrefix(trimmed, "-") {
		if _, val, ok := strings.Cut(trimmed, "="); ok && val != "" {
			return val
		}
	}
	return trimmed
}

// IsSensitivePath checks whether filePath matches a sensitive filename, extension, or directory pattern.
// It returns true and the matched rule description if the path is sensitive.
func IsSensitivePath(filePath string) (bool, string) {
	trimmed := stripFlagPrefix(filePath)
	if trimmed == "" {
		return false, ""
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
	target := stripFlagPrefix(filePath)
	if sensitive, reason := IsSensitivePath(target); sensitive {
		return fmt.Errorf("access to sensitive path %q is denied (%s)", filePath, reason)
	}
	if resolved := resolveSymlinksBestEffort(target); resolved != "" && resolved != target {
		if sensitive, reason := IsSensitivePath(resolved); sensitive {
			return fmt.Errorf("access to sensitive symlink target %q is denied (%s)", filePath, reason)
		}
	}
	return nil
}

func resolveSymlinksBestEffort(filePath string) string {
	return resolveSymlinksWithDepth(filePath, 0)
}

func resolveSymlinksWithDepth(filePath string, depth int) string {
	if depth > maxSymlinkHops {
		return ""
	}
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
		} else if os.IsNotExist(err) {
			if info, lErr := os.Lstat(curr); lErr == nil && info.Mode()&os.ModeSymlink != 0 {
				if linkTarget, rErr := os.Readlink(curr); rErr == nil {
					if !filepath.IsAbs(linkTarget) {
						linkTarget = filepath.Join(filepath.Dir(curr), linkTarget)
					}
					for _, s := range slices.Backward(suffix) {
						linkTarget = filepath.Join(linkTarget, s)
					}
					return resolveSymlinksWithDepth(linkTarget, depth+1)
				}
			}
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			return ""
		}
		suffix = append(suffix, filepath.Base(curr))
		curr = parent
	}
}
