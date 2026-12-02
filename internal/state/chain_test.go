package state

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ssh-keyflow/internal/roster"
)

// chainedAccepted is an accepted schema 3 roster of version, signed on top
// of the roster with digest previous.
func chainedAccepted(t *testing.T, version int64, previous string) *Accepted {
	t.Helper()
	data, err := (roster.Roster{Format: roster.Format, Schema: roster.ChainSchema, FleetID: testFleetID, Version: version, PreviousSHA256: previous,
		CreatedAt: stamp, LoginAccount: "admin", PublishURL: "https://keys.example/fleet/",
		Nodes: []roster.Node{{ID: "node-" + strings.Repeat("ab", 16), Name: "laptop", Roles: []string{"client"}, ClientKeys: []string{ed25519Key(3)}}}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	return &Accepted{Version: version, SHA256: hex.EncodeToString(digest[:]), Roster: string(data), Signature: testSignature, AcceptedAt: stamp}
}

func save(t *testing.T, home string, document State) {
	t.Helper()
	if err := CheckWritable(home); err != nil {
		t.Fatal(err)
	}
	if err := WithLock(home, func(store *LockedStore) error { return store.Save(document) }); err != nil {
		t.Fatal(err)
	}
}

// chainedHome saves versions 1 to last, one save each, and returns the state
// and the accepted rosters by version.
func chainedHome(t *testing.T, last int64) (string, State, map[int64]*Accepted) {
	t.Helper()
	home := t.TempDir()
	document := validV4(t, home)
	versions := map[int64]*Accepted{1: chainedAccepted(t, 1, "")}
	document.Fleet.Accepted = versions[1]
	save(t, home, document)
	for version := int64(2); version <= last; version++ {
		versions[version] = chainedAccepted(t, version, versions[version-1].SHA256)
		document.Fleet.Accept(versions[version])
		save(t, home, document)
	}
	return home, document, versions
}

func TestAncestorDigestFollowsTheChainRecord(t *testing.T) {
	home, document, versions := chainedHome(t, 6)
	for version := int64(1); version < 6; version++ {
		if digest, ok := AncestorDigest(home, document.Fleet.Accepted, version); !ok || digest != versions[version].SHA256 {
			t.Fatalf("version %d: %q %v", version, digest, ok)
		}
	}
	// A roster the accepted one does not descend from is never reached.
	if _, ok := AncestorDigest(home, chainedAccepted(t, 6, strings.Repeat("0", 64)), 4); ok {
		t.Fatal("an unrelated chain was followed")
	}

	// Versions accepted and replaced within one save are recorded.
	versions[7] = chainedAccepted(t, 7, versions[6].SHA256)
	versions[8] = chainedAccepted(t, 8, versions[7].SHA256)
	document.Fleet.Accept(versions[7])
	document.Fleet.Accept(versions[8])
	save(t, home, document)
	if digest, ok := AncestorDigest(home, versions[8], 5); !ok || digest != versions[5].SHA256 {
		t.Fatal("a version replaced in the same save broke the chain:", digest, ok)
	}

	// Without the record, or with an invalid one, only the version the
	// accepted roster names can be found.
	for name, body := range map[string]string{
		"missing":       "",
		"not json":      "{",
		"wrong schema":  `{"schema":2,"entries":[]}`,
		"unknown field": `{"schema":1,"entries":[],"extra":1}`,
		"bad entry":     `{"schema":1,"entries":[{"version":7,"sha256":"x","previous_sha256":"y"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(Directory(home), ChainFile)
			if body == "" {
				if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			if digest, ok := AncestorDigest(home, versions[8], 7); !ok || digest != versions[7].SHA256 {
				t.Fatal("one behind needs no record:", digest, ok)
			}
			if _, ok := AncestorDigest(home, versions[8], 6); ok {
				t.Fatal("followed a missing or invalid record")
			}
		})
	}
}

func TestChainRecordKeepsTheNewestEntries(t *testing.T) {
	home, document, versions := chainedHome(t, chainLimit+6)
	entries := readChain(Directory(home))
	if len(entries) != chainLimit || entries[0].Version != chainLimit+6 || entries[chainLimit-1].Version != 7 {
		t.Fatalf("unexpected record: %d entries, %+v", len(entries), entries)
	}
	if digest, ok := AncestorDigest(home, document.Fleet.Accepted, 6); !ok || digest != versions[6].SHA256 {
		t.Fatal("the oldest recorded entry does not reach its previous version:", digest, ok)
	}
	if _, ok := AncestorDigest(home, document.Fleet.Accepted, 5); ok {
		t.Fatal("followed past the record")
	}
}

// Entries that do not link from the accepted roster (another fleet's left
// behind, a superseded fork's) are dropped on the next write and never take
// the place of usable ones.
func TestChainRecordKeepsOnlyLinkedEntries(t *testing.T) {
	home, _, versions := chainedHome(t, 3)
	document, err := Load(home)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(Directory(home), ChainFile)
	var stale []string
	for version := 50; version < 50+chainLimit; version++ {
		stale = append(stale, fmt.Sprintf(`{"version":%d,"sha256":"%s","previous_sha256":"%s"}`, version, strings.Repeat("1", 64), strings.Repeat("2", 64)))
	}
	if err := os.WriteFile(path, []byte(`{"schema":1,"entries":[`+strings.Join(stale, ",")+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	versions[4] = chainedAccepted(t, 4, versions[3].SHA256)
	document.Fleet.Accept(versions[4])
	save(t, home, document)
	entries := readChain(Directory(home))
	if len(entries) != 2 || entries[0].Version != 4 || entries[1].Version != 3 {
		t.Fatalf("stale entries kept or linked ones lost: %+v", entries)
	}
	if digest, ok := AncestorDigest(home, versions[4], 2); !ok || digest != versions[2].SHA256 {
		t.Fatal(digest, ok)
	}

	// A record larger than maxChainBytes is ignored.
	if err := os.WriteFile(path, append([]byte(`{"schema":1,"entries":[]}`), bytes.Repeat([]byte(" "), maxChainBytes)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if readChain(Directory(home)) != nil {
		t.Fatal("an oversized record was read")
	}
}

func TestChainRecordOnlyForChainedFleets(t *testing.T) {
	home := t.TempDir()
	document := validV4(t, home)
	save(t, home, document)
	path := filepath.Join(Directory(home), ChainFile)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("an unchained fleet wrote a chain record:", err)
	}

	home, document, _ = chainedHome(t, 3)
	path = filepath.Join(Directory(home), ChainFile)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	// Leaving the fleet removes the record.
	document.Fleet = nil
	save(t, home, document)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("the chain record outlived the fleet:", err)
	}
}
