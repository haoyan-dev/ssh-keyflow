package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

// leaveFixture pins a fleet on an admin node ("laptop", see adminNode) whose
// accepted roster lists only this node, or also a peer with others. With
// admin, the root key files are fake files at keyPath (fleet/root_ed25519
// when ""), pinned as the signing root; extraRoot pins a second root.
func leaveFixture(t *testing.T, others, admin, extraRoot bool, keyPath string) string {
	t.Helper()
	home := tempHome(t)
	adminNode(t, home)
	view, _, err := app.ShowNode(home)
	if err != nil {
		t.Fatal(err)
	}
	node := view.Node
	nodes := []roster.Node{{ID: node.ID, Name: node.Name, Roles: node.Roles, Addresses: node.Addresses, Port: node.Port, ClientKeys: node.ClientKeys, HostKeys: node.HostKeys}}
	if others {
		nodes = append([]roster.Node{{ID: peerID, Name: "peer", Roles: []string{"client"}, ClientKeys: []string{edKey(7)}}}, nodes...)
	}
	data, err := roster.Roster{Format: roster.Format, Schema: roster.PlainSchema, FleetID: testFleetID, Version: 4, CreatedAt: now(), LoginAccount: "admin", Nodes: nodes}.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	document := load(t, home)
	root, _ := roster.ParsePublicKey(edKey(9), false)
	document.Fleet = &state.Fleet{ID: testFleetID, Roots: []state.Root{{PublicKey: root.Text, Fingerprint: root.Fingerprint, PinnedAt: timestamp}},
		Accepted: &state.Accepted{Version: 4, SHA256: hex.EncodeToString(digest[:]), Roster: string(data), Signature: fakeSignature, AcceptedAt: timestamp}}
	if extraRoot {
		second, _ := roster.ParsePublicKey(edKey(10), false)
		document.Fleet.Roots = append(document.Fleet.Roots, state.Root{PublicKey: second.Text, Fingerprint: second.Fingerprint, PinnedAt: timestamp})
	}
	if admin {
		if keyPath == "" {
			keyPath = filepath.Join(state.Directory(home), "fleet", "root_ed25519")
		}
		write(t, keyPath, "private root fixture\n")
		write(t, keyPath+".pub", root.Text+" ssh-keyflow-fleet-root\n")
		document.Fleet.RootKey = &state.RootKey{Fingerprint: root.Fingerprint, PublicPath: keyPath + ".pub", PrivatePath: keyPath}
	}
	saveFixture(t, home, document)
	return home
}

// leave runs fleet leave on home; approve answers the prompt.
func leave(t *testing.T, home string, approve, dryRun, abandon bool) (string, error) {
	t.Helper()
	options, out := applyOptions(t, home, approve)
	options.DryRun, options.AbandonFleet = dryRun, abandon
	err := app.LeaveFleet(context.Background(), options)
	return out.String(), err
}

// leftDirectories lists fleet/left-* directories.
func leftDirectories(t *testing.T, home string) []string {
	t.Helper()
	var left []string
	for _, name := range fleetEntries(t, home) {
		if strings.HasPrefix(name, "left-") {
			left = append(left, name)
		}
	}
	return left
}

func TestFleetLeaveOneNodeAdminMovesTheRootKey(t *testing.T) {
	home := leaveFixture(t, false, true, false, "")
	before := load(t, home)
	beforeBytes := read(t, statePath(home))
	private := before.Fleet.RootKey.PrivatePath

	out, err := leave(t, home, false, true, false)
	if err != nil || !strings.Contains(out, "Leave fleet "+testFleetID) || !regexp.MustCompile(`(?m)^  `+regexp.QuoteMeta(private)+` +moved$`).MatchString(out) ||
		!strings.Contains(out, "\n  Moved files go to "+filepath.Join(filepath.Dir(private), "left-"+testFleetID+"-")) ||
		!strings.HasSuffix(out, "\n\nAfterwards ssh-keyflow fleet init --login-account <name> creates a new fleet and ssh-keyflow fleet join <host[:port]> joins an existing one.\n"+
			"No SSH file is written and no other node is contacted.\nDry run: no changes made.\n") {
		t.Fatal("dry run:", err, out)
	}
	unchanged(t, home, beforeBytes, "fleet leave --dry-run")
	if left := leftDirectories(t, home); left != nil {
		t.Fatal("dry run created", left)
	}

	if out, err := leave(t, home, false, false, false); !errors.Is(err, app.ErrCancelled) {
		t.Fatal("declined leave:", err, out)
	}
	unchanged(t, home, beforeBytes, "a declined leave")

	out, err = leave(t, home, true, false, false)
	if err != nil {
		t.Fatal(err, out)
	}
	after := load(t, home)
	if after.Fleet != nil || !reflect.DeepEqual(after.Keys, before.Keys) || !reflect.DeepEqual(after.Node, before.Node) ||
		!reflect.DeepEqual(after.Creations, before.Creations) || after.Version != before.Version {
		t.Fatalf("leave changed more than the fleet: %+v", after)
	}
	if !bytes.Equal(read(t, statePath(home)+".bak"), beforeBytes) {
		t.Fatal("state.json.bak does not hold the state before leaving")
	}
	left := leftDirectories(t, home)
	if len(left) != 1 || !strings.HasPrefix(left[0], "left-"+testFleetID+"-") {
		t.Fatal("left directory:", left, fleetEntries(t, home))
	}
	moved := filepath.Join(state.Directory(home), "fleet", left[0])
	if !strings.Contains(out, "Root key files moved to "+moved) {
		t.Fatal("output does not name the moved key:", out)
	}
	for _, name := range []string{"root_ed25519", "root_ed25519.pub"} {
		if _, err := os.Lstat(filepath.Join(moved, name)); err != nil {
			t.Fatal("root key file not moved:", err)
		}
	}
	if path, _ := filepath.Glob(filepath.Join(state.Directory(home), "fleet", "root_ed25519*")); path != nil {
		t.Fatal("root key files left in place:", path)
	}
	if view, _, err := app.ShowFleet(home, 30*24*time.Hour, time.Now()); err != nil || view.Fleet != nil {
		t.Fatal("fleet show after leave:", view, err)
	}
	if view, _, err := app.ShowNode(home); err != nil || view.IsAdmin {
		t.Fatal("node show after leave:", view.IsAdmin, err)
	}

	// fleet init and fleet join get past their refusals.
	initOptions, initOut, _ := fleetOptions(home, fakeRunner{t, "OpenSSH_9.6p1"}, false)
	initOptions.DryRun = true
	if err := app.InitFleet(context.Background(), initOptions); err != nil || !strings.Contains(initOut.String(), "Create a new fleet") ||
		!strings.Contains(initOut.String(), "To join an existing fleet instead, run ssh-keyflow fleet join") {
		t.Fatal("fleet init after leave:", err, initOut)
	}
	join, _, _ := fleetOptions(home, nil, true)
	join.Input, join.MaxAge = strings.NewReader(joinCode+"\n"), 30*24*time.Hour
	if err := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: "127.0.0.1:1"}); err == nil || !strings.Contains(err.Error(), "cannot connect") {
		t.Fatal("fleet join after leave:", err)
	}

	// Nothing is left to leave: no prompt, success.
	options, again := applyOptions(t, home, false)
	options.Confirm = noPrompt(t)
	options.RequireTerminal = func() error { return errors.New("no terminal") }
	if err := app.LeaveFleet(context.Background(), options); err != nil || !strings.Contains(again.String(), "nothing to leave") {
		t.Fatal("second leave:", err, again)
	}
}

func TestFleetLeaveAbandonGuard(t *testing.T) {
	home := leaveFixture(t, true, true, false, "")
	before := read(t, statePath(home))
	for _, dryRun := range []bool{true, false} {
		_, err := leave(t, home, true, dryRun, false)
		assertRefusal(t, err, "this node is the only one that can sign fleet "+testFleetID+": roster version 4 lists other nodes and no other root is pinned; nothing was saved",
			"here: ssh-keyflow fleet root add <public-key-file> (or, to leave anyway: ssh-keyflow fleet leave --abandon-fleet)",
			"then, here: ssh-keyflow fleet export --out <dir>",
			"then, on another node, with a copy of the directory: ssh-keyflow fleet accept <dir>",
			"then, on that node: ssh-keyflow fleet root use <private-key-file>",
			"then, here: ssh-keyflow fleet leave")
		unchanged(t, home, before, "a refused leave")
		if leftDirectories(t, home) != nil {
			t.Fatal("a refused leave moved the root key")
		}
	}
	out, err := leave(t, home, true, false, true)
	if err != nil || !strings.Contains(out, "can no longer be signed") || strings.Contains(out, "fleet remove") {
		t.Fatal("--abandon-fleet:", err, out)
	}
	if load(t, home).Fleet != nil || len(leftDirectories(t, home)) != 1 {
		t.Fatal("--abandon-fleet did not leave")
	}

	// A second pinned root can still sign: no flag needed, and its holder
	// should drop this node from the roster.
	home = leaveFixture(t, true, true, true, "")
	if out, err := leave(t, home, true, false, false); err != nil || strings.Contains(out, "can no longer be signed") ||
		!strings.Contains(out, "run ssh-keyflow fleet remove laptop on a node that can still sign the fleet") ||
		strings.Count(out, "Leaving does not change the roster: run ssh-keyflow fleet remove laptop on a node that can still sign the fleet so other nodes drop this node.\n") != 2 {
		t.Fatal("admin with a second root:", err, out)
	}
	if load(t, home).Fleet != nil {
		t.Fatal("admin with a second root did not leave")
	}
}

// State validation already rejects an unparsable accepted roster, so leave
// refuses when it loads the state.
func TestFleetLeaveRefusesAnUnparsableRoster(t *testing.T) {
	home := leaveFixture(t, false, true, false, "")
	document := load(t, home)
	document.Fleet.Accepted.Roster = "{"
	digest := sha256.Sum256([]byte("{"))
	document.Fleet.Accepted.SHA256 = hex.EncodeToString(digest[:])
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	write(t, statePath(home), string(data))
	before := read(t, statePath(home))
	for _, dryRun := range []bool{true, false} {
		if out, err := leave(t, home, true, dryRun, false); err == nil || !strings.Contains(err.Error(), "accepted roster") {
			t.Fatal("unparsable roster was not refused:", err, out)
		}
		unchanged(t, home, before, "a refused leave")
		if leftDirectories(t, home) != nil {
			t.Fatal("a refused leave moved the root key")
		}
	}
}

// Both fleet init refusals for a node that pins a fleet name fleet leave.
func TestFleetInitRefusalsNameFleetLeave(t *testing.T) {
	home := leaveFixture(t, true, false, false, "")
	init := func(want string) {
		t.Helper()
		options, _, _ := fleetOptions(home, nil, true)
		if err := app.InitFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), want) ||
			!strings.Contains(err.Error(), "\nNext:\n  1. to start a new fleet, here: ssh-keyflow fleet leave\n  2. then, here: ssh-keyflow fleet init --login-account <name>") {
			t.Fatal("fleet init:", err)
		}
	}
	init("already accepted")
	document := load(t, home)
	document.Fleet.Accepted = nil
	saveFixture(t, home, document)
	init("without its root key")
}

func TestFleetLeaveMemberRemindsTheAdmin(t *testing.T) {
	home := leaveFixture(t, true, false, false, "")
	out, err := leave(t, home, true, false, false)
	if err != nil || !strings.Contains(out, "run ssh-keyflow fleet remove laptop on the admin node") || strings.Contains(out, "Moves root key") {
		t.Fatal(err, out)
	}
	if load(t, home).Fleet != nil || fleetEntries(t, home) != nil {
		t.Fatal("member leave: fleet kept or fleet/ written")
	}
}

func TestFleetLeaveRefusesWhileApplyOutputIsPresent(t *testing.T) {
	home, _ := applyFleet(t)
	write(t, authorizedKeys(home), "ssh-ed25519 AAAAbreakglass me\n")
	apply, out := applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), apply); err != nil {
		t.Fatal(err, out)
	}
	before := read(t, statePath(home))
	files := map[string][]byte{}
	for _, path := range []string{authorizedKeys(home), clientFile(home, "fleet_config"), clientFile(home, "fleet_known_hosts"), filepath.Join(home, ".ssh", "config")} {
		files[path] = read(t, path)
	}
	for _, dryRun := range []bool{true, false} {
		if out, err := leave(t, home, true, dryRun, true); err == nil || !strings.HasSuffix(err.Error(), "; nothing was saved\nNext:\n  1. here: ssh-keyflow fleet apply --remove\n  2. then, here: ssh-keyflow fleet leave") {
			t.Fatal("leave with applied files:", err, out)
		}
		unchanged(t, home, before, "a refused leave")
		for path, data := range files {
			if !bytes.Equal(read(t, path), data) {
				t.Fatal("a refused leave changed", path)
			}
		}
	}
	remove, out := applyOptions(t, home, true)
	remove.Remove = true
	if err := app.ApplyFleet(context.Background(), remove); err != nil {
		t.Fatal(err, out)
	}
	if out, err := leave(t, home, true, false, false); err != nil {
		t.Fatal("leave after fleet apply --remove:", err, out)
	}
	if load(t, home).Fleet != nil {
		t.Fatal("fleet kept")
	}
}

// A Windows administrator without elevation cannot check
// administrators_authorized_keys; leave names it in a note and proceeds,
// as fleet apply --remove reports nothing to remove there.
func TestFleetLeaveNotesAnUncheckedAdministratorFile(t *testing.T) {
	home := leaveFixture(t, false, true, false, "")
	options, out := applyOptions(t, home, true)
	options.System.Windows = true
	options.System.Account = func() (bool, bool, error) { return true, false, nil }
	if err := app.LeaveFleet(context.Background(), options); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out.String(), "Notes\n  "+filepath.Join(home, "sshd", "administrators_authorized_keys")+" was not checked") ||
		!strings.Contains(out.String(), "Left fleet "+testFleetID) || load(t, home).Fleet != nil {
		t.Fatalf("output=%s", out)
	}
}

func TestFleetLeaveNeedsATerminalToChange(t *testing.T) {
	home := leaveFixture(t, false, true, false, "")
	before := read(t, statePath(home))
	options, _ := applyOptions(t, home, true)
	options.RequireTerminal = func() error { return errors.New("this operation requires a real terminal") }
	if err := app.LeaveFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "real terminal") {
		t.Fatal(err)
	}
	unchanged(t, home, before, "a leave without a terminal")
	if leftDirectories(t, home) != nil {
		t.Fatal("a leave without a terminal moved the root key")
	}
}

func TestFleetLeaveFailedMoveSavesNothing(t *testing.T) {
	home := leaveFixture(t, false, true, false, "")
	before := read(t, statePath(home))
	key := load(t, home).Fleet.RootKey
	calls := 0
	app.SetRename(t, func(from, to string) error {
		calls++
		if calls == 2 {
			return errors.New("injected failure")
		}
		return os.Rename(from, to)
	})
	if out, err := leave(t, home, true, false, false); err == nil || !strings.Contains(err.Error(), "injected failure") || !strings.Contains(err.Error(), "nothing was saved") {
		t.Fatal(err, out)
	}
	unchanged(t, home, before, "a failed move")
	for _, path := range []string{key.PrivatePath, key.PublicPath} {
		if _, err := os.Lstat(path); err != nil {
			t.Fatal("root key file not in place after a failed move:", err)
		}
	}
	if left := leftDirectories(t, home); left != nil {
		t.Fatal("a failed move left", left)
	}
}

func TestFleetLeaveFailedSaveMovesTheKeysBack(t *testing.T) {
	home := leaveFixture(t, false, true, false, "")
	before := read(t, statePath(home))
	key := load(t, home).Fleet.RootKey
	app.FailLeaveSave(t, errors.New("injected save failure"))
	if out, err := leave(t, home, true, false, false); err == nil || !strings.Contains(err.Error(), "injected save failure") ||
		!strings.Contains(err.Error(), "moved back and nothing was saved") {
		t.Fatal(err, out)
	}
	unchanged(t, home, before, "a failed save")
	for _, path := range []string{key.PrivatePath, key.PublicPath} {
		if _, err := os.Lstat(path); err != nil {
			t.Fatal("root key file not moved back after a failed save:", err)
		}
	}
	if left := leftDirectories(t, home); left != nil {
		t.Fatal("a failed save left", left)
	}
}

// A missing root key file is reported as missing even outside fleet/.
func TestFleetLeaveReportsAMissingKeyOutsideTheFleetDirectory(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "usb", "backup_root")
	home := leaveFixture(t, false, true, false, outside)
	if err := os.Remove(outside); err != nil {
		t.Fatal(err)
	}
	out, err := leave(t, home, true, false, false)
	row := func(path, action string) bool {
		return regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(path) + ` +` + regexp.QuoteMeta(action)).MatchString(out)
	}
	if err != nil || !row(outside, "already missing; nothing to move") || row(outside, "outside") ||
		!row(outside+".pub", "outside the fleet directory; not moved") {
		t.Fatal(err, out)
	}
}

func TestFleetLeaveNamesARootKeyOutsideTheFleetDirectory(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "media", "backup_root")
	home := leaveFixture(t, false, true, false, outside)
	out, err := leave(t, home, true, false, false)
	if err != nil || !strings.Contains(out, outside+" was not moved") || strings.Contains(out, "Root key files moved") {
		t.Fatal(err, out)
	}
	for _, path := range []string{outside, outside + ".pub"} {
		if _, err := os.Lstat(path); err != nil {
			t.Fatal("a root key outside fleet/ was moved:", err)
		}
	}
	if load(t, home).Fleet != nil || leftDirectories(t, home) != nil {
		t.Fatal("unexpected state after leave")
	}
}

// With native ssh-keygen: init by mistake, leave, init a new fleet.
func TestFleetLeaveAfterAMistakenInit(t *testing.T) {
	home := tempHome(t)
	adminNode(t, home)
	runner := newKeygenRunner(t, always("fleet-pass-1"))
	options, out, _ := fleetOptions(home, runner, true)
	if err := app.InitFleet(context.Background(), options); err != nil {
		t.Fatal(err, out)
	}
	first := load(t, home).Fleet.ID
	if out, err := leave(t, home, true, false, false); err != nil {
		t.Fatal(err, out)
	}
	options, out, _ = fleetOptions(home, runner, true)
	if err := app.InitFleet(context.Background(), options); err != nil {
		t.Fatal("init after leave:", err, out)
	}
	if fleet := load(t, home).Fleet; fleet == nil || fleet.ID == first || fleet.Accepted == nil {
		t.Fatalf("no new fleet after leave: %+v", fleet)
	}
	if left := leftDirectories(t, home); len(left) != 1 || !strings.Contains(left[0], first) {
		t.Fatal("the first fleet's root key was not kept:", left)
	}
}
