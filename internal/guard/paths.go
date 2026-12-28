package guard

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

// maxSymlinkHops bounds recursive symlink resolution depth (16 hops provides headroom for
// legitimate nested symlinks while failing closed well below OS ELOOP limits to stop loops).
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
	// Normalize backslashes before cleaning so POSIX slash+dot segments (e.g. a\.git\./config) collapse properly.
	normalized := path.Clean(strings.ReplaceAll(trimmed, `\`, "/"))
	baseLower := strings.ToLower(path.Base(normalized))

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
	resolved, resolveErr := resolveSymlinksBestEffort(target)
	if resolveErr != nil {
		return fmt.Errorf("access to path %q is denied (%w)", filePath, resolveErr)
	}
	if resolved != "" && resolved != target {
		if sensitive, reason := IsSensitivePath(resolved); sensitive {
			return fmt.Errorf("access to sensitive symlink target %q is denied (%s)", filePath, reason)
		}
	}
	return nil
}

func resolveSymlinksBestEffort(filePath string) (string, error) {
	return resolveSymlinksWithDepth(filePath, 0)
}

func resolveSymlinksWithDepth(filePath string, depth int) (string, error) {
	if depth > maxSymlinkHops {
		return "", fmt.Errorf("symlink resolution exceeded max depth %d (possible symlink loop)", maxSymlinkHops)
	}
	trimmed := strings.TrimSpace(filePath)
	if trimmed == "" {
		return "", nil
	}
	curr := filepath.Clean(trimmed)
	var suffix []string
	for {
		if resolved, err := filepath.EvalSymlinks(curr); err == nil {
			for _, s := range slices.Backward(suffix) {
				resolved = filepath.Join(resolved, s)
			}
			return resolved, nil
		} else if errors.Is(err, syscall.ELOOP) || strings.Contains(err.Error(), "too many links") {
			return "", fmt.Errorf("symlink loop detected while resolving %q", curr)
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
			return "", nil
		}
		suffix = append(suffix, filepath.Base(curr))
		curr = parent
	}
}
