package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/state"
)

func updateNode(t *testing.T, home string, update app.NodeUpdate, approve bool) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := app.UpdateNode(app.NodeUpdateOptions{Home: home, Output: &out, Update: update,
		Confirm: func(string) (bool, error) { return approve, nil }})
	return out.String(), err
}

func strPtr(value string) *string       { return &value }
func listPtr(value ...string) *[]string { return &value }
func intPtr(value int) *int             { return &value }

func stateFile(t *testing.T, home string) []byte {
	t.Helper()
	return read(t, filepath.Join(state.Directory(home), "state.json"))
}

// ed25519Line is a valid ssh-ed25519 public key whose 32 key bytes are all fill.
func ed25519Line(fill byte) string {
	var blob []byte
	blob = binary.BigEndian.AppendUint32(blob, 11)
	blob = append(blob, "ssh-ed25519"...)
	blob = binary.BigEndian.AppendUint32(blob, 32)
	blob = append(blob, bytes.Repeat([]byte{fill}, 32)...)
	return "ssh-ed25519 " + base64.StdEncoding.EncodeToString(blob)
}

func TestNodeUpdateAddsRemoteRoleKeepingTheRest(t *testing.T) {
	home := tempHome(t)
	key := imported(t, home, "laptop-key", publicKey)
	_, dir := sshdFixture(t, home)
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"client"}, Key: key.Name}, true); err != nil {
		t.Fatal(err)
	}
	before := load(t, home).Node
	out, err := updateNode(t, home, app.NodeUpdate{Roles: listPtr("client", "remote"), Addresses: listPtr("desk.lan"), SSHDir: dir}, true)
	if err != nil {
		t.Fatal(out, err)
	}
	wantFields(t, out, "Roles", "client -> client,remote\n", "Addresses", "(none) -> desk.lan\n", "Port", "(none) -> 22\n",
		"Host keys", "old  (none)\n                 new  ssh-ed25519 "+fingerprintOf(t, hostKeyFixture)+"\n", "Name", "desk\n")
	for _, want := range []string{"Update this machine's node description " + before.ID,
		"Only state.json changes", "Node description " + before.ID + " updated."} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "Name:") || strings.Contains(out, "Client key:") {
		t.Fatalf("unchanged fields in the plan\n%s", out)
	}
	// Outside a fleet there is no roster reminder: the output ends with the
	// saved line, and neither reminder appears anywhere.
	if !strings.HasSuffix(out, "Node description "+before.ID+" updated.\n") ||
		strings.Contains(out, "The roster is not changed.") || strings.Contains(out, "fleet sign") ||
		strings.Contains(out, "fleet approve") || strings.Contains(out, "fleet join") || strings.Contains(out, "node export") {
		t.Fatalf("roster reminder outside a fleet\n%s", out)
	}
	node := load(t, home).Node
	if node.ID != before.ID || node.UpdatedAt == before.UpdatedAt || node.Name != "desk" || node.ClientKeyIDs[0] != key.ID ||
		strings.Join(node.Roles, ",") != "client,remote" || node.Addresses[0] != "desk.lan" || node.HostKeys[0] != hostKeyFixture ||
		node.SSHDConfig != filepath.Join(dir, "sshd_config") {
		t.Fatalf("unexpected node %+v", node)
	}
	if load(t, home).Version != state.Version {
		t.Fatal("schema changed")
	}
}

func TestNodeUpdateKeepsOmittedFieldsAndClearsGivenOnes(t *testing.T) {
	home := tempHome(t)
	_, dir := sshdFixture(t, home)
	custom := filepath.Join(home, "custom", "sshd_config")
	write(t, custom, "HostKey "+filepath.Join(dir, "ssh_host_ed25519_key")+"\n")
	if _, err := setNode(t, home, app.NodeRequest{Name: "vps", Roles: []string{"remote"}, Addresses: []string{"vps.lan"},
		Port: 2222, LoginAccount: "deploy", SSHDConfig: custom, SSHDir: dir}, true); err != nil {
		t.Fatal(err)
	}
	if out, err := updateNode(t, home, app.NodeUpdate{Addresses: listPtr("vps.example", "192.0.2.1"), SSHDir: dir}, true); err != nil ||
		!hasField(out, "Addresses", "vps.lan -> 192.0.2.1, vps.example\n") || !hasField(out, "Port", "2222\n") {
		t.Fatal(out, err)
	}
	node := load(t, home).Node
	if node.Port != 2222 || node.LoginAccount != "deploy" || node.SSHDConfig != custom || strings.Join(node.Addresses, ",") != "192.0.2.1,vps.example" {
		t.Fatalf("omitted fields not kept %+v", node)
	}
	out, err := updateNode(t, home, app.NodeUpdate{LoginAccount: strPtr(""), SSHDConfig: strPtr(""), Port: intPtr(22), SSHDir: dir}, true)
	if err != nil || !hasField(out, "Port", "2222 -> 22\n") || !hasField(out, "Login account", "deploy -> (the fleet's common account)\n") ||
		!hasField(out, "Addresses", "192.0.2.1, vps.example\n") {
		t.Fatal(out, err)
	}
	node = load(t, home).Node
	if node.Port != 0 || node.LoginAccount != "" || node.SSHDConfig != filepath.Join(dir, "sshd_config") || len(node.Addresses) != 2 {
		t.Fatalf("fields not cleared %+v", node)
	}
	// The stored default path stays the default: an update that changes
	// nothing else is unchanged, even though the path is now stored.
	if out, err := updateNode(t, home, app.NodeUpdate{Name: strPtr("vps"), SSHDir: dir}, true); err != nil || out != "The node description is unchanged; nothing to save.\n" {
		t.Fatal(out, err)
	}
}

// twoKeyNode is a client and remote node with two saved client keys, which
// the CLI never writes. It returns the keys in ID order.
func twoKeyNode(t *testing.T) (home, dir string, first, second state.Key) {
	t.Helper()
	home = tempHome(t)
	first = imported(t, home, "main", publicKey)
	second = imported(t, home, "backup", otherPublicKey)
	if second.ID < first.ID {
		first, second = second, first
	}
	_, dir = sshdFixture(t, home)
	if out, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"client", "remote"}, Key: first.ID,
		Addresses: []string{"desk.lan"}, SSHDir: dir}, true); err != nil {
		t.Fatal(out, err)
	}
	document := load(t, home)
	document.Node.ClientKeyIDs = []string{first.ID, second.ID}
	saveFixture(t, home, document)
	return home, dir, first, second
}

func TestNodeUpdateKeepsEverySavedClientKey(t *testing.T) {
	for name, test := range map[string]struct {
		update app.NodeUpdate
		keeps  bool
	}{
		"port":            {app.NodeUpdate{Port: intPtr(2200)}, true},
		"removing remote": {app.NodeUpdate{Roles: listPtr("client")}, true},
		"removing client": {app.NodeUpdate{Roles: listPtr("remote")}, false},
	} {
		t.Run(name, func(t *testing.T) {
			home, dir, first, second := twoKeyNode(t)
			test.update.SSHDir = dir
			var want []string
			if test.keeps {
				want = []string{first.ID, second.ID}
			}
			before := stateFile(t, home)
			dry := test.update
			dry.DryRun = true
			out, err := updateNode(t, home, dry, false)
			if err != nil || !strings.Contains(out, "Dry run: no changes made.") || !bytes.Equal(before, stateFile(t, home)) {
				t.Fatal(out, err)
			}
			if changed := hasField(out, "Client keys", "old  "); changed == test.keeps {
				t.Errorf("key change in the plan: %v\n%s", changed, out)
			}
			if out, err := updateNode(t, home, test.update, true); err != nil {
				t.Fatal(out, err)
			}
			if got := load(t, home).Node.ClientKeyIDs; !slices.Equal(got, want) {
				t.Fatalf("saved keys %v, want %v", got, want)
			}
		})
	}
}

func TestNodeUpdateWithTwoKeysAndNoChange(t *testing.T) {
	home, dir, _, _ := twoKeyNode(t)
	before := stateFile(t, home)
	var out bytes.Buffer
	err := app.UpdateNode(app.NodeUpdateOptions{Home: home, Output: &out, Update: app.NodeUpdate{Name: strPtr("desk"), SSHDir: dir}, Confirm: noPrompt(t)})
	if err != nil || out.String() != "The node description is unchanged; nothing to save.\n" || !bytes.Equal(before, stateFile(t, home)) {
		t.Fatal(out.String(), err)
	}
}

// --key replaces the whole list, whichever key it names.
func TestNodeUpdateKeyReplacesEverySavedKey(t *testing.T) {
	for _, pick := range []int{0, 1} {
		home, dir, first, second := twoKeyNode(t)
		key := []state.Key{first, second}[pick]
		if out, err := updateNode(t, home, app.NodeUpdate{Key: strPtr(key.Name), SSHDir: dir}, true); err != nil || !hasField(out, "Client keys", "old  ") {
			t.Fatal(out, err)
		}
		if got := load(t, home).Node.ClientKeyIDs; !slices.Equal(got, []string{key.ID}) {
			t.Fatalf("saved keys %v, want %s", got, key.ID)
		}
		// Naming the only saved key changes nothing.
		if out, err := updateNode(t, home, app.NodeUpdate{Key: strPtr(key.Name), SSHDir: dir}, true); err != nil || out != "The node description is unchanged; nothing to save.\n" {
			t.Fatal(out, err)
		}
	}
}

// An unusable key blocks an update that would keep it, and no other.
func TestNodeUpdateWithAnUnusableSavedKey(t *testing.T) {
	for _, broken := range []int{0, 1} {
		for _, part := range []string{"public", "private"} {
			t.Run(fmt.Sprintf("key %d %s", broken+1, part), func(t *testing.T) {
				home, dir, first, second := twoKeyNode(t)
				bad, good := first, second
				if broken == 1 {
					bad, good = second, first
				}
				path := bad.PublicPath
				if part == "private" {
					path = bad.PrivatePath
				}
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				before := stateFile(t, home)
				for _, dryRun := range []bool{true, false} {
					out, err := updateNode(t, home, app.NodeUpdate{Port: intPtr(2200), DryRun: dryRun, SSHDir: dir}, true)
					if out != "" || !bytes.Equal(before, stateFile(t, home)) {
						t.Fatal("an unusable kept key did not stop the update:", out)
					}
					assertRefusalSteps(t, err,
						"to keep the saved client keys, here: restore this key's files, then rerun the same command",
						"or, to replace all of them with another usable managed key, here: rerun the same command with --key <key>")
					if !strings.Contains(err.Error(), bad.ID) {
						t.Fatal("the error does not name the key:", err)
					}
				}
				document := load(t, home)
				if out, err := updateNode(t, home, app.NodeUpdate{Key: strPtr(good.Name), SSHDir: dir}, true); err != nil {
					t.Fatal(out, err)
				}
				if got := load(t, home).Node.ClientKeyIDs; !slices.Equal(got, []string{good.ID}) {
					t.Fatalf("saved keys %v, want %s", got, good.ID)
				}
				saveFixture(t, home, document)
				if out, err := updateNode(t, home, app.NodeUpdate{Roles: listPtr("remote"), SSHDir: dir}, true); err != nil {
					t.Fatal(out, err)
				}
				if got := load(t, home).Node.ClientKeyIDs; got != nil {
					t.Fatalf("saved keys %v, want none", got)
				}
			})
		}
	}
}

func TestNodeUpdateRereadsHostKeysWithoutRemoteChanges(t *testing.T) {
	home := tempHome(t)
	config, dir := sshdFixture(t, home)
	if _, err := setNode(t, home, app.NodeRequest{Name: "vps", Roles: []string{"remote"}, Addresses: []string{"vps.lan"}, SSHDir: dir}, true); err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(dir, "ssh_host_second_key")
	write(t, second+".pub", ed25519Line(4)+" root@host\n")
	write(t, config, "HostKey "+filepath.Join(dir, "ssh_host_ed25519_key")+"\nHostKey "+second+"\n")
	out, err := updateNode(t, home, app.NodeUpdate{Name: strPtr("vps"), SSHDir: dir}, true)
	if err != nil || !hasField(out, "Host keys", "old  ssh-ed25519 "+fingerprintOf(t, hostKeyFixture)+"\n") ||
		!strings.Contains(out, "\n                 new  ssh-ed25519 ") || !strings.Contains(out, "\n                      ssh-ed25519 ") ||
		!hasField(out, "Name", "vps\n") {
		t.Fatal(out, err)
	}
	if keys := load(t, home).Node.HostKeys; len(keys) != 2 || !strings.Contains(strings.Join(keys, "\n"), ed25519Line(4)) {
		t.Fatalf("host keys not re-read %v", keys)
	}
}

func TestNodeUpdateDroppingARoleDropsItsFields(t *testing.T) {
	home := tempHome(t)
	key := imported(t, home, "laptop-key", publicKey)
	config, dir := sshdFixture(t, home)
	full := app.NodeRequest{Name: "desk", Roles: []string{"client", "remote"}, Key: key.ID, Addresses: []string{"desk.lan"},
		Port: 2222, LoginAccount: "deploy", SSHDConfig: config, SSHDir: dir}
	if _, err := setNode(t, home, full, true); err != nil {
		t.Fatal(err)
	}
	if out, err := updateNode(t, home, app.NodeUpdate{Roles: listPtr("client"), SSHDir: dir}, true); err != nil {
		t.Fatal(out, err)
	}
	if node := load(t, home).Node; node.ClientKeyIDs[0] != key.ID || node.Addresses != nil || node.Port != 0 ||
		node.LoginAccount != "" || node.SSHDConfig != "" || node.HostKeys != nil {
		t.Fatalf("remote fields kept %+v", node)
	}
	if _, err := setNode(t, home, full, true); err != nil {
		t.Fatal(err)
	}
	if out, err := updateNode(t, home, app.NodeUpdate{Roles: listPtr("remote"), SSHDir: dir}, true); err != nil || !hasField(out, "Client keys", "old  \"laptop-key\"") || !strings.Contains(out, "\n                 new  (none)\n") {
		t.Fatal(out, err)
	}
	if node := load(t, home).Node; node.ClientKeyIDs != nil || node.Port != 2222 || node.LoginAccount != "deploy" || node.HostKeys[0] != hostKeyFixture {
		t.Fatalf("client key kept or remote fields lost %+v", node)
	}
}

func TestNodeUpdateRefusesInvalidInputAndMergesBeforeThePrompt(t *testing.T) {
	home := tempHome(t)
	key := imported(t, home, "laptop-key", publicKey)
	_, dir := sshdFixture(t, home)
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"client"}, Key: key.ID}, true); err != nil {
		t.Fatal(err)
	}
	before := stateFile(t, home)
	for name, example := range map[string]struct {
		update app.NodeUpdate
		want   string
	}{
		"no flag":                     {app.NodeUpdate{DryRun: true}, "at least one"},
		"empty name":                  {app.NodeUpdate{Name: strPtr("")}, "--name"},
		"empty roles":                 {app.NodeUpdate{Roles: listPtr("")}, "--roles"},
		"empty key":                   {app.NodeUpdate{Key: strPtr("")}, "--key"},
		"empty addresses":             {app.NodeUpdate{Addresses: listPtr("")}, "--addresses"},
		"port zero":                   {app.NodeUpdate{Port: intPtr(0)}, "--port"},
		"mistyped role":               {app.NodeUpdate{Roles: listPtr("client", "Remote"), Port: intPtr(2222)}, "--roles"},
		"remote without addresses":    {app.NodeUpdate{Roles: listPtr("client", "remote")}, "--addresses"},
		"addresses without remote":    {app.NodeUpdate{Roles: listPtr("client"), Addresses: listPtr("desk.lan")}, "need the remote role"},
		"remote only, client key":     {app.NodeUpdate{Roles: listPtr("remote"), Key: strPtr(key.ID), Addresses: listPtr("a.lan")}, "--key"},
		"remote flag without remote":  {app.NodeUpdate{Port: intPtr(2222)}, "need the remote role"},
		"account without remote role": {app.NodeUpdate{LoginAccount: strPtr("")}, "need the remote role"},
		"bad name":                    {app.NodeUpdate{Name: strPtr("Desk")}, "--name"},
		"missing key":                 {app.NodeUpdate{Key: strPtr("absent")}, "absent"},
	} {
		t.Run(name, func(t *testing.T) {
			example.update.SSHDir = dir
			if out, err := updateNode(t, home, example.update, true); !errors.Is(err, app.ErrInvalidInput) || !strings.Contains(err.Error(), example.want) || out != "" {
				t.Fatal(out, err)
			}
			if !bytes.Equal(before, stateFile(t, home)) {
				t.Fatal("refused update changed state")
			}
		})
	}
	// Dropping the only client key and asking for client again needs --key.
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"remote"}, Addresses: []string{"desk.lan"}, SSHDir: dir}, true); err != nil {
		t.Fatal(err)
	}
	before = stateFile(t, home)
	if _, err := updateNode(t, home, app.NodeUpdate{Roles: listPtr("client", "remote"), SSHDir: dir}, true); !errors.Is(err, app.ErrInvalidInput) || !strings.Contains(err.Error(), "--key") {
		t.Fatal("client without a key was accepted", err)
	}
	if !bytes.Equal(before, stateFile(t, home)) {
		t.Fatal("refused update changed state")
	}
}

func TestNodeUpdateWithoutDescriptionPointsToNodeSet(t *testing.T) {
	home := tempHome(t)
	for _, dryRun := range []bool{false, true} {
		out, err := updateNode(t, home, app.NodeUpdate{Name: strPtr("desk"), DryRun: dryRun}, true)
		if err == nil || errors.Is(err, app.ErrInvalidInput) || !strings.Contains(err.Error(), "node set") || out != "" {
			t.Fatal(out, err)
		}
	}
	if _, err := os.Stat(state.Directory(home)); !os.IsNotExist(err) {
		t.Fatal("update created storage", err)
	}
}

func TestNodeUpdateUnchangedDryRunNoTerminalAndCancel(t *testing.T) {
	home := tempHome(t)
	key := imported(t, home, "laptop-key", publicKey)
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"client"}, Key: key.ID}, true); err != nil {
		t.Fatal(err)
	}
	before := stateFile(t, home)
	noTerminal := errors.New("no terminal")
	run := func(update app.NodeUpdate, terminal bool) (string, error) {
		var out bytes.Buffer
		options := app.NodeUpdateOptions{Home: home, Output: &out, Update: update,
			Confirm: func(string) (bool, error) { return false, nil }}
		if !terminal {
			options.RequireTerminal = func() error { return noTerminal }
		}
		err := app.UpdateNode(options)
		return out.String(), err
	}
	// Same values, given by name instead of id: nothing changes, no prompt, no terminal.
	if out, err := run(app.NodeUpdate{Name: strPtr("desk"), Key: strPtr(key.Name)}, false); err != nil || out != "The node description is unchanged; nothing to save.\n" {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: strPtr("desk"), DryRun: true}, false); err != nil ||
		out != "The node description is unchanged; nothing to save.\nDry run: no changes made.\n" {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: strPtr("laptop"), DryRun: true}, false); err != nil ||
		!hasField(out, "Name", "desk -> laptop\n") || !strings.Contains(out, "Dry run: no changes made.") || strings.Contains(out, "Type yes") {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: strPtr("laptop")}, false); !errors.Is(err, noTerminal) || out != "" {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: strPtr("laptop")}, true); !errors.Is(err, app.ErrCancelled) || !strings.Contains(out, "Type yes") {
		t.Fatal(out, err)
	}
	if !bytes.Equal(before, stateFile(t, home)) {
		t.Fatal("unchanged, dry run, no terminal or cancelled update changed state")
	}
}

// The no-fleet case is in TestNodeUpdateAddsRemoteRoleKeepingTheRest.
func TestNodeUpdateRosterReminderFollowsTheNodeType(t *testing.T) {
	admin := tempHome(t)
	adminNode(t, admin)
	options, out, _ := fleetOptions(admin, newKeygenRunner(t, always("fleet-pass-1")), true)
	if err := app.InitFleet(context.Background(), options); err != nil {
		t.Fatal(err, out)
	}
	text, err := updateNode(t, admin, app.NodeUpdate{Name: strPtr("laptop2")}, true)
	if err != nil || !strings.Contains(text, "The roster is not changed.\nNext:\n  1. here: ssh-keyflow fleet sign\n") || !strings.Contains(text, "fleet apply") ||
		strings.Contains(text, "fleet approve") || strings.Contains(text, "node export") {
		t.Fatal(text, err)
	}

	member := memberHome(t, "desk", otherPublicKey)
	accept, out, _ := acceptOptions(t, member, rosterDir(t, newSigner(t), testRoster(t, 1, now())), true)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, out)
	}
	text, err = updateNode(t, member, app.NodeUpdate{Name: strPtr("desk2")}, true)
	if err != nil || !strings.Contains(text, "The roster is not changed. Other nodes see the change after accepting the new roster and running fleet apply. With fleet join, both nodes need v0.17.0 or later.\nNext:\n"+
		"  1. on the admin node: ssh-keyflow fleet approve\n  2. then, here: ssh-keyflow fleet join <host[:port]>\n"+
		"  3. or, without fleet approve, here: ssh-keyflow node export --out <dir>\n"+
		"  4. then, on the admin node, with a copy of the directory: ssh-keyflow fleet add <dir>\n"+
		"  5. then, either way, on the admin node: ssh-keyflow fleet export --out <dir>\n"+
		"  6. then, on the nodes without the new version: ssh-keyflow fleet accept <dir> (or ssh-keyflow fleet sync <url>)\n"+
		"  7. then, on every node: ssh-keyflow fleet apply\n") ||
		strings.Contains(text, "fleet sign") {
		t.Fatal(text, err)
	}
}
