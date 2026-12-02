package sshfiles

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const fleetA = "fleet-0123456789abcdef0123456789abcdef"
const fleetB = "fleet-fedcba9876543210fedcba9876543210"

func TestEditKeysPreservesOutsideBytes(t *testing.T) {
	body := []string{"ssh-ed25519 AAAA ssh-keyflow:laptop"}
	for _, original := range []string{
		"", "ssh-ed25519 BBBB me\n", "ssh-ed25519 BBBB me", "# c\r\nssh-ed25519 BBBB me\r\n",
		"from=\"10.0.0.1\" ssh-rsa CCCC x\n\n# trailing comment\n",
	} {
		keys, err := ParseKeys([]byte(original))
		if err != nil {
			t.Fatal(err)
		}
		added, err := EditKeys(keys, BlockEdit{FleetID: fleetA, Version: 3, Body: body})
		if err != nil {
			t.Fatal(err)
		}
		prefix := original
		if prefix != "" && !strings.HasSuffix(prefix, "\n") {
			prefix += "\n"
		}
		if !bytes.HasPrefix(added, []byte(prefix)) {
			t.Fatalf("outside bytes changed: %q -> %q", original, added)
		}
		if strings.Contains(original, "\r\n") != strings.Contains(string(added[len(prefix):]), "\r\n") {
			t.Fatalf("block does not follow the file's line endings: %q", added)
		}
		parsed, err := ParseKeys(added)
		if err != nil || len(parsed.Blocks) != 1 || parsed.Blocks[0].Edited() || parsed.Blocks[0].Version != 3 {
			t.Fatalf("reparse %q: %+v %v", added, parsed, err)
		}
		// Replacing in place and removing keep the outside bytes too.
		replaced, err := EditKeys(parsed, BlockEdit{FleetID: fleetA, Version: 4, Body: append(body, "ssh-ed25519 DDDD ssh-keyflow:desk")})
		if err != nil || !bytes.HasPrefix(replaced, []byte(prefix)) {
			t.Fatalf("replace %q: %v", replaced, err)
		}
		reparsed, _ := ParseKeys(replaced)
		removed, err := EditKeys(reparsed, BlockEdit{FleetID: fleetA})
		if err != nil || string(removed) != prefix {
			t.Fatalf("remove: %q %v, want %q", removed, err, prefix)
		}
	}
}

func TestEditKeysInPlaceKeepsLaterLines(t *testing.T) {
	data := "a key\n" + RenderBlock(fleetA, 1, []string{"old"}, "\n") + "later key\n"
	keys, err := ParseKeys([]byte(data))
	if err != nil || keys.Outside != 2 {
		t.Fatalf("%+v %v", keys, err)
	}
	result, err := EditKeys(keys, BlockEdit{FleetID: fleetA, Version: 2, Body: []string{"new"}})
	if err != nil {
		t.Fatal(err)
	}
	want := "a key\n" + RenderBlock(fleetA, 2, []string{"new"}, "\n") + "later key\n"
	if string(result) != want {
		t.Fatalf("got %q want %q", result, want)
	}
}

func TestParseKeysRejectsDamagedMarkers(t *testing.T) {
	good := RenderBlock(fleetA, 1, []string{"k"}, "\n")
	for name, data := range map[string]string{
		"no end":        strings.Replace(good, "# END ssh-keyflow fleet "+fleetA+"\n", "", 1),
		"end only":      "# END ssh-keyflow fleet " + fleetA + "\n",
		"nested":        strings.Replace(good, "k\n", good, 1),
		"bad begin":     "# BEGIN ssh-keyflow fleet x\n# END ssh-keyflow fleet x\n",
		"wrong end":     strings.Replace(good, "END ssh-keyflow fleet "+fleetA, "END ssh-keyflow fleet "+fleetB, 1),
		"indented open": "  " + good,
	} {
		if _, err := ParseKeys([]byte(data)); err == nil {
			t.Errorf("%s: accepted %q", name, data)
		}
	}
}

func TestEditKeysRefusesEditedAndForeignBlocks(t *testing.T) {
	edited := strings.Replace(RenderBlock(fleetA, 1, []string{"k"}, "\n"), "k\n", "k2\n", 1)
	keys, err := ParseKeys([]byte(edited))
	if err != nil || !keys.Blocks[0].Edited() {
		t.Fatalf("edit not detected: %v", err)
	}
	if _, err := EditKeys(keys, BlockEdit{FleetID: fleetA, Version: 2, Body: []string{"k"}}); err == nil ||
		err.Error() != "requires review: the managed block of fleet "+fleetA+" was edited by hand\nNext:\n  1. to replace it: ssh-keyflow fleet apply --overwrite-edited" {
		t.Fatal("replaced an edited block:", err)
	}
	if _, err := EditKeys(keys, BlockEdit{FleetID: fleetA}); err == nil {
		t.Fatal("removed an edited block")
	}
	if result, err := EditKeys(keys, BlockEdit{FleetID: fleetA, Version: 2, Body: []string{"k"}, OverwriteEdited: true}); err != nil || bytes.Contains(result, []byte("k2")) {
		t.Fatalf("overwrite: %q %v", result, err)
	}
	foreign, _ := ParseKeys([]byte(RenderBlock(fleetB, 1, []string{"k"}, "\n")))
	if _, err := EditKeys(foreign, BlockEdit{FleetID: fleetA, Version: 1, Body: []string{"k"}}); err == nil ||
		err.Error() != "requires review: a managed block of another fleet ("+fleetB+") is present\nNext:\n  1. here: ssh-keyflow fleet apply --remove (or remove it by hand)" {
		t.Fatal("wrote beside another fleet's block:", err)
	}
	if result, err := EditKeys(foreign, BlockEdit{FleetID: fleetA}); err != nil || len(result) == 0 {
		t.Fatalf("removing our absent block must leave another fleet's block alone: %q %v", result, err)
	}
	if result, err := EditKeys(foreign, BlockEdit{FleetID: fleetA, AnyFleet: true}); err != nil || len(result) != 0 {
		t.Fatalf("--remove must delete every fleet's block: %q %v", result, err)
	}
	twice, _ := ParseKeys([]byte(RenderBlock(fleetA, 1, []string{"k"}, "\n") + RenderBlock(fleetA, 1, []string{"k"}, "\n")))
	if _, err := EditKeys(twice, BlockEdit{FleetID: fleetA, Version: 2, Body: []string{"k"}}); err == nil {
		t.Fatal("replaced a repeated block")
	}
}

func TestOwnedHeader(t *testing.T) {
	data := RenderOwned(fleetA, 7, []string{"Host a", "  HostName a.example"})
	owned, err := ParseOwned(data)
	if err != nil || owned.FleetID != fleetA || owned.Version != 7 || owned.Edited {
		t.Fatalf("%+v %v", owned, err)
	}
	if owned, _ := ParseOwned(append(data, "Host evil\n"...)); !owned.Edited {
		t.Fatal("edit not detected")
	}
	if _, err := ParseOwned([]byte("Host mine\n")); err == nil {
		t.Fatal("a file without a header was taken as ours")
	}
}

func TestInclude(t *testing.T) {
	for _, original := range []string{"", "Host x\n  User y\n", "Host x\r\n"} {
		if FindInclude([]byte(original)) != IncludeAbsent {
			t.Fatalf("found include in %q", original)
		}
		added := AddInclude([]byte(original))
		if !bytes.HasSuffix(added, []byte(original)) || FindInclude(added) != IncludeMarked {
			t.Fatalf("add: %q", added)
		}
		if strings.Contains(original, "\r\n") != bytes.Contains(added[:len(added)-len(original)], []byte("\r\n")) {
			t.Fatalf("include does not follow line endings: %q", added)
		}
		if removed := RemoveInclude(added); string(removed) != original {
			t.Fatalf("remove: %q want %q", removed, original)
		}
	}
	for _, line := range []string{"Include ~/.ssh/ssh-keyflow/fleet_config\n", "include \"~/.ssh/ssh-keyflow/fleet_config\" ~/.ssh/other\n", "  Include ~/.ssh/a ~/.ssh/ssh-keyflow/fleet_config\n"} {
		if FindInclude([]byte(line)) != IncludeByHand {
			t.Fatalf("unmarked include not found in %q", line)
		}
	}
	if FindInclude([]byte("Include ~/.ssh/ssh-keyflow/fleet_config.old\n")) != IncludeAbsent {
		t.Fatal("matched another file")
	}
	hand := []byte("Include ~/.ssh/ssh-keyflow/fleet_config\n")
	if !bytes.Equal(RemoveInclude(hand), hand) {
		t.Fatal("removed an include written by hand")
	}
}

func TestQuotePath(t *testing.T) {
	home := filepath.Join(string(filepath.Separator)+"home", "u")
	if got := QuotePath(home, filepath.Join(home, ".ssh", "id_ed25519")); got != "~/.ssh/id_ed25519" {
		t.Fatal(got)
	}
	if got := QuotePath(home, filepath.Join(string(filepath.Separator)+"keys dir", "k")); !strings.HasPrefix(got, `"`) || strings.Contains(got, `\`) {
		t.Fatal(got)
	}
}

func TestDiffShowsAddedLineEnding(t *testing.T) {
	text := Diff(Change{Before: File{Path: "f", Exists: true, Data: []byte("a")}, After: []byte("a\nb\n")})
	if !strings.Contains(text, "- a  (no line ending)") || !strings.Contains(text, "+ b") {
		t.Fatal(text)
	}
}

func TestCommitIsAtomicAndKeepsBackup(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "authorized_keys")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	before, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Commit(Change{Before: before, After: []byte("new\n")}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "new\n" {
		t.Fatalf("%q", data)
	}
	if data, _ := os.ReadFile(path + BackupSuffix); string(data) != "old\n" {
		t.Fatalf("backup %q", data)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0600 {
			t.Fatalf("mode %v", info.Mode())
		}
	}
	entries, _ := os.ReadDir(directory)
	if len(entries) != 2 {
		t.Fatalf("temporary file left: %v", entries)
	}
	// A file that changed since the plan stops the write.
	stale, _ := Read(path)
	os.WriteFile(path, []byte("someone else\n"), 0600)
	if err := Commit(Change{Before: stale, After: []byte("mine\n")}); err == nil ||
		err.Error() != "requires review: "+path+" changed after the plan was shown; nothing more was written\nNext:\n  1. to plan again, here: ssh-keyflow fleet apply" {
		t.Fatal("overwrote a file changed after the plan:", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "someone else\n" {
		t.Fatalf("%q", data)
	}
	// Deleting keeps the backup.
	current, _ := Read(path)
	if err := Commit(Change{Before: current}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("not deleted")
	}
	// A new file gets NewMode.
	fresh := filepath.Join(directory, "sub", "config")
	missing, _ := Read(fresh)
	if err := Commit(Change{Before: missing, After: []byte("x\n"), NewMode: 0600}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(fresh + BackupSuffix); !os.IsNotExist(err) {
		t.Fatal("backup written for a new file")
	}
}

func TestReadRefusesLinks(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "target")
	os.WriteFile(target, []byte("x"), 0600)
	link := filepath.Join(directory, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if _, err := Read(link); err == nil {
		t.Fatal("followed a link")
	}
}

func TestEditKeysRefusesTwoBlocksOfTheFleet(t *testing.T) {
	block := RenderBlock(fleetA, 1, []string{"k"}, "\n")
	keys, err := ParseKeys([]byte(block + block))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EditKeys(keys, BlockEdit{FleetID: fleetA, Version: 2, Body: []string{"k"}}); err == nil ||
		err.Error() != "requires review: fleet "+fleetA+" has more than one managed block\nNext:\n  1. here: ssh-keyflow fleet apply --remove (or remove the extra one by hand)" {
		t.Fatal(err)
	}
}
