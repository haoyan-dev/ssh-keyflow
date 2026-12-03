package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/pake"
	"ssh-keyflow/internal/roster"
)

const joinCode = "482190673315"

// joinAdmin is an admin node with a signed version 1.
func joinAdmin(t *testing.T) (home string, runner app.Runner) {
	t.Helper()
	home = tempHome(t)
	adminNode(t, home)
	runner = newKeygenRunner(t, always("fleet-pass-1"))
	options, out, _ := fleetOptions(home, runner, true)
	if err := app.InitFleet(context.Background(), options); err != nil {
		t.Fatal(err, out)
	}
	return home, runner
}

// joinMember is a new client node named name.
func joinMember(t *testing.T, name string) string {
	t.Helper()
	home := tempHome(t)
	imported(t, home, name, otherPublicKey)
	if out, err := setNode(t, home, app.NodeRequest{Name: name, Roles: []string{"client"}, Key: name}, true); err != nil {
		t.Fatal(out, err)
	}
	return home
}

type session struct {
	approveErr, joinErr error
	approveOut, joinOut string
}

// joinSession runs fleet approve (code joinCode) and fleet join (typing
// typed) over loopback; configure, if any, adjusts the approving side.
func joinSession(t *testing.T, admin string, adminRunner app.Runner, adminYes bool, member, typed string, memberYes bool, configure ...func(*app.FleetOptions)) session {
	t.Helper()
	approve, approveOut, _ := fleetOptions(admin, adminRunner, adminYes)
	for _, change := range configure {
		change(&approve)
	}
	ready := make(chan net.Addr, 1)
	done := make(chan error, 1)
	go func() {
		done <- app.ApproveJoin(context.Background(), app.JoinOptions{FleetOptions: approve, Listen: "127.0.0.1:0", Timeout: time.Minute,
			Code: joinCode, Ready: func(address net.Addr) { ready <- address }})
	}()
	var address net.Addr
	select {
	case address = <-ready:
	case err := <-done:
		t.Fatal("approve ended before listening:", err, approveOut)
	}
	join, joinOut, _ := acceptOptions(t, member, "", memberYes)
	join.Input = strings.NewReader(typed + "\n")
	joinErr := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: address.String()})
	approveErr := <-done
	return session{approveErr, joinErr, approveOut.String(), joinOut.String()}
}

func TestFleetJoinAndApproveEndToEnd(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinMember(t, "desk")
	result := joinSession(t, admin, runner, true, member, "4821-9067 3315", true)
	if result.approveErr != nil || result.joinErr != nil {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	for _, want := range []string{"One-time code: 4821-9067-3315", "\nAdds node desk\n", "Compare the name, roles and fingerprints with ssh-keyflow node show on desk",
		"Authenticated connection from 127.0.0.1:", "Signed and accepted roster version 2", "The new node accepted roster version 2."} {
		if !strings.Contains(result.approveOut, want) {
			t.Fatalf("approve output lacks %q:\n%s", want, result.approveOut)
		}
	}
	adminFleet := load(t, admin).Fleet
	for _, want := range []string{"Sent this node's description", adminFleet.Roots[0].Fingerprint + ", pinned now (first acceptance)",
		"Run fleet apply to write the roster to this node's SSH files."} {
		if !strings.Contains(result.joinOut, want) {
			t.Fatalf("join output lacks %q:\n%s", want, result.joinOut)
		}
	}
	fleet := load(t, member).Fleet
	if fleet == nil || fleet.ID != adminFleet.ID || fleet.RootKey != nil || fleet.Roots[0].PublicKey != adminFleet.Roots[0].PublicKey ||
		fleet.Accepted.Roster != adminFleet.Accepted.Roster || fleet.Accepted.Version != 2 {
		t.Fatalf("member did not pin and accept version 2: %+v", fleet)
	}
	verifyIndependently(t, *fleet)
	if entries := fleetEntries(t, admin); len(entries) != 2 {
		t.Fatalf("approve left files in fleet/: %v", entries)
	}
}

// joinedMember is a client node named name that joined admin's fleet.
func joinedMember(t *testing.T, admin string, runner app.Runner, name string) string {
	t.Helper()
	member := joinMember(t, name)
	if result := joinSession(t, admin, runner, true, member, joinCode, true); result.approveErr != nil || result.joinErr != nil {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	return member
}

// entry is the roster entry of node id in home's accepted roster.
func entry(t *testing.T, home, id string) roster.Node {
	t.Helper()
	for _, node := range accepted(t, home).Nodes {
		if node.ID == id {
			return node
		}
	}
	t.Fatalf("roster of %s does not list %s", home, id)
	return roster.Node{}
}

// fleet join on a node that pins the admin's fleet updates its entry.
func TestFleetJoinUpdatesTheEntryOfAPinnedNode(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	pins := load(t, member).Fleet.Roots

	// Roles and addresses changed with node set.
	// sshdFixture's host key is the admin node's; desk gets its own.
	dir := filepath.Join(member, "etc-ssh")
	hostKey := generateKey(t, "ed25519", "")
	write(t, filepath.Join(dir, "ssh_host_ed25519_key.pub"), string(read(t, hostKey+".pub")))
	config := filepath.Join(dir, "sshd_config")
	write(t, config, "HostKey "+filepath.Join(dir, "ssh_host_ed25519_key")+"\n")
	if out, err := setNode(t, member, app.NodeRequest{Name: "desk", Roles: []string{"client", "remote"}, Key: "desk",
		Addresses: []string{"desk.lan"}, SSHDConfig: config, SSHDir: dir}, true); err != nil {
		t.Fatal(out, err)
	}
	id := load(t, member).Node.ID
	result := joinSession(t, admin, runner, true, member, joinCode, true)
	if result.approveErr != nil || result.joinErr != nil {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	for _, want := range []string{"\nReplaces the entry of node desk\n", " -> ", "Type yes to replace node desk and sign roster version 3:",
		"The new node accepted roster version 3."} {
		if !strings.Contains(result.approveOut, want) {
			t.Fatalf("approve output lacks %q:\n%s", want, result.approveOut)
		}
	}
	if strings.Contains(result.approveOut, "Publish roster version") {
		t.Fatalf("a fleet without a publish URL was told to publish:\n%s", result.approveOut)
	}
	for _, want := range []string{"as an update of its entry in fleet " + load(t, admin).Fleet.ID, ", pinned; signature verified",
		"2 (accepted) -> 3\n", "Run fleet apply to write the roster to this node's SSH files."} {
		if !strings.Contains(result.joinOut, want) {
			t.Fatalf("join output lacks %q:\n%s", want, result.joinOut)
		}
	}
	if strings.Contains(result.joinOut, "first acceptance") || strings.Contains(result.joinOut, "--repin") {
		t.Fatalf("an update asked to pin a root:\n%s", result.joinOut)
	}
	fleet := load(t, member).Fleet
	if fleet.Accepted.Version != 3 || fleet.Accepted.Roster != load(t, admin).Fleet.Accepted.Roster || !reflect.DeepEqual(fleet.Roots, pins) {
		t.Fatalf("member did not accept version 3 under its pins: %+v", fleet)
	}
	if node := entry(t, member, id); !slices.Contains(node.Roles, "remote") || !slices.Equal(node.Addresses, []string{"desk.lan"}) {
		t.Fatalf("entry not updated: %+v", node)
	}

	// An unchanged entry is signed again with a fresh created_at.
	result = joinSession(t, admin, runner, true, member, joinCode, true)
	if result.approveErr != nil || result.joinErr != nil || !strings.Contains(result.approveOut, "\nEntry of node desk (unchanged)\n") || !strings.Contains(result.approveOut, "The entry is unchanged; signing refreshes created_at.") {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	if accepted(t, member).Version != 4 {
		t.Fatal("member did not accept version 4")
	}

	// A rotated client key is enough: the node proves nothing with the old key.
	oldKeys := entry(t, admin, id).ClientKeys
	rotated := generateKey(t, "ed25519", "")
	imported(t, member, "desk-2", strings.TrimSpace(string(read(t, rotated+".pub"))))
	if out, err := setNode(t, member, app.NodeRequest{Name: "desk", Roles: []string{"client", "remote"}, Key: "desk-2",
		Addresses: []string{"desk.lan"}, SSHDConfig: config, SSHDir: dir}, true); err != nil {
		t.Fatal(out, err)
	}
	result = joinSession(t, admin, runner, true, member, joinCode, true)
	if result.approveErr != nil || result.joinErr != nil || !strings.Contains(result.approveOut, "\nReplaces the entry of node desk\n") {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	if node := entry(t, admin, id); len(node.ClientKeys) != 1 || slices.Equal(node.ClientKeys, oldKeys) || !strings.HasPrefix(string(read(t, rotated+".pub")), node.ClientKeys[0]) {
		t.Fatalf("client key not rotated: %+v", node)
	}
	if accepted(t, member).Version != 5 || !reflect.DeepEqual(load(t, member).Fleet.Roots, pins) {
		t.Fatal("member did not accept version 5 under its pins")
	}
}

// node set (client), fleet join, node update adding the remote role, then
// fleet join as an update: the admin's roster carries the new roles and
// addresses, and the update's reminder names the step that sends them.
func TestNodeUpdateThenFleetJoinUpdatesTheAdminRoster(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	id := load(t, member).Node.ID
	if node := entry(t, admin, id); !slices.Equal(node.Roles, []string{"client"}) || len(node.Addresses) != 0 {
		t.Fatalf("unexpected first entry: %+v", node)
	}

	dir := filepath.Join(member, "etc-ssh")
	hostKey := generateKey(t, "ed25519", "")
	write(t, filepath.Join(dir, "ssh_host_ed25519_key.pub"), string(read(t, hostKey+".pub")))
	config := filepath.Join(dir, "sshd_config")
	write(t, config, "HostKey "+filepath.Join(dir, "ssh_host_ed25519_key")+"\n")
	out, err := updateNode(t, member, app.NodeUpdate{Roles: listPtr("client", "remote"), Addresses: listPtr("desk.lan", "192.0.2.20"),
		SSHDConfig: strPtr(config), SSHDir: dir}, true)
	if err != nil || !strings.Contains(out, "Next:\n  1. on the admin node: ssh-keyflow fleet approve\n  2. then, here: ssh-keyflow fleet join <host[:port]>\n") {
		t.Fatal(out, err)
	}
	if node := entry(t, admin, id); len(node.Addresses) != 0 {
		t.Fatalf("node update changed the roster by itself: %+v", node)
	}

	result := joinSession(t, admin, runner, true, member, joinCode, true)
	if result.approveErr != nil || result.joinErr != nil || !strings.Contains(result.approveOut, "\nReplaces the entry of node desk\n") {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	node := entry(t, admin, id)
	// The canonical roster sorts addresses.
	if !slices.Equal(node.Roles, []string{"client", "remote"}) || !slices.Equal(node.Addresses, []string{"192.0.2.20", "desk.lan"}) ||
		len(node.HostKeys) != 1 || !strings.HasPrefix(string(read(t, hostKey+".pub")), node.HostKeys[0]) || node.Name != "desk" {
		t.Fatalf("admin roster entry not updated: %+v", node)
	}
	if fleet := load(t, member).Fleet; fleet.Accepted.Version != 3 || fleet.Accepted.Roster != load(t, admin).Fleet.Accepted.Roster {
		t.Fatalf("member did not accept the admin's version 3: %+v", fleet)
	}
}

// In a fleet with a publish URL, fleet approve fetches first and reminds the
// admin to publish what it signed.
func TestFleetJoinUpdateRemindsToPublish(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	site := filepath.Join(t.TempDir(), "site")
	url, client, requests := serveDir(t, site)
	if out, _, err := signOn(t, admin, runner, func(options *app.FleetOptions) { options.Target, options.Client = url, client }, app.SetPublishURL); err != nil {
		t.Fatal(err, out)
	}
	publish(t, admin, site)
	if out, err := acceptExport(t, member, site, false); err != nil {
		t.Fatal(err, out)
	}
	result := joinSession(t, admin, runner, true, member, joinCode, true, func(options *app.FleetOptions) { options.Client = client })
	if result.approveErr != nil || result.joinErr != nil {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	if requests.Load() == 0 || !strings.Contains(result.approveOut, "The new node accepted roster version 4.\nPublish roster version 4 at "+url+" with ssh-keyflow fleet export --out <dir>") {
		t.Fatalf("no fetch (%d) or publish reminder:\n%s", requests.Load(), result.approveOut)
	}
	if accepted(t, member).Version != 4 {
		t.Fatal("member did not accept version 4")
	}

	// A first join signs a new version too, so the reminder is the same.
	publish(t, admin, site)
	newcomer := joinMember(t, "tablet")
	imported(t, newcomer, "tablet-2", strings.TrimSpace(string(read(t, generateKey(t, "ed25519", "")+".pub"))))
	if out, err := setNode(t, newcomer, app.NodeRequest{Name: "tablet", Roles: []string{"client"}, Key: "tablet-2"}, true); err != nil {
		t.Fatal(out, err)
	}
	result = joinSession(t, admin, runner, true, newcomer, joinCode, true, func(options *app.FleetOptions) { options.Client = client })
	if result.approveErr != nil || result.joinErr != nil || !strings.Contains(result.joinOut, "pinned now (first acceptance)") ||
		!strings.Contains(result.approveOut, "The new node accepted roster version 5.\nPublish roster version 5 at "+url+" with ssh-keyflow fleet export --out <dir>") {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
}

// Updates that would change trust are refused with guidance, and change
// nothing on either side.
func TestFleetJoinUpdateRefusals(t *testing.T) {
	admin, _ := joinAdmin(t)
	backup := generateKey(t, "ed25519", "backup-pass-2")
	runner := newKeygenRunner(t, func(command app.Command) string {
		if slices.Contains(command.Args, backup) {
			return "backup-pass-2"
		}
		return "fleet-pass-1"
	})
	member := joinedMember(t, admin, runner, "desk")

	// A node pinning another fleet is refused by the admin before any plan.
	other, otherRunner := joinAdmin(t)
	before, beforeMember := read(t, statePath(other)), read(t, statePath(member))
	result := joinSession(t, other, otherRunner, true, member, joinCode, true)
	if result.approveErr == nil || !strings.Contains(result.approveErr.Error(), "pins another fleet") ||
		result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "the admin node refused this node: the joining node pins another fleet") ||
		!strings.HasSuffix(result.joinErr.Error(), "; nothing was changed\nNext:\n  1. on the joining node, to join fleet "+load(t, other).Fleet.ID+": ssh-keyflow fleet leave") {
		t.Fatal(result.approveErr, result.joinErr)
	}
	assertRefusal(t, result.approveErr, "the joining node pins another fleet ("+load(t, member).Fleet.ID+", not "+load(t, other).Fleet.ID+")",
		"on the joining node, to join fleet "+load(t, other).Fleet.ID+": ssh-keyflow fleet leave")
	assertRefusal(t, result.joinErr, "the admin node refused this node: the joining node pins another fleet ("+load(t, member).Fleet.ID+", not "+load(t, other).Fleet.ID+"); nothing was changed",
		"on the joining node, to join fleet "+load(t, other).Fleet.ID+": ssh-keyflow fleet leave")
	if strings.Contains(result.approveOut, "Sign roster version") {
		t.Fatalf("a plan was shown for another fleet:\n%s", result.approveOut)
	}
	unchanged(t, other, before, "a refused join of another fleet")
	unchanged(t, member, beforeMember, "a refused join of another fleet")

	// A node with a root key signs its own entry.
	admin2 := read(t, statePath(admin))
	join, _, _ := acceptOptions(t, admin, "", true)
	join.Input = strings.NewReader(joinCode + "\n")
	if err := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: "127.0.0.1:1"}); err == nil || !strings.Contains(err.Error(), "fleet sign") {
		t.Fatal(err)
	}
	unchanged(t, admin, admin2, "a join on an admin node")

	// A version signed by a root the node does not pin needs --repin: refused.
	if out, err := edit(t, app.AddRoot, admin, runner, backup+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	if out, err := edit(t, app.UseRoot, admin, runner, backup, true, false); err != nil {
		t.Fatal(err, out)
	}
	beforeMember = read(t, statePath(member))
	result = joinSession(t, admin, runner, true, member, joinCode, true)
	if result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "the admin node signed roster version 4, but fleet join never accepts a version that needs fleet accept --repin") ||
		!strings.Contains(result.joinErr.Error(), "not a pinned root") || !strings.HasSuffix(result.joinErr.Error(), "; rejected; nothing was changed\nNext:\n  1. get the files, on the admin node: ssh-keyflow fleet export --out <dir>\n"+
		"  2. if the admin node added this root in a version this node missed, compare its fingerprint on the admin node: ssh-keyflow fleet show\n"+
		"  3. then, here: ssh-keyflow fleet accept --repin <dir>") ||
		!strings.Contains(result.approveOut, "the new node did not accept it") {
		t.Fatal(result.approveErr, result.joinErr, result.approveOut)
	}
	unchanged(t, member, beforeMember, "a join that needs --repin")
}

// A version that forks from the node's accepted one in a chained fleet needs
// --supersede: refused, pointing to the published files.
func TestFleetJoinUpdateRefusesAFork(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	const url = "https://keys.example/fleet/"
	offline := func(options *app.FleetOptions) { options.Offline = true }
	if out, _, err := signOn(t, admin, runner, func(options *app.FleetOptions) { options.Target = url }, app.SetPublishURL); err != nil {
		t.Fatal(err, out)
	}
	if out, err := acceptExport(t, member, exportFleet(t, admin), false); err != nil {
		t.Fatal(err, out)
	}
	// The member accepts a version 4 that the admin node then loses.
	adminState := read(t, statePath(admin))
	adminChain, chainErr := os.ReadFile(chainPath(admin))
	lostSecond := time.Now().UTC().Truncate(time.Second)
	if out, _, err := signOn(t, admin, runner, offline, app.SignFleet); err != nil {
		t.Fatal(err, out)
	}
	if out, err := acceptExport(t, member, exportFleet(t, admin), false); err != nil {
		t.Fatal(err, out)
	}
	// created_at has one-second resolution: a join signed in the same second
	// as the lost version 4 would sign the same bytes, and no fork exists.
	for !time.Now().UTC().Truncate(time.Second).After(lostSecond.Add(time.Second)) {
		time.Sleep(20 * time.Millisecond)
	}
	write(t, statePath(admin), string(adminState))
	if chainErr == nil {
		write(t, chainPath(admin), string(adminChain))
	}
	before := read(t, statePath(member))
	result := joinSession(t, admin, runner, true, member, joinCode, true, offline)
	if result.approveErr != nil || result.joinErr == nil ||
		!strings.Contains(result.joinErr.Error(), "the admin node signed roster version 4, but fleet join never accepts a version that needs fleet accept --supersede") ||
		!strings.Contains(result.joinErr.Error(), "the fleet forked") ||
		!strings.Contains(result.joinErr.Error(), "(or download roster.json, roster.json.sig and fleet-root.pub from "+url+" into <dir> once it is published)\n  2. to replace this node's version with it, here: ssh-keyflow fleet accept --supersede <dir>") {
		t.Fatal(result.approveErr, result.joinErr, result.approveOut)
	}
	unchanged(t, member, before, "a join that needs --supersede")
}

// fakeAdmin serves one join on loopback as an admin node would up to the
// request, then runs reply; it reports the request and any error.
type fakeExchange struct {
	request []byte
	err     error
}

func fakeAdmin(t *testing.T, reply func(*pake.Channel) error) (string, <-chan fakeExchange) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	done := make(chan fakeExchange, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- fakeExchange{err: err}
			return
		}
		defer conn.Close()
		channel, err := pake.Handshake(conn, pake.B, joinCode, pake.ReadTimeout)
		if err != nil {
			done <- fakeExchange{err: fmt.Errorf("handshake: %w", err)}
			return
		}
		request, err := channel.Receive()
		if err != nil {
			done <- fakeExchange{err: fmt.Errorf("receive request: %w", err)}
			return
		}
		done <- fakeExchange{request: request, err: reply(channel)}
	}()
	return listener.Addr().String(), done
}

// exchanged waits for the fake admin and fails on its error.
func exchanged(t *testing.T, done <-chan fakeExchange) []byte {
	t.Helper()
	select {
	case result := <-done:
		if result.err != nil {
			t.Fatal("fake admin:", result.err)
		}
		return result.request
	case <-time.After(time.Minute):
		t.Fatal("fake admin did not finish")
		return nil
	}
}

// fakeJoin runs fleet join on home against address.
func fakeJoin(t *testing.T, home, address string) error {
	t.Helper()
	join, _, _ := acceptOptions(t, home, "", true)
	join.Input = strings.NewReader(joinCode + "\n")
	return app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: address})
}

// The node checks the fleet of the received roster itself: an admin node that
// ignored fleet_id and sent its own fleet's roster is refused.
func TestFleetJoinRejectsARosterOfAnotherFleet(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	other, _ := joinAdmin(t)
	export := exportFleet(t, other)
	decision, err := json.Marshal(map[string]string{
		"roster":    base64.StdEncoding.EncodeToString(read(t, filepath.Join(export, "roster.json"))),
		"signature": base64.StdEncoding.EncodeToString(read(t, filepath.Join(export, "roster.json.sig"))),
		"root":      strings.TrimSpace(string(read(t, filepath.Join(export, "fleet-root.pub")))),
	})
	if err != nil {
		t.Fatal(err)
	}
	address, done := fakeAdmin(t, func(channel *pake.Channel) error {
		if err := channel.Send(decision); err != nil {
			return fmt.Errorf("send decision: %w", err)
		}
		result, err := channel.Receive()
		if err != nil {
			return fmt.Errorf("receive result: %w", err)
		}
		if string(result) != `{"accepted":false}` {
			return fmt.Errorf("result %s, want not accepted", result)
		}
		return nil
	})
	before := read(t, statePath(member))
	err = fakeJoin(t, member, address)
	request := exchanged(t, done)
	if err == nil || !strings.Contains(err.Error(), "this node pins fleet "+load(t, admin).Fleet.ID) || !strings.Contains(err.Error(), "; rejected; nothing was changed\nNext:\n  1. to join fleet "+load(t, other).Fleet.ID+": ssh-keyflow fleet leave") {
		t.Fatal(err)
	}
	if !strings.Contains(string(request), `"fleet_id":"`+load(t, admin).Fleet.ID+`"`) {
		t.Fatalf("the request did not name the pinned fleet: %s", request)
	}
	unchanged(t, member, before, "a roster of another fleet")
}

// A first join sends no fleet_id, so admin nodes before v0.17.0 accept it.
func TestFleetFirstJoinSendsNoFleetID(t *testing.T) {
	address, done := fakeAdmin(t, func(channel *pake.Channel) error {
		if err := channel.Send([]byte(`{"refused":"test"}`)); err != nil {
			return fmt.Errorf("send refusal: %w", err)
		}
		return nil
	})
	err := fakeJoin(t, joinMember(t, "desk"), address)
	request := exchanged(t, done)
	if err == nil || !strings.Contains(err.Error(), "test") {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(request, &fields); err != nil || len(fields) != 1 || fields["node"] == nil {
		t.Fatalf("a first join request should hold only node: %v %v", fields, err)
	}
}

// An admin node before v0.17.0 cannot read fleet_id and closes the
// connection; the updating node says why and what to do.
func TestFleetJoinUpdateExplainsAnOlderAdminNode(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	address, done := fakeAdmin(t, func(*pake.Channel) error { return nil })
	before := read(t, statePath(member))
	err := fakeJoin(t, member, address)
	exchanged(t, done)
	if err == nil || !strings.Contains(err.Error(), "closed the connection without a decision") ||
		!strings.HasSuffix(err.Error(), "; nothing was changed\nNext:\n  1. on the admin node: upgrade SSH KeyFlow\n"+
			"  2. or, to update this node's entry without fleet join, here: ssh-keyflow node export --out <dir>\n"+
			"  3. then, on the admin node, with a copy of the directory: ssh-keyflow fleet add <dir>\n"+
			"  4. then, on the admin node: ssh-keyflow fleet export --out <dir>\n"+
			"  5. then, here, with a copy of that directory: ssh-keyflow fleet accept <dir>") ||
		!errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	unchanged(t, member, before, "a join an older admin node could not read")
}

func TestFleetJoinWrongCodeChangesNothing(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinMember(t, "desk")
	before, beforeMember := read(t, statePath(admin)), read(t, statePath(member))
	result := joinSession(t, admin, runner, true, member, "482190673316", true)
	if result.approveErr == nil || !strings.Contains(result.approveErr.Error(), "wrong code") ||
		result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "wrong code") {
		t.Fatal(result.approveErr, result.joinErr)
	}
	if strings.Contains(result.approveOut, "desk") || strings.Contains(result.approveOut, "connection from") || !bytes.Equal(before, read(t, statePath(admin))) || !bytes.Equal(beforeMember, read(t, statePath(member))) {
		t.Fatal("a wrong code showed or changed something", result.approveOut)
	}
}

func TestFleetJoinRefusals(t *testing.T) {
	admin, runner := joinAdmin(t)

	// The admin declines: nothing is signed or pinned.
	member := joinMember(t, "desk")
	before := read(t, statePath(admin))
	result := joinSession(t, admin, runner, false, member, joinCode, true)
	if !errors.Is(result.approveErr, app.ErrCancelled) || result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "the admin declined") {
		t.Fatal(result.approveErr, result.joinErr)
	}
	if !bytes.Equal(before, read(t, statePath(admin))) || load(t, member).Fleet != nil {
		t.Fatal("a declined approval changed state")
	}

	// A taken name is a fleet add refusal, sent to the new node.
	taken := joinMember(t, "laptop")
	result = joinSession(t, admin, runner, true, taken, joinCode, true)
	if result.approveErr == nil || !strings.Contains(result.approveErr.Error(), "already used") ||
		result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "already used") {
		t.Fatal(result.approveErr, result.joinErr)
	}
	if !bytes.Equal(before, read(t, statePath(admin))) || load(t, taken).Fleet != nil {
		t.Fatal("a refused join changed state")
	}

	// The new node declines: the admin has signed, the node pins nothing.
	result = joinSession(t, admin, runner, true, member, joinCode, false)
	if result.approveErr != nil || !errors.Is(result.joinErr, app.ErrCancelled) || !strings.Contains(result.approveOut, "the new node did not accept it") {
		t.Fatal(result.approveErr, result.joinErr, result.approveOut)
	}
	if load(t, member).Fleet != nil {
		t.Fatal("a declined join pinned a root")
	}
	if signed, err := roster.Parse([]byte(load(t, admin).Fleet.Accepted.Roster)); err != nil || signed.Version != 2 {
		t.Fatal("admin did not sign version 2", err)
	}
}

func TestFleetApproveAndJoinPreconditions(t *testing.T) {
	member := joinMember(t, "desk")
	approve, _, _ := fleetOptions(member, nil, true)
	if err := app.ApproveJoin(context.Background(), app.JoinOptions{FleetOptions: approve, Listen: "127.0.0.1:0", Timeout: time.Minute}); err == nil ||
		err.Error() != "no fleet\nNext:\n  1. here: ssh-keyflow fleet init --login-account <name>" {
		t.Fatal(err)
	}

	admin, runner := joinAdmin(t)
	approve, out, _ := fleetOptions(admin, runner, true)
	start := time.Now()
	if err := app.ApproveJoin(context.Background(), app.JoinOptions{FleetOptions: approve, Listen: "127.0.0.1:0", Timeout: 200 * time.Millisecond}); err == nil ||
		!strings.Contains(err.Error(), "no node joined within") || time.Since(start) > 10*time.Second {
		t.Fatal(err, out)
	}
	if !strings.Contains(out.String(), "One-time code: ") {
		t.Fatal(out)
	}

	bare := tempHome(t)
	join, _, _ := acceptOptions(t, bare, "", true)
	if err := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: "127.0.0.1"}); err == nil || !strings.Contains(err.Error(), "node set") {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "bad host", "a:b:c", "admin.lan:abc", "admin.lan:0", "admin.lan:99999", ":7422", "[admin.lan"} {
		if err := app.CheckJoinAddress(bad); !errors.Is(err, app.ErrInvalidInput) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	for _, good := range []string{"admin.lan", "10.0.0.1:9000", "fe80::1", "[fe80::1]:7422"} {
		if err := app.CheckJoinAddress(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
	join, _, _ = acceptOptions(t, member, "", true)
	join.Input = strings.NewReader("1234\n")
	if err := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: "127.0.0.1:1"}); err == nil || !strings.Contains(err.Error(), "digits") {
		t.Fatal(err)
	}
}

// hookWriter calls hook when a write contains marker.
type hookWriter struct {
	bytes.Buffer
	marker string
	hook   func()
}

func (writer *hookWriter) Write(data []byte) (int, error) {
	if strings.Contains(string(data), writer.marker) {
		writer.hook()
	}
	return writer.Buffer.Write(data)
}

// The accepted roster is replaced right after fleet approve signs, so it
// does not list the joining node: approve refuses on both sides.
func TestFleetApproveRefusesARosterChangedWhileSigning(t *testing.T) {
	admin, runner := joinAdmin(t)
	before := string(read(t, statePath(admin)))
	result := joinSession(t, admin, runner, true, joinMember(t, "desk"), joinCode, true, func(options *app.FleetOptions) {
		options.Output = &hookWriter{marker: "Signed and accepted roster version 2", hook: func() {
			if err := os.WriteFile(statePath(admin), []byte(before), 0600); err != nil {
				t.Error(err)
			}
		}}
	})
	reason := "the accepted roster changed while signing and does not list the new node"
	steps := []string{"here: ssh-keyflow fleet show", "here: ssh-keyflow fleet approve"}
	assertRefusal(t, result.approveErr, reason, steps...)
	assertRefusal(t, result.joinErr, "the admin node refused this node: "+reason+"; nothing was changed", steps...)
}
