package checkpoint

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/pathutil"
)

var stepHeadingRe = regexp.MustCompile(`^##\s+\[([^\]]+)\]\s+Step\s+([0-9]+):\s+(.+)$`)

// ParsedLog holds the parsed header block, milestone entries, and non-fatal parse warnings.
type ParsedLog struct {
	Header   Header
	Entries  []StepEntry
	Warnings []string
}

// Read returns the full Markdown body and parsed header for a checkpoint log identified by UUIDv7.
func (m *Manager) Read(in ReadInput) (ReadOutput, error) {
	id, err := ValidateCheckpointID(in.CheckpointID)
	if err != nil {
		return ReadOutput{}, err
	}
	relPath := checkpointRelPath(id)

	var out ReadOutput
	err = m.withRLockedRoot(id, func(root *os.Root) error {
		raw, err := root.ReadFile(relPath)
		if err != nil {
			return fmt.Errorf("read checkpoint log %q: %w", id, err)
		}
		rawStr := string(raw)
		parsed := ParseLogMarkdown(rawStr)
		if parsed.Header.CheckpointID == "" {
			parsed.Header.CheckpointID = id
		}
		out = ReadOutput{
			OK:           true,
			CheckpointID: id,
			Header:       parsed.Header,
			Body:         rawStr,
		}
		return nil
	})
	return out, err
}

// Resume resolves a checkpoint log (by explicit UUIDv7 or latest matching project/branch/context)
// and parses its recovery state.
func (m *Manager) Resume(in ResumeInput) (ResumeOutput, error) {
	id, err := m.resolveResumeID(in)
	if err != nil {
		return ResumeOutput{}, err
	}
	relPath := checkpointRelPath(id)

	var out ResumeOutput
	err = m.withRLockedRoot(id, func(root *os.Root) error {
		raw, err := root.ReadFile(relPath)
		if err != nil {
			return fmt.Errorf("read checkpoint log %q: %w", id, err)
		}
		rawStr := string(raw)
		parsed := ParseLogMarkdown(rawStr)
		if parsed.Header.CheckpointID == "" {
			parsed.Header.CheckpointID = id
		}
		out = buildResumeOutput(id, parsed)
		if in.IncludeEntries {
			out.Entries = slices.Clone(parsed.Entries)
		}
		if in.IncludeBody {
			out.Body = rawStr
		}
		return nil
	})
	return out, err
}

func (m *Manager) resolveResumeID(in ResumeInput) (string, error) {
	if strings.TrimSpace(in.CheckpointID) != "" {
		return ValidateCheckpointID(in.CheckpointID)
	}
	if strings.TrimSpace(in.Context) == "" {
		return "", fmt.Errorf("either checkpoint_id or context must be provided")
	}
	docType, err := NormalizeDocType(in.DocType)
	if err != nil {
		return "", err
	}
	ctxSlug, err := pathutil.SanitizeSlug(in.Context)
	if err != nil {
		return "", err
	}
	pb, err := pathutil.ResolveProjectBranch(pathutil.ProjectBranchInput{
		Project: in.Project,
		Branch:  in.Branch,
	})
	if err != nil {
		return "", err
	}
	latest, err := m.findLatestID(latestQuery{
		Project: pb.Project,
		Branch:  pb.Branch,
		Context: ctxSlug,
		DocType: docType,
	})
	if err != nil {
		return "", err
	}
	if latest == "" {
		return "", fmt.Errorf("no %s log found for %s/%s/%s", docType, pb.Project, pb.Branch, ctxSlug)
	}
	return latest, nil
}

func buildResumeOutput(id string, parsed ParsedLog) ResumeOutput {
	completed := []string{}
	unresolved := []StepEntry{}
	var lastCompleted *StepEntry
	var latestEntry *StepEntry
	nextSteps := []string{}

	for i := range parsed.Entries {
		e := parsed.Entries[i]
		latestEntry = &e
		switch e.Status {
		case StepStatusCompleted:
			completed = append(completed, fmt.Sprintf("Step %d: %s", e.Step, e.Title))
			cp := e
			lastCompleted = &cp
		case StepStatusBlocked, StepStatusFailed:
			unresolved = append(unresolved, e)
		}
	}
	if latestEntry != nil && len(latestEntry.NextSteps) > 0 {
		nextSteps = latestEntry.NextSteps
	}
	warnings := parsed.Warnings
	if warnings == nil {
		warnings = []string{}
	}

	return ResumeOutput{
		OK:               true,
		CheckpointID:     id,
		Header:           parsed.Header,
		TotalSteps:       len(parsed.Entries),
		CompletedSteps:   completed,
		UnresolvedSteps:  unresolved,
		LastCompleted:    lastCompleted,
		LatestEntry:      latestEntry,
		CurrentNextSteps: nextSteps,
		ParseWarnings:    warnings,
	}
}

// ParseLogMarkdown parses the header block and milestone entries from a checkpoint log Markdown document.
func ParseLogMarkdown(content string) ParsedLog {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	hdrSec := parseHeaderSection(lines)
	entries, stepWarnings := parseStepEntries(lines[hdrSec.bodyStart:])
	warnings := append(hdrSec.warnings, stepWarnings...)
	return ParsedLog{
		Header:   hdrSec.header,
		Entries:  entries,
		Warnings: warnings,
	}
}

type parsedHeaderSection struct {
	header    Header
	bodyStart int
	warnings  []string
}

func parseHeaderSection(lines []string) parsedHeaderSection {
	var h Header
	var warnings []string
	idx := 0
	for ; idx < len(lines); idx++ {
		line := strings.TrimSpace(lines[idx])
		if line == "---" {
			idx++
			break
		}
		if strings.HasPrefix(line, "## [") {
			break
		}
		if after, ok := strings.CutPrefix(line, "# Task Checkpoint Log:"); ok {
			h.Title = strings.TrimSpace(after)
			continue
		}
		parseHeaderBullet(&h, line)
	}
	if h.Title == "" {
		warnings = append(warnings, "missing '# Task Checkpoint Log:' header title")
	}
	if h.DocType == "" {
		h.DocType = DocTypeCheckpoint
	}
	return parsedHeaderSection{
		header:    h,
		bodyStart: idx,
		warnings:  warnings,
	}
}

func parseHeaderBullet(h *Header, line string) {
	switch {
	case strings.HasPrefix(line, "- **Checkpoint ID**:"):
		h.CheckpointID = strings.Trim(trimHeaderVal(line, "- **Checkpoint ID**:"), "`")
	case strings.HasPrefix(line, "- **Doc Type**:"):
		h.DocType = DocType(strings.Trim(trimHeaderVal(line, "- **Doc Type**:"), "`"))
	case strings.HasPrefix(line, "- **Created**:"):
		h.Created = trimHeaderVal(line, "- **Created**:")
	case strings.HasPrefix(line, "- **Project**:"):
		h.Project = strings.Trim(trimHeaderVal(line, "- **Project**:"), "`")
	case strings.HasPrefix(line, "- **Branch**:"):
		h.Branch = strings.Trim(trimHeaderVal(line, "- **Branch**:"), "`")
	case strings.HasPrefix(line, "- **Context**:"):
		h.Context = strings.Trim(trimHeaderVal(line, "- **Context**:"), "`")
	case strings.HasPrefix(line, "- **Objective**:"):
		h.Objective = trimHeaderVal(line, "- **Objective**:")
	case strings.HasPrefix(line, "- **Status**:"):
		h.Status = LogStatus(trimHeaderVal(line, "- **Status**:"))
	}
}

func trimHeaderVal(line, prefix string) string {
	return strings.TrimSpace(strings.TrimPrefix(line, prefix))
}

func parseStepEntries(lines []string) ([]StepEntry, []string) {
	var entries []StepEntry
	var warnings []string
	var curr *StepEntry
	section := ""

	flush := func() {
		if curr != nil {
			entries = append(entries, *curr)
			curr = nil
		}
	}

	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if m := stepHeadingRe.FindStringSubmatch(trimmed); m != nil {
			flush()
			num, _ := strconv.Atoi(m[2])
			curr = &StepEntry{
				Timestamp: m[1],
				Step:      num,
				Title:     strings.TrimSpace(m[3]),
				Actions:   []string{},
				Findings:  []string{},
				Decisions: []string{},
				NextSteps: []string{},
			}
			section = ""
			continue
		}
		if curr == nil || trimmed == "" || trimmed == "---" {
			continue
		}
		section = parseStepLine(curr, stepLineInput{raw: raw, trimmed: trimmed, section: section})
	}
	flush()
	return entries, warnings
}

type stepLineInput struct {
	raw     string
	trimmed string
	section string
}

type sectionItem struct {
	section string
	text    string
}

func parseStepLine(curr *StepEntry, in stepLineInput) string {
	switch {
	case strings.HasPrefix(in.raw, "  - ") || strings.HasPrefix(in.raw, "\t- "):
		item := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(in.raw), "-"))
		if item != "(none)" && item != "" {
			appendSectionItem(curr, sectionItem{section: in.section, text: item})
		}
	case strings.HasPrefix(in.trimmed, "- **Status**:"):
		curr.Status = StepStatus(trimHeaderVal(in.trimmed, "- **Status**:"))
		return ""
	case strings.HasPrefix(in.trimmed, "- **Executed Actions**:"):
		return "actions"
	case strings.HasPrefix(in.trimmed, "- **Verification & Findings**:"):
		return "findings"
	case strings.HasPrefix(in.trimmed, "- **Decisions & Rationale**:"):
		return "decisions"
	case strings.HasPrefix(in.trimmed, "- **Next Step**:"):
		return "next"
	}
	return in.section
}

func appendSectionItem(curr *StepEntry, item sectionItem) {
	switch item.section {
	case "actions":
		curr.Actions = append(curr.Actions, item.text)
	case "findings":
		curr.Findings = append(curr.Findings, item.text)
	case "decisions":
		curr.Decisions = append(curr.Decisions, item.text)
	case "next":
		curr.NextSteps = append(curr.NextSteps, item.text)
	}
}
