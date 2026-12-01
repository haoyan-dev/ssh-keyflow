package app_test

import (
	"bytes"
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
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

	// A node that pins a fleet cannot join again.
	join, _, _ := acceptOptions(t, member, "", true)
	join.Input = strings.NewReader(joinCode + "\n")
	if err := app.JoinFleet(context.Background(), app.JoinOptions{FleetOptions: join, Address: "127.0.0.1:1"}); err == nil || !strings.Contains(err.Error(), "already pins fleet") || !strings.Contains(err.Error(), "run fleet leave first") {
		t.Fatal(err)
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
