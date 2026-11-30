package sshfiles

import (
	"fmt"
	"strings"
)

// Diff is a short line diff of one change: the lines between the common
// prefix and suffix, marked - and +, with one line of context each side.
func Diff(change Change) string {
	var text strings.Builder
	path, before, after := change.Before.Path, change.Before.Data, change.After
	switch {
	case change.Delete():
		fmt.Fprintf(&text, "--- %s\n+++ (deleted)\n", path)
	case !change.Before.Exists:
		fmt.Fprintf(&text, "--- (new file)\n+++ %s\n", path)
	default:
		fmt.Fprintf(&text, "--- %s\n+++ %s\n", path, path)
	}
	old, next := texts(before), texts(after)
	prefix := 0
	for prefix < len(old) && prefix < len(next) && old[prefix] == next[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(old)-prefix && suffix < len(next)-prefix && old[len(old)-1-suffix] == next[len(next)-1-suffix] {
		suffix++
	}
	start := max(prefix-1, 0)
	fmt.Fprintf(&text, "@@ line %d @@\n", start+1)
	for _, line := range old[start:prefix] {
		text.WriteString("  " + line + "\n")
	}
	for _, line := range old[prefix : len(old)-suffix] {
		text.WriteString("- " + line + "\n")
	}
	for _, line := range next[prefix : len(next)-suffix] {
		text.WriteString("+ " + line + "\n")
	}
	if suffix > 0 {
		text.WriteString("  " + old[len(old)-suffix] + "\n")
	}
	return text.String()
}

// texts are the lines of data; an unterminated last line is marked so that
// adding its line ending shows in the diff.
func texts(data []byte) []string {
	var lines []string
	for _, current := range splitLines(data) {
		text := current.text
		if current.end == len(data) && (len(data) == 0 || data[len(data)-1] != '\n') {
			text += "  (no line ending)"
		}
		lines = append(lines, text)
	}
	return lines
}
