package app_test

import (
	"strings"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

// fingerprints replaces {FP<seed>} in want with the fingerprint of edKey(seed).
func fingerprints(t *testing.T, want string, seeds ...byte) string {
	t.Helper()
	var pairs []string
	for _, seed := range seeds {
		key, err := roster.ParsePublicKey(edKey(seed), false)
		if err != nil {
			t.Fatal(err)
		}
		pairs = append(pairs, "{FP"+string('0'+seed)+"}", key.Fingerprint)
	}
	return strings.NewReplacer(pairs...).Replace(want)
}

var (
	laptopID = "node-" + strings.Repeat("aa", 16)
	vpsID    = "node-" + strings.Repeat("bb", 16)
	phoneID  = "node-" + strings.Repeat("cc", 16)
	v6ID     = "node-" + strings.Repeat("dd", 16)
	showNow  = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
)

// showRoster holds a client+remote laptop, a remote-only vps with its own
// port and login account, a client-only phone and a remote on an IPv6 address.
func showRoster(publishURL string) roster.Roster {
	return roster.Roster{FleetID: "fleet-" + strings.Repeat("ef", 16), Version: 3, CreatedAt: "2026-11-30T00:00:00Z", LoginAccount: "admin", PublishURL: publishURL,
		Nodes: []roster.Node{
			{ID: laptopID, Name: "laptop", Roles: []string{"client", "remote"}, Addresses: []string{"laptop.lan"}, ClientKeys: []string{edKey(1)}, HostKeys: []string{edKey(2)}},
			{ID: vpsID, Name: "vps", Roles: []string{"remote"}, LoginAccount: "deploy", Addresses: []string{"203.0.113.5", "vps.example.com"}, Port: 2222, HostKeys: []string{edKey(3)}},
			{ID: phoneID, Name: "phone", Roles: []string{"client"}, ClientKeys: []string{edKey(4)}},
			{ID: v6ID, Name: "v6", Roles: []string{"remote"}, Addresses: []string{"2001:db8::1"}, HostKeys: []string{edKey(5)}},
		}}
}

func showRecord(parsed roster.Roster, self string, admin bool) app.FleetRecord {
	return app.FleetRecord{Roots: []app.FleetRoot{{Fingerprint: "SHA256:root"}}, SHA256: strings.Repeat("0f", 32), Parsed: parsed, IsAdmin: admin, Self: self}
}

const fleetShowNodes = `
Node laptop{LAPTOP}
  Addresses      laptop.lan
  Port           22
  Login account  admin (the fleet's common account)
  Client keys    ssh-ed25519 {FP1}
  Host keys      ssh-ed25519 {FP2}

Node vps
  Addresses      203.0.113.5, vps.example.com
  Port           2222
  Login account  deploy
  Host keys      ssh-ed25519 {FP3}

Node phone{PHONE}
  Client keys  ssh-ed25519 {FP4}

Node v6
  Addresses      2001:db8::1
  Port           22
  Login account  admin (the fleet's common account)
  Host keys      ssh-ed25519 {FP5}
`

func TestDescribeRosterAdminClientRemoteWithPublishURL(t *testing.T) {
	got := app.DescribeRoster(showRecord(showRoster("https://keys.example/fleet/"), laptopID, true), showNow)
	want := `Fleet
  ID                    fleet-efefefefefefefefefefefefefefefef
  Version               3
  Created               2026-11-30T00:00:00Z (2 days old)
  SHA-256               0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f
  Common login account  admin
  Publish URL           https://keys.example/fleet/
  Admin node            yes (this node holds the fleet root key)

Roots
  SHA256:root

Nodes (4; * this node)
     NAME    ROLES          ADDRESSES                     ID
  *  laptop  client,remote  laptop.lan                    node-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
     vps     remote         203.0.113.5, vps.example.com  node-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
     phone   client         (none)                        node-cccccccccccccccccccccccccccccccc
     v6      remote         2001:db8::1                   node-dddddddddddddddddddddddddddddddd

SSH aliases on this node (after fleet apply)
  ssh vps  -> deploy@203.0.113.5:2222
  ssh v6   -> admin@[2001:db8::1]:22
` + strings.NewReplacer("{LAPTOP}", " (this node)", "{PHONE}", "").Replace(fleetShowNodes)
	if want = fingerprints(t, want, 1, 2, 3, 4, 5); got != want {
		t.Fatalf("fleet show:\n%s\nwant:\n%s", got, want)
	}
}

func TestDescribeRosterMemberClientOnlyWithoutPublishURL(t *testing.T) {
	got := app.DescribeRoster(showRecord(showRoster(""), phoneID, false), showNow)
	want := `Fleet
  ID                    fleet-efefefefefefefefefefefefefefefef
  Version               3
  Created               2026-11-30T00:00:00Z (2 days old)
  SHA-256               0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f
  Common login account  admin
  Admin node            no

Roots
  SHA256:root

Nodes (4; * this node)
     NAME    ROLES          ADDRESSES                     ID
     laptop  client,remote  laptop.lan                    node-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
     vps     remote         203.0.113.5, vps.example.com  node-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
  *  phone   client         (none)                        node-cccccccccccccccccccccccccccccccc
     v6      remote         2001:db8::1                   node-dddddddddddddddddddddddddddddddd

SSH aliases on this node (after fleet apply)
  ssh laptop  -> admin@laptop.lan:22
  ssh vps     -> deploy@203.0.113.5:2222
  ssh v6      -> admin@[2001:db8::1]:22
` + strings.NewReplacer("{LAPTOP}", "", "{PHONE}", " (this node)").Replace(fleetShowNodes)
	if want = fingerprints(t, want, 1, 2, 3, 4, 5); got != want {
		t.Fatalf("fleet show:\n%s\nwant:\n%s", got, want)
	}
}

// Every case without aliases names why, and an unreadable key or a node
// without keys still prints a line.
func TestDescribeRosterAliasReasons(t *testing.T) {
	two := showRoster("")
	two.Nodes = []roster.Node{two.Nodes[0], two.Nodes[2]}
	unknownSelf := "node-" + strings.Repeat("99", 16)
	for _, example := range []struct {
		name   string
		record app.FleetRecord
		want   string
	}{
		{"remote only", showRecord(showRoster(""), vpsID, false), "None: this node lacks the client role, so fleet apply writes no aliases."},
		{"no other remote", showRecord(two, laptopID, true), "None: no other node has the remote role."},
		{"no node description", showRecord(showRoster(""), "", false), "None: this machine has no node description, so fleet apply writes no aliases."},
		{"not in roster", showRecord(showRoster(""), unknownSelf, false), "None: this node is not in roster version 3, so fleet apply writes no aliases."},
	} {
		t.Run(example.name, func(t *testing.T) {
			got := app.DescribeRoster(example.record, showNow)
			if !strings.Contains(got, "SSH aliases on this node (after fleet apply)\n  "+example.want+"\n\n") || strings.Contains(got, "  ssh ") {
				t.Fatalf("fleet show:\n%s", got)
			}
			if marked := example.record.Self == vpsID || example.record.Self == laptopID; marked != strings.Contains(got, "\n  *  ") {
				t.Fatalf("only a listed node is marked:\n%s", got)
			}
		})
	}
	odd := showRoster("")
	odd.Nodes = []roster.Node{{ID: phoneID, Name: "phone", Roles: []string{"client"}, ClientKeys: []string{"ssh-ed25519 !!"}}, {ID: vpsID, Name: "bare", Roles: []string{"client"}}}
	got := app.DescribeRoster(showRecord(odd, "", false), time.Time{})
	if !strings.Contains(got, "\nNode phone\n  Client keys  unreadable (") || !strings.Contains(got, "; compare with --json\n") || !strings.Contains(got, "\nNode bare\n  Client keys  (none)\n") {
		t.Fatalf("fleet show:\n%s", got)
	}
}

func TestDescribeNode(t *testing.T) {
	admin := app.NodeView{IsAdmin: true, Node: &app.RosterNode{ID: laptopID, Name: "laptop", Roles: []string{"client", "remote"}, LoginAccount: "me",
		Addresses: []string{"10.0.0.2", "laptop.lan"}, Port: 2200, ClientKeys: []string{edKey(1)}, HostKeys: []string{edKey(2), edKey(3)}}}
	member := app.NodeView{Node: &app.RosterNode{ID: phoneID, Name: "phone", Roles: []string{"client"}, ClientKeys: []string{edKey(4)}}}
	remote := app.NodeView{Node: &app.RosterNode{ID: vpsID, Name: "vps", Roles: []string{"remote"}, Addresses: []string{"vps.example.com"}, HostKeys: []string{edKey(5)}}}
	withRoster := app.NodeView{CommonAccount: "admin", Node: &app.RosterNode{ID: vpsID, Name: "vps", Roles: []string{"remote"}, Addresses: []string{"vps.example.com"}}}
	for _, example := range []struct {
		name string
		view app.NodeView
		want string
	}{
		{"admin client and remote", admin, `Node
  Name        laptop
  ID          node-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
  Roles       client,remote
  Admin node  yes (this node holds the fleet root key)

Client role
  Client keys  ssh-ed25519 {FP1}

Remote role
  Addresses      10.0.0.2, laptop.lan
  Port           2200
  Login account  me
  Host keys      ssh-ed25519 {FP2}
                 ssh-ed25519 {FP3}
`},
		{"member client only", member, `Node
  Name        phone
  ID          node-cccccccccccccccccccccccccccccccc
  Roles       client
  Admin node  no

Client role
  Client keys  ssh-ed25519 {FP4}

Remote role
  Not set: other nodes cannot connect to this node.
  to accept connections: ssh-keyflow node update --roles client,remote --addresses <host>
`},
		{"remote only", remote, `Node
  Name        vps
  ID          node-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
  Roles       remote
  Admin node  no

Client role
  Not set: this node does not connect to other nodes; fleet apply writes no SSH aliases here.

Remote role
  Addresses      vps.example.com
  Port           22
  Login account  (the fleet's common account)
  Host keys      ssh-ed25519 {FP5}
`},
		{"remote only with a roster", withRoster, `Node
  Name        vps
  ID          node-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
  Roles       remote
  Admin node  no

Client role
  Not set: this node does not connect to other nodes; fleet apply writes no SSH aliases here.

Remote role
  Addresses      vps.example.com
  Port           22
  Login account  admin (the fleet's common account)
  Host keys      (none)
`},
		{"no description", app.NodeView{IsAdmin: true}, "No node description yet.\nNext:\n  1. here: ssh-keyflow node set --name <name> --roles client --key <key> (or, to accept connections too: ssh-keyflow node set --name <name> --roles client,remote --key <key> --addresses <host>)\n"},
	} {
		t.Run(example.name, func(t *testing.T) {
			if got, want := app.DescribeNode(example.view), fingerprints(t, example.want, 1, 2, 3, 4, 5); got != want {
				t.Fatalf("node show:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestDescribeKeys(t *testing.T) {
	if got := app.DescribeKeys(state.State{}); got != "Key pairs\n  (none)\n" {
		t.Fatalf("empty keys list: %q", got)
	}
	document := state.State{
		Keys: []state.Key{
			{ID: "key-1", Name: "laptop", Fingerprint: "SHA256:one", PublicPath: `C:\Users\me\.ssh\laptop.pub`},
			{ID: "key-22", Name: "work-key", Fingerprint: "SHA256:two", PublicPath: "/home/me/.ssh/work-key.pub"},
		},
		Creations: []state.Creation{{ID: "creation-3", Name: "new", Stage: "pending", CreatedAt: "2026-12-01T00:00:00Z"}},
	}
	want := `Key pairs
  ID      NAME      FINGERPRINT  PUBLIC PATH
  key-1   laptop    SHA256:one   C:\Users\me\.ssh\laptop.pub
  key-22  work-key  SHA256:two   /home/me/.ssh/work-key.pub

Unfinished creations (finish one with ssh-keyflow resume --id <id>)
  ID          NAME  STAGE    CREATED
  creation-3  new   pending  2026-12-01T00:00:00Z
`
	if got := app.DescribeKeys(document); got != want {
		t.Fatalf("keys list:\n%s\nwant:\n%s", got, want)
	}
	document.Keys = nil
	if got := app.DescribeKeys(document); !strings.HasPrefix(got, "Key pairs\n  (none)\n\nUnfinished creations") {
		t.Fatalf("keys list with only creations:\n%s", got)
	}
}

func TestShowEmptyTexts(t *testing.T) {
	if app.NoRosterText != "No accepted roster yet.\nNext:\n  1. to start a fleet, here: ssh-keyflow fleet init --login-account <name>\n  2. or, to join a fleet, on its admin node: ssh-keyflow fleet approve\n  3. then, here: ssh-keyflow fleet join <host[:port]>\n  4. or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>\n" {
		t.Fatalf("no roster: %q", app.NoRosterText)
	}
}
