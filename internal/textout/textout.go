// Package textout renders the human-readable text output of the CLI:
// titled sections, aligned label/value lines, tables and guidance with
// numbered next steps. Output is plain ASCII layout with no colour; values
// are never truncated, and alignment counts characters (runes), not bytes.
//
// Text output is for people. Scripts rely only on --json output, exit codes
// and keys public (docs/application-contract.md).
package textout

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// gap separates a label from its value and one table column from the next.
const gap = "  "

// indent is the indentation of the content of a section and of next steps.
const indent = "  "

// None is printed in place of a table that has no rows.
const None = "(none)"

// Section is a title at column 0 followed by its content lines, which
// Sections indents by two spaces.
type Section struct {
	Title string
	Lines []string
}

// Sections renders the sections in order with one blank line between them.
// Empty content lines stay empty rather than carrying the indentation.
// The result ends with a newline unless there are no sections.
func Sections(sections ...Section) string {
	var b strings.Builder
	for i, section := range sections {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(section.Title)
		b.WriteString("\n")
		for _, line := range section.Lines {
			if line != "" {
				b.WriteString(indent)
				b.WriteString(line)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// Field is one label/value line.
type Field struct {
	Label string
	Value string
}

// Fields returns one line per field, with the values aligned two spaces
// after the longest label. A field with an empty value is just its label.
func Fields(fields ...Field) []string {
	width := 0
	for _, field := range fields {
		width = max(width, utf8.RuneCountInString(field.Label))
	}
	lines := make([]string, 0, len(fields))
	for _, field := range fields {
		if field.Value == "" {
			lines = append(lines, field.Label)
			continue
		}
		lines = append(lines, pad(field.Label, width)+gap+field.Value)
	}
	return lines
}

// Row is one row of a MarkedTable; Marked rows show "*" in the marker column.
type Row struct {
	Marked bool
	Cells  []string
}

// Table returns the header row in capitals followed by one line per row.
// Columns are separated by at least two spaces and aligned by character
// count; the last column is not padded. A table without rows is the single
// line None. Rows may have fewer cells than the header; missing cells are
// empty.
func Table(header []string, rows ...[]string) []string {
	if len(rows) == 0 {
		return []string{None}
	}
	upper := make([]string, len(header))
	for i, title := range header {
		upper[i] = strings.ToUpper(title)
	}
	return align(append([][]string{upper}, rows...))
}

// MarkedTable is Table with a leading marker column: "*" for marked rows,
// blank for the others and for the header.
func MarkedTable(header []string, rows ...Row) []string {
	if len(rows) == 0 {
		return []string{None}
	}
	plain := make([][]string, len(rows))
	for i, row := range rows {
		mark := " "
		if row.Marked {
			mark = "*"
		}
		plain[i] = append([]string{mark}, row.Cells...)
	}
	return Table(append([]string{" "}, header...), plain...)
}

// align pads every cell but the last of each line to its column's width.
func align(cells [][]string) []string {
	var widths []int
	for _, line := range cells {
		for i, cell := range line {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	lines := make([]string, len(cells))
	for n, line := range cells {
		var b strings.Builder
		for i := range widths {
			cell := ""
			if i < len(line) {
				cell = line[i]
			}
			if i > 0 {
				b.WriteString(gap)
			}
			if i == len(widths)-1 {
				b.WriteString(cell)
			} else {
				b.WriteString(pad(cell, widths[i]))
			}
		}
		lines[n] = strings.TrimRight(b.String(), " ")
	}
	return lines
}

// Guidance renders a refusal or notice: the reason on the first line, then,
// when there are steps, "Next:" and one numbered line per step, each step
// being one command. The result ends with a newline.
func Guidance(reason string, steps ...string) string {
	var b strings.Builder
	b.WriteString(reason)
	b.WriteString("\n")
	if len(steps) == 0 {
		return b.String()
	}
	b.WriteString("Next:\n")
	width := len(strconv.Itoa(len(steps)))
	for i, step := range steps {
		b.WriteString(indent)
		number := strconv.Itoa(i + 1)
		b.WriteString(strings.Repeat(" ", width-len(number)))
		b.WriteString(number)
		b.WriteString(". ")
		b.WriteString(step)
		b.WriteString("\n")
	}
	return b.String()
}

// pad right-pads s with spaces to width characters.
func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s)))
}
