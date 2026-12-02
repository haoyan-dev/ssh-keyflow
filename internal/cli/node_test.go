package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/state"
)

func TestNodeCommandsUsageAndTerminalFailures(test *testing.T) {
	cases := []struct {
		arguments []string
		code      int
		message   string
	}{
		{[]string{"node", "set", "--roles", "client"}, 2, "name"},
		{[]string{"node", "set", "--name", "laptop"}, 2, "roles"},
		{[]string{"node", "set", "--name", "Laptop", "--roles", "client", "--key", "known"}, 2, "name"},
		{[]string{"node", "set", "--name", "laptop", "--roles", "host"}, 2, "role"},
		{[]string{"node", "set", "--name", "laptop", "--roles", "client", "--roles", "remote"}, 2, "once"},
		{[]string{"node", "set", "--name", "vps", "--roles", "remote", "--addresses", "a.lan,,b.lan"}, 2, "addresses"},
		{[]string{"node", "set", "--name", "vps", "--roles", "remote", "--addresses", "vps.lan", "--port", "0"}, 2, "--port"},
		{[]string{"node", "set", "--name", "laptop", "--roles", "client", "--key", "known"}, 1, "terminal"},
		{[]string{"node", "show", "extra"}, 2, "unknown"},
	}
	for _, example := range cases {
		test.Run(strings.Join(example.arguments, " "), func(test *testing.T) {
			home := test.TempDir()
			code, output, diagnostics := run(test, home, example.arguments...)
			if code != example.code || output != "" || !strings.Contains(diagnostics, example.message) {
				test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
			}
			assertEmptyHome(test, home)
		})
	}
}

func TestNodeShowJSONBeforeSetIsNullAndReadOnly(test *testing.T) {
	home := test.TempDir()
	code, output, diagnostics := run(test, home, "node", "show", "--json")
	if code != 0 || output != "{\"node\":null,\"is_admin\":false}\n" || diagnostics != "" {
		test.Fatalf("exit=%d stdout=%q stderr=%s", code, output, diagnostics)
	}
	assertEmptyHome(test, home)
}

// node show prints sections with the no-remote note on stdout; --json keeps
// its exact form; neither writes.
func TestNodeShowTextAndJSON(test *testing.T) {
	home := fixture(test)
	path := filepath.Join(state.Directory(home), "state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		test.Fatal(err)
	}
	var document state.State
	if err := json.Unmarshal(data, &document); err != nil {
		test.Fatal(err)
	}
	id := "node-" + strings.Repeat("ab", 16)
	document.Node = &state.Node{ID: id, Name: "laptop", Roles: []string{"client"}, ClientKeyIDs: []string{"key-known"}, UpdatedAt: "2026-12-01T00:00:00Z"}
	if data, err = json.Marshal(document); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		test.Fatal(err)
	}
	public, err := app.PublicKey(home, "known")
	if err != nil {
		test.Fatal(err)
	}
	before := tree(test, home)
	code, output, diagnostics := run(test, home, "node", "show", "--json")
	if want := `{"node":{"id":"` + id + `","name":"laptop","roles":["client"],"client_keys":["` + public + `"]},"is_admin":false}` + "\n"; code != 0 || output != want || diagnostics != "" {
		test.Fatalf("exit=%d stdout=%q want=%q stderr=%s", code, output, want, diagnostics)
	}
	code, output, diagnostics = run(test, home, "node", "show")
	want := "Node\n  Name        laptop\n  ID          " + id + "\n  Roles       client\n  Admin node  no\n\n" +
		"Client role\n  Client keys  ssh-ed25519 " + document.Keys[0].Fingerprint + "\n\n" +
		"Remote role\n  Not set: other nodes cannot connect to this node.\n  to accept connections: ssh-keyflow node update --roles client,remote --addresses <host>\n"
	if code != 0 || output != want || diagnostics != "" {
		test.Fatalf("exit=%d stdout=%s\nwant:\n%s\nstderr=%s", code, output, want, diagnostics)
	}
	if !reflect.DeepEqual(before, tree(test, home)) {
		test.Fatal("node show changed files")
	}
}

func TestNodeShowWithoutDescription(test *testing.T) {
	home := test.TempDir()
	code, output, diagnostics := run(test, home, "node", "show")
	if code != 0 || output != "No node description yet.\nNext:\n  1. here: ssh-keyflow node set --name <name> --roles client --key <key> (or, to accept connections too: ssh-keyflow node set --name <name> --roles client,remote --key <key> --addresses <host>)\n" || diagnostics != "" {
		test.Fatalf("exit=%d stdout=%q stderr=%s", code, output, diagnostics)
	}
	assertEmptyHome(test, home)
}

func TestNodeSetDryRunNeedsNoTerminalAndWritesNothing(test *testing.T) {
	home := fixture(test)
	path := filepath.Join(state.Directory(home), "state.json")
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, []byte(`"version":4,`)) {
		test.Fatal("unexpected fixture", string(data), err)
	}
	if err := os.WriteFile(path, bytes.Replace(data, []byte(`"version":4,`), []byte(`"version":3,`), 1), 0600); err != nil {
		test.Fatal(err)
	}
	before := tree(test, home)
	code, output, diagnostics := run(test, home, "node", "set", "--name", "laptop", "--roles", "client", "--key", "known", "--dry-run")
	if code != 0 || !strings.Contains(output, "Dry run: no changes made.") || !regexp.MustCompile(`(?m)^  Client keys +"known" \[key-known\] SHA256:`).MatchString(output) {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	if !strings.Contains(diagnostics, "schema v3") || strings.Contains(output, "schema v3") {
		test.Fatalf("migration notice not on stderr only: stdout=%s stderr=%s", output, diagnostics)
	}
	if !reflect.DeepEqual(before, tree(test, home)) {
		test.Fatal("dry run changed files")
	}
}

// node show --json is exactly the node in roster form and is_admin, byte for
// byte, also for a remote node in a fleet: the text view's common account
// never reaches it.
func TestNodeShowRemoteJSONIsByteForByte(test *testing.T) {
	home, _ := acceptedFleet(test)
	path := filepath.Join(state.Directory(home), "state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		test.Fatal(err)
	}
	var document state.State
	if err := json.Unmarshal(data, &document); err != nil {
		test.Fatal(err)
	}
	const host = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEB"
	id := "node-" + strings.Repeat("ef", 16)
	document.Node = &state.Node{ID: id, Name: "vps", Roles: []string{"remote"}, Addresses: []string{"203.0.113.5", "vps.example.com"}, Port: 2222,
		HostKeys: []string{host}, SSHDConfig: filepath.Join(home, "sshd_config"), UpdatedAt: "2026-12-01T00:00:00Z"}
	if data, err = json.Marshal(document); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		test.Fatal(err)
	}
	code, output, diagnostics := run(test, home, "node", "show", "--json")
	want := `{"node":{"id":"` + id + `","name":"vps","roles":["remote"],"addresses":["203.0.113.5","vps.example.com"],"port":2222,"host_keys":["` + host + `"]},"is_admin":false}` + "\n"
	if code != 0 || output != want || diagnostics != "" {
		test.Fatalf("node show --json changed: exit=%d\n%s\nwant:\n%s\nstderr=%s", code, output, want, diagnostics)
	}
	code, output, _ = run(test, home, "node", "show")
	if code != 0 || !strings.Contains(output, "\n  Addresses      203.0.113.5, vps.example.com\n  Port           2222\n  Login account  admin (the fleet's common account)\n  Host keys      ssh-ed25519 SHA256:") {
		test.Fatalf("node show: exit=%d\n%s", code, output)
	}
}
