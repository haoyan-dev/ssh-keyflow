package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/sshfiles"
	"ssh-keyflow/internal/state"
)

const (
	serverID = "node-ffffffffffffffffffffffffffffffff"
	peerID   = "node-00000000000000000000000000000001"
)

// edKey is an Ed25519 public key text built from seed.
func edKey(seed byte) string {
	var blob bytes.Buffer
	for _, part := range [][]byte{[]byte("ssh-ed25519"), bytes.Repeat([]byte{seed}, 32)} {
		binary.Write(&blob, binary.BigEndian, uint32(len(part)))
		blob.Write(part)
	}
	return "ssh-ed25519 " + base64.StdEncoding.EncodeToString(blob.Bytes())
}

var fakeSignature = "-----BEGIN SSH SIGNATURE-----\n" + base64.StdEncoding.EncodeToString([]byte("SSHSIG\x00\x00\x00\x01")) + "\n-----END SSH SIGNATURE-----\n"

// applyFleet sets the admin node (client and remote "laptop") and accepts a
// roster holding it, a client-only peer and a remote-only server. selfRoles
// overrides this node's roles in the roster.
func applyFleet(t *testing.T, selfRoles ...string) (home string, self roster.Node) {
	t.Helper()
	home = tempHome(t)
	adminNode(t, home)
	acceptRoster(t, home, 1, selfRoles...)
	view, _, err := app.ShowNode(home)
	if err != nil {
		t.Fatal(err)
	}
	return home, roster.Node{ID: view.Node.ID, Name: view.Node.Name, ClientKeys: view.Node.ClientKeys}
}

func acceptRoster(t *testing.T, home string, version int64, selfRoles ...string) {
	t.Helper()
	view, _, err := app.ShowNode(home)
	if err != nil {
		t.Fatal(err)
	}
	node := view.Node
	self := roster.Node{ID: node.ID, Name: node.Name, Roles: node.Roles, Addresses: node.Addresses, Port: node.Port, ClientKeys: node.ClientKeys, HostKeys: node.HostKeys}
	if len(selfRoles) > 0 {
		self.Roles = selfRoles
		if !strings.Contains(strings.Join(selfRoles, ","), "remote") {
			self.Addresses, self.Port, self.HostKeys = nil, 0, nil
		}
		if !strings.Contains(strings.Join(selfRoles, ","), "client") {
			self.ClientKeys = nil
		}
	}
	nodes := []roster.Node{
		{ID: peerID, Name: "peer", Roles: []string{"client"}, ClientKeys: []string{edKey(7)}},
		self,
		{ID: serverID, Name: "server", Roles: []string{"remote"}, LoginAccount: "ops", Addresses: []string{"10.0.0.5"}, Port: 2222, HostKeys: []string{edKey(8)}},
	}
	data, err := roster.Roster{Format: roster.Format, Schema: roster.PlainSchema, FleetID: testFleetID, Version: version, CreatedAt: now(), LoginAccount: "admin", Nodes: nodes}.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	document := load(t, home)
	root := edKey(9)
	parsed, _ := roster.ParsePublicKey(root, false)
	digest := sha256.Sum256(data)
	document.Fleet = &state.Fleet{ID: testFleetID, Roots: []state.Root{{PublicKey: root, Fingerprint: parsed.Fingerprint, PinnedAt: timestamp}},
		Accepted: &state.Accepted{Version: version, SHA256: hex.EncodeToString(digest[:]), Roster: string(data), Signature: fakeSignature, AcceptedAt: timestamp}}
	saveFixture(t, home, document)
}

func applyOptions(t *testing.T, home string, approve bool) (app.FleetOptions, *bytes.Buffer) {
	options, out, _ := fleetOptions(home, nil, approve)
	options.System = &app.ApplySystem{CurrentUser: func() (string, error) { return "admin", nil }, SSHDDirectory: filepath.Join(home, "sshd")}
	return options, out
}

func authorizedKeys(home string) string { return filepath.Join(home, ".ssh", "authorized_keys") }

func clientFile(home, name string) string { return filepath.Join(state.Directory(home), name) }

func TestFleetApplyWritesAllFilesAndSettles(t *testing.T) {
	home, self := applyFleet(t)
	write(t, authorizedKeys(home), "ssh-ed25519 AAAAbreakglass me\n")
	write(t, filepath.Join(home, ".ssh", "config"), "Host *\n  ServerAliveInterval 30\n")

	options, out := applyOptions(t, home, false)
	options.DryRun = true
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "+ "+edKey(7)+" ssh-keyflow:peer") || !strings.Contains(out.String(), "Dry run: no changes made.") {
		t.Fatal(out.String())
	}
	if string(read(t, authorizedKeys(home))) != "ssh-ed25519 AAAAbreakglass me\n" {
		t.Fatal("dry run wrote")
	}
	if _, err := os.Lstat(clientFile(home, "fleet_config")); !os.IsNotExist(err) {
		t.Fatal("dry run wrote fleet_config")
	}

	options, out = applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err, out.String())
	}
	keys := string(read(t, authorizedKeys(home)))
	if !strings.HasPrefix(keys, "ssh-ed25519 AAAAbreakglass me\n# BEGIN ssh-keyflow fleet "+testFleetID+" roster 1 ") ||
		!strings.Contains(keys, edKey(7)+" ssh-keyflow:peer\n") || strings.Contains(keys, self.ClientKeys[0]) {
		t.Fatalf("authorized_keys:\n%s", keys)
	}
	if string(read(t, authorizedKeys(home)+sshfiles.BackupSuffix)) != "ssh-ed25519 AAAAbreakglass me\n" {
		t.Fatal("no backup")
	}
	config := string(read(t, clientFile(home, "fleet_config")))
	for _, want := range []string{"Host server\n", "  HostName 10.0.0.5\n", "  Port 2222\n", "  User ops\n", "  HostKeyAlias " + serverID + "\n",
		"  UserKnownHostsFile ~/.ssh/ssh-keyflow/fleet_known_hosts\n", "  StrictHostKeyChecking yes\n", "  IdentityFile ~/laptop\n", "  IdentitiesOnly yes\n"} {
		if !strings.Contains(config, want) {
			t.Fatalf("fleet_config lacks %q:\n%s", want, config)
		}
	}
	if strings.Contains(config, "Host laptop") || strings.Contains(config, "Host peer") {
		t.Fatalf("fleet_config aliases this node or a client:\n%s", config)
	}
	known := string(read(t, clientFile(home, "fleet_known_hosts")))
	if !strings.Contains(known, serverID+" "+edKey(8)+"\n") || strings.Count(known, "\n") != 2 {
		t.Fatalf("fleet_known_hosts:\n%s", known)
	}
	if got := string(read(t, filepath.Join(home, ".ssh", "config"))); got != sshfiles.IncludeMarker+"\n"+sshfiles.IncludeLine+"\nHost *\n  ServerAliveInterval 30\n" {
		t.Fatalf("~/.ssh/config:\n%s", got)
	}
	for _, path := range []string{"known_hosts", "config"} {
		if _, err := os.Lstat(clientFile(home, path)); !os.IsNotExist(err) {
			t.Fatalf("wrote v0.10.0 file %s", path)
		}
	}

	// A second apply has nothing to do and asks nothing.
	options, out = applyOptions(t, home, false)
	options.Confirm = noPrompt(t)
	if err := app.ApplyFleet(context.Background(), options); err != nil || !strings.Contains(out.String(), "nothing to do") {
		t.Fatal(err, out.String())
	}

	// A new roster version replaces the block in place.
	write(t, authorizedKeys(home), string(read(t, authorizedKeys(home)))+"later key\n")
	acceptRoster(t, home, 2)
	options, _ = applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	keys = string(read(t, authorizedKeys(home)))
	if !strings.Contains(keys, " roster 2 ") || !strings.HasSuffix(keys, "later key\n") || strings.Count(keys, "# BEGIN") != 1 {
		t.Fatalf("authorized_keys:\n%s", keys)
	}
}

func TestFleetApplyRefusesAndChangesNothing(t *testing.T) {
	home, _ := applyFleet(t)
	snapshot := func() string {
		var all strings.Builder
		filepath.WalkDir(home, func(path string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && !strings.HasSuffix(path, "state.lock") {
				data, _ := os.ReadFile(path)
				all.WriteString(path + "\x00" + string(data) + "\x00")
			}
			return nil
		})
		return all.String()
	}
	try := func(name string, change func(*app.FleetOptions), want string) {
		t.Helper()
		before := snapshot()
		options, out := applyOptions(t, home, true)
		change(&options)
		err := app.ApplyFleet(context.Background(), options)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v %s", name, err, out.String())
		}
		if snapshot() != before {
			t.Fatalf("%s changed files", name)
		}
	}
	// No key outside the block: the break-glass rule.
	try("break-glass", func(*app.FleetOptions) {}, "refused: "+authorizedKeys(home)+" has no key outside the managed block, so a broken block could lock this account out\nNext:\n"+
		"  1. here: add a break-glass key there first, for example the output of ssh-keyflow keys public --key <name> on another machine (or, to write the block anyway: ssh-keyflow fleet apply --no-break-glass)")
	write(t, authorizedKeys(home), "ssh-ed25519 AAAAbreakglass me\n")
	try("wrong account", func(options *app.FleetOptions) {
		options.System.CurrentUser = func() (string, error) { return "mallory", nil }
	}, "but it runs as mallory\nNext:\n  1. as admin: ssh-keyflow fleet apply")
	try("unelevated Windows admin", func(options *app.FleetOptions) {
		options.System.Windows = true
		options.System.Account = func() (bool, bool, error) { return true, false, nil }
	}, "elevated terminal")
	write(t, clientFile(home, "fleet_config"), "Host mine\n")
	try("foreign fleet_config", func(*app.FleetOptions) {}, "requires review: "+clientFile(home, "fleet_config")+" exists without an ssh-keyflow header\nNext:\n  1. here: move it away so fleet apply can own it")
	write(t, clientFile(home, "fleet_config"), string(sshfiles.RenderOwned("fleet-"+strings.Repeat("ab", 16), 1, []string{"Host other"})))
	try("another fleet's fleet_config", func(*app.FleetOptions) {}, "belongs to fleet fleet-"+strings.Repeat("ab", 16)+"\nNext:\n  1. here: ssh-keyflow fleet apply --remove (or remove it by hand)")
	os.Remove(clientFile(home, "fleet_config"))

	// An edited block needs --overwrite-edited.
	options, _ := applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	write(t, authorizedKeys(home), strings.Replace(string(read(t, authorizedKeys(home))), "ssh-keyflow:peer", "ssh-keyflow:intruder", 1))
	acceptRoster(t, home, 2)
	try("edited block", func(*app.FleetOptions) {}, "--overwrite-edited")
	options, _ = applyOptions(t, home, true)
	options.OverwriteEdited = true
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(read(t, authorizedKeys(home))), "intruder") {
		t.Fatal("edited block kept")
	}
}

func TestFleetApplyNoBreakGlassAndAdminFile(t *testing.T) {
	home, _ := applyFleet(t)
	options, _ := applyOptions(t, home, true)
	options.NoBreakGlass = true
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(read(t, authorizedKeys(home))), "# BEGIN ssh-keyflow") {
		t.Fatal("block not written")
	}
	// An elevated Windows administrator writes administrators_authorized_keys.
	// On real Windows that sets the Administrators owner, which needs elevation.
	if _, elevated, _ := sshfiles.Account(); runtime.GOOS == "windows" && !elevated {
		t.Skip("the administrators_authorized_keys ACL needs an elevated process (Windows CI runs elevated)")
	}
	admin := filepath.Join(home, "sshd", "administrators_authorized_keys")
	write(t, admin, "ssh-ed25519 AAAAbreakglass admin\r\n")
	options, _ = applyOptions(t, home, true)
	options.System.Windows = true
	options.System.CurrentUser = func() (string, error) { return `HOST\Admin`, nil }
	options.System.Account = func() (bool, bool, error) { return true, true, nil }
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	data := string(read(t, admin))
	if !strings.HasPrefix(data, "ssh-ed25519 AAAAbreakglass admin\r\n# BEGIN ssh-keyflow") || !strings.HasSuffix(data, "\r\n") {
		t.Fatalf("admin file:\n%q", data)
	}
}

func TestFleetApplyRemoveAndDroppedRoles(t *testing.T) {
	home, _ := applyFleet(t)
	original := "ssh-ed25519 AAAAbreakglass me\nno final newline"
	write(t, authorizedKeys(home), original)
	userConfig := "Host x\n"
	write(t, filepath.Join(home, ".ssh", "config"), userConfig)
	options, out := applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "(no line ending)") {
		t.Fatalf("added line ending not shown:\n%s", out.String())
	}

	// Dropping the client role removes the client files and the Include, and
	// keeps the remote block.
	acceptRoster(t, home, 2, "remote")
	options, _ = applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if string(read(t, filepath.Join(home, ".ssh", "config"))) != userConfig {
		t.Fatal("Include kept")
	}
	if _, err := os.Lstat(clientFile(home, "fleet_config")); !os.IsNotExist(err) {
		t.Fatal("fleet_config kept")
	}
	if !strings.Contains(string(read(t, authorizedKeys(home))), "# BEGIN") {
		t.Fatal("block removed")
	}

	// --remove needs no roster and restores the outside lines.
	options, _ = applyOptions(t, home, true)
	options.Remove = true
	if err := app.ApplyFleet(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if got := string(read(t, authorizedKeys(home))); got != original+"\n" {
		t.Fatalf("authorized_keys after remove: %q", got)
	}
	options, out = applyOptions(t, home, false)
	options.Remove, options.Confirm = true, noPrompt(t)
	if err := app.ApplyFleet(context.Background(), options); err != nil || !strings.Contains(out.String(), "nothing to remove") {
		t.Fatal(err, out.String())
	}
}

func TestFleetApplyNeedsThisNodeInTheRoster(t *testing.T) {
	home := tempHome(t)
	adminNode(t, home)
	options, _ := applyOptions(t, home, true)
	if err := app.ApplyFleet(context.Background(), options); err == nil || err.Error() != "no accepted roster\nNext:\n  1. to start a fleet, here: ssh-keyflow fleet init --login-account <name>\n"+
		"  2. or, to join a fleet, on its admin node: ssh-keyflow fleet approve\n  3. then, here: ssh-keyflow fleet join <host[:port]>\n"+
		"  4. or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>\n"+
		"  5. then, once this node has accepted a roster, here: ssh-keyflow fleet apply" {
		t.Fatal(err)
	}
	acceptRoster(t, home, 1)
	document := load(t, home)
	document.Node.ID = "node-" + strings.Repeat("12", 16)
	saveFixture(t, home, document)
	if err := app.ApplyFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "is not in roster version 1") {
		t.Fatal(err)
	}
}

// addedByAdmin are the steps after node export on a node that does not sign.
var addedByAdmin = []string{
	"then, on the admin node, with a copy of the directory: ssh-keyflow fleet add <dir>",
	"then, on the admin node: ssh-keyflow fleet export --out <dir>",
	"then, here, with a copy of that directory: ssh-keyflow fleet accept <dir>",
	"then, here: ssh-keyflow fleet apply",
}

// signFixture makes home a node that signs, without key files.
func signFixture(t *testing.T, home string) {
	t.Helper()
	document := load(t, home)
	path := filepath.Join(state.Directory(home), "fleet", "root_ed25519")
	document.Fleet.RootKey = &state.RootKey{Fingerprint: document.Fleet.Roots[0].Fingerprint, PublicPath: path + ".pub", PrivatePath: path}
	saveFixture(t, home, document)
}

// A node that signs adds its own entry with fleet sign, as fleet add refuses it.
func TestFleetApplyStepsForANodeOutsideTheRoster(t *testing.T) {
	home, _ := applyFleet(t)
	document := load(t, home)
	document.Node.ID = "node-" + strings.Repeat("ab", 16)
	saveFixture(t, home, document)
	options, _ := applyOptions(t, home, true)
	assertRefusalSteps(t, app.ApplyFleet(context.Background(), options), append([]string{"here: ssh-keyflow node export --out <dir>"}, addedByAdmin...)...)
	signFixture(t, home)
	assertRefusalSteps(t, app.ApplyFleet(context.Background(), options), "here: ssh-keyflow fleet sign", "then, here: ssh-keyflow fleet apply")
}

// The roster lists a client key this node no longer uses.
func TestFleetApplyRefusesWithoutAManagedClientKey(t *testing.T) {
	home, _ := applyFleet(t)
	key := imported(t, home, "other", otherPublicKey)
	document := load(t, home)
	document.Node.ClientKeyIDs = []string{key.ID}
	saveFixture(t, home, document)
	options, _ := applyOptions(t, home, true)
	assertRefusal(t, app.ApplyFleet(context.Background(), options), "none of this node's client keys in the roster is a managed key here",
		append([]string{"here: ssh-keyflow node update --key <key>", "then, here: ssh-keyflow node export --out <dir>"}, addedByAdmin...)...)
	signFixture(t, home)
	assertRefusal(t, app.ApplyFleet(context.Background(), options), "none of this node's client keys in the roster is a managed key here",
		"here: ssh-keyflow node update --key <key>",
		"then, here: ssh-keyflow fleet sign",
		"then, here: ssh-keyflow fleet apply")
}
