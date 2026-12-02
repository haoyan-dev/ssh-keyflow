package app_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/state"
)

func updateNode(t *testing.T, home string, update app.NodeUpdate, approve bool) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := app.UpdateNode(app.NodeUpdateOptions{Home: home, Output: &out, Update: update, Terminal: true,
		Confirm: func(string) (bool, error) { return approve, nil }})
	return out.String(), err
}

func text(value string) *string      { return &value }
func list(value ...string) *[]string { return &value }
func number(value int) *int          { return &value }

func stateFile(t *testing.T, home string) []byte {
	t.Helper()
	return read(t, filepath.Join(state.Directory(home), "state.json"))
}

func TestNodeUpdateAddsRemoteRoleKeepingTheRest(t *testing.T) {
	home := tempHome(t)
	key := imported(t, home, "laptop-key", publicKey)
	_, dir := sshdFixture(t, home)
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"client"}, Key: key.Name}, true); err != nil {
		t.Fatal(err)
	}
	before := load(t, home).Node
	out, err := updateNode(t, home, app.NodeUpdate{Roles: list("client", "remote"), Addresses: list("desk.lan"), SSHDir: dir}, true)
	if err != nil {
		t.Fatal(out, err)
	}
	for _, want := range []string{"Update this machine's node description " + before.ID, "Roles: client -> client,remote",
		"Addresses: (none) -> desk.lan", "Port: (none) -> 22", "Host keys: (none) -> ssh-ed25519 SHA256:",
		"Only state.json changes", "fleet sign", "node export"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "Name:") || strings.Contains(out, "Client key:") {
		t.Fatalf("unchanged fields shown\n%s", out)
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
	if out, err := updateNode(t, home, app.NodeUpdate{Addresses: list("vps.example", "192.0.2.1"), SSHDir: dir}, true); err != nil ||
		!strings.Contains(out, "Addresses: vps.lan -> 192.0.2.1, vps.example") {
		t.Fatal(out, err)
	}
	node := load(t, home).Node
	if node.Port != 2222 || node.LoginAccount != "deploy" || node.SSHDConfig != custom || strings.Join(node.Addresses, ",") != "192.0.2.1,vps.example" {
		t.Fatalf("omitted fields not kept %+v", node)
	}
	out, err := updateNode(t, home, app.NodeUpdate{LoginAccount: text(""), SSHDConfig: text(""), Port: number(22), SSHDir: dir}, true)
	if err != nil || !strings.Contains(out, "Port: 2222 -> 22") || !strings.Contains(out, "Login account: deploy -> (the fleet's common account)") {
		t.Fatal(out, err)
	}
	node = load(t, home).Node
	if node.Port != 0 || node.LoginAccount != "" || node.SSHDConfig != filepath.Join(dir, "sshd_config") || len(node.Addresses) != 2 {
		t.Fatalf("fields not cleared %+v", node)
	}
	// The stored default path stays the default: an update that changes
	// nothing else is unchanged, even though the path is now stored.
	if out, err := updateNode(t, home, app.NodeUpdate{Name: text("vps"), SSHDir: dir}, true); err != nil || out != "The node description is unchanged; nothing to save.\n" {
		t.Fatal(out, err)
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
	if out, err := updateNode(t, home, app.NodeUpdate{Roles: list("client"), SSHDir: dir}, true); err != nil {
		t.Fatal(out, err)
	}
	if node := load(t, home).Node; node.ClientKeyIDs[0] != key.ID || node.Addresses != nil || node.Port != 0 ||
		node.LoginAccount != "" || node.SSHDConfig != "" || node.HostKeys != nil {
		t.Fatalf("remote fields kept %+v", node)
	}
	if _, err := setNode(t, home, full, true); err != nil {
		t.Fatal(err)
	}
	if out, err := updateNode(t, home, app.NodeUpdate{Roles: list("remote"), SSHDir: dir}, true); err != nil || !strings.Contains(out, "Client key: \"laptop-key\"") {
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
		"empty name":                  {app.NodeUpdate{Name: text("")}, "--name"},
		"empty roles":                 {app.NodeUpdate{Roles: list("")}, "--roles"},
		"empty key":                   {app.NodeUpdate{Key: text("")}, "--key"},
		"empty addresses":             {app.NodeUpdate{Addresses: list("")}, "--addresses"},
		"port zero":                   {app.NodeUpdate{Port: number(0)}, "--port"},
		"remote without addresses":    {app.NodeUpdate{Roles: list("client", "remote")}, "--addresses"},
		"remote only, client key":     {app.NodeUpdate{Roles: list("remote"), Key: text(key.ID), Addresses: list("a.lan")}, "--key"},
		"remote flag without remote":  {app.NodeUpdate{Port: number(2222)}, "need the remote role"},
		"account without remote role": {app.NodeUpdate{LoginAccount: text("")}, "need the remote role"},
		"bad name":                    {app.NodeUpdate{Name: text("Desk")}, "--name"},
	} {
		t.Run(name, func(t *testing.T) {
			example.update.SSHDir = dir
			if out, err := updateNode(t, home, example.update, true); !errors.Is(err, app.ErrInvalidInput) || !strings.Contains(err.Error(), example.want) || out != "" {
				t.Fatal(out, err)
			}
		})
	}
	// Dropping the only client key and asking for client again needs --key.
	if _, err := setNode(t, home, app.NodeRequest{Name: "desk", Roles: []string{"remote"}, Addresses: []string{"desk.lan"}, SSHDir: dir}, true); err != nil {
		t.Fatal(err)
	}
	before = stateFile(t, home)
	if _, err := updateNode(t, home, app.NodeUpdate{Roles: list("client", "remote"), SSHDir: dir}, true); !errors.Is(err, app.ErrInvalidInput) || !strings.Contains(err.Error(), "--key") {
		t.Fatal("client without a key was accepted", err)
	}
	if !bytes.Equal(before, stateFile(t, home)) {
		t.Fatal("refused update changed state")
	}
}

func TestNodeUpdateWithoutDescriptionPointsToNodeSet(t *testing.T) {
	home := tempHome(t)
	for _, dryRun := range []bool{false, true} {
		out, err := updateNode(t, home, app.NodeUpdate{Name: text("desk"), DryRun: dryRun}, true)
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
	run := func(update app.NodeUpdate, terminal bool) (string, error) {
		var out bytes.Buffer
		err := app.UpdateNode(app.NodeUpdateOptions{Home: home, Output: &out, Update: update, Terminal: terminal,
			Confirm: func(string) (bool, error) { return false, nil }})
		return out.String(), err
	}
	// Same values, given by name instead of id: nothing changes, no prompt, no terminal.
	if out, err := run(app.NodeUpdate{Name: text("desk"), Key: text(key.Name)}, false); err != nil || out != "The node description is unchanged; nothing to save.\n" {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: text("laptop"), DryRun: true}, false); err != nil ||
		!strings.Contains(out, "Name: desk -> laptop") || !strings.Contains(out, "Dry run: no changes made.") || strings.Contains(out, "Type yes") {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: text("laptop")}, false); !errors.Is(err, app.ErrNoTerminal) || out != "" {
		t.Fatal(out, err)
	}
	if out, err := run(app.NodeUpdate{Name: text("laptop")}, true); !errors.Is(err, app.ErrCancelled) || !strings.Contains(out, "Type yes") {
		t.Fatal(out, err)
	}
	if !bytes.Equal(before, stateFile(t, home)) {
		t.Fatal("unchanged, dry run, no terminal or cancelled update changed state")
	}
}
