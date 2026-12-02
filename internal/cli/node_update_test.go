package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ssh-keyflow/internal/state"
)

// nodeFixture is fixture with a client node description "desk" using key-known.
func nodeFixture(test *testing.T) string {
	test.Helper()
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
	document.Node = &state.Node{ID: "node-0123456789abcdef0123456789abcdef", Name: "desk", Roles: []string{"client"}, ClientKeyIDs: []string{"key-known"},
		UpdatedAt: "2026-12-01T00:00:00Z"}
	if data, err = json.Marshal(document); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		test.Fatal(err)
	}
	return home
}

func TestNodeUpdateUsageErrorsAndMissingDescription(test *testing.T) {
	cases := []struct {
		arguments []string
		code      int
		message   string
	}{
		{[]string{"node", "update"}, 2, "at least one"},
		{[]string{"node", "update", "--dry-run"}, 2, "at least one"},
		{[]string{"node", "update", "--name", ""}, 2, "--name"},
		{[]string{"node", "update", "--roles", ""}, 2, "--roles"},
		{[]string{"node", "update", "--key", ""}, 2, "--key"},
		{[]string{"node", "update", "--addresses", ""}, 2, "--addresses"},
		{[]string{"node", "update", "--port", "0"}, 2, "--port"},
		{[]string{"node", "update", "--roles", "client", "--roles", "remote"}, 2, "once"},
		{[]string{"node", "update", "extra", "--name", "desk"}, 2, "unknown"},
		{[]string{"node", "update", "--name", "desk"}, 1, "here: ssh-keyflow node set --name <name> --roles client --key <key> ("},
		{[]string{"node", "update", "--name", "desk", "--dry-run"}, 1, "here: ssh-keyflow node set --name <name> --roles client --key <key> ("},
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

func TestNodeUpdateOnAStoredNodeWithoutTerminal(test *testing.T) {
	cases := []struct {
		arguments []string
		code      int
		output    string
		message   string
	}{
		{[]string{"node", "update", "--name", "laptop"}, 1, "", "terminal"},
		{[]string{"node", "update", "--login-account", ""}, 2, "", "remote role"},
		{[]string{"node", "update", "--roles", "client,remote"}, 2, "", "--addresses"},
		{[]string{"node", "update", "--roles", "remote", "--addresses", "desk.lan", "--key", "known"}, 2, "", "--key"},
		{[]string{"node", "update", "--key", "missing"}, 2, "", "missing"},
		{[]string{"node", "update", "--roles", "client,Remote", "--port", "2222"}, 2, "", "--roles"},
		{[]string{"node", "update", "--roles", "client", "--addresses", "desk.lan"}, 2, "", "remote role"},
		{[]string{"node", "update", "--name", "desk", "--dry-run"}, 0, "The node description is unchanged; nothing to save.\nDry run: no changes made.\n", ""},
		{[]string{"node", "update", "--name", "desk", "--key", "known"}, 0, "The node description is unchanged; nothing to save.\n", ""},
		{[]string{"node", "update", "--name", "laptop", "--dry-run"}, 0, "desk -> laptop\n", ""},
	}
	for _, example := range cases {
		test.Run(strings.Join(example.arguments, " "), func(test *testing.T) {
			home := nodeFixture(test)
			before := tree(test, home)
			code, output, diagnostics := run(test, home, example.arguments...)
			if code != example.code || !strings.Contains(output, example.output) || (example.output == "" && output != "") ||
				!strings.Contains(diagnostics, example.message) {
				test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
			}
			if !reflect.DeepEqual(before, tree(test, home)) {
				test.Fatal("node update without a terminal changed files")
			}
		})
	}
}

func TestNodeHelpListsUpdateNextToSet(test *testing.T) {
	code, output, _ := run(test, test.TempDir(), "node", "--help")
	if code != 0 || !strings.Contains(output, "set ") || !strings.Contains(output, "update ") {
		test.Fatalf("exit=%d stdout=%s", code, output)
	}
}
