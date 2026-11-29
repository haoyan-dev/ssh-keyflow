package sshfiles

import (
	"bytes"
	"regexp"
	"runtime"
	"strings"
)

// IncludeMarker and IncludeLine are the two lines fleet apply inserts at the
// top of ~/.ssh/config.
const (
	IncludeMarker = "# ssh-keyflow: fleet aliases (fleet apply --remove deletes these two lines)"
	IncludeLine   = "Include ~/.ssh/ssh-keyflow/fleet_config"
)

// unmarkedInclude matches an Include the user wrote by hand that lists
// fleet_config as one of its (optionally quoted) files.
var unmarkedInclude = regexp.MustCompile(`(?i)^\s*include\s+(.*\s)?["']?[^\s"']*ssh-keyflow[/\\]fleet_config["']?(\s|$)`)

// IncludeState is what ~/.ssh/config holds of the fleet Include.
type IncludeState int

const (
	IncludeAbsent IncludeState = iota
	// IncludeMarked is the marker line directly followed by IncludeLine.
	IncludeMarked
	// IncludeByHand is an Include of fleet_config without the marker; it is
	// never removed.
	IncludeByHand
)

// FindInclude reports how data includes fleet_config.
func FindInclude(data []byte) IncludeState {
	lines := splitLines(data)
	state := IncludeAbsent
	for index, current := range lines {
		if current.text == IncludeMarker && index+1 < len(lines) && lines[index+1].text == IncludeLine {
			return IncludeMarked
		}
		if unmarkedInclude.MatchString(current.text) {
			state = IncludeByHand
		}
	}
	return state
}

// AddInclude inserts the marked Include as the first two lines, with the
// file's line endings.
func AddInclude(data []byte) []byte {
	newline := NewlineOf(data)
	return append([]byte(IncludeMarker+newline+IncludeLine+newline), data...)
}

// RemoveInclude deletes every marked Include pair and keeps all other bytes.
func RemoveInclude(data []byte) []byte {
	lines := splitLines(data)
	var result bytes.Buffer
	for index := 0; index < len(lines); index++ {
		current := lines[index]
		if current.text == IncludeMarker && index+1 < len(lines) && lines[index+1].text == IncludeLine {
			index++
			continue
		}
		result.Write(data[current.start:current.end])
	}
	return result.Bytes()
}

// QuotePath is a path for ssh_config: forward slashes, "~/" for paths under
// home, and double quotes when it has a space.
func QuotePath(home, path string) string {
	slashed := strings.ReplaceAll(path, `\`, "/")
	prefix := strings.TrimSuffix(strings.ReplaceAll(home, `\`, "/"), "/") + "/"
	if home != "" && hasPrefix(slashed, prefix) {
		slashed = "~/" + slashed[len(prefix):]
	}
	if strings.ContainsAny(slashed, " \t") {
		return `"` + slashed + `"`
	}
	return slashed
}

// hasPrefix compares paths case-insensitively on Windows only.
func hasPrefix(path, prefix string) bool {
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(path), strings.ToLower(prefix))
	}
	return strings.HasPrefix(path, prefix)
}
