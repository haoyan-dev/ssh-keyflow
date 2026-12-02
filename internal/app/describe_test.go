package app

import (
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
		"sent":       textout.Plan("Sent this node's description.", []textout.Section{nodeSection("This node", node)}),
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
// replaces, has the role.
func TestPlanNodeSectionsListRemoteFieldsOnlyForTheRemoteRole(t *testing.T) {
	client := roster.Node{ID: "node-" + strings.Repeat("aa", 16), Name: "phone", Roles: []string{"client"}}
	remote := client
	remote.Roles, remote.Addresses = []string{"client", "remote"}, []string{"phone.lan"}

	shown := strings.Join(nodeSection("Adds node phone", client).Lines, "\n")
	for _, label := range []string{"Addresses", "Port", "Login account"} {
		if strings.Contains(shown, label) {
			t.Fatalf("a client-only node shows %s:\n%s", label, shown)
		}
	}
	want := []string{"Addresses      phone.lan -> (none)", "Port           22 -> (none)", "Login account  (the fleet's common account) -> (none)"}
	replaced := strings.Join(replacedNodeSection("Replaces node phone", remote, client).Lines, "\n")
	for _, line := range want {
		if !strings.Contains(replaced, line) {
			t.Fatalf("dropping the remote role lacks %q:\n%s", line, replaced)
		}
	}
}
