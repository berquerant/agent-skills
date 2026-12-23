package refgraph

import (
	"fmt"
	"path/filepath"
	"strings"
)

type tocEntry struct {
	Title  string
	Anchor string
	Indent int
}

type mdTable struct {
	Headers []string
	Rows    [][]string
}

type mdDoc struct {
	buf strings.Builder
}

func (d *mdDoc) Comment(text string) {
	fmt.Fprintf(&d.buf, "<!-- %s -->\n\n", text)
}

func (d *mdDoc) Heading(level int, text string) {
	fmt.Fprintf(&d.buf, "%s %s\n\n", strings.Repeat("#", level), text)
}

func (d *mdDoc) Paragraph(lines ...string) {
	for _, line := range lines {
		d.buf.WriteString(line)
		d.buf.WriteByte('\n')
	}
	d.buf.WriteByte('\n')
}

func (d *mdDoc) Bullets(items []string) {
	for _, item := range items {
		d.buf.WriteString(item)
		d.buf.WriteByte('\n')
	}
	d.buf.WriteByte('\n')
}

func (d *mdDoc) Rule() {
	d.buf.WriteString("---\n\n")
}

func (d *mdDoc) TOC(entries []tocEntry) {
	for _, e := range entries {
		fmt.Fprintf(&d.buf, "%s- [%s](#%s)\n", strings.Repeat("  ", e.Indent), e.Title, e.Anchor)
	}
	d.buf.WriteByte('\n')
}

func (d *mdDoc) Flowchart(f flowchart) {
	f.Render(&d.buf)
	d.buf.WriteByte('\n')
}

func (d *mdDoc) Table(t mdTable) {
	writeTableRow(&d.buf, t.Headers)
	sep := make([]string, len(t.Headers))
	for i := range sep {
		sep[i] = "---"
	}
	writeTableRow(&d.buf, sep)
	for _, row := range t.Rows {
		writeTableRow(&d.buf, row)
	}
	d.buf.WriteByte('\n')
}

func (d *mdDoc) String() string {
	return strings.TrimRight(d.buf.String(), "\n") + "\n"
}

func writeTableRow(b *strings.Builder, cells []string) {
	b.WriteString("| ")
	b.WriteString(strings.Join(cells, " | "))
	b.WriteString(" |\n")
}

func relLink(baseDir, relPath, label string) string {
	rel, err := filepath.Rel(filepath.FromSlash(baseDir), filepath.FromSlash(relPath))
	if err != nil {
		rel = relPath
	}
	return fmt.Sprintf("[`%s`](%s)", label, filepath.ToSlash(rel))
}

func formatCodeList(items []string) string {
	if len(items) == 0 {
		return "—"
	}
	wrapped := make([]string, len(items))
	for i, item := range items {
		wrapped[i] = "`" + item + "`"
	}
	return strings.Join(wrapped, ", ")
}

func joinOrDash(items []string) string {
	if len(items) == 0 {
		return "—"
	}
	return strings.Join(items, ", ")
}
