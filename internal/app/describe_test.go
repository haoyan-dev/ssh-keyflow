package app

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/textout"
)

// A name or address with a terminal escape or a bidi override is escaped in
// fleet show, node show and a plan, never written raw.
func TestTextViewsEscapeNodeValues(t *testing.T) {
	name, address := "evil\x1b[31m", "host\u202e.example"
	node := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: name, Roles: []string{"client", "remote"}, Addresses: []string{address}}
	other := node
	other.ID, other.Name = "node-"+strings.Repeat("bb", 16), "other"
	current := roster.Roster{FleetID: "fleet-" + strings.Repeat("cd", 16), Version: 2, LoginAccount: "admin", Nodes: []roster.Node{node, other}}
	previous := current
	previous.Nodes = []roster.Node{other}

	views := map[string]string{
		"fleet show": DescribeRoster(FleetRecord{Parsed: current, Self: other.ID}, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)),
		"node show":  DescribeNode(NodeView{Node: &RosterNode{ID: node.ID, Name: name, Roles: node.Roles, Addresses: node.Addresses}}),
		"plan":       textout.Plan("Sign roster version 2", rosterChangeSections("", previous, current), "No SSH file is written."),
		"sent":       textout.Plan("Sent this node's description.", []textout.Section{nodeSection("This node", node, "admin")}),
	}
	for view, text := range views {
		if strings.ContainsAny(text, "\x1b\u202e") {
			t.Fatalf("%s writes a raw control or bidi character:\n%q", view, text)
		}
		if !strings.Contains(text, `evil\x1b[31m`) || !strings.Contains(text, `host\u202e.example`) {
			t.Fatalf("%s lacks the escaped values:\n%s", view, text)
		}
	}
}

// A plan lists the remote role's fields only when the node, or the node it
// replaces, has the role, and Host keys then too or when either has host
// keys. A node without its own login account shows the common one.
func TestPlanNodeSectionsListRemoteFieldsOnlyForTheRemoteRole(t *testing.T) {
	client := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: "phone", Roles: []string{"client"}}
	remote := client
	remote.Roles, remote.Addresses, remote.HostKeys = []string{"client", "remote"}, []string{"phone.lan", "10.0.0.7"}, []string{testHostKey(7)}
	fingerprint := describeKey(testHostKey(7), true)

	shown := strings.Join(nodeSection("Adds node phone", client, "admin").Lines, "\n")
	for _, label := range []string{"Addresses", "Port", "Login account", "Host keys"} {
		if strings.Contains(shown, label) {
			t.Fatalf("a client-only node without host keys shows %s:\n%s", label, shown)
		}
	}
	keyed := client
	keyed.HostKeys = remote.HostKeys
	shown = strings.Join(nodeSection("Adds node phone", keyed, "admin").Lines, "\n")
	if !strings.Contains(shown, "Host keys    "+fingerprint) || strings.Contains(shown, "Addresses") {
		t.Fatalf("a client-only node with host keys lists them, and no remote field:\n%s", shown)
	}
	shown = strings.Join(nodeSection("Adds node phone", remote, "").Lines, "\n")
	for _, line := range []string{"Addresses      phone.lan, 10.0.0.7\n", "Login account  (the fleet's common account)\n", "Host keys      " + fingerprint} {
		if !strings.Contains(shown, line) {
			t.Fatalf("a remote node lacks %q:\n%s", line, shown)
		}
	}

	want := []string{"Addresses      phone.lan, 10.0.0.7 -> (none)", "Port           22 -> (none)",
		"Login account  admin (the fleet's common account) -> (none)", "Host keys      old  " + fingerprint + "\n               new  (none)"}
	replaced := strings.Join(replacedNodeSection("Replaces node phone", remote, client, "admin", "admin").Lines, "\n")
	for _, line := range want {
		if !strings.Contains(replaced, line) {
			t.Fatalf("dropping the remote role lacks %q:\n%s", line, replaced)
		}
	}
}

// A published fork two behind that differs only in the common login account
// names the account as what is lost, not the nodes, and does not say that
// nothing is lost; with node changes too, the step to redo them follows.
func TestLostChangesRefusalFollowsWhatDiffers(t *testing.T) {
	node := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: "desk", Roles: []string{"client"}}
	mine := roster.Roster{Version: 7, LoginAccount: "admin", Nodes: []roster.Node{node}}
	published := mine
	published.Version, published.LoginAccount = 5, "ops"

	text := lostChangesRefusal("forked", mine, published).Error()
	want := "forked\nNext:\n  1. publish it there: ssh-keyflow fleet export --out <dir>\n" +
		"\nCommon login account\n  This node's version 7  admin\n  Published version 5    ops"
	if text != want {
		t.Fatalf("account only:\n%s\nwant:\n%s", text, want)
	}

	published.Nodes = nil
	text = lostChangesRefusal("forked", mine, published).Error()
	for _, line := range []string{"  2. then redo the other admin node's changes listed below: ssh-keyflow fleet add <dir> (or ssh-keyflow fleet remove <node-name-or-id>)\n",
		"\nOnly in this node's version 7: node desk (", "\nCommon login account\n  This node's version 7  admin\n  Published version 5    ops"} {
		if !strings.Contains(text, line) {
			t.Fatalf("nodes and account lack %q:\n%s", line, text)
		}
	}
	if strings.Contains(text, "\n  3. ") {
		t.Fatal("a step besides publishing and redoing:", text)
	}
	if strings.Contains(text, "None; no node change is lost.") {
		t.Fatal("nodes and account:", text)
	}

	published.Nodes, published.LoginAccount = mine.Nodes, mine.LoginAccount
	text = lostChangesRefusal("forked", mine, published).Error()
	if !strings.HasSuffix(text, "Next:\n  1. publish it there: ssh-keyflow fleet export --out <dir>\n\nDifferences between this node's version 7 and version 5\n  None; no node change is lost.") {
		t.Fatalf("nothing differs:\n%s", text)
	}
}

// testHostKey is an ed25519 public key line made from seed.
func testHostKey(seed byte) string {
	blob := []byte{0, 0, 0, 11}
	blob = append(blob, "ssh-ed25519"...)
	blob = append(blob, 0, 0, 0, 32)
	blob = append(blob, bytes.Repeat([]byte{seed}, 32)...)
	return "ssh-ed25519 " + base64.StdEncoding.EncodeToString(blob)
}

// A key rotation shows one key per line on each side; unchanged keys and
// addresses stay as they are.
func TestReplacedNodeSectionShowsOneKeyPerLine(t *testing.T) {
	before := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: "desk", Roles: []string{"client", "remote"},
		Addresses: []string{"desk.lan"}, ClientKeys: []string{testHostKey(1), testHostKey(2)}, HostKeys: []string{testHostKey(3)}}
	after := before
	after.ClientKeys, after.Addresses = []string{testHostKey(4)}, []string{"desk.lan", "10.0.0.7"}
	got := strings.Join(replacedNodeSection("Replaces node desk", before, after, "admin", "admin").Lines, "\n")
	want := strings.Join([]string{
		"Name           desk",
		"ID             " + before.ID,
		"Roles          client,remote",
		"Addresses      desk.lan -> desk.lan, 10.0.0.7",
		"Port           22",
		"Login account  admin (the fleet's common account)",
		"Client keys    old  " + describeKey(testHostKey(1), false),
		"                    " + describeKey(testHostKey(2), false),
		"               new  " + describeKey(testHostKey(4), false),
		"Host keys      " + describeKey(testHostKey(3), true),
	}, "\n")
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// A node lists Client keys when it has the client role or client keys, in
// plans and in fleet show alike.
func TestClientKeysAreListedForTheClientRoleOrKeys(t *testing.T) {
	remote := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: "vps", Roles: []string{"remote"}, Addresses: []string{"vps.lan"}}
	keyed, client := remote, remote
	keyed.ClientKeys = []string{testHostKey(1)}
	client.Roles = []string{"client"}
	for name, example := range map[string]struct {
		node roster.Node
		want bool
	}{"remote only": {remote, false}, "remote with a client key": {keyed, true}, "client without keys": {client, true}} {
		plan := strings.Join(nodeSection("Adds node", example.node, "admin").Lines, "\n")
		show := strings.Join(shownFields(rosterNodeFields(roster.Roster{LoginAccount: "admin"}, example.node)), "\n")
		if strings.Contains(plan, "Client keys") != example.want || strings.Contains(show, "Client keys") != example.want {
			t.Fatalf("%s:\n%s\n\n%s", name, plan, show)
		}
	}
	dropped := strings.Join(replacedNodeSection("Replaces node", client, remote, "admin", "admin").Lines, "\n")
	if !strings.Contains(dropped, "Client keys    (none)") {
		t.Fatalf("a dropped client role lists Client keys:\n%s", dropped)
	}
}

// fleet show and node show give an own account equal to the common one as
// the common one; a plan still shows setting it as a change.
func TestShownAccount(t *testing.T) {
	for _, example := range []struct{ own, common, want string }{
		{"", "admin", "admin (the fleet's common account)"},
		{"admin", "admin", "admin (the fleet's common account)"},
		{"ops", "admin", "ops"},
		{"ops", "", "ops"},
		{"", "", "(the fleet's common account)"},
	} {
		if got := shownAccount(example.own, example.common); got != example.want {
			t.Errorf("shownAccount(%q, %q) = %q, want %q", example.own, example.common, got, example.want)
		}
	}
	if accountValue("", "admin") == accountValue("admin", "admin") {
		t.Error("a plan hides setting the common account as the own one")
	}
}

func TestCounted(t *testing.T) {
	for count, want := range map[int]string{0: "0 nodes", 1: "1 node", 2: "2 nodes"} {
		if got := counted(count, "node"); got != want {
			t.Errorf("counted(%d) = %q, want %q", count, got, want)
		}
	}
}

func TestMemberNoteIsEscapedWhenWritten(t *testing.T) {
	plan := leavePlan{member: "evil\x1b[31m", signer: "the admin node"}
	want := "Leaving does not change the roster: run ssh-keyflow fleet remove evil\\x1b[31m on the admin node so other nodes drop this node.\n"
	if got := textout.Guidance(plan.memberNote()); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
