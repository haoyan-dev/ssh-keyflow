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
func fingerprints(test *testing.T, want string, seeds ...byte) string {
	test.Helper()
	var pairs []string
	for _, seed := range seeds {
		key, err := roster.ParsePublicKey(edKey(seed), false)
		if err != nil {
			test.Fatal(err)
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
  Login account  admin
  Client key     ssh-ed25519 {FP1}
  Host key       ssh-ed25519 {FP2}

Node vps
  Addresses      203.0.113.5, vps.example.com
  Port           2222
  Login account  deploy
  Host key       ssh-ed25519 {FP3}

Node phone{PHONE}
  Client key  ssh-ed25519 {FP4}

Node v6
  Addresses      2001:db8::1
  Port           22
  Login account  admin
  Host key       ssh-ed25519 {FP5}
`

func TestDescribeRosterAdminClientRemoteWithPublishURL(test *testing.T) {
	got := app.DescribeRoster(showRecord(showRoster("https://keys.example/fleet/"), laptopID, true), showNow)
	want := `Fleet
  ID             fleet-efefefefefefefefefefefefefefefef
  Version        3
  Created        2026-11-30T00:00:00Z (2 days old)
  SHA-256        0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f
  Login account  admin
  Publish URL    https://keys.example/fleet/
  Admin node     yes (this node holds the fleet root key)

Roots
  SHA256:root

Nodes (4; * this node)
     NAME    ROLES          ADDRESSES                    ID
  *  laptop  client,remote  laptop.lan                   node-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
     vps     remote         203.0.113.5,vps.example.com  node-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
     phone   client         -                            node-cccccccccccccccccccccccccccccccc
     v6      remote         2001:db8::1                  node-dddddddddddddddddddddddddddddddd

SSH aliases on this node (after fleet apply)
  ssh vps  -> deploy@203.0.113.5:2222
  ssh v6   -> admin@[2001:db8::1]:22
` + strings.NewReplacer("{LAPTOP}", " (this node)", "{PHONE}", "").Replace(fleetShowNodes)
	if want = fingerprints(test, want, 1, 2, 3, 4, 5); got != want {
		test.Fatalf("fleet show:\n%s\nwant:\n%s", got, want)
	}
}

func TestDescribeRosterMemberClientOnlyWithoutPublishURL(test *testing.T) {
	got := app.DescribeRoster(showRecord(showRoster(""), phoneID, false), showNow)
	want := `Fleet
  ID             fleet-efefefefefefefefefefefefefefefef
  Version        3
  Created        2026-11-30T00:00:00Z (2 days old)
  SHA-256        0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f
  Login account  admin
  Admin node     no

Roots
  SHA256:root

Nodes (4; * this node)
     NAME    ROLES          ADDRESSES                    ID
     laptop  client,remote  laptop.lan                   node-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
     vps     remote         203.0.113.5,vps.example.com  node-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
  *  phone   client         -                            node-cccccccccccccccccccccccccccccccc
     v6      remote         2001:db8::1                  node-dddddddddddddddddddddddddddddddd

SSH aliases on this node (after fleet apply)
  ssh laptop  -> admin@laptop.lan:22
  ssh vps     -> deploy@203.0.113.5:2222
  ssh v6      -> admin@[2001:db8::1]:22
` + strings.NewReplacer("{LAPTOP}", "", "{PHONE}", " (this node)").Replace(fleetShowNodes)
	if want = fingerprints(test, want, 1, 2, 3, 4, 5); got != want {
		test.Fatalf("fleet show:\n%s\nwant:\n%s", got, want)
	}
}

// Every case without aliases names why, and an unreadable key or a node
// without keys still prints a line.
func TestDescribeRosterAliasReasons(test *testing.T) {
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
		test.Run(example.name, func(test *testing.T) {
			got := app.DescribeRoster(example.record, showNow)
			if !strings.Contains(got, "SSH aliases on this node (after fleet apply)\n  "+example.want+"\n\n") || strings.Contains(got, "  ssh ") {
				test.Fatalf("fleet show:\n%s", got)
			}
			if marked := example.record.Self == vpsID || example.record.Self == laptopID; marked != strings.Contains(got, "\n  *  ") {
				test.Fatalf("only a listed node is marked:\n%s", got)
			}
		})
	}
	odd := showRoster("")
	odd.Nodes = []roster.Node{{ID: phoneID, Name: "phone", Roles: []string{"client"}, ClientKeys: []string{"ssh-ed25519 !!"}}, {ID: vpsID, Name: "bare", Roles: []string{"client"}}}
	got := app.DescribeRoster(showRecord(odd, "", false), time.Time{})
	if !strings.Contains(got, "\nNode phone\n  Client key  unreadable (") || !strings.Contains(got, "; compare with --json\n") || !strings.Contains(got, "\nNode bare\n  Keys  (none)\n") {
		test.Fatalf("fleet show:\n%s", got)
	}
}

func TestDescribeNode(test *testing.T) {
	admin := app.NodeView{IsAdmin: true, Node: &app.RosterNode{ID: laptopID, Name: "laptop", Roles: []string{"client", "remote"}, LoginAccount: "me",
		Addresses: []string{"10.0.0.2", "laptop.lan"}, Port: 2200, ClientKeys: []string{edKey(1)}, HostKeys: []string{edKey(2), edKey(3)}}}
	member := app.NodeView{Node: &app.RosterNode{ID: phoneID, Name: "phone", Roles: []string{"client"}, ClientKeys: []string{edKey(4)}}}
	remote := app.NodeView{Node: &app.RosterNode{ID: vpsID, Name: "vps", Roles: []string{"remote"}, Addresses: []string{"vps.example.com"}, HostKeys: []string{edKey(5)}}}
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
  Client key  ssh-ed25519 {FP1}

Remote role
  Addresses      10.0.0.2, laptop.lan
  Port           2200
  Login account  me
  Host key       ssh-ed25519 {FP2}
  Host key       ssh-ed25519 {FP3}
`},
		{"member client only", member, `Node
  Name        phone
  ID          node-cccccccccccccccccccccccccccccccc
  Roles       client
  Admin node  no

Client role
  Client key  ssh-ed25519 {FP4}

Remote role
  Not set: other nodes cannot connect to this node.
  To accept connections: node update --roles client,remote --addresses <host>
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
  Host key       ssh-ed25519 {FP5}
`},
		{"no description", app.NodeView{IsAdmin: true}, "No node description yet.\nNext:\n  1. node set --name <name> --roles <roles>\n"},
	} {
		test.Run(example.name, func(test *testing.T) {
			if got, want := app.DescribeNode(example.view), fingerprints(test, example.want, 1, 2, 3, 4, 5); got != want {
				test.Fatalf("node show:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestDescribeKeys(test *testing.T) {
	if got := app.DescribeKeys(state.State{}); got != "Key pairs\n  (none)\n" {
		test.Fatalf("empty keys list: %q", got)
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

Unfinished creations (finish one with resume --id <id>)
  ID          NAME  STAGE    CREATED
  creation-3  new   pending  2026-12-01T00:00:00Z
`
	if got := app.DescribeKeys(document); got != want {
		test.Fatalf("keys list:\n%s\nwant:\n%s", got, want)
	}
	document.Keys = nil
	if got := app.DescribeKeys(document); !strings.HasPrefix(got, "Key pairs\n  (none)\n\nUnfinished creations") {
		test.Fatalf("keys list with only creations:\n%s", got)
	}
}

func TestShowEmptyTexts(test *testing.T) {
	if app.NoRosterText != "No accepted roster yet.\nNext:\n  1. On the admin node: fleet init --login-account <name>\n  2. On another node: fleet join <host[:port]> (with fleet approve on the admin node)\n" {
		test.Fatalf("no roster: %q", app.NoRosterText)
	}
}
