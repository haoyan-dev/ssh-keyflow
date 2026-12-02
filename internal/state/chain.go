package state

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"

	"ssh-keyflow/internal/roster"
)

// The chain record (ADR 0010): ChainFile, next to state.json, keeps the
// version, SHA-256 and previous_sha256 of recent accepted chained rosters, so
// the fetch before signing can tell whether an older published version is
// one this node's accepted version was signed on top of. It is separate from
// state.json, whose schema stays v4. A missing, invalid or stale file only
// shortens what can be checked; AncestorDigest starts from the accepted
// roster and follows digests, so an entry that does not link is never used.
const ChainFile = "fleet-chain.json"

const (
	chainSchema = 1
	// chainLimit is how many entries the record keeps, newest versions first.
	chainLimit = 32
)

// chainEntry is one accepted chained roster: its version, SHA-256 and
// previous_sha256.
type chainEntry struct {
	Version        int64  `json:"version"`
	SHA256         string `json:"sha256"`
	PreviousSHA256 string `json:"previous_sha256"`
}

type chainRecord struct {
	Schema  int          `json:"schema"`
	Entries []chainEntry `json:"entries"`
}

// maxChainBytes bounds the chain record read; 32 entries take about 7 KiB.
const maxChainBytes = 64 << 10

// Accept makes accepted the fleet's accepted roster. The roster it replaces
// goes into the chain record on the next save, even when the save holds a
// later version (the fetch before signing accepts and signs in one save).
func (fleet *Fleet) Accept(accepted *Accepted) {
	if fleet.Accepted != nil {
		fleet.replaced = append(fleet.replaced, *fleet.Accepted)
	}
	fleet.Accepted = accepted
}

// entryOf is the entry of an accepted roster; ok is false for a roster that
// is not chained or names no previous version.
func entryOf(accepted Accepted) (chainEntry, bool) {
	parsed, err := roster.Parse([]byte(accepted.Roster))
	if err != nil || !parsed.Chained() || parsed.PreviousSHA256 == "" {
		return chainEntry{}, false
	}
	return chainEntry{Version: accepted.Version, SHA256: accepted.SHA256, PreviousSHA256: parsed.PreviousSHA256}, true
}

func (entry chainEntry) valid() bool {
	return entry.Version >= 2 && validDigest(entry.SHA256) && validDigest(entry.PreviousSHA256)
}

// readChain returns the entries in directory's chain record, or nil when it
// is missing, invalid or larger than maxChainBytes.
func readChain(directory string) []chainEntry {
	file, err := os.Open(filepath.Join(directory, ChainFile))
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxChainBytes+1))
	if err != nil || len(data) > maxChainBytes {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var record chainRecord
	if err := decoder.Decode(&record); err != nil || record.Schema != chainSchema || len(record.Entries) > chainLimit {
		return nil
	}
	for _, entry := range record.Entries {
		if !entry.valid() {
			return nil
		}
	}
	return record.Entries
}

// recordChain updates the chain record in directory for a save that
// replaces previous (the fleet on disk, if any) with next. It keeps only the
// entries that link by digest back from next's accepted roster, newest
// first, so entries of another fleet or of a superseded fork never take the
// place of usable ones. Without such entries the record is removed. It
// writes only when the entries change.
func recordChain(directory string, previous, next *Fleet) error {
	path := filepath.Join(directory, ChainFile)
	stored := readChain(directory)
	var linked []chainEntry
	if next != nil && next.Accepted != nil {
		candidates := slices.Clone(stored)
		var accepted []Accepted
		if previous != nil && previous.Accepted != nil && previous.ID == next.ID {
			accepted = append(accepted, *previous.Accepted)
		}
		accepted = append(accepted, next.replaced...)
		for _, record := range accepted {
			if entry, ok := entryOf(record); ok {
				candidates = append(candidates, entry)
			}
		}
		entry, ok := entryOf(*next.Accepted)
		for ok && len(linked) < chainLimit {
			linked = append(linked, entry)
			i := slices.IndexFunc(candidates, func(candidate chainEntry) bool {
				return candidate.Version == entry.Version-1 && candidate.SHA256 == entry.PreviousSHA256
			})
			if ok = i >= 0; ok {
				entry = candidates[i]
			}
		}
	}
	if len(linked) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if slices.Equal(linked, stored) {
		return nil
	}
	data, err := json.MarshalIndent(chainRecord{Schema: chainSchema, Entries: linked}, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, append(data, '\n'))
}

// AncestorDigest returns the SHA-256 of the given version, older than the
// accepted one, in the chain the accepted roster was signed on top of. It
// follows previous_sha256 from the accepted roster through home's chain
// record; ok is false when the chain cannot be followed that far.
func AncestorDigest(home string, accepted *Accepted, version int64) (digest string, ok bool) {
	own, err := roster.Parse([]byte(accepted.Roster))
	if err != nil {
		return "", false
	}
	entries := readChain(Directory(home))
	digest, at := own.PreviousSHA256, accepted.Version-1
	for digest != "" && at > version {
		i := slices.IndexFunc(entries, func(entry chainEntry) bool { return entry.Version == at && entry.SHA256 == digest })
		if i < 0 {
			return "", false
		}
		digest, at = entries[i].PreviousSHA256, at-1
	}
	if digest == "" || at != version {
		return "", false
	}
	return digest, true
}
