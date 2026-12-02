package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

func digestOf(text string) string {
	digest := sha256.Sum256([]byte(text))
	return hex.EncodeToString(digest[:])
}

// signOn runs a signing command on home after a yes, with configure applied.
func signOn(t *testing.T, home string, runner app.Runner, configure func(*app.FleetOptions), run func(context.Context, app.FleetOptions) error) (string, string, error) {
	t.Helper()
	options, out, errs := fleetOptions(home, runner, true)
	configure(&options)
	err := run(context.Background(), options)
	return out.String(), errs.String(), err
}

// memberHome is a client node named name with public key line key.
func memberHome(t *testing.T, name, key string) string {
	t.Helper()
	home := tempHome(t)
	imported(t, home, name, key)
	if out, err := setNode(t, home, app.NodeRequest{Name: name, Roles: []string{"client"}, Key: name}, true); err != nil {
		t.Fatal(out, err)
	}
	return home
}

// nodeExport writes node export of home to a new directory.
func nodeExport(t *testing.T, home string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "node")
	if err := app.ExportNode(app.ExportOptions{Home: home, Out: dir, Output: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// publish replaces the published export in site with home's fleet export.
func publish(t *testing.T, home, site string) {
	t.Helper()
	if err := os.RemoveAll(site); err != nil {
		t.Fatal(err)
	}
	if err := app.ExportFleet(app.ExportOptions{Home: home, Out: site, Output: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
}

// fleet publish-url set signs schema 3 with previous_sha256; until then the
// admin keeps the lowest schema, as in v0.14.0.
func TestFleetPublishURLSetWritesSchema3(t *testing.T) {
	admin, runner := joinAdmin(t)
	if signed := accepted(t, admin); signed.Schema != roster.PlainSchema || signed.PublishURL != "" || signed.PreviousSHA256 != "" {
		t.Fatalf("version 1 should be schema 1: %+v", signed)
	}
	backup := generateKey(t, "ed25519", "backup-pass-2")
	if out, err := edit(t, app.AddRoot, admin, runner, backup+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	if signed := accepted(t, admin); signed.Schema != roster.RootsSchema || signed.PreviousSHA256 != "" {
		t.Fatalf("roots without a publish URL should be schema 2: %+v", signed)
	}

	before := read(t, statePath(admin))
	out, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet", true, true)
	if err != nil || !strings.Contains(out, "Publish URL\n  (none) -> https://keys.example/fleet/\n") || !strings.Contains(out, "upgrade every node first") ||
		!strings.Contains(out, "Dry run: no changes made.") {
		t.Fatal(err, out)
	}
	unchanged(t, admin, before, "a dry run")
	if _, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet/", false, false); err == nil {
		t.Fatal("a declined publish-url set succeeded")
	}
	unchanged(t, admin, before, "a declined publish-url set")

	version2 := digestOf(load(t, admin).Fleet.Accepted.Roster)
	if out, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet", true, false); err != nil || !strings.Contains(out, "Signed and accepted roster version 3") {
		t.Fatal(err, out)
	}
	signed := accepted(t, admin)
	if signed.Schema != roster.ChainSchema || signed.PublishURL != "https://keys.example/fleet/" || signed.PreviousSHA256 != version2 || len(signed.Roots) != 2 {
		t.Fatalf("publish-url set should sign schema 3 chained to version 2: %+v", signed)
	}
	view, _, err := app.ShowFleet(admin, 30*24*time.Hour, time.Now())
	if err != nil || !strings.Contains(app.DescribeRoster(*view.Fleet, time.Now()), "\n  Publish URL           https://keys.example/fleet/\n") {
		t.Fatal("fleet show should name the publish URL:", err)
	}

	// The same URL again is refused before signing (offline: keys.example
	// serves nothing).
	before = read(t, statePath(admin))
	if _, _, err := signOn(t, admin, runner, func(options *app.FleetOptions) {
		options.Target, options.Offline = "https://keys.example/fleet/", true
	}, app.SetPublishURL); err == nil || !strings.Contains(err.Error(), "already the publish URL") {
		t.Fatal(err)
	}
	unchanged(t, admin, before, "the same publish URL")

	// A member accepts the schema 3 roster.
	member := tempHome(t)
	if out, err := acceptExport(t, member, exportFleet(t, admin), false); err != nil {
		t.Fatal(err, out)
	}
	if accepted(t, member).PublishURL != "https://keys.example/fleet/" {
		t.Fatal("member did not accept schema 3")
	}

	for _, bad := range []string{"http://keys.example/", "https://keys.example/?a", "https://u@keys.example/", "keys.example/fleet", "https://keys.example/#a"} {
		if err := app.CheckPublishURL(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// Two admin nodes, A (root A) and B (the backup root), share one publish URL:
// each signing command fetches the published export first and signs on top
// of a newer chained version.
func TestCoAdminCatchesUpBeforeSigning(t *testing.T) {
	a, runnerA := joinAdmin(t)
	rootA := load(t, a).Fleet.RootKey.Fingerprint
	backup := generateKey(t, "ed25519", "backup-pass-2")
	runnerB := newKeygenRunner(t, always("backup-pass-2"))
	site := filepath.Join(t.TempDir(), "site")
	url, client, requests := serveDir(t, site)
	online := func(more func(*app.FleetOptions)) func(*app.FleetOptions) {
		return func(options *app.FleetOptions) {
			options.Client = client
			more(options)
		}
	}
	addNode := func(dir string) func(*app.FleetOptions) {
		return online(func(options *app.FleetOptions) { options.Dir = dir })
	}

	// Versions 2 to 4 on A: the backup root, node desk (B), the publish URL.
	b := memberHome(t, "desk", otherPublicKey)
	if out, err := edit(t, app.AddRoot, a, runnerA, backup+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	if out, _, err := signOn(t, a, runnerA, addNode(nodeExport(t, b)), app.AddNode); err != nil {
		t.Fatal(err, out)
	}
	if out, _, err := signOn(t, a, runnerA, online(func(options *app.FleetOptions) { options.Target = url }), app.SetPublishURL); err != nil ||
		!strings.Contains(out, "\nAfter signing, publish this version at "+url+" with ssh-keyflow fleet export --out <dir> before any admin node signs again.\nNo SSH file is written.\n") {
		t.Fatal(err, out)
	}
	if requests.Load() != 0 {
		t.Fatal("signing before the publish URL was set fetched it", requests.Load())
	}
	publish(t, a, site)

	// B accepts version 4 and signs with the backup root.
	if out, err := acceptExport(t, b, exportFleet(t, a), false); err != nil {
		t.Fatal(err, out)
	}
	if out, err := edit(t, app.UseRoot, b, runnerB, backup, true, false); err != nil {
		t.Fatal(err, out)
	}

	// A signs version 5 on top of the published version 4, its own.
	spare := memberHome(t, "spare", edKey(5)+" spare@example")
	out, _, err := signOn(t, a, runnerA, addNode(nodeExport(t, spare)), app.AddNode)
	if err != nil || !strings.Contains(out, "Roster version 4 published at "+url+" is this node's accepted version.") ||
		!strings.Contains(out, "Signed and accepted roster version 5") || requests.Load() == 0 {
		t.Fatal(err, out)
	}
	publish(t, a, site)
	version5 := load(t, a).Fleet.Accepted.Roster

	// B fetches version 5, shows A's change, accepts it and chains version 6.
	third := memberHome(t, "third", edKey(6)+" third@example")
	out, _, err = signOn(t, b, runnerB, addNode(nodeExport(t, third)), app.AddNode)
	for _, want := range []string{"Catch up with the published version", url, "roster version 5, signed by root " + rootA, "4 (accepted) -> 5",
		"Fetched version 5: Adds node spare\n",
		"Signed and accepted roster version 6"} {
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("B lacks %q: %v\n%s", want, err, out)
		}
	}
	signed := accepted(t, b)
	names := []string{}
	for _, node := range signed.Nodes {
		names = append(names, node.Name)
	}
	if signed.Version != 6 || signed.Schema != roster.ChainSchema || signed.PreviousSHA256 != digestOf(version5) ||
		!slices.Contains(names, "spare") || !slices.Contains(names, "third") || load(t, b).Fleet.RootKey == nil {
		t.Fatalf("B's version 6 does not chain to A's version 5: %+v", signed)
	}
	publish(t, b, site)

	// fleet approve on A catches up to version 6 and chains version 7.
	phone := memberHome(t, "phone", edKey(7)+" phone@example")
	result := joinSession(t, a, runnerA, true, phone, joinCode, true, func(options *app.FleetOptions) { options.Client = client })
	if result.approveErr != nil || result.joinErr != nil {
		t.Fatalf("approve: %v\n%s\njoin: %v\n%s", result.approveErr, result.approveOut, result.joinErr, result.joinOut)
	}
	for _, want := range []string{"Catch up with the published version", "roster version 6, signed by root ", "Fetched version 6: Adds node third\n", "The new node accepted roster version 7."} {
		if !strings.Contains(result.approveOut, want) {
			t.Fatalf("approve output lacks %q:\n%s", want, result.approveOut)
		}
	}
	if signed := accepted(t, a); signed.Version != 7 || signed.PreviousSHA256 != digestOf(load(t, b).Fleet.Accepted.Roster) {
		t.Fatalf("A's version 7 does not chain to B's version 6: %+v", signed)
	}

	// An older published version is a notice; the dry run signs on top of
	// this node's version.
	out, _, err = signOn(t, a, runnerA, online(func(options *app.FleetOptions) { options.Target, options.DryRun = "spare", true }), app.RemoveNode)
	if err != nil || !strings.Contains(out, "The version published at "+url+" is 6, older than this node's accepted version 7") ||
		!strings.Contains(out, "Sign roster version 8") || !strings.Contains(out, "Dry run: no changes made.") {
		t.Fatal(err, out)
	}
	publish(t, a, site)

	// A failed fetch refuses and changes nothing.
	before := read(t, statePath(a))
	if _, _, err := signOn(t, a, runnerA, func(options *app.FleetOptions) { options.Client, options.Target = &http.Client{}, "spare" }, app.RemoveNode); err == nil ||
		!strings.Contains(err.Error(), "cannot check "+url) || !strings.Contains(err.Error(), "rerun the same command with --offline, such as ssh-keyflow fleet sign --offline)") || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatal(err)
	}
	unchanged(t, a, before, "a failed fetch")

	// --offline signs without fetching, with a warning.
	fetched := requests.Load()
	out, errs, err := signOn(t, a, runnerA, func(options *app.FleetOptions) { options.Offline, options.Target = true, "spare" }, app.RemoveNode)
	if err != nil || !strings.Contains(errs, "warning: --offline: the version published at "+url+" is not checked; if another admin node signed a newer version there, this version forks the fleet and one of the two must be superseded\n") ||
		accepted(t, a).Version != 8 || requests.Load() != fetched {
		t.Fatal(err, out, errs)
	}

	// B, an admin node, syncs the published version 7 without a prompt.
	sync, syncOut, _ := syncOptions(t, b, url, client)
	if err := app.SyncFleet(context.Background(), sync); err != nil || !strings.Contains(syncOut.String(), "Accepted roster version 7") ||
		load(t, b).Fleet.RootKey == nil {
		t.Fatal(err, syncOut)
	}

	// B signs version 8 on top of the published 7: a fork with A's offline 8,
	// which A detects before signing again.
	if out, _, err := signOn(t, b, runnerB, online(func(options *app.FleetOptions) { options.Target = "third" }), app.RemoveNode); err != nil {
		t.Fatal(err, out)
	}
	publish(t, b, site)
	before = read(t, statePath(a))
	if _, _, err := signOn(t, a, runnerA, online(func(options *app.FleetOptions) { options.Target = "phone" }), app.RemoveNode); err == nil ||
		!strings.Contains(err.Error(), "differs from the accepted roster of the same version") || !strings.Contains(err.Error(), "fleet accept --supersede <dir>") {
		t.Fatal(err)
	}
	unchanged(t, a, before, "a fork")

	// phone accepts A's version 8; B's version 9, signed on its own 8, forks.
	if out, err := acceptExport(t, phone, exportFleet(t, a), false); err != nil {
		t.Fatal(err, out)
	}
	if out, _, err := signOn(t, b, runnerB, online(func(options *app.FleetOptions) { options.Target = "phone" }), app.RemoveNode); err != nil {
		t.Fatal(err, out)
	}
	publish(t, b, site)
	before = read(t, statePath(phone))
	if out, err := acceptExport(t, phone, site, false); err == nil || !strings.Contains(err.Error(), "was not signed on top of the accepted version 8") ||
		!strings.Contains(err.Error(), "fleet accept --supersede <dir>") {
		t.Fatal(err, out)
	}
	sync, syncOut, _ = syncOptions(t, phone, url, client)
	if err := app.SyncFleet(context.Background(), sync); err == nil || !strings.Contains(err.Error(), "the fleet forked") {
		t.Fatal("fleet sync superseded:", err, syncOut)
	}
	unchanged(t, phone, before, "a rejected fork")

	// --supersede on a member accepts it after a yes.
	supersede := func(home string, approve, dryRun bool) (string, error) {
		options, out, _ := acceptOptions(t, home, site, approve)
		options.Supersede, options.DryRun = true, dryRun
		err := app.AcceptFleet(context.Background(), options)
		return out.String(), err
	}
	if out, err := supersede(phone, false, false); err == nil {
		t.Fatal("a declined supersede succeeded", out)
	}
	unchanged(t, phone, before, "a declined supersede")
	if out, err := supersede(phone, true, false); err != nil || !strings.HasPrefix(out, "Supersede: replace this node's accepted roster version 8 with version 9 of fleet ") ||
		!hasField(out, "Version", "8 (accepted) -> 9\n") || !strings.Contains(out, "\nRemoves node phone\n") || accepted(t, phone).Version != 9 {
		t.Fatal(err, out)
	}

	// On A, --supersede lists the node changes A's version 8 loses, then A
	// signs on top of version 9 again.
	before = read(t, statePath(a))
	out, err = supersede(a, true, true)
	for _, want := range []string{"Supersede: replace this node's accepted roster version 8 with version 9 of fleet ",
		"\nOnly in this node's version 8: node third (added here, or removed by the other admin node)\n",
		"\nOnly in this node's version 8: node phone (added here, or removed by the other admin node)\n",
		"\nOnly in version 9: node spare (removed here, or added by the other admin node)\n",
		"Redo the changes this node made with ssh-keyflow fleet add <dir> or ssh-keyflow fleet remove <node-name-or-id> after accepting.\nOnly state.json changes; no SSH file is written.\nDry run: no changes made.\n"} {
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("A's supersede lacks %q: %v\n%s", want, err, out)
		}
	}
	unchanged(t, a, before, "a supersede dry run")
	if out, err := supersede(a, true, false); err != nil || accepted(t, a).Version != 9 || load(t, a).Fleet.RootKey == nil {
		t.Fatal(err, out)
	}
	version9 := load(t, a).Fleet.Accepted.SHA256
	if out, _, err := signOn(t, a, runnerA, online(func(options *app.FleetOptions) { options.Target = "spare" }), app.RemoveNode); err != nil ||
		accepted(t, a).Version != 10 || accepted(t, a).PreviousSHA256 != version9 {
		t.Fatal("A does not sign on top of the superseding version:", err, out)
	}
}

// forkFixture is admin nodes A and B sharing a publish URL: version 4 is
// published and B signs with the backup root; A then signs unpublished
// versions (offline) and B, on version 4, publishes its own version 5 adding
// phone.
type forkFixture struct {
	a, b             string
	runnerA, runnerB app.Runner
	site, url        string
	client           *http.Client
	requests         *atomic.Int64
}

func (fixture forkFixture) online(target string) func(*app.FleetOptions) {
	return func(options *app.FleetOptions) { options.Client, options.Target = fixture.client, target }
}

func newForkFixture(t *testing.T, unpublished int) forkFixture {
	t.Helper()
	fixture := forkFixture{site: filepath.Join(t.TempDir(), "site")}
	fixture.a, fixture.runnerA = joinAdmin(t)
	backup := generateKey(t, "ed25519", "backup-pass-2")
	fixture.runnerB = newKeygenRunner(t, always("backup-pass-2"))
	fixture.url, fixture.client, fixture.requests = serveDir(t, fixture.site)
	add := func(dir string, offline bool) func(*app.FleetOptions) {
		return func(options *app.FleetOptions) {
			options.Client, options.Dir, options.Offline = fixture.client, dir, offline
		}
	}
	a := fixture.a

	fixture.b = memberHome(t, "desk", otherPublicKey)
	if out, err := edit(t, app.AddRoot, a, fixture.runnerA, backup+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	if out, _, err := signOn(t, a, fixture.runnerA, add(nodeExport(t, fixture.b), false), app.AddNode); err != nil {
		t.Fatal(err, out)
	}
	if out, _, err := signOn(t, a, fixture.runnerA, fixture.online(fixture.url), app.SetPublishURL); err != nil {
		t.Fatal(err, out)
	}
	publish(t, a, fixture.site)
	if out, err := acceptExport(t, fixture.b, exportFleet(t, a), false); err != nil {
		t.Fatal(err, out)
	}
	if out, err := edit(t, app.UseRoot, fixture.b, fixture.runnerB, backup, true, false); err != nil {
		t.Fatal(err, out)
	}

	for n, name := range []string{"spare", "third", "fourth"}[:unpublished] {
		node := memberHome(t, name, edKey(byte(10+n))+" "+name+"@example")
		if out, _, err := signOn(t, a, fixture.runnerA, add(nodeExport(t, node), true), app.AddNode); err != nil {
			t.Fatal(err, out)
		}
	}
	phone := memberHome(t, "phone", edKey(7)+" phone@example")
	if out, _, err := signOn(t, fixture.b, fixture.runnerB, add(nodeExport(t, phone), false), app.AddNode); err != nil || accepted(t, fixture.b).Version != 5 {
		t.Fatal(err, out)
	}
	publish(t, fixture.b, fixture.site)
	return fixture
}

// chainPath is home's chain record.
func chainPath(home string) string { return filepath.Join(state.Directory(home), state.ChainFile) }

// stateSchema is the version field of home's state.json.
func stateSchema(t *testing.T, home string) int {
	t.Helper()
	var document struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(read(t, statePath(home)), &document); err != nil {
		t.Fatal(err)
	}
	return document.Version
}

// A holds two unpublished versions when B publishes its own version 5. A's
// fetch sees B's 5 one behind its 6, but not the 5 its 6 descends from, and
// refuses to sign; once A publishes, B gets the fork error.
func TestCoAdminRefusesToDropAnOlderPublishedFork(t *testing.T) {
	fixture := newForkFixture(t, 2)
	a, b, url := fixture.a, fixture.b, fixture.url

	before := read(t, statePath(a))
	_, _, err := signOn(t, a, fixture.runnerA, fixture.online("spare"), app.RemoveNode)
	for _, want := range []string{"the version published at " + url + " is 5, older than this node's accepted version 6",
		"is not the version 5 that version 6 descends from", "the fleet forked; rejected", "would lose its changes",
		"would lose its changes; nothing was changed\nNext:\n  1. publish this node's version 6 there first: ssh-keyflow fleet export --out <dir>\n",
		"\n  2. on the other admin node (nodes on the published version then reject this node's version as a fork): ssh-keyflow fleet accept --supersede <dir>, which lists the changes to redo"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("A's signing lacks %q: %v", want, err)
		}
	}
	assertRefusalSteps(t, err, "publish this node's version 6 there first: ssh-keyflow fleet export --out <dir>",
		"on the other admin node (nodes on the published version then reject this node's version as a fork): ssh-keyflow fleet accept --supersede <dir>, which lists the changes to redo")
	unchanged(t, a, before, "a published fork one behind")

	// --offline still skips the fetch.
	fetched := fixture.requests.Load()
	if out, errs, err := signOn(t, a, fixture.runnerA, func(options *app.FleetOptions) {
		options.Offline, options.Target, options.DryRun = true, "spare", true
	}, app.RemoveNode); err != nil || !strings.Contains(errs, "warning: --offline") || !strings.Contains(out, "Sign roster version 7") || fixture.requests.Load() != fetched {
		t.Fatal(err, out, errs)
	}
	unchanged(t, a, before, "an offline dry run")

	// A publishes its 6; B's next signing sees the fork and names --supersede.
	publish(t, a, fixture.site)
	before = read(t, statePath(b))
	if _, _, err := signOn(t, b, fixture.runnerB, fixture.online("phone"), app.RemoveNode); err == nil ||
		!strings.Contains(err.Error(), "was not signed on top of the accepted version 5") || !strings.Contains(err.Error(), "fleet accept --supersede <dir>") {
		t.Fatal(err)
	}
	unchanged(t, b, before, "a fork after publishing")

	// A's own version 6 published one behind its 7, and two behind its 8
	// through the chain record, is a notice; signing continues.
	if out, _, err := signOn(t, a, fixture.runnerA, fixture.online("spare"), app.RemoveNode); err != nil || accepted(t, a).Version != 7 {
		t.Fatal(err, out)
	}
	out, _, err := signOn(t, a, fixture.runnerA, fixture.online("third"), app.RemoveNode)
	if err != nil || !strings.Contains(out, "The version published at "+url+" is 6, older than this node's accepted version 7;") || accepted(t, a).Version != 8 {
		t.Fatal(err, out)
	}
	dryRun := func(options *app.FleetOptions) { fixture.online("desk")(options); options.DryRun = true }
	out, _, err = signOn(t, a, fixture.runnerA, dryRun, app.RemoveNode)
	if err != nil || !strings.Contains(out, "The version published at "+url+" is 6, older than this node's accepted version 8;") ||
		!strings.Contains(out, "Sign roster version 9") {
		t.Fatal(err, out)
	}
	if schema := stateSchema(t, a); schema != 4 {
		t.Fatal("the chain record changed the state schema:", schema)
	}

	// Without the chain record, two behind cannot be checked: a warning.
	if err := os.Remove(chainPath(a)); err != nil {
		t.Fatal(err)
	}
	out, _, err = signOn(t, a, fixture.runnerA, dryRun, app.RemoveNode)
	if err != nil || !strings.Contains(out, "warning: the version published at "+url+" is 6, older than this node's accepted version 8, and cannot be checked against the versions this node recorded. If another admin node published it, signing here loses its changes. Publish this node's version there with ssh-keyflow fleet export --out <dir>.\n") ||
		!strings.Contains(out, "Sign roster version 9") {
		t.Fatal(err, out)
	}
	// An invalid record is the same.
	if err := os.WriteFile(chainPath(a), []byte(`{"schema": 1, "entries": [{"version": 7}]}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _, err = signOn(t, a, fixture.runnerA, dryRun, app.RemoveNode); err != nil || !strings.Contains(out, "and cannot be checked") {
		t.Fatal(err, out)
	}
}

// With three unpublished versions, A's version 7 is two ahead of B's
// published 5: nodes on B's 5 would accept it without a fork error. The
// refusal lists the nodes for A to redo B's changes after publishing.
func TestCoAdminRefusesAnOlderPublishedForkTwoBehind(t *testing.T) {
	fixture := newForkFixture(t, 3)
	a, url := fixture.a, fixture.url

	before := read(t, statePath(a))
	_, _, err := signOn(t, a, fixture.runnerA, fixture.online("spare"), app.RemoveNode)
	for _, want := range []string{"the version published at " + url + " is 5, older than this node's accepted version 7",
		"is not the version 5 that version 7 descends from", "the fleet forked; rejected",
		"accept this node's version 7 without a fork error", "because it is two or more ahead; nothing was changed\nNext:\n  1. publish it there: ssh-keyflow fleet export --out <dir>\n" +
			"  2. then redo the other admin node's changes listed below: ssh-keyflow fleet add <dir> (or ssh-keyflow fleet remove <node-name-or-id>)\n",
		// The steps end and the first node's section starts; the sections
		// follow roster order, which sorts by random node id.
		"<node-name-or-id>)\n\nOnly in this node's version 7: node "} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("A's signing lacks %q: %v", want, err)
		}
	}
	for _, want := range []string{
		"\nOnly in this node's version 7: node spare (added here, or removed by the other admin node)\n  Name         spare\n",
		"\nOnly in this node's version 7: node third (added here, or removed by the other admin node)\n  Name         third\n",
		"\nOnly in this node's version 7: node fourth (added here, or removed by the other admin node)\n  Name         fourth\n",
		"\nOnly in version 5: node phone (removed here, or added by the other admin node)\n  Name         phone\n"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("A's signing lacks the section %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "None; no node change is lost.") || strings.Contains(err.Error(), "common login account") {
		t.Fatal("only nodes differ:", err)
	}
	if strings.Contains(err.Error(), "--supersede") {
		t.Fatal("two behind, --supersede on the other admin node does not apply:", err)
	}
	unchanged(t, a, before, "a published fork two behind")
}
