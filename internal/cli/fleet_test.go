package cli_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"ssh-keyflow/internal/cli"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

func TestFleetUsageErrorsExitTwoWithoutWriting(test *testing.T) {
	for _, arguments := range [][]string{
		{"fleet", "init"},
		{"fleet", "init", "--login-account", "a b"},
		{"fleet", "init", "--login-account", "admin", "extra"},
		{"fleet", "sign", "extra"},
		{"fleet", "show", "--max-age", "0"},
		{"fleet", "show", "--max-age", "x"},
		{"fleet", "show", "--max-age", "36501"},
		{"fleet", "show", "--max-age", "200000"},
		{"fleet", "apply", "extra"},
		{"fleet", "apply", "--max-age", "0"},
		{"fleet", "apply", "--bogus"},
		{"fleet", "approve", "--timeout", "30s"},
		{"fleet", "approve", "--timeout", "2h"},
		{"fleet", "approve", "extra"},
		{"fleet", "join"},
		{"fleet", "join", "bad host"},
		{"fleet", "join", "a:b:c"},
		{"fleet", "join", "admin.lan", "extra"},
		{"fleet", "sync"},
		{"fleet", "sync", "ftp://keys.example/fleet/"},
		{"fleet", "serve", "extra"},
		{"fleet", "serve", "--bogus"},
		{"fleet", "serve", "--dry-run"},
		{"fleet", "sync", "keys.example/fleet"},
		{"fleet", "sync", "https://user:pw@keys.example/fleet/"},
		{"fleet", "sync", "https://keys.example/fleet/?v=1"},
		{"fleet", "sync", "https://keys.example/fleet/#top"},
		{"fleet", "sync", "https://keys.example/", "--max-age", "0"},
		{"fleet", "sync", "https://keys.example/", "extra"},
		{"fleet", "remove"},
		{"fleet", "remove", "a", "b"},
		{"fleet", "root", "add"},
		{"fleet", "root", "retire", "SHA256:short"},
		{"fleet", "root", "retire", "laptop", "--dry-run"},
		{"fleet", "root", "use"},
		{"fleet", "root", "use", "a", "b"},
		{"fleet", "publish-url", "set"},
		{"fleet", "publish-url", "set", "http://keys.example/fleet/"},
		{"fleet", "publish-url", "set", "https://keys.example/fleet/?v=1"},
		{"fleet", "publish-url", "set", "https://u@keys.example/fleet/"},
		{"fleet", "publish-url", "set", "https://keys.example/", "extra"},
		{"fleet", "accept", "--repin"},
		{"fleet", "leave", "extra"},
		{"fleet", "leave", "--bogus"},
		// --offline belongs only to commands that sign on top of an accepted roster.
		{"fleet", "init", "--login-account", "admin", "--offline"},
		{"fleet", "accept", "dir", "--offline"},
		{"fleet", "sync", "https://keys.example/fleet/", "--offline"},
		{"fleet", "join", "admin.lan", "--offline"},
		{"fleet", "root", "use", "key", "--offline"},
		{"fleet", "leave", "--offline"},
		// fleet sync never supersedes.
		{"fleet", "sync", "https://keys.example/fleet/", "--supersede"},
		{"fleet", "accept", "--supersede"},
	} {
		home := test.TempDir()
		code, output, diagnostics := run(test, home, arguments...)
		if code != 2 || output != "" || !strings.Contains(diagnostics, "Usage:") {
			test.Fatalf("%v: exit=%d stdout=%s stderr=%s", arguments, code, output, diagnostics)
		}
		assertEmptyHome(test, home)
	}
}

func TestFleetChangesNeedATerminal(test *testing.T) {
	for _, arguments := range [][]string{{"fleet", "init", "--login-account", "admin"}, {"fleet", "sign"}, {"fleet", "approve"}, {"fleet", "join", "admin.lan"},
		{"fleet", "remove", "desk"}, {"fleet", "root", "add", "backup.pub"}, {"fleet", "root", "retire", "SHA256:" + strings.Repeat("a", 43)},
		{"fleet", "publish-url", "set", "https://keys.example/fleet"},
		// --offline parses on every signing command.
		{"fleet", "sign", "--offline"}, {"fleet", "approve", "--offline"}, {"fleet", "remove", "desk", "--offline"},
		{"fleet", "root", "add", "backup.pub", "--offline"}, {"fleet", "root", "retire", "SHA256:" + strings.Repeat("a", 43), "--offline"},
		{"fleet", "publish-url", "set", "https://keys.example/fleet", "--offline"}} {
		home := test.TempDir()
		code, _, diagnostics := run(test, home, arguments...)
		if code != 1 || !strings.Contains(diagnostics, "real terminal") || strings.Contains(diagnostics, "Usage:") {
			test.Fatalf("%v: exit=%d stderr=%s", arguments, code, diagnostics)
		}
		assertEmptyHome(test, home)
	}
}

// fleet sync needs no terminal: without a pinned fleet it fails on the state,
// not on the terminal, and makes no request.
func TestFleetSyncNeedsNoTerminal(test *testing.T) {
	// http:// is accepted (ADR 0011).
	for _, url := range []string{"https://keys.invalid/fleet/", "http://keys.invalid:7423/"} {
		home := test.TempDir()
		code, _, diagnostics := run(test, home, "fleet", "sync", url)
		if code != 1 || !strings.Contains(diagnostics, "pins no fleet") || strings.Contains(diagnostics, "terminal") {
			test.Fatalf("%s: exit=%d stderr=%s", url, code, diagnostics)
		}
		assertEmptyHome(test, home)
	}
}

// fleet serve listens on every interface at port 7423 unless --listen says
// otherwise.
func TestFleetServeDefaultListenAddress(test *testing.T) {
	home := test.TempDir()
	code, output, diagnostics := run(test, home, "fleet", "serve", "--help")
	if code != 0 || !strings.Contains(output, `TCP address to listen on (default ":7423")`) {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	assertEmptyHome(test, home)
}

// fleet serve exits 1 once this node leaves its fleet while it runs.
func TestFleetServeExitsOneAfterLeavingTheFleet(test *testing.T) {
	home, _ := acceptedFleet(test)
	type result struct {
		code        int
		diagnostics string
	}
	// Its own context, so a failing test still stops the server.
	ctx, cancel := context.WithCancel(context.Background())
	finished, exited := make(chan result, 1), make(chan struct{})
	// The banner names the bound port, so no port is picked in advance.
	banner, output := io.Pipe()
	go func() {
		defer close(exited)
		var diagnostics bytes.Buffer
		code := cli.Run(ctx, []string{"fleet", "serve", "--listen", "127.0.0.1:0"}, cli.Options{
			Home: home, Input: strings.NewReader(""), Output: output, Error: &diagnostics, Runner: forbiddenSSH{test}})
		output.Close()
		finished <- result{code, diagnostics.String()}
	}()
	ports := make(chan string, 1)
	go func() {
		port := regexp.MustCompile(`on TCP port (\d+)`)
		lines := bufio.NewScanner(banner)
		for lines.Scan() {
			if match := port.FindStringSubmatch(lines.Text()); match != nil {
				ports <- match[1]
				break
			}
		}
		close(ports)
		io.Copy(io.Discard, banner)
	}()
	test.Cleanup(func() {
		cancel()
		select {
		case <-exited:
		case <-time.After(10 * time.Second):
			test.Error("fleet serve did not stop within 10 s of cancellation")
		}
	})
	var url string
	select {
	case port, ok := <-ports:
		if !ok {
			done := <-finished
			test.Fatalf("fleet serve printed no port: exit=%d stderr=%s", done.code, done.diagnostics)
		}
		url = "http://127.0.0.1:" + port + "/roster.json"
	case <-time.After(10 * time.Second):
		test.Fatal("fleet serve did not start within 10 s")
	}
	if response, err := http.Get(url); err != nil {
		test.Fatal("request while in the fleet:", err)
	} else {
		response.Body.Close()
	}

	document, err := state.Load(home)
	if err != nil {
		test.Fatal(err)
	}
	document.Fleet = nil
	if err := state.WithLock(home, func(store *state.LockedStore) error { return store.Save(document) }); err != nil {
		test.Fatal(err)
	}
	response, err := http.Get(url)
	if err != nil {
		test.Fatal("request after leaving:", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		test.Fatal("request after leaving:", response.Status)
	}
	select {
	case done := <-finished:
		// One stderr line: the CLI's error; the server adds none.
		if done.code != 1 || strings.Count(done.diagnostics, "left its fleet") != 1 || strings.Contains(done.diagnostics, "Usage:") {
			test.Fatalf("exit=%d stderr=%s", done.code, done.diagnostics)
		}
	case <-time.After(10 * time.Second):
		test.Fatal("fleet serve did not exit after the node left its fleet")
	}
}

// fleet serve needs no terminal and exits 1 without a roster or a free port.
func TestFleetServeFailsWithoutRosterOrPort(test *testing.T) {
	home := test.TempDir()
	code, output, diagnostics := run(test, home, "fleet", "serve", "--listen", "127.0.0.1:0")
	if code != 1 || output != "" || !strings.Contains(diagnostics, "no accepted roster to serve") || strings.Contains(diagnostics, "terminal") {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	assertEmptyHome(test, home)

	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		test.Fatal(err)
	}
	defer busy.Close()
	home, _ = acceptedFleet(test)
	code, output, diagnostics = run(test, home, "fleet", "serve", "--listen", busy.Addr().String())
	if code != 1 || output != "" || !strings.Contains(diagnostics, "cannot listen on") {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
}

func TestFleetApplyWithoutRosterFailsWithoutWriting(test *testing.T) {
	for _, arguments := range [][]string{{"fleet", "apply"}, {"fleet", "apply", "--dry-run"}} {
		home := test.TempDir()
		code, _, diagnostics := run(test, home, arguments...)
		if code != 1 || !strings.Contains(diagnostics, "no accepted roster") || strings.Contains(diagnostics, "Usage:") {
			test.Fatalf("%v: exit=%d stderr=%s", arguments, code, diagnostics)
		}
		assertEmptyHome(test, home)
	}
	home := test.TempDir()
	if code, output, diagnostics := run(test, home, "fleet", "apply", "--remove", "--dry-run"); code != 0 || !strings.Contains(output, "nothing to remove") {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	assertEmptyHome(test, home)
}

func TestFleetDryRunWithoutNodeStopsBeforeProbing(test *testing.T) {
	home := test.TempDir()
	code, _, diagnostics := run(test, home, "fleet", "init", "--login-account", "admin", "--dry-run")
	if code != 1 || diagnostics != "no node description\nNext:\n  1. here: ssh-keyflow node set --name <name> --roles client --key <key> (or, to accept connections too: ssh-keyflow node set --name <name> --roles client,remote --key <key> --addresses <host>)\n" {
		test.Fatalf("exit=%d stderr=%s", code, diagnostics)
	}
	assertEmptyHome(test, home)
}

func TestFleetShowBeforeAnyRoster(test *testing.T) {
	home := test.TempDir()
	code, output, diagnostics := run(test, home, "fleet", "show", "--json")
	if code != 0 || output != "{\"fleet\":null}\n" || diagnostics != "" {
		test.Fatalf("exit=%d stdout=%q stderr=%s", code, output, diagnostics)
	}
	code, output, _ = run(test, home, "fleet", "show")
	if code != 0 || !strings.HasPrefix(output, "No accepted roster yet.\nNext:\n  1. to start a fleet, here: ssh-keyflow fleet init --login-account <name>\n  2. or, to join a fleet, on its admin node: ssh-keyflow fleet approve\n  3. then, here: ssh-keyflow fleet join <host[:port]>\n  4. or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>\n") {
		test.Fatalf("exit=%d stdout=%s", code, output)
	}
	assertEmptyHome(test, home)
}

// After an unfinished fleet init, fleet show names only the step to finish it.
func TestFleetShowAfterAnUnfinishedInit(test *testing.T) {
	home, _ := acceptedFleet(test)
	document, err := state.Load(home)
	if err != nil {
		test.Fatal(err)
	}
	path := filepath.Join(state.Directory(home), "fleet", "root_ed25519")
	document.Fleet.Accepted = nil
	document.Fleet.RootKey = &state.RootKey{Fingerprint: document.Fleet.Roots[0].Fingerprint, PublicPath: path + ".pub", PrivatePath: path}
	encoded, err := json.Marshal(document)
	if err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state.Directory(home), "state.json"), encoded, 0600); err != nil {
		test.Fatal(err)
	}
	code, output, diagnostics := run(test, home, "fleet", "show")
	if code != 0 || output != "No accepted roster yet.\nNext:\n  1. to sign version 1, here: ssh-keyflow fleet init --login-account <name>\n" || !strings.Contains(diagnostics, "fleet init is unfinished") {
		test.Fatalf("exit=%d stdout=%q stderr=%s", code, output, diagnostics)
	}
	code, output, _ = run(test, home, "fleet", "show", "--json")
	if code != 0 || output != "{\"fleet\":null}\n" {
		test.Fatalf("exit=%d stdout=%q", code, output)
	}
}

// acceptedFleet writes a state whose accepted roster was signed long ago.
// State checks the signature's form, not its validity.
func acceptedFleet(test *testing.T) (home, text string) {
	test.Helper()
	home = test.TempDir()
	key := func(seed byte) string {
		var blob []byte
		for _, part := range [][]byte{[]byte("ssh-ed25519"), bytes.Repeat([]byte{seed}, 32)} {
			blob = append(blob, 0, 0, 0, byte(len(part)))
			blob = append(blob, part...)
		}
		return "ssh-ed25519 " + base64.StdEncoding.EncodeToString(blob)
	}
	root := key(9)
	parsed, err := roster.ParsePublicKey(root, false)
	if err != nil {
		test.Fatal(err)
	}
	fleetID := "fleet-" + strings.Repeat("cd", 16)
	data, err := (roster.Roster{Format: roster.Format, Schema: roster.PlainSchema, FleetID: fleetID, Version: 7, CreatedAt: "2026-01-01T00:00:00Z", LoginAccount: "admin",
		Nodes: []roster.Node{{ID: "node-" + strings.Repeat("ab", 16), Name: "laptop", Roles: []string{"client"}, ClientKeys: []string{key(1)}}}}).Marshal()
	if err != nil {
		test.Fatal(err)
	}
	digest := sha256.Sum256(data)
	// An SSHSIG blob naming root as its signer; its signature is not checked here.
	sshsig := []byte("SSHSIG\x00\x00\x00\x01")
	rootBlob, _ := base64.StdEncoding.DecodeString(strings.Fields(root)[1])
	for _, part := range [][]byte{rootBlob, []byte(roster.Namespace), nil, []byte("sha512"), []byte("signature")} {
		sshsig = append(sshsig, 0, 0, byte(len(part)>>8), byte(len(part)))
		sshsig = append(sshsig, part...)
	}
	signature := "-----BEGIN SSH SIGNATURE-----\n" + base64.StdEncoding.EncodeToString(sshsig) + "\n-----END SSH SIGNATURE-----\n"
	document := state.State{Version: state.Version, Keys: []state.Key{}, Fleet: &state.Fleet{ID: fleetID,
		Roots:    []state.Root{{PublicKey: root, Fingerprint: parsed.Fingerprint, PinnedAt: "2026-01-01T00:00:00Z"}},
		Accepted: &state.Accepted{Version: 7, SHA256: hex.EncodeToString(digest[:]), Roster: string(data), Signature: signature, AcceptedAt: "2026-01-01T00:00:00Z"}}}
	if err := document.Validate(); err != nil {
		test.Fatal(err)
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		test.Fatal(err)
	}
	if err := os.MkdirAll(state.Directory(home), 0700); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state.Directory(home), "state.json"), encoded, 0600); err != nil {
		test.Fatal(err)
	}
	return home, string(data)
}

// fleet leave with no fleet prints so and exits 0 without a prompt, a
// terminal or storage; with a fleet it needs a terminal unless --dry-run.
// The apply check runs on testSystem, never on the real machine.
func TestFleetLeave(test *testing.T) {
	home := test.TempDir()
	for _, arguments := range [][]string{{"fleet", "leave"}, {"fleet", "leave", "--dry-run"}} {
		if code, output, diagnostics := runOn(test, home, testSystem(home, "admin"), arguments...); code != 0 || output != "This node pins no fleet; nothing to leave.\n" {
			test.Fatalf("%v: exit=%d stdout=%s stderr=%s", arguments, code, output, diagnostics)
		}
	}
	assertEmptyHome(test, home)

	home, _ = acceptedFleet(test)
	system := testSystem(home, "admin")
	before := tree(test, home)
	code, _, diagnostics := runOn(test, home, system, "fleet", "leave")
	if code != 1 || !strings.Contains(diagnostics, "real terminal") || strings.Contains(diagnostics, "Usage:") {
		test.Fatalf("exit=%d stderr=%s", code, diagnostics)
	}
	code, output, diagnostics := runOn(test, home, system, "fleet", "leave", "--dry-run")
	if code != 0 || !strings.Contains(output, "Leave fleet fleet-") || !strings.Contains(output, "Dry run: no changes made.") {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	// The double reaches the planner: a failing account lookup refuses.
	windows := testSystem(home, "admin")
	windows.Windows = true
	windows.Account = func() (bool, bool, error) { return false, false, errors.New("groups unavailable") }
	code, _, diagnostics = runOn(test, home, windows, "fleet", "leave", "--dry-run")
	if code != 1 || !strings.Contains(diagnostics, "groups unavailable") || !strings.Contains(diagnostics, "fleet apply --remove") {
		test.Fatalf("exit=%d stderr=%s", code, diagnostics)
	}
	if !reflect.DeepEqual(before, tree(test, home)) {
		test.Fatal("fleet leave without a terminal, with --dry-run or refused changed files")
	}
}

func TestFleetShowJSONAndAgeWarning(test *testing.T) {
	home, text := acceptedFleet(test)
	before := tree(test, home)
	code, output, diagnostics := run(test, home, "fleet", "show", "--json", "--max-age", "1")
	if code != 0 || !strings.HasSuffix(output, "}\n") || strings.Count(output, "\n") != 1 {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	if !strings.Contains(diagnostics, "roster version 7 was signed 2026-01-01T00:00:00Z") || !strings.Contains(diagnostics, "--max-age 1 days") || strings.Contains(output, "warning") {
		test.Fatalf("age warning must be on stderr only: stderr=%s", diagnostics)
	}
	var shown struct {
		Fleet struct {
			Roots  []map[string]string `json:"roots"`
			SHA256 string              `json:"sha256"`
			Roster json.RawMessage     `json:"roster"`
		} `json:"fleet"`
	}
	decoder := json.NewDecoder(strings.NewReader(output))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&shown); err != nil {
		test.Fatal(err)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(text)); err != nil {
		test.Fatal(err)
	}
	digest := sha256.Sum256([]byte(text))
	if len(shown.Fleet.Roots) != 1 || !strings.HasPrefix(shown.Fleet.Roots[0]["fingerprint"], "SHA256:") || len(shown.Fleet.Roots[0]) != 1 ||
		shown.Fleet.SHA256 != hex.EncodeToString(digest[:]) || string(shown.Fleet.Roster) != compact.String() {
		test.Fatalf("unexpected fleet show --json: %s", output)
	}
	// The JSON document is exactly the roots, digest and roster, byte for byte.
	if want := `{"fleet":{"roots":[{"fingerprint":"` + shown.Fleet.Roots[0]["fingerprint"] + `"}],"sha256":"` + shown.Fleet.SHA256 + `","roster":` + compact.String() + "}}\n"; output != want {
		test.Fatalf("fleet show --json changed:\n%s\nwant:\n%s", output, want)
	}
	code, output, diagnostics = run(test, home, "fleet", "show")
	if code != 0 || !strings.HasPrefix(output, "Fleet\n  ID                    fleet-") || !strings.Contains(output, "\n  Version               7\n  Created               2026-01-01T00:00:00Z (") ||
		!strings.Contains(output, " days old)\n") || !strings.Contains(output, "\n  Admin node            no\n") ||
		!strings.Contains(output, "\n     laptop  client  (none)     node-abababababababababababababababab\n") ||
		!strings.Contains(output, "SSH aliases on this node (after fleet apply)\n  None: this machine has no node description") {
		test.Fatalf("text view: exit=%d stdout=%s", code, output)
	}
	if strings.Contains(output, "was signed") || !strings.Contains(diagnostics, "was signed") {
		test.Fatalf("age warning must stay on stderr: stdout=%s stderr=%s", output, diagnostics)
	}
	if !reflect.DeepEqual(before, tree(test, home)) {
		test.Fatal("fleet show changed files")
	}
}

func TestFleetExchangeUsageErrorsExitTwo(test *testing.T) {
	missing := filepath.Join(test.TempDir(), "missing")
	for _, arguments := range [][]string{
		{"node", "export"},
		{"fleet", "export"},
		{"fleet", "export", "--out", "x", "extra"},
		{"fleet", "add"},
		{"fleet", "add", missing},
		{"fleet", "add", "a", "b"},
		{"fleet", "accept"},
		{"fleet", "accept", missing},
		{"fleet", "accept", missing, "--dry-run"},
		{"fleet", "accept", test.TempDir(), "--max-age", "0"},
	} {
		home := test.TempDir()
		code, output, diagnostics := run(test, home, arguments...)
		if code != 2 || output != "" || !strings.Contains(diagnostics, "Usage:") {
			test.Fatalf("%v: exit=%d stdout=%s stderr=%s", arguments, code, output, diagnostics)
		}
		assertEmptyHome(test, home)
	}
}

func TestFleetExchangeRuntimeErrorsExitOne(test *testing.T) {
	dir := test.TempDir()
	// fleet add needs the terminal for the passphrase before planning; fleet
	// accept plans first, so a settled re-accept needs none.
	for _, check := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"fleet", "add", dir}, "real terminal"},
		{[]string{"fleet", "accept", dir}, "must hold exactly"},
	} {
		home := test.TempDir()
		code, _, diagnostics := run(test, home, check.arguments...)
		if code != 1 || !strings.Contains(diagnostics, check.want) || strings.Contains(diagnostics, "Usage:") {
			test.Fatalf("%v: exit=%d stderr=%s", check.arguments, code, diagnostics)
		}
		assertEmptyHome(test, home)
	}
	out := filepath.Join(test.TempDir(), "out")
	for _, arguments := range [][]string{{"node", "export", "--out", out}, {"fleet", "export", "--out", out}} {
		home := test.TempDir()
		code, _, diagnostics := run(test, home, arguments...)
		if code != 1 || strings.Contains(diagnostics, "Usage:") {
			test.Fatalf("%v: exit=%d stderr=%s", arguments, code, diagnostics)
		}
		assertEmptyHome(test, home)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		test.Fatal("a failed export created --out")
	}
}

func TestFleetExportWritesTheAcceptedRoster(test *testing.T) {
	home, text := acceptedFleet(test)
	out := filepath.Join(test.TempDir(), "out")
	code, output, diagnostics := run(test, home, "fleet", "export", "--out", out)
	if code != 0 || !strings.Contains(output, "Wrote roster version 7") || diagnostics != "" {
		test.Fatalf("exit=%d stdout=%s stderr=%s", code, output, diagnostics)
	}
	data, err := os.ReadFile(filepath.Join(out, "roster.json"))
	if err != nil || string(data) != text {
		test.Fatal("roster.json differs", err)
	}
	code, _, diagnostics = run(test, home, "fleet", "export", "--out", out)
	if code != 1 || !strings.Contains(diagnostics, "absent or empty") {
		test.Fatalf("second export: exit=%d stderr=%s", code, diagnostics)
	}
}
