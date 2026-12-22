package skilllint

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/guard"
	"github.com/berquerant/agent-skills/mcp/internal/set"
)

type protocolRulesConfig struct {
	ProseForbiddenPatterns []proseForbiddenPatternConfig `json:"prose_forbidden_patterns"`
	GateRequirements       []gateRequirementConfig       `json:"gate_requirements"`
}

type proseForbiddenPatternConfig struct {
	Name          string   `json:"name"`
	Pattern       string   `json:"pattern"`
	ExcludeSkills []string `json:"exclude_skills"`
	Message       string   `json:"message"`
	Reason        string   `json:"reason"`
}

type gateRequirementConfig struct {
	Name              string   `json:"name"`
	TriggerPattern    string   `json:"trigger_pattern"`
	RequiredSubstring string   `json:"required_substring"`
	ExcludeSkills     []string `json:"exclude_skills"`
	Message           string   `json:"message"`
	Reason            string   `json:"reason"`
}

type compiledProtocolRules struct {
	proseRules []compiledProseRule
	gateRules  []compiledGateRule
}

type compiledProseRule struct {
	name          string
	pattern       *regexp.Regexp
	excludeSkills set.Set[string]
	message       string
	reason        string
}

type compiledGateRule struct {
	name              string
	triggerPattern    *regexp.Regexp
	requiredSubstring string
	excludeSkills     set.Set[string]
	message           string
	reason            string
}

func loadProtocolRules(rulesPath string) (*compiledProtocolRules, error) {
	trimmed := strings.TrimSpace(rulesPath)
	if trimmed == "" {
		return nil, nil
	}
	if err := guard.CheckPathAllowed(trimmed); err != nil {
		return nil, fmt.Errorf("protocol_rules %q: %w", rulesPath, err)
	}
	absPath, err := filepath.Abs(trimmed)
	if err != nil {
		return nil, fmt.Errorf("resolve protocol_rules %q: %w", rulesPath, err)
	}
	raw, err := readFileInRoot(filepath.Dir(absPath), filepath.Base(absPath))
	if err != nil {
		return nil, fmt.Errorf("read protocol_rules %q: %w", rulesPath, err)
	}
	var cfg protocolRulesConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("decode protocol_rules %q: %w", rulesPath, err)
	}
	return compileProtocolRules(cfg)
}

func compileProtocolRules(cfg protocolRulesConfig) (*compiledProtocolRules, error) {
	proseRules, err := compileProseRules(cfg.ProseForbiddenPatterns)
	if err != nil {
		return nil, err
	}
	gateRules, err := compileGateRules(cfg.GateRequirements)
	if err != nil {
		return nil, err
	}
	return &compiledProtocolRules{
		proseRules: proseRules,
		gateRules:  gateRules,
	}, nil
}

func compileProseRules(items []proseForbiddenPatternConfig) ([]compiledProseRule, error) {
	rules := make([]compiledProseRule, 0, len(items))
	for i, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, fmt.Errorf("prose_forbidden_patterns[%d]: name must not be empty", i)
		}
		if strings.TrimSpace(item.Pattern) == "" {
			return nil, fmt.Errorf("prose_forbidden_patterns[%d] (%s): pattern must not be empty", i, name)
		}
		re, err := regexp.Compile(item.Pattern)
		if err != nil {
			return nil, fmt.Errorf("prose_forbidden_patterns[%d] (%s): compile pattern: %w", i, name, err)
		}
		msg := strings.TrimSpace(item.Message)
		if msg == "" {
			return nil, fmt.Errorf("prose_forbidden_patterns[%d] (%s): message must not be empty", i, name)
		}
		reason := strings.TrimSpace(item.Reason)
		if reason == "" {
			return nil, fmt.Errorf("prose_forbidden_patterns[%d] (%s): reason must not be empty", i, name)
		}
		rules = append(rules, compiledProseRule{
			name:          name,
			pattern:       re,
			excludeSkills: toSkillSet(item.ExcludeSkills),
			message:       msg,
			reason:        reason,
		})
	}
	return rules, nil
}

func compileGateRules(items []gateRequirementConfig) ([]compiledGateRule, error) {
	rules := make([]compiledGateRule, 0, len(items))
	for i, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, fmt.Errorf("gate_requirements[%d]: name must not be empty", i)
		}
		if strings.TrimSpace(item.TriggerPattern) == "" {
			return nil, fmt.Errorf("gate_requirements[%d] (%s): trigger_pattern must not be empty", i, name)
		}
		re, err := regexp.Compile(item.TriggerPattern)
		if err != nil {
			return nil, fmt.Errorf("gate_requirements[%d] (%s): compile trigger_pattern: %w", i, name, err)
		}
		if strings.TrimSpace(item.RequiredSubstring) == "" {
			return nil, fmt.Errorf("gate_requirements[%d] (%s): required_substring must not be empty", i, name)
		}
		msg := strings.TrimSpace(item.Message)
		if msg == "" {
			return nil, fmt.Errorf("gate_requirements[%d] (%s): message must not be empty", i, name)
		}
		reason := strings.TrimSpace(item.Reason)
		if reason == "" {
			return nil, fmt.Errorf("gate_requirements[%d] (%s): reason must not be empty", i, name)
		}
		rules = append(rules, compiledGateRule{
			name:              name,
			triggerPattern:    re,
			requiredSubstring: item.RequiredSubstring,
			excludeSkills:     toSkillSet(item.ExcludeSkills),
			message:           msg,
			reason:            reason,
		})
	}
	return rules, nil
}

func toSkillSet(items []string) set.Set[string] {
	s := set.WithCap[string](len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			s.Add(trimmed)
		}
	}
	return s
}

func checkLProtocolGatesAndThresholds(
	rules *compiledProtocolRules,
	skillName string,
	skillContent string,
	mdContents map[string]string,
) []Finding {
	if rules == nil {
		return nil
	}
	var findings []Finding
	findings = append(findings, checkProseForbiddenPatterns(rules.proseRules, skillName, mdContents)...)
	findings = append(findings, checkGateRequirements(rules.gateRules, skillName, skillContent)...)
	return findings
}

func checkProseForbiddenPatterns(rules []compiledProseRule, skillName string, mdContents map[string]string) []Finding {
	var findings []Finding
	for _, rel := range sortedMapKeys(mdContents) {
		inCode := false
		for idx, line := range splitLines(mdContents[rel]) {
			if isFenceDelimiter(line) {
				inCode = !inCode
				continue
			}
			if inCode {
				continue
			}
			for _, rule := range rules {
				if rule.excludeSkills.Has(skillName) {
					continue
				}
				if rule.pattern.MatchString(line) {
					findings = append(findings, Finding{
						Check:    CheckL,
						Severity: SeverityWarning,
						File:     rel,
						Line:     idx + 1,
						Message:  formatProtocolMessage(rule.message, rule.reason),
					})
				}
			}
		}
	}
	return findings
}

// checkGateRequirements matches each rule's trigger_pattern and required_substring
// against the raw SKILL.md content as a whole (including frontmatter and fenced code blocks).
func checkGateRequirements(rules []compiledGateRule, skillName string, skillContent string) []Finding {
	var findings []Finding
	for _, rule := range rules {
		if rule.excludeSkills.Has(skillName) {
			continue
		}
		if rule.triggerPattern.MatchString(skillContent) && !strings.Contains(skillContent, rule.requiredSubstring) {
			findings = append(findings, Finding{
				Check:    CheckL,
				Severity: SeverityWarning,
				File:     "SKILL.md",
				Message:  formatProtocolMessage(rule.message, rule.reason),
			})
		}
	}
	return findings
}

func formatProtocolMessage(message, reason string) string {
	if reason == "" {
		return message
	}
	return fmt.Sprintf("%s (reason: %s)", message, reason)
}
