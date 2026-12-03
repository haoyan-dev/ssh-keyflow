package textout

import "strings"

// Plan renders the plan a state-changing command prints before its
// confirmation or for --dry-run: the one-line summary, then the sections
// after a blank line, then the closing lines after a blank line. The caller
// prints the confirmation prompt (or the dry-run line) right after, so the
// closing lines and the prompt come last. Empty closing lines are skipped.
// The result ends with a newline.
func Plan(summary string, sections []Section, closing ...string) string {
	var b strings.Builder
	b.WriteString(escape(summary))
	b.WriteString("\n")
	if len(sections) > 0 {
		b.WriteString("\n")
		b.WriteString(Sections(sections...))
	}
	wroteBlank := false
	for _, line := range closing {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !wroteBlank {
			b.WriteString("\n")
			wroteBlank = true
		}
		b.WriteString(escape(line))
		b.WriteString("\n")
	}
	return b.String()
}
