package app_test

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

// generateKey writes an Ed25519 (or keyType) key pair with passphrase and
// returns the private key path.
func generateKey(t *testing.T, keyType, passphrase string) string {
	t.Helper()
	private := filepath.Join(t.TempDir(), "key")
	if output, err := exec.Command("ssh-keygen", "-q", "-t", keyType, "-N", passphrase, "-C", "backup@example", "-f", private).CombinedOutput(); err != nil {
		t.Fatal(err, string(output))
	}
	return private
}

// exportFleet writes the accepted roster of home to a new directory.
func exportFleet(t *testing.T, home string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "roster")
	if err := app.ExportFleet(app.ExportOptions{Home: home, Out: dir, Output: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// acceptExport accepts the roster in dir on home after a yes.
func acceptExport(t *testing.T, home, dir string, repin bool) (string, error) {
	t.Helper()
	accept, out, _ := acceptOptions(t, home, dir, true)
	accept.Repin = repin
	err := app.AcceptFleet(context.Background(), accept)
	return out.String(), err
}

func pinned(fleet *state.Fleet) []string {
	var fingerprints []string
	for _, root := range fleet.Roots {
		fingerprints = append(fingerprints, root.Fingerprint)
	}
	slices.Sort(fingerprints)
	return fingerprints
}

func sorted(values ...string) []string {
	slices.Sort(values)
	return values
}

// edit runs a fleet root or remove command on home with target.
func edit(t *testing.T, run func(context.Context, app.FleetOptions) error, home string, runner app.Runner, target string, approve, dryRun bool) (string, error) {
	t.Helper()
	options, out, _ := fleetOptions(home, runner, approve)
	options.Target, options.DryRun = target, dryRun
	err := run(context.Background(), options)
	return out.String(), err
}

func accepted(t *testing.T, home string) roster.Roster {
	t.Helper()
	parsed, err := roster.Parse([]byte(load(t, home).Fleet.Accepted.Roster))
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// unchanged fails the test when home's state differs from before.
func unchanged(t *testing.T, home string, before []byte, what string) {
	t.Helper()
	if !bytes.Equal(before, read(t, statePath(home))) {
		t.Fatalf("%s changed state", what)
	}
}

func TestFleetRootsAddUseRetireAndRemove(t *testing.T) {
	ctx := context.Background()
	admin, member, lagging := tempHome(t), tempHome(t), tempHome(t)
	adminNode(t, admin)
	backup := generateKey(t, "ed25519", "backup-pass-2")
	runner := newKeygenRunner(t, func(command app.Command) string {
		if slices.Contains(command.Args, backup) {
			return "backup-pass-2"
		}
		return "fleet-pass-1"
	})
	options, out, _ := fleetOptions(admin, runner, true)
	if err := app.InitFleet(ctx, options); err != nil {
		t.Fatal(err, out)
	}
	imported(t, member, "desk", otherPublicKey)
	if out, err := setNode(t, member, app.NodeRequest{Name: "desk", Roles: []string{"client"}, Key: "desk"}, true); err != nil {
		t.Fatal(out, err)
	}
	nodeDir := filepath.Join(t.TempDir(), "node")
	if err := app.ExportNode(app.ExportOptions{Home: member, Out: nodeDir, Output: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	options, out, _ = fleetOptions(admin, runner, true)
	options.Dir = nodeDir
	if err := app.AddNode(ctx, options); err != nil {
		t.Fatal(err, out)
	}
	rootA := load(t, admin).Fleet.Roots[0]
	v2 := exportFleet(t, admin)
	for _, home := range []string{member, lagging} {
		if out, err := acceptExport(t, home, v2, false); err != nil {
			t.Fatal(err, out)
		}
	}

	// fleet root add: refusals change nothing.
	before := read(t, statePath(admin))
	ecdsa := generateKey(t, "ecdsa", "")
	for name, target := range map[string]string{
		"pinned root":     load(t, admin).Fleet.RootKey.PublicPath,
		"non-Ed25519 key": ecdsa + ".pub",
		"private key":     backup,
		"missing file":    filepath.Join(t.TempDir(), "absent.pub"),
	} {
		if out, err := edit(t, app.AddRoot, admin, runner, target, true, false); err == nil {
			t.Fatalf("root add %s: accepted\n%s", name, out)
		}
		unchanged(t, admin, before, "a refused root add")
	}
	out1, err := edit(t, app.AddRoot, admin, runner, backup+".pub", false, true)
	if err != nil || !hasField(out1, "Adds root", "SHA256:") || !strings.Contains(out1, "2 roots") || !strings.Contains(out1, "Dry run: no changes made.") {
		t.Fatal("root add --dry-run:", err, out1)
	}
	unchanged(t, admin, before, "root add --dry-run")
	if out, err := edit(t, app.AddRoot, admin, runner, backup+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	fleet := load(t, admin).Fleet
	backupKey, err := roster.ParsePublicKey(strings.TrimSpace(string(read(t, backup+".pub"))), false)
	if err != nil {
		t.Fatal(err)
	}
	third := accepted(t, admin)
	if third.Version != 3 || third.Schema != roster.RootsSchema || !slices.Equal(third.Roots, sorted(rootA.PublicKey, backupKey.Text)) ||
		!slices.Equal(pinned(fleet), sorted(rootA.Fingerprint, backupKey.Fingerprint)) || fleet.RootKey.Fingerprint != rootA.Fingerprint {
		t.Fatalf("root add: %+v pins %v", third, pinned(fleet))
	}
	if index := slices.IndexFunc(fleet.Roots, func(root state.Root) bool { return root.PublicKey == rootA.PublicKey }); fleet.Roots[index].PinnedAt != rootA.PinnedAt {
		t.Fatal("an existing pin lost its pinned_at")
	}
	verifyIndependently(t, state.Fleet{Roots: []state.Root{rootA}, Accepted: fleet.Accepted})

	// A member that accepts version 3 pins both roots.
	v3 := exportFleet(t, admin)
	if key, err := roster.SignatureKey(string(read(t, filepath.Join(v3, "roster.json.sig")))); err != nil || key != rootA.PublicKey ||
		string(read(t, filepath.Join(v3, "fleet-root.pub"))) != rootA.PublicKey+"\n" {
		t.Fatal("version 3 is not exported with its signing root", key, err)
	}
	if out, err := acceptExport(t, member, v3, false); err != nil || !hasField(out, "Pins root", backupKey.Fingerprint+", listed by the roster\n") || !strings.Contains(out, "Pinned fleet roots:") {
		t.Fatal("member accept of version 3:", err, out)
	}
	if !slices.Equal(pinned(load(t, member).Fleet), pinned(fleet)) {
		t.Fatal("member pins do not follow version 3")
	}

	// A witness that syncs version 3 pins both roots too.
	witness := tempHome(t)
	if out, err := acceptExport(t, witness, v2, false); err != nil {
		t.Fatal(err, out)
	}
	url3, client3, _ := serveDir(t, v3)
	sync3, out3, _ := syncOptions(t, witness, url3, client3)
	if err := app.SyncFleet(ctx, sync3); err != nil || !hasField(out3.String(), "Pins root", backupKey.Fingerprint) {
		t.Fatal("witness sync of version 3:", err, out3)
	}
	if !slices.Equal(pinned(load(t, witness).Fleet), pinned(fleet)) {
		t.Fatal("witness pins do not follow version 3")
	}

	// Recovery: another node that pins the backup root uses it and signs; the
	// witness accepts that roster against its pins, without a repin.
	spare := tempHome(t)
	imported(t, spare, "spare", edKey(5)+" spare@example")
	if out, err := setNode(t, spare, app.NodeRequest{Name: "spare", Roles: []string{"client"}, Key: "spare"}, true); err != nil {
		t.Fatal(out, err)
	}
	if out, err := acceptExport(t, spare, v3, false); err != nil {
		t.Fatal(err, out)
	}
	if out, err := edit(t, app.UseRoot, spare, runner, backup, true, false); err != nil || !strings.Contains(out, "becomes an admin node") {
		t.Fatal("spare root use:", err, out)
	}
	options, out, _ = fleetOptions(spare, runner, true)
	if err := app.SignFleet(ctx, options); err != nil {
		t.Fatal("spare fleet sign:", err, out)
	}
	signed := load(t, spare).Fleet
	if key, err := roster.SignatureKey(signed.Accepted.Signature); err != nil || key != backupKey.Text || accepted(t, spare).Version != 4 {
		t.Fatal("spare did not sign version 4 with the backup root", key, err)
	}
	verifyIndependently(t, state.Fleet{Roots: []state.Root{{PublicKey: backupKey.Text}}, Accepted: signed.Accepted})
	if out, err := acceptExport(t, witness, exportFleet(t, spare), false); err != nil ||
		!hasField(out, "Signing root", backupKey.Fingerprint+", pinned; signature verified\n") || strings.Contains(out, "--repin") {
		t.Fatal("witness accept of the spare's version 4:", err, out)
	}

	// fleet root use: an unpinned or unprotected key is refused.
	unprotected := generateKey(t, "ed25519", "")
	before = read(t, statePath(admin))
	if out, err := edit(t, app.UseRoot, admin, runner, unprotected, true, false); err == nil || !strings.Contains(err.Error(), "not a pinned root") {
		t.Fatal("root use of an unpinned key:", err, out)
	}
	unchanged(t, admin, before, "a refused root use")
	if out, err := edit(t, app.AddRoot, admin, runner, unprotected+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	before = read(t, statePath(admin))
	if out, err := edit(t, app.UseRoot, admin, runner, unprotected, true, false); err == nil || !strings.Contains(err.Error(), "passphrase-protected") {
		t.Fatal("root use of an unprotected key:", err, out)
	}
	unchanged(t, admin, before, "a refused root use")
	if out, err := edit(t, app.UseRoot, admin, runner, backup, false, true); err != nil || !hasField(out, "Root", rootA.Fingerprint+" -> "+backupKey.Fingerprint+"\n") || !strings.Contains(out, "Root "+rootA.Fingerprint+" stays pinned until fleet root retire.") {
		t.Fatal("root use --dry-run:", err, out)
	}
	unchanged(t, admin, before, "root use --dry-run")
	if out, err := edit(t, app.UseRoot, admin, runner, backup, true, false); err != nil || !strings.Contains(out, "signs fleet") {
		t.Fatal(err, out)
	}
	if key := load(t, admin).Fleet.RootKey; key.Fingerprint != backupKey.Fingerprint || key.PrivatePath != backup || accepted(t, admin).Version != 4 {
		t.Fatalf("root use: %+v", key)
	}

	// fleet root retire: the signing root is refused; retiring the others
	// returns to schema 1.
	unprotectedKey, err := roster.ParsePublicKey(strings.TrimSpace(string(read(t, unprotected+".pub"))), false)
	if err != nil {
		t.Fatal(err)
	}
	before = read(t, statePath(admin))
	for _, target := range []string{backupKey.Fingerprint, "SHA256:" + strings.Repeat("A", 43)} {
		if out, err := edit(t, app.RetireRoot, admin, runner, target, true, false); err == nil {
			t.Fatal("retired", target, out)
		}
		unchanged(t, admin, before, "a refused retire")
	}
	if out, err := edit(t, app.RetireRoot, admin, runner, unprotectedKey.Fingerprint, true, false); err != nil {
		t.Fatal(err, out)
	}
	if out, err := edit(t, app.RetireRoot, admin, runner, rootA.Fingerprint, true, false); err != nil {
		t.Fatal(err, out)
	}
	sixth := accepted(t, admin)
	fleet = load(t, admin).Fleet
	if sixth.Version != 6 || sixth.Schema != roster.PlainSchema || sixth.Roots != nil || !slices.Equal(pinned(fleet), []string{backupKey.Fingerprint}) {
		t.Fatalf("after retiring: %+v pins %v", sixth, pinned(fleet))
	}
	verifyIndependently(t, *fleet)

	// A member that followed version 3 accepts version 6, signed by the backup
	// root it pins, and drops the retired pins.
	v6 := exportFleet(t, admin)
	if string(read(t, filepath.Join(v6, "fleet-root.pub"))) != backupKey.Text+"\n" {
		t.Fatal("version 6 is not exported with the backup root")
	}
	if out, err := acceptExport(t, member, v6, false); err != nil || !hasField(out, "Unpins root", rootA.Fingerprint+", no longer listed by the roster\n") {
		t.Fatal("member accept of version 6:", err, out)
	}
	if !slices.Equal(pinned(load(t, member).Fleet), []string{backupKey.Fingerprint}) {
		t.Fatal("member pins do not follow version 6")
	}

	// A node that missed version 3 is told to repin; fleet sync never repins.
	before = read(t, statePath(lagging))
	if out, err := acceptExport(t, lagging, v6, false); err == nil || !strings.Contains(err.Error(), "fleet accept --repin") {
		t.Fatal("lagging accept without --repin:", err, out)
	}
	url, client, _ := serveDir(t, v6)
	sync, out, _ := syncOptions(t, lagging, url, client)
	if err := app.SyncFleet(ctx, sync); err == nil || !strings.Contains(err.Error(), "--repin") {
		t.Fatal("fleet sync of an unpinned root:", err, out)
	}
	unchanged(t, lagging, before, "a refused repin")
	repin, out, _ := acceptOptions(t, lagging, v6, false)
	repin.Repin = true
	if err := app.AcceptFleet(ctx, repin); err == nil || !hasField(out.String(), "Signing root", backupKey.Fingerprint+", not pinned on this node; pinned now (--repin)\n") {
		t.Fatal("declined repin:", err, out)
	}
	unchanged(t, lagging, before, "a declined repin")
	if out, err := acceptExport(t, lagging, v6, true); err != nil || !hasField(out, "Unpins root", rootA.Fingerprint+", no longer listed by the roster\n") {
		t.Fatal("repin:", err, out)
	}
	if !slices.Equal(pinned(load(t, lagging).Fleet), []string{backupKey.Fingerprint}) || accepted(t, lagging).Version != 6 {
		t.Fatal("lagging node did not repin")
	}

	// fleet apply on the admin node authorizes desk's key before the removal.
	deskKey := strings.TrimSuffix(otherPublicKey, " other@example")
	write(t, authorizedKeys(admin), "ssh-ed25519 AAAAbreakglass me\n")
	apply, applied := applyOptions(t, admin, true)
	if err := app.ApplyFleet(ctx, apply); err != nil || !strings.Contains(string(read(t, authorizedKeys(admin))), deskKey) {
		t.Fatal("apply before removal:", err, applied)
	}

	// fleet remove: this node and unknown nodes are refused.
	before = read(t, statePath(admin))
	for _, target := range []string{"laptop", load(t, admin).Node.ID, "absent"} {
		if out, err := edit(t, app.RemoveNode, admin, runner, target, true, false); err == nil {
			t.Fatal("removed", target, out)
		}
		unchanged(t, admin, before, "a refused remove")
	}
	removePlan := planLines(
		`Removes node desk`,
		`  Name           desk`,
		`  ID             `+load(t, member).Node.ID,
		`  Roles          client`,
		`  Addresses      (none)`,
		`  Port           (none)`,
		`  Login account  (none)`,
		`  Client keys    ssh-ed25519 `+fingerprintOf(t, entry(t, admin, load(t, member).Node.ID).ClientKeys[0]),
		`  Host keys      (none)`,
		``,
		`Signing`,
		`  ssh-keygen  <ssh-keygen>`,
		``,
		`Each node that accepts this version and runs fleet apply removes the node's keys and host entries. To add it back, use fleet add.`,
		`No SSH file is written.`,
		`Type yes to remove node desk and sign roster version 7:`,
	)
	if out, err := edit(t, app.RemoveNode, admin, runner, "desk", true, false); err != nil || !strings.Contains(keygenShown(out), " (1 nodes, 1 roots)\n\n"+removePlan) {
		t.Fatalf("%v\n%s\nwant\n%s", err, out, removePlan)
	}
	if seventh := accepted(t, admin); seventh.Version != 7 || len(seventh.Nodes) != 1 || seventh.Nodes[0].Name != "laptop" {
		t.Fatalf("fleet remove: %+v", seventh)
	}
	if out, err := acceptExport(t, member, exportFleet(t, admin), false); err != nil || !strings.Contains(out, "\nRemoves node desk\n") {
		t.Fatal("member accept of version 7:", err, out)
	}
	// fleet apply on another node then removes desk's key.
	apply, applied = applyOptions(t, admin, true)
	if err := app.ApplyFleet(ctx, apply); err != nil || strings.Contains(string(read(t, authorizedKeys(admin))), deskKey) {
		t.Fatal("apply after removal:", err, applied)
	}
}

func TestFleetRootAddRefusesANinthRoot(t *testing.T) {
	ctx := context.Background()
	admin := tempHome(t)
	adminNode(t, admin)
	runner := newKeygenRunner(t, always("fleet-pass-1"))
	options, out, _ := fleetOptions(admin, runner, true)
	if err := app.InitFleet(ctx, options); err != nil {
		t.Fatal(err, out)
	}
	for range roster.MaxRoots - 1 {
		if out, err := edit(t, app.AddRoot, admin, runner, generateKey(t, "ed25519", "")+".pub", true, false); err != nil {
			t.Fatal(err, out)
		}
	}
	if roots := load(t, admin).Fleet.Roots; len(roots) != roster.MaxRoots {
		t.Fatalf("%d roots pinned", len(roots))
	}
	before := read(t, statePath(admin))
	if out, err := edit(t, app.AddRoot, admin, runner, generateKey(t, "ed25519", "")+".pub", true, false); err == nil || !strings.Contains(err.Error(), "retire one first") {
		t.Fatal("a ninth root:", err, out)
	}
	unchanged(t, admin, before, "a refused ninth root")
}

func TestFleetAcceptRequiresTheSigningRootInRoots(t *testing.T) {
	signer, other := newSigner(t), newSigner(t)
	listed := roster.Roster{Format: roster.Format, FleetID: testFleetID, Version: 5, CreatedAt: now(), LoginAccount: "admin",
		Nodes: []roster.Node{{ID: "node-5a1e0c3b7d9f4e2a8b6c1d0e9f7a3b5c", Name: "laptop", Roles: []string{"client"}, ClientKeys: []string{strings.TrimSuffix(otherPublicKey, " other@example")}}}}
	data, err := listed.WithRoots([]string{other.key.Text}, signer.key.Text).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	home := tempHome(t)
	accept, out, _ := acceptOptions(t, home, rosterDir(t, signer, data), true)
	if err := app.AcceptFleet(context.Background(), accept); err == nil || !strings.Contains(err.Error(), "does not list its signing root") {
		t.Fatal("accepted a roster that does not list its signing root:", err, out)
	}
	assertNoFleet(t, home)

	// Listing both roots pins both on first acceptance.
	data, err = listed.WithRoots([]string{other.key.Text, signer.key.Text}, signer.key.Text).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	accept, out, _ = acceptOptions(t, home, rosterDir(t, signer, data), true)
	if err := app.AcceptFleet(context.Background(), accept); err != nil || !hasField(out.String(), "Pins root", other.key.Fingerprint+", listed by the roster\n") {
		t.Fatal(err, out)
	}
	if !slices.Equal(pinned(load(t, home).Fleet), sorted(signer.key.Fingerprint, other.key.Fingerprint)) {
		t.Fatal("first acceptance did not pin the roster's roots")
	}
}

func assertNoFleet(t *testing.T, home string) {
	t.Helper()
	if document := load(t, home); document.Fleet != nil {
		t.Fatal("a refusal pinned a fleet")
	}
}

func TestCheckFingerprint(t *testing.T) {
	if err := app.CheckFingerprint("SHA256:" + strings.Repeat("a", 43)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "SHA256:short", "MD5:" + strings.Repeat("a", 43), "SHA256:" + strings.Repeat("a", 44)} {
		if err := app.CheckFingerprint(bad); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}
