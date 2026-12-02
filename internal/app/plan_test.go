package app_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/sshfiles"
)

// hasField reports whether out has a plan field line: label in a section,
// aligned two or more spaces before a value starting with value.
func hasField(out, label, value string) bool {
	return regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(label) + ` {2,}` + regexp.QuoteMeta(value)).MatchString(out)
}

// wantFields fails unless out has each label/value pair as a field line.
func wantFields(t *testing.T, out string, pairs ...string) {
	t.Helper()
	for index := 0; index+1 < len(pairs); index += 2 {
		if !hasField(out, pairs[index], pairs[index+1]) {
			t.Fatalf("missing field %q %q in\n%s", pairs[index], pairs[index+1], out)
		}
	}
}

// lines joins lines with a newline after each.
func planLines(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

// keygenShown replaces the ssh-keygen path and version, which depend on the
// machine, keeping the alignment of the label.
func keygenShown(out string) string {
	return regexp.MustCompile(`(?m)^(  ssh-keygen +)\S.*$`).ReplaceAllString(out, "${1}<ssh-keygen>")
}

func fingerprintOf(t *testing.T, line string) string {
	t.Helper()
	key, err := roster.ParsePublicKey(strings.Join(strings.Fields(line)[:2], " "), false)
	if err != nil {
		t.Fatal(err)
	}
	return key.Fingerprint
}

// A replacement shows each changed field as old -> new and every unchanged
// field once, then the closing line, then the prompt or the dry-run line.
func TestNodeSetReplacementPlan(t *testing.T) {
	home := tempHome(t)
	key := imported(t, home, "laptop-key", publicKey)
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"client"}, Key: key.Name}, true); err != nil {
		t.Fatal(err)
	}
	id := load(t, home).Node.ID
	out, err := setNode(t, home, app.NodeRequest{Name: "laptop", Roles: []string{"client"}, Key: key.Name, DryRun: true}, false)
	want := planLines(
		`Replace this machine's node description `+id+` ("desk")`,
		``,
		`Node`,
		`  Name           desk -> laptop`,
		`  Roles          client`,
		`  Client key     "laptop-key" [`+key.ID+`] `+key.Fingerprint,
		`  Addresses      (none)`,
		`  Port           (none)`,
		`  Login account  (none)`,
		`  sshd config    (none)`,
		`  Host keys      (none)`,
		``,
		`Only state.json changes; no SSH file is written.`,
		`Dry run: no changes made.`,
	)
	if err != nil || out != want {
		t.Fatalf("%v\n%s\nwant\n%s", err, out, want)
	}

	// Confirmed, the prompt follows the closing line.
	out, err = setNode(t, home, app.NodeRequest{Name: "laptop", Roles: []string{"client"}, Key: key.Name}, false)
	if err == nil || !strings.Contains(out, "\n\nOnly state.json changes; no SSH file is written.\nType yes to save this node description:\n") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// A first acceptance lists the roster, the root it pins and each node; the
// comparison reminder and the closing line come last.
func TestFleetAcceptFirstAcceptancePlan(t *testing.T) {
	signer := newSigner(t)
	home := tempHome(t)
	created := now()
	data := testRoster(t, 5, created)
	digest := sha256.Sum256(data)
	accept, out, _ := acceptOptions(t, home, rosterDir(t, signer, data), false)
	accept.DryRun, accept.Confirm = true, noPrompt(t)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, out)
	}
	want := planLines(
		`Accept roster version 5 of fleet `+testFleetID+` (1 nodes)`,
		``,
		`Roster`,
		`  Fleet ID              `+testFleetID,
		`  Version               5`,
		`  Created               `+created,
		`  SHA-256               `+hex.EncodeToString(digest[:]),
		`  Common login account  admin`,
		`  ssh-keygen            <ssh-keygen>`,
		``,
		`Roots`,
		`  Signing root  `+signer.key.Fingerprint+`, pinned now (first acceptance)`,
		``,
		`Node laptop`,
		`  Name           laptop`,
		`  ID             node-5a1e0c3b7d9f4e2a8b6c1d0e9f7a3b5c`,
		`  Roles          client`,
		`  Addresses      (none)`,
		`  Port           (none)`,
		`  Login account  (none)`,
		`  Client keys    ssh-ed25519 `+fingerprintOf(t, otherPublicKey),
		`  Host keys      (none)`,
		``,
		`Compare the root fingerprints and fleet id with fleet show on the admin node before typing yes.`,
		`Only state.json changes; no SSH file is written.`,
		`Dry run: no changes made.`,
	)
	if got := keygenShown(out.String()); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// Accepting a newer version shows the version as old -> new and one section
// per added, replaced or removed node.
func TestFleetAcceptChangesPlan(t *testing.T) {
	signer := newSigner(t)
	home := tempHome(t)
	accept, out, _ := acceptOptions(t, home, rosterDir(t, signer, testRoster(t, 5, now())), true)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, out)
	}
	laptop := roster.Node{ID: "node-5a1e0c3b7d9f4e2a8b6c1d0e9f7a3b5c", Name: "laptop", Roles: []string{"client", "remote"},
		Addresses: []string{"laptop.lan"}, ClientKeys: []string{strings.TrimSuffix(otherPublicKey, " other@example")}, HostKeys: []string{edKey(8)}}
	server := roster.Node{ID: "node-0123456789abcdef0123456789abcdef", Name: "server", Roles: []string{"remote"}, LoginAccount: "ops",
		Addresses: []string{"10.0.0.5"}, Port: 2222, HostKeys: []string{edKey(9)}}
	data, err := roster.Roster{Format: roster.Format, Schema: roster.PlainSchema, FleetID: testFleetID, Version: 6, CreatedAt: now(), LoginAccount: "admin",
		Nodes: []roster.Node{server, laptop}}.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	accept, out, _ = acceptOptions(t, home, rosterDir(t, signer, data), false)
	accept.DryRun, accept.Confirm = true, noPrompt(t)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, out)
	}
	got := out.String()
	wantFields(t, got, "Version", "5 (accepted) -> 6\n", "Common login account", "admin\n",
		"Signing root", signer.key.Fingerprint+", pinned; signature verified\n")
	for _, want := range []string{
		planLines(
			``,
			`Replaces node laptop`,
			`  Name           laptop`,
			`  ID             node-5a1e0c3b7d9f4e2a8b6c1d0e9f7a3b5c`,
			`  Roles          client -> client,remote`,
			`  Addresses      (none) -> laptop.lan`,
			`  Port           (none) -> 22`,
			`  Login account  (none) -> (the fleet's common account)`,
			`  Client keys    ssh-ed25519 `+fingerprintOf(t, otherPublicKey),
			`  Host keys      (none) -> ssh-ed25519 `+fingerprintOf(t, edKey(8)),
		),
		planLines(
			``,
			`Adds node server`,
			`  Name           server`,
			`  ID             node-0123456789abcdef0123456789abcdef`,
			`  Roles          remote`,
			`  Addresses      10.0.0.5`,
			`  Port           2222`,
			`  Login account  ops`,
			`  Client keys    (none)`,
			`  Host keys      ssh-ed25519 `+fingerprintOf(t, edKey(9)),
		),
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing\n%s\nin\n%s", want, got)
		}
	}
	if !strings.HasSuffix(got, "\n\nOnly state.json changes; no SSH file is written.\nDry run: no changes made.\n") || strings.Contains(got, "Compare the root") {
		t.Fatal(got)
	}
}

// fleet apply lists the files, then each file's diff under its action and
// path, keeping the line markers and the no-line-ending indication.
func TestFleetApplyPlanShowsFilesAndDiffs(t *testing.T) {
	home, _ := applyFleet(t)
	write(t, authorizedKeys(home), "ssh-ed25519 AAAAbreakglass me")
	options, out := applyOptions(t, home, false)
	options.DryRun = true
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "Apply roster version 1 of fleet "+testFleetID+" to this node (roles client,remote, ") {
		t.Fatal(got)
	}
	if !regexp.MustCompile(`(?m)^Files\n  ACTION  FILE\n(  (Create|Update|Delete)  \S.*\n)+\n`).MatchString(got) ||
		!regexp.MustCompile(`(?m)^  Update  `+regexp.QuoteMeta(authorizedKeys(home))+`$`).MatchString(got) {
		t.Fatal("files table:\n" + got)
	}
	want := planLines(
		``,
		`Update `+authorizedKeys(home),
		`  @@ line 1 @@`,
		`  - ssh-ed25519 AAAAbreakglass me  (no line ending)`,
		`  + ssh-ed25519 AAAAbreakglass me`,
		`  + # BEGIN ssh-keyflow fleet `+testFleetID+` roster 1 `,
	)
	if !strings.Contains(got, strings.TrimSuffix(want, "\n")) || strings.Contains(got, "--- ") || strings.Contains(got, "+++ ") {
		t.Fatalf("diff of authorized_keys:\n%s", got)
	}
	if !strings.HasSuffix(got, "\n\nEach replaced file's previous content is kept beside it in <file>"+sshfiles.BackupSuffix+".\nDry run: no changes made.\n") {
		t.Fatal(got)
	}
	if string(read(t, authorizedKeys(home))) != "ssh-ed25519 AAAAbreakglass me" {
		t.Fatal("dry run wrote")
	}
	if _, err := os.Lstat(authorizedKeys(home) + sshfiles.BackupSuffix); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a backup", err)
	}
}
