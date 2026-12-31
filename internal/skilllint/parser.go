package skilllint

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/token"
)

var (
	inlineCodeRegex = regexp.MustCompile("`[^`]*`")
	mdLinkRegex     = regexp.MustCompile(`\]\(([^)]*)\)`)
)

var allowedFrontmatterKeys = map[string]struct{}{
	"name":          {},
	"description":   {},
	"license":       {},
	"compatibility": {},
	"metadata":      {},
	"allowed-tools": {},
}

type frontmatterData struct {
	Name          string
	Description   string
	License       string
	Compatibility string
	Metadata      map[string]string
	AllowedTools  string
	UnknownKeys   []string
	TypeErrors    []string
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
	if hasYAMLAliasOrAnchor(raw) {
		return frontmatterData{}, fmt.Errorf("YAML anchors and aliases are not allowed in skill frontmatter")
	}
	var rawMap map[string]any
	if err := yaml.Unmarshal([]byte(raw), &rawMap); err != nil {
		return frontmatterData{}, err
	}
	return decodeFrontmatterMap(rawMap), nil
}

func decodeFrontmatterMap(rawMap map[string]any) frontmatterData {
	var data frontmatterData
	keys := make([]string, 0, len(rawMap))
	for k := range rawMap {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for _, k := range keys {
		if _, ok := allowedFrontmatterKeys[k]; !ok {
			data.UnknownKeys = append(data.UnknownKeys, k)
			continue
		}
		assignFrontmatterField(&data, k, rawMap[k])
	}
	data.Name = strings.TrimSpace(data.Name)
	data.Description = strings.TrimSpace(strings.Join(strings.Fields(data.Description), " "))
	data.License = strings.TrimSpace(data.License)
	data.Compatibility = strings.TrimSpace(data.Compatibility)
	data.AllowedTools = strings.TrimSpace(data.AllowedTools)
	return data
}

func assignFrontmatterField(data *frontmatterData, key string, val any) {
	if val == nil {
		return
	}
	if key == "metadata" {
		meta, errMsg := parseFrontmatterMetadata(val)
		if errMsg != "" {
			data.TypeErrors = append(data.TypeErrors, errMsg)
			return
		}
		data.Metadata = meta
		return
	}
	str, ok := val.(string)
	if !ok {
		data.TypeErrors = append(data.TypeErrors, fmt.Sprintf("%s must be a string", key))
		return
	}
	switch key {
	case "name":
		data.Name = str
	case "description":
		data.Description = str
	case "license":
		data.License = str
	case "compatibility":
		data.Compatibility = str
	case "allowed-tools":
		data.AllowedTools = str
	}
}

func parseFrontmatterMetadata(val any) (map[string]string, string) {
	switch m := val.(type) {
	case map[string]any:
		out := make(map[string]string, len(m))
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			s, ok := m[k].(string)
			if !ok {
				return nil, fmt.Sprintf("metadata.%s must be a string", k)
			}
			out[k] = s
		}
		return out, ""
	case map[any]any:
		out := make(map[string]string, len(m))
		for k, v := range m {
			ks, kok := k.(string)
			vs, vok := v.(string)
			if !kok || !vok {
				return nil, "metadata must be a string-to-string map"
			}
			out[ks] = vs
		}
		return out, ""
	default:
		return nil, "metadata must be a string-to-string map"
	}
}

// hasYAMLAliasOrAnchor inspects YAML lexer tokens so compact forms like `key:&a val` or `[&a]`
// are caught without false positives inside quoted strings.
func hasYAMLAliasOrAnchor(raw string) bool {
	for _, tok := range lexer.Tokenize(raw) {
		if tok.Type == token.AnchorType || tok.Type == token.AliasType {
			return true
		}
	}
	return false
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
