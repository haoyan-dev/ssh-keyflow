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
		"Login account  admin (the fleet's common account) -> (none)", "Host keys      " + fingerprint + " -> (none)"}
	replaced := strings.Join(replacedNodeSection("Replaces node phone", remote, client, "admin", "admin").Lines, "\n")
	for _, line := range want {
		if !strings.Contains(replaced, line) {
			t.Fatalf("dropping the remote role lacks %q:\n%s", line, replaced)
		}
	}
}

// A published fork two behind that differs only in the common login account
// names the account as what is lost, not the nodes, and does not say that
// nothing is lost; with node changes too, both steps follow.
func TestLostChangesRefusalFollowsWhatDiffers(t *testing.T) {
	node := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: "desk", Roles: []string{"client"}}
	mine := roster.Roster{Version: 7, LoginAccount: "admin", Nodes: []roster.Node{node}}
	published := mine
	published.Version, published.LoginAccount = 5, "ops"

	text := lostChangesRefusal("forked", mine, published).Error()
	want := "forked\nNext:\n  1. publish it there: ssh-keyflow fleet export --out <dir>\n" +
		"  2. then check the common login account listed below: only ssh-keyflow fleet init --login-account <name> sets it, when a fleet starts; no command changes it in this fleet\n" +
		"\nCommon login account\n  admin -> ops"
	if text != want {
		t.Fatalf("account only:\n%s\nwant:\n%s", text, want)
	}

	published.Nodes = nil
	text = lostChangesRefusal("forked", mine, published).Error()
	for _, line := range []string{"  2. then redo the other admin node's changes listed below: ssh-keyflow fleet add <dir> (or ssh-keyflow fleet remove <node-name-or-id>)\n",
		"  3. then check the common login account listed below:", "\nOnly in this node's version 7: node desk (", "\nCommon login account\n  admin -> ops"} {
		if !strings.Contains(text, line) {
			t.Fatalf("nodes and account lack %q:\n%s", line, text)
		}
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
