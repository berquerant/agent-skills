package skilllint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
)

const (
	// maxInlineShellCmdChars flags inline shell lines >= 120 chars to stay aligned with command-snippet.
	maxInlineShellCmdChars = 120
	// ownerExecBit is the POSIX owner-execute permission bit required for files under scripts/.
	ownerExecBit = 0o100
)

var (
	// absMachinePathRegex flags absolute/home/drive paths that break cross-machine skill portability.
	absMachinePathRegex = regexp.MustCompile(`\]\((/|file://)|/Users/|/home/[a-z]|[A-Z]:[/\\]`)
	// externalURLRegex locates HTTP(S) URLs reported as informational metadata under Check J.
	externalURLRegex = regexp.MustCompile(`https?://[^\s)>` + "`" + `"]+`)
	// manualCoTPhraseRegex flags legacy manual chain-of-thought prompting replaced by Verify: checkpoints.
	manualCoTPhraseRegex = regexp.MustCompile(`(?i)think step[- ]by[- ]step`)
)

func checkELinksAndPortability(skillDirAbs string, mdContents map[string]string) []Finding {
	relFiles := sortedMapKeys(mdContents)
	findings := checkERelativeLinks(skillDirAbs, relFiles, mdContents)
	findings = append(findings, checkEPortabilityAndSecrets(relFiles, mdContents)...)
	return findings
}

type linkCheckContext struct {
	skillDirAbs string
	mdAbsDir    string
	rel         string
	target      string
	root        *os.Root
	openErr     error
}

func checkERelativeLinks(skillDirAbs string, relFiles []string, mdContents map[string]string) []Finding {
	var findings []Finding
	root, openErr := os.OpenRoot(skillDirAbs)
	if openErr == nil {
		defer func() { _ = root.Close() }()
	}

	for _, rel := range relFiles {
		lines := splitLines(mdContents[rel])
		mdAbsDir := filepath.Dir(filepath.Join(skillDirAbs, rel))
		for _, target := range extractRelativeLinkTargets(lines) {
			if f, ok := checkRelativeLinkTarget(linkCheckContext{
				skillDirAbs: skillDirAbs,
				mdAbsDir:    mdAbsDir,
				rel:         rel,
				target:      target,
				root:        root,
				openErr:     openErr,
			}); ok {
				findings = append(findings, f)
			}
		}
	}
	return findings
}

func checkRelativeLinkTarget(ctx linkCheckContext) (Finding, bool) {
	if filepath.IsAbs(ctx.target) {
		return Finding{
			Check:    CheckE,
			Severity: SeverityError,
			File:     ctx.rel,
			Message:  fmt.Sprintf("OUT-OF-SCOPE absolute link target: %s -> %s", ctx.rel, ctx.target),
		}, true
	}
	resolved := filepath.Join(ctx.mdAbsDir, ctx.target)
	if guardErr := guard.CheckPathAllowed(resolved); guardErr != nil {
		return Finding{
			Check:    CheckE,
			Severity: SeverityError,
			File:     ctx.rel,
			Message:  fmt.Sprintf("SENSITIVE link target: %s -> %s (%v)", ctx.rel, ctx.target, guardErr),
		}, true
	}
	relToSkill, relErr := filepath.Rel(ctx.skillDirAbs, resolved)
	if relErr != nil || relToSkill == ".." || strings.HasPrefix(relToSkill, ".."+string(filepath.Separator)) {
		return Finding{
			Check:    CheckE,
			Severity: SeverityError,
			File:     ctx.rel,
			Message:  fmt.Sprintf("OUT-OF-SCOPE link target: %s -> %s (escapes skill directory)", ctx.rel, ctx.target),
		}, true
	}
	statErr := ctx.openErr
	if ctx.root != nil {
		_, statErr = ctx.root.Stat(relToSkill)
	}
	if statErr != nil {
		return Finding{
			Check:    CheckE,
			Severity: SeverityError,
			File:     ctx.rel,
			Message:  fmt.Sprintf("BROKEN link: %s -> %s", ctx.rel, ctx.target),
		}, true
	}
	return Finding{}, false
}

func checkEPortabilityAndSecrets(relFiles []string, mdContents map[string]string) []Finding {
	var findings []Finding
	for _, rel := range relFiles {
		for idx, line := range splitLines(mdContents[rel]) {
			if absMachinePathRegex.MatchString(line) {
				findings = append(findings, Finding{
					Check:    CheckE,
					Severity: SeverityError,
					File:     rel,
					Line:     idx + 1,
					Message:  fmt.Sprintf("ABSOLUTE/MACHINE path found in %s:%d", rel, idx+1),
				})
			}
			for _, sec := range guard.ScanTextForSecrets(line) {
				findings = append(findings, Finding{
					Check:    CheckE,
					Severity: SeverityError,
					File:     rel,
					Line:     idx + 1,
					Message:  fmt.Sprintf("CREDENTIAL/SECRET pattern detected (%s) in %s:%d", sec, rel, idx+1),
				})
			}
		}
	}
	return findings
}

func checkFScriptPermissions(skillDirAbs string, relFiles []string) []Finding {
	root, err := os.OpenRoot(skillDirAbs)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()

	var findings []Finding
	sortedRel := slices.Clone(relFiles)
	slices.Sort(sortedRel)
	for _, rel := range sortedRel {
		if !strings.HasPrefix(rel, "scripts/") && !strings.HasPrefix(rel, "scripts\\") {
			continue
		}
		info, statErr := root.Stat(rel)
		if statErr != nil || info.IsDir() {
			continue
		}
		if info.Mode()&ownerExecBit == 0 {
			findings = append(findings, Finding{
				Check:    CheckF,
				Severity: SeverityError,
				File:     rel,
				Message:  fmt.Sprintf("NON-EXECUTABLE script: %s", rel),
			})
		}
	}
	return findings
}

func checkJExternalURLs(allContents map[string]string) []string {
	var urls []string
	for _, rel := range sortedMapKeys(allContents) {
		for idx, line := range splitLines(allContents[rel]) {
			for _, u := range externalURLRegex.FindAllString(line, -1) {
				urls = append(urls, fmt.Sprintf("%s:%d:%s", rel, idx+1, u))
			}
		}
	}
	return urls
}

func checkKCommandAndPromptHygiene(mdContents map[string]string) []Finding {
	var findings []Finding
	for _, rel := range sortedMapKeys(mdContents) {
		base := filepath.Base(rel)
		if base == "automated-checks.md" || base == "skill-review-checklist.md" {
			continue
		}
		findings = append(findings, inspectFileHygiene(rel, splitLines(mdContents[rel]))...)
	}
	return findings
}

func inspectFileHygiene(rel string, lines []string) []Finding {
	var findings []Finding
	inCode := false
	inSh := false

	for idx, line := range lines {
		lineNum := idx + 1
		if isShellFenceStart(line) && !inCode {
			inCode = true
			inSh = true
			continue
		}
		if isFenceDelimiter(line) {
			inCode = !inCode
			inSh = false
			continue
		}
		if inSh {
			trimmed := strings.TrimLeft(line, " \t")
			if !strings.HasPrefix(trimmed, "#") && len(line) >= maxInlineShellCmdChars {
				findings = append(findings, Finding{
					Check:    CheckK,
					Severity: SeverityWarning,
					File:     rel,
					Line:     lineNum,
					Message:  fmt.Sprintf("long inline shell command (%d chars >= %d) in %s:%d", len(line), maxInlineShellCmdChars, rel, lineNum),
				})
			}
			continue
		}
		if inCode {
			continue
		}
		findings = append(findings, inspectProseHygieneLine(rel, lineNum, line)...)
	}
	return findings
}

func inspectProseHygieneLine(rel string, lineNum int, line string) []Finding {
	var findings []Finding
	cleaned := stripInlineCode(line)
	if manualCoTPhraseRegex.MatchString(cleaned) {
		findings = append(findings, Finding{
			Check:    CheckK,
			Severity: SeverityWarning,
			File:     rel,
			Line:     lineNum,
			Message:  fmt.Sprintf("manual chain-of-thought phrasing in %s:%d", rel, lineNum),
		})
	}
	return findings
}

func sortedMapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
