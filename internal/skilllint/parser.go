package skilllint

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/goccy/go-yaml"
)

var (
	inlineCodeRegex = regexp.MustCompile("`[^`]*`")
	mdLinkRegex     = regexp.MustCompile(`\]\(([^)]*)\)`)
)

type frontmatterData struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

func readFileInRoot(rootDir, relPath string) ([]byte, error) {
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(relPath)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("file %s is not a regular file", relPath)
	}
	if info.Size() > maxLintFileBytes {
		return nil, fmt.Errorf("file %s exceeds max lint size (%d bytes)", relPath, maxLintFileBytes)
	}
	return root.ReadFile(relPath)
}

func countNewlines(b []byte) int {
	return bytes.Count(b, []byte{'\n'})
}

func splitLines(content string) []string {
	trimmed := strings.TrimSuffix(content, "\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func isFenceDelimiter(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " \t"), "```")
}

func isShellFenceStart(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed == "```sh" || trimmed == "```bash" || trimmed == "```zsh"
}

func stripInlineCode(line string) string {
	return inlineCodeRegex.ReplaceAllString(line, "")
}

func extractFrontmatterLines(lines []string) []string {
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t\r") != "---" {
		return nil
	}
	var fm []string
	for _, line := range lines[1:] {
		if strings.TrimRight(line, " \t\r") == "---" {
			return fm
		}
		fm = append(fm, line)
	}
	return nil
}

// maxFrontmatterBytes caps YAML frontmatter size to limit untrusted-input parsing overhead.
const maxFrontmatterBytes = 16 * 1024

func parseFrontmatter(lines []string) (frontmatterData, error) {
	fmLines := extractFrontmatterLines(lines)
	if len(fmLines) == 0 {
		return frontmatterData{}, nil
	}
	raw := strings.Join(fmLines, "\n")
	if len(raw) > maxFrontmatterBytes {
		return frontmatterData{}, fmt.Errorf("frontmatter exceeds max size (%d bytes)", maxFrontmatterBytes)
	}
	// Reject YAML anchors/aliases in skill frontmatter to prevent alias-expansion bombs on untrusted repos.
	if hasYAMLAliasOrAnchor(fmLines) {
		return frontmatterData{}, fmt.Errorf("YAML anchors and aliases are not allowed in skill frontmatter")
	}
	var data frontmatterData
	if err := yaml.Unmarshal([]byte(raw), &data); err != nil {
		return frontmatterData{}, err
	}
	data.Name = strings.TrimSpace(data.Name)
	data.Description = strings.TrimSpace(strings.Join(strings.Fields(data.Description), " "))
	return data, nil
}

func hasYAMLAliasOrAnchor(lines []string) bool {
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		for tok := range strings.FieldsSeq(trimmed) {
			if len(tok) > 1 && (tok[0] == '&' || tok[0] == '*') && isYAMLAnchorChar(tok[1]) {
				return true
			}
		}
	}
	return false
}

func isYAMLAnchorChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func extractRelativeLinkTargets(lines []string) []string {
	inCode := false
	var targets []string
	for _, line := range lines {
		if isFenceDelimiter(line) {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		cleaned := stripInlineCode(line)
		matches := mdLinkRegex.FindAllStringSubmatch(cleaned, -1)
		for _, m := range matches {
			target := cleanLinkTarget(m[1])
			if target != "" {
				targets = append(targets, target)
			}
		}
	}
	return targets
}

func cleanLinkTarget(raw string) string {
	target := raw
	if idx := strings.IndexByte(target, '#'); idx >= 0 {
		target = target[:idx]
	}
	if fields := strings.Fields(target); len(fields) > 0 {
		target = fields[0]
	} else {
		target = ""
	}
	if target == "" ||
		strings.HasPrefix(target, "http:") ||
		strings.HasPrefix(target, "https:") ||
		strings.HasPrefix(target, "mailto:") {
		return ""
	}
	return target
}

func resolveRepoRoot(skillDirAbs string) string {
	curr := filepath.Clean(skillDirAbs)
	for {
		if _, err := os.Stat(filepath.Join(curr, ".git")); err == nil {
			return curr
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}
	parent2 := filepath.Clean(filepath.Join(skillDirAbs, "..", ".."))
	return parent2
}
