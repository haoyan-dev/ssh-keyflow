package app_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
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
	for _, want := range []string{"One-time code: 4821-9067-3315", "Adds node desk:", "Compare the name, roles and fingerprints with node show on desk",
		"Authenticated connection from 127.0.0.1:", "Signed and accepted roster version 2", "The new node accepted roster version 2."} {
		if !strings.Contains(result.approveOut, want) {
			t.Fatalf("approve output lacks %q:\n%s", want, result.approveOut)
		}
	}
	adminFleet := load(t, admin).Fleet
	for _, want := range []string{"Sent this node's description", "First acceptance: this pins fleet root key " + adminFleet.Roots[0].Fingerprint,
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
	for _, want := range []string{"Replaces the entry of node desk:", "  was: ", "  now: ", "Type yes to replace node desk and sign roster version 3:",
		"The new node accepted roster version 3."} {
		if !strings.Contains(result.approveOut, want) {
			t.Fatalf("approve output lacks %q:\n%s", want, result.approveOut)
		}
	}
	if strings.Contains(result.approveOut, "Publish roster version") {
		t.Fatalf("a fleet without a publish URL was told to publish:\n%s", result.approveOut)
	}
	for _, want := range []string{"as an update of its entry in fleet " + load(t, admin).Fleet.ID, "Signature verified against pinned root",
		"Changes since accepted version 2:", "Run fleet apply to write the roster to this node's SSH files."} {
		if !strings.Contains(result.joinOut, want) {
			t.Fatalf("join output lacks %q:\n%s", want, result.joinOut)
		}
	}
	if strings.Contains(result.joinOut, "First acceptance") || strings.Contains(result.joinOut, "Repin") {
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
	if result.approveErr != nil || result.joinErr != nil || !strings.Contains(result.approveOut, "The entry of node desk is unchanged; signing refreshes created_at.") {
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
	if result.approveErr != nil || result.joinErr != nil || !strings.Contains(result.approveOut, "Replaces the entry of node desk:") {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	if node := entry(t, admin, id); len(node.ClientKeys) != 1 || slices.Equal(node.ClientKeys, oldKeys) || !strings.HasPrefix(string(read(t, rotated+".pub")), node.ClientKeys[0]) {
		t.Fatalf("client key not rotated: %+v", node)
	}
	if accepted(t, member).Version != 5 || !reflect.DeepEqual(load(t, member).Fleet.Roots, pins) {
		t.Fatal("member did not accept version 5 under its pins")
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
	if requests.Load() == 0 || !strings.Contains(result.approveOut, "The new node accepted roster version 4.\nPublish roster version 4 at "+url+" with fleet export") {
		t.Fatalf("no fetch (%d) or publish reminder:\n%s", requests.Load(), result.approveOut)
	}
	if accepted(t, member).Version != 4 {
		t.Fatal("member did not accept version 4")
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
		result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "run fleet leave on the joining node first") {
		t.Fatal(result.approveErr, result.joinErr)
	}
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
	if result.joinErr == nil || !strings.Contains(result.joinErr.Error(), "not a pinned root") || !strings.Contains(result.joinErr.Error(), "--repin") ||
		!strings.Contains(result.approveOut, "the new node did not accept it") {
		t.Fatal(result.approveErr, result.joinErr, result.approveOut)
	}
	unchanged(t, member, beforeMember, "a join that needs --repin")
}

// The node checks the fleet of the received roster itself: an admin node that
// ignored fleet_id and sent its own fleet's roster is refused.
func TestFleetJoinRejectsARosterOfAnotherFleet(t *testing.T) {
	admin, runner := joinAdmin(t)
	member := joinedMember(t, admin, runner, "desk")
	other, _ := joinAdmin(t)
	export := exportFleet(t, other)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	decision, err := json.Marshal(map[string]string{
		"roster":    base64.StdEncoding.EncodeToString(read(t, filepath.Join(export, "roster.json"))),
		"signature": base64.StdEncoding.EncodeToString(read(t, filepath.Join(export, "roster.json.sig"))),
		"root":      strings.TrimSpace(string(read(t, filepath.Join(export, "fleet-root.pub")))),
	})
	if err != nil {
		t.Fatal(err)
	}
	sent := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			sent <- err.Error()
			return
		}
		defer conn.Close()
		channel, err := pake.Handshake(conn, pake.B, joinCode, pake.ReadTimeout)
		if err != nil {
			sent <- err.Error()
			return
		}
		request, _ := channel.Receive()
		channel.Send(decision)
		channel.Receive()
		sent <- string(request)
	}()
	before := read(t, statePath(member))
	join, _, _ := acceptOptions(t, member, "", true)
	join.Input = strings.NewReader(joinCode + "\n")
	err = app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: listener.Addr().String()})
	if err == nil || !strings.Contains(err.Error(), "this node pins fleet "+load(t, admin).Fleet.ID) || !strings.Contains(err.Error(), "run fleet leave first") {
		t.Fatal(err)
	}
	if request := <-sent; !strings.Contains(request, `"fleet_id":"`+load(t, admin).Fleet.ID+`"`) {
		t.Fatalf("the request did not name the pinned fleet: %s", request)
	}
	unchanged(t, member, before, "a roster of another fleet")
}

// A first join sends no fleet_id, so admin nodes before v0.17.0 accept it.
func TestFleetFirstJoinSendsNoFleetID(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	sent := make(chan []byte, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			sent <- nil
			return
		}
		defer conn.Close()
		channel, err := pake.Handshake(conn, pake.B, joinCode, pake.ReadTimeout)
		if err != nil {
			sent <- nil
			return
		}
		request, _ := channel.Receive()
		channel.Send([]byte(`{"refused":"test"}`))
		sent <- request
	}()
	join, _, _ := acceptOptions(t, joinMember(t, "desk"), "", true)
	join.Input = strings.NewReader(joinCode + "\n")
	if err := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: listener.Addr().String()}); err == nil || !strings.Contains(err.Error(), "test") {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(<-sent, &fields); err != nil || len(fields) != 1 || fields["node"] == nil {
		t.Fatalf("a first join request should hold only node: %v %v", fields, err)
	}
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
		!strings.Contains(err.Error(), "run fleet init") {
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
