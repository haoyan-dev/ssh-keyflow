// Package sshfiles reads and writes the SSH files that `fleet apply` owns or
// shares (.scratch/fleet-apply/spec.md): the managed block in
// authorized_keys, the app-owned fleet_known_hosts and fleet_config, and the
// marked Include in ~/.ssh/config. Lines it does not own are never changed.
package sshfiles

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"ssh-keyflow/internal/textout"
)

const (
	beginPrefix = "# BEGIN ssh-keyflow"
	endPrefix   = "# END ssh-keyflow"
	ownedSuffix = " (managed; do not edit)"
)

var (
	beginLine = regexp.MustCompile(`^# BEGIN ssh-keyflow fleet (fleet-[0-9a-f]{32}) roster ([1-9][0-9]{0,15}) sha256:([0-9a-f]{64}) \(managed; do not edit\)$`)
	ownedLine = regexp.MustCompile(`^# ssh-keyflow fleet (fleet-[0-9a-f]{32}) roster ([1-9][0-9]{0,15}) sha256:([0-9a-f]{64}) \(managed; do not edit\)$`)
)

// Digest is the hex SHA-256 of body lines, each followed by LF.
func Digest(body []string) string {
	hash := sha256.New()
	for _, line := range body {
		hash.Write([]byte(line + "\n"))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// Block is one managed block found in an authorized_keys file.
type Block struct {
	FleetID string
	Version int64
	Digest  string
	Body    []string
	// Start and End are the byte offsets of the block, End after the end
	// marker's line ending (or the end of the file).
	Start, End int
}

// Edited reports whether the body no longer matches the digest in the begin
// marker, that is, someone changed the lines inside the block.
func (block Block) Edited() bool { return Digest(block.Body) != block.Digest }

// Keys is a parsed authorized_keys file.
type Keys struct {
	Data []byte
	// Newline is "\r\n" when the file already uses CRLF, otherwise "\n".
	Newline string
	Blocks  []Block
	// Outside counts key lines outside every block: not blank and not a comment.
	Outside int
}

// line is one line of data without its line ending, and where it starts and ends.
type line struct {
	text       string
	start, end int
}

func splitLines(data []byte) []line {
	var lines []line
	for start := 0; start < len(data); {
		end := bytes.IndexByte(data[start:], '\n')
		next := len(data)
		if end >= 0 {
			next = start + end + 1
		}
		text := strings.TrimSuffix(strings.TrimSuffix(string(data[start:next]), "\n"), "\r")
		lines = append(lines, line{text: text, start: start, end: next})
		start = next
	}
	return lines
}

// NewlineOf is CRLF when data contains one, otherwise LF.
func NewlineOf(data []byte) string {
	if bytes.Contains(data, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

// ParseKeys finds the managed blocks of an authorized_keys file. A marker it
// cannot read, a begin without its end, an end without a begin, or a nested
// begin is an error: the file needs review before apply touches it.
func ParseKeys(data []byte) (Keys, error) {
	keys := Keys{Data: data, Newline: NewlineOf(data)}
	var open *Block
	for number, current := range splitLines(data) {
		trimmed := strings.TrimSpace(current.text)
		switch {
		case strings.HasPrefix(trimmed, beginPrefix):
			if open != nil {
				return Keys{}, fmt.Errorf("line %d: a managed block begins inside another", number+1)
			}
			match := beginLine.FindStringSubmatch(current.text)
			if match == nil {
				return Keys{}, fmt.Errorf("line %d: unreadable ssh-keyflow begin marker", number+1)
			}
			version, _ := strconv.ParseInt(match[2], 10, 64)
			open = &Block{FleetID: match[1], Version: version, Digest: match[3], Start: current.start}
		case strings.HasPrefix(trimmed, endPrefix):
			if open == nil {
				return Keys{}, fmt.Errorf("line %d: an ssh-keyflow end marker without a begin", number+1)
			}
			if current.text != endPrefix+" fleet "+open.FleetID {
				return Keys{}, fmt.Errorf("line %d: the end marker does not match fleet %s", number+1, open.FleetID)
			}
			open.End = current.end
			keys.Blocks = append(keys.Blocks, *open)
			open = nil
		case open != nil:
			open.Body = append(open.Body, current.text)
		case trimmed != "" && !strings.HasPrefix(trimmed, "#"):
			keys.Outside++
		}
	}
	if open != nil {
		return Keys{}, fmt.Errorf("the managed block of fleet %s has no end marker", open.FleetID)
	}
	return keys, nil
}

// RenderBlock is the managed block text for body, using newline.
func RenderBlock(fleetID string, version int64, body []string, newline string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "%s fleet %s roster %d sha256:%s%s%s", beginPrefix, fleetID, version, Digest(body), ownedSuffix, newline)
	for _, entry := range body {
		text.WriteString(entry + newline)
	}
	text.WriteString(endPrefix + " fleet " + fleetID + newline)
	return text.String()
}

// BlockEdit is what to do with the managed blocks of a file.
type BlockEdit struct {
	FleetID string
	Version int64
	// Body is the wanted block; nil removes the fleet's block.
	Body []string
	// AnyFleet removes the blocks of every fleet (fleet apply --remove).
	AnyFleet bool
	// OverwriteEdited allows replacing or removing a block whose body changed.
	OverwriteEdited bool
}

// EditKeys returns the file with the edit made. Lines outside the blocks
// keep their bytes; the only outside change is a line ending added to an
// unterminated last line before a new block is appended.
func EditKeys(keys Keys, edit BlockEdit) ([]byte, error) {
	var result bytes.Buffer
	position, replaced := 0, false
	for _, block := range keys.Blocks {
		ours := block.FleetID == edit.FleetID
		if !ours && !edit.AnyFleet {
			if edit.Body == nil {
				continue
			}
			return nil, textout.Refuse(fmt.Sprintf("requires review: a managed block of another fleet (%s) is present", block.FleetID),
				"here: ssh-keyflow fleet apply --remove (or remove it by hand)")
		}
		if ours && edit.Body != nil && replaced {
			return nil, textout.Refuse(fmt.Sprintf("requires review: fleet %s has more than one managed block", block.FleetID),
				"here: ssh-keyflow fleet apply --remove (or remove the extra one by hand)")
		}
		if block.Edited() && !edit.OverwriteEdited {
			return nil, textout.Refuse(fmt.Sprintf("requires review: the managed block of fleet %s was edited by hand", block.FleetID),
				"to replace it: ssh-keyflow fleet apply --overwrite-edited")
		}
		result.Write(keys.Data[position:block.Start])
		if ours && edit.Body != nil && !replaced {
			result.WriteString(RenderBlock(edit.FleetID, edit.Version, edit.Body, keys.Newline))
			replaced = true
		}
		position = block.End
	}
	result.Write(keys.Data[position:])
	if edit.Body != nil && !replaced {
		if result.Len() > 0 && !bytes.HasSuffix(result.Bytes(), []byte("\n")) {
			result.WriteString(keys.Newline)
		}
		result.WriteString(RenderBlock(edit.FleetID, edit.Version, edit.Body, keys.Newline))
	}
	return result.Bytes(), nil
}

// Owned is the header of an app-owned file (fleet_known_hosts, fleet_config).
type Owned struct {
	FleetID string
	Version int64
	Edited  bool
}

// RenderOwned is an app-owned file: the header line, then body, LF endings.
func RenderOwned(fleetID string, version int64, body []string) []byte {
	var text strings.Builder
	fmt.Fprintf(&text, "# ssh-keyflow fleet %s roster %d sha256:%s%s\n", fleetID, version, Digest(body), ownedSuffix)
	for _, entry := range body {
		text.WriteString(entry + "\n")
	}
	return []byte(text.String())
}

// ParseOwned reads the header of an app-owned file. A file without a
// readable header is not ours and is an error.
func ParseOwned(data []byte) (Owned, error) {
	lines := splitLines(data)
	if len(lines) == 0 {
		return Owned{}, fmt.Errorf("no ssh-keyflow header")
	}
	match := ownedLine.FindStringSubmatch(lines[0].text)
	if match == nil {
		return Owned{}, fmt.Errorf("no ssh-keyflow header")
	}
	version, _ := strconv.ParseInt(match[2], 10, 64)
	var body []string
	for _, entry := range lines[1:] {
		body = append(body, entry.text)
	}
	return Owned{FleetID: match[1], Version: version, Edited: Digest(body) != match[3]}, nil
}
