package guard

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ScanTextForSecrets returns the names of all secret patterns detected in text.
func ScanTextForSecrets(text string) []string {
	if text == "" {
		return nil
	}
	var detected []string
	for _, rule := range secretValuePatterns {
		if rule.pattern.MatchString(text) {
			detected = append(detected, rule.name)
		}
	}
	return detected
}

// CheckNoSecrets inspects one or more strings and returns an error if any secret pattern is matched.
func CheckNoSecrets(texts ...string) error {
	var found []string
	for _, t := range texts {
		if t == "" {
			continue
		}
		for _, rule := range secretValuePatterns {
			if rule.pattern.MatchString(t) {
				desc := formatRuleReason(rule.name, rule.reason)
				if !slices.Contains(found, desc) {
					found = append(found, desc)
				}
			}
		}
	}
	if len(found) > 0 {
		return fmt.Errorf("sensitive secret pattern detected (%s); writing or caching sensitive values is denied", strings.Join(found, "; "))
	}
	return nil
}

// RedactSecretsInString replaces any matched secret value in text with RedactedMask.
// When a pattern defines a named "secret" capture group, only that span is replaced so
// trailing boundary delimiters are preserved.
func RedactSecretsInString(text string) string {
	if text == "" {
		return ""
	}
	out := text
	for _, rule := range secretValuePatterns {
		out = redactWithRule(out, rule.pattern)
	}
	return out
}

func redactWithRule(text string, re *regexp.Regexp) string {
	secretIdx := re.SubexpIndex("secret")
	if secretIdx < 0 {
		return re.ReplaceAllString(text, RedactedMask)
	}
	matches := re.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	last := 0
	for _, m := range matches {
		start, end := m[2*secretIdx], m[2*secretIdx+1]
		if start < 0 || end < 0 {
			continue
		}
		b.WriteString(text[last:start])
		b.WriteString(RedactedMask)
		last = end
	}
	b.WriteString(text[last:])
	return b.String()
}
