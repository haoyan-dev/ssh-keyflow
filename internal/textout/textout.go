// Package textout renders the human-readable text output of the CLI:
// titled sections, aligned label/value lines, tables, aligned rows,
// old -> new changes and guidance with numbered next steps. Output is plain
// layout with no colour, and values are never truncated.
//
// Every value is escaped before it is measured: control characters,
// format characters (such as bidirectional overrides), line and paragraph
// separators, private-use and surrogate code points, and invalid UTF-8 are
// written as Go escapes (\t, \x1b, \u202e, \xff), so they never reach the
// terminal raw. Backslashes are not escaped. Alignment uses display width:
// East Asian Wide and Fullwidth characters count 2, combining marks (Mn, Me)
// count 0 and other characters count 1.
//
// The formatter never adds trailing spaces: padding is only written before
// a following value. A value's own trailing spaces are kept.
//
// Text output is for people. Scripts rely only on --json output, exit codes,
// --version output and keys public (docs/application-contract.md).
package textout

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

// gap separates a label from its value and one column from the next.
const gap = "  "

// indent is the indentation of the content of a section and of next steps.
const indent = "  "

// None is printed in place of an empty table and of an empty field value.
const None = "(none)"

// Section is a title at column 0 followed by its content lines, which
// Sections indents by two spaces.
type Section struct {
	Title string
	Lines []string
}

// Sections renders the sections in order with one blank line between them.
// Content lines that are empty or only whitespace are printed as empty
// lines without indentation. The result ends with a newline unless there
// are no sections.
func Sections(sections ...Section) string {
	var b strings.Builder
	for i, section := range sections {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(escape(section.Title))
		b.WriteString("\n")
		for _, line := range section.Lines {
			if strings.TrimSpace(line) != "" {
				b.WriteString(indent)
				b.WriteString(escape(line))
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
// after the widest label. An empty value is printed as None.
func Fields(fields ...Field) []string {
	rows := make([][]string, len(fields))
	for i, field := range fields {
		value := field.Value
		if value == "" {
			value = None
		}
		rows[i] = []string{field.Label, value}
	}
	return align(rows)
}

// Row is one row of a MarkedTable; Marked rows show "*" in the marker column.
type Row struct {
	Marked bool
	Cells  []string
}

// Table returns the header row, upper-cased with strings.ToUpper, followed
// by one line per row. Columns are separated by at least two spaces and
// aligned by display width. A table without rows is the single line None.
// Rows may have fewer or more cells than the header; a missing cell is
// empty and an extra cell gets its own column.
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
		mark := "" // the blank header keeps the column one character wide
		if row.Marked {
			mark = "*"
		}
		plain[i] = append([]string{mark}, row.Cells...)
	}
	return Table(append([]string{" "}, header...), plain...)
}

// Rows aligns rows into columns like Table, without a header. Unlike Table
// it returns no lines for no rows, so the caller can say why there are none.
func Rows(rows ...[]string) []string {
	return align(rows)
}

// Change returns "old -> new" for a changed value, or new when the values
// are equal. Plans use it for each field of a replacement.
func Change(old, new string) string {
	if old == new {
		return escape(new)
	}
	return escape(old) + " -> " + escape(new)
}

// ChangedList is a changed list field with one value per line: the old values
// marked "old", then the new ones marked "new". Values align on each side, and
// a side without values is None.
func ChangedList(label string, old, new []string) []Field {
	var fields []Field
	for _, side := range []struct {
		mark   string
		values []string
	}{{"old", old}, {"new", new}} {
		values := side.values
		if len(values) == 0 {
			values = []string{None}
		}
		for i, value := range values {
			mark := side.mark
			if i > 0 {
				mark = strings.Repeat(" ", len(mark))
			}
			field := Field{Value: mark + gap + value}
			if len(fields) == 0 {
				field.Label = label
			}
			fields = append(fields, field)
		}
	}
	return fields
}

// Guidance renders a refusal or notice for printing as is: the reason on the
// first line, then, when there are steps, "Next:" and one numbered line per
// step, each step being one command. The result ends with a newline.
func Guidance(reason string, steps ...string) string {
	var b strings.Builder
	b.WriteString(escape(reason))
	b.WriteString("\n")
	if len(steps) == 0 {
		return b.String()
	}
	b.WriteString("Next:\n")
	numberWidth := len(strconv.Itoa(len(steps)))
	for i, step := range steps {
		fmt.Fprintf(&b, "%s%*d. %s\n", indent, numberWidth, i+1, escape(step))
	}
	return b.String()
}

// GuidanceError is Guidance as an error, without the final newline, for
// refusals returned to internal/cli, which prints errors with Fprintln.
// Wrap it in the command's failure type to keep the exit code.
func GuidanceError(reason string, steps ...string) error {
	return errors.New(strings.TrimSuffix(Guidance(reason, steps...), "\n"))
}

// align escapes every cell and pads each cell that is followed by a
// non-empty cell to its column's display width. Trailing empty cells are
// dropped, so lines never end in padding.
func align(rows [][]string) []string {
	escaped := make([][]string, len(rows))
	var widths []int
	for n, row := range rows {
		escaped[n] = make([]string, len(row))
		for i, cell := range row {
			cell = escape(cell)
			escaped[n][i] = cell
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], displayWidth(cell))
		}
	}
	lines := make([]string, len(rows))
	for n, row := range escaped {
		last := len(row) - 1
		for last >= 0 && row[last] == "" {
			last--
		}
		var b strings.Builder
		for i := 0; i <= last; i++ {
			if i > 0 {
				b.WriteString(gap)
			}
			b.WriteString(row[i])
			if i < last {
				b.WriteString(strings.Repeat(" ", widths[i]-displayWidth(row[i])))
			}
		}
		lines[n] = b.String()
	}
	return lines
}

// displayWidth returns the terminal width of an escaped string: East Asian
// Wide and Fullwidth characters count 2, combining marks (Mn, Me) count 0
// and other characters count 1.
func displayWidth(s string) int {
	total := 0
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Mn, unicode.Me):
		case isWide(r):
			total += 2
		default:
			total++
		}
	}
	return total
}

func isWide(r rune) bool {
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return true
	}
	return false
}

// escape writes runes that must not reach the terminal raw as Go escapes.
// The result contains none of them, so escaping twice changes nothing.
func escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case unicode.In(r, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs, unicode.Zl, unicode.Zp):
			quoted := strconv.QuoteRuneToASCII(r)
			b.WriteString(quoted[1 : len(quoted)-1])
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}
