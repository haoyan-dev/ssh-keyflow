package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

// Files of an exported roster (roster-format 1.1) and of a node description.
const (
	rosterFile    = "roster.json"
	signatureFile = "roster.json.sig"
	rootFile      = "fleet-root.pub"
	nodeFile      = "node.json"
	// maxRootFileBytes bounds fleet-root.pub, one public key line.
	maxRootFileBytes = 16 << 10
)

// ExportOptions runs `node export` and `fleet export`, which change no state.
type ExportOptions struct {
	Home string
	// Out is the output directory; it must be absent or empty.
	Out    string
	Output io.Writer
	// Error receives the migration notice (contract: notices of read-only
	// paths go to stderr).
	Error io.Writer
}

// load fills defaults and reads state without initializing storage, printing
// any migration notice to Error.
func (options *ExportOptions) load() (state.State, error) {
	if options.Home == "" {
		return state.State{}, fmt.Errorf("Home is required")
	}
	if options.Out == "" {
		return state.State{}, fmt.Errorf("%w: --out is required", ErrInvalidInput)
	}
	if options.Output == nil {
		options.Output = os.Stdout
	}
	if options.Error == nil {
		options.Error = os.Stderr
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return state.State{}, err
	}
	return document, migrationNotice(options.Error, document)
}

type exportFile struct {
	name string
	data []byte
}

// writeExport creates out (absent or empty) and each file exclusively. On a
// failure it removes the files it wrote.
func writeExport(home, out string, files []exportFile) (string, error) {
	directory, err := filepath.Abs(expandPath(home, out))
	if err != nil {
		return "", err
	}
	switch info, err := os.Lstat(directory); {
	case os.IsNotExist(err):
		if err := os.MkdirAll(directory, 0700); err != nil {
			return "", err
		}
	case err != nil:
		return "", err
	case !info.IsDir():
		return "", fmt.Errorf("--out %s is a link or not a directory; nothing was written", directory)
	default:
		entries, err := os.ReadDir(directory)
		if err != nil {
			return "", err
		}
		if len(entries) > 0 {
			return "", fmt.Errorf("--out %s must be absent or empty; nothing was written", directory)
		}
	}
	var written []string
	for _, file := range files {
		path := filepath.Join(directory, file.name)
		if err := createFile(path, file.data, 0644); err != nil {
			if !errors.Is(err, fs.ErrExist) {
				written = append(written, path)
			}
			var cleanup []error
			for _, done := range written {
				cleanup = append(cleanup, os.Remove(done))
			}
			if removeErr := errors.Join(cleanup...); removeErr != nil {
				return "", fmt.Errorf("could not write %s: %w; could not remove every file written so far: %w", path, err, removeErr)
			}
			return "", fmt.Errorf("could not write %s: %w; removed the files written so far", path, err)
		}
		written = append(written, path)
	}
	return directory, nil
}

// ExportNode writes this machine's node description file, node.json, for the
// admin node to add with `fleet add`.
func ExportNode(options ExportOptions) error {
	document, err := options.load()
	if err != nil {
		return err
	}
	// The common account is the admin node's; `fleet add` drops an equal override.
	node, err := rosterNode(document, "")
	if err != nil {
		return err
	}
	data, err := roster.NodeFile{Format: roster.NodeFormat, Schema: roster.NodeSchema, Node: node}.Marshal()
	if err != nil {
		return fmt.Errorf("node description: %w", err)
	}
	directory, err := writeExport(options.Home, options.Out, []exportFile{{nodeFile, data}})
	if err != nil {
		return err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Wrote %s for this node:\n", filepath.Join(directory, nodeFile))
	describeRosterNode(&text, "  ", node)
	fmt.Fprintf(&text, "On the admin node, run fleet add <dir> with a copy of this directory and compare these fingerprints.\n")
	_, err = io.WriteString(options.Output, text.String())
	return err
}

// fleetExportFiles are the three files of the accepted roster version, as
// fleet export writes and fleet serve serves them, and the signing root;
// verb names the command in the no-roster error.
func fleetExportFiles(document state.State, verb string) ([]exportFile, state.Root, error) {
	fleet := document.Fleet
	if fleet == nil || fleet.Accepted == nil {
		return nil, state.Root{}, fmt.Errorf("no accepted roster to %s; run fleet init on the admin node or fleet accept", verb)
	}
	root, err := acceptedSigner(*fleet)
	if err != nil {
		return nil, state.Root{}, err
	}
	return []exportFile{
		{rosterFile, []byte(fleet.Accepted.Roster)},
		{signatureFile, []byte(fleet.Accepted.Signature)},
		{rootFile, []byte(root.PublicKey + "\n")},
	}, root, nil
}

// ExportFleet writes the accepted roster, its signature and the fleet root
// public key (roster-format 1.1). It needs no passphrase.
func ExportFleet(options ExportOptions) error {
	document, err := options.load()
	if err != nil {
		return err
	}
	files, root, err := fleetExportFiles(document, "export")
	if err != nil {
		return err
	}
	directory, err := writeExport(options.Home, options.Out, files)
	if err != nil {
		return err
	}
	fleet := document.Fleet
	_, err = fmt.Fprintf(options.Output, "Wrote roster version %d of fleet %s (SHA-256 %s, root %s) to %s.\nOn another node, run fleet accept <dir> with a copy of this directory.\n",
		fleet.Accepted.Version, fleet.ID, fleet.Accepted.SHA256, root.Fingerprint, directory)
	return err
}

// CheckInputDirectory checks a `<dir>` argument before anything else runs; a
// missing or unreadable directory is a usage error (roster-format 2 rule 1).
func CheckInputDirectory(home, dir string) error {
	_, err := inputDirectory(home, dir)
	return err
}

func inputDirectory(home, dir string) (string, error) {
	path, err := filepath.Abs(expandPath(home, dir))
	if err == nil {
		var info os.FileInfo
		if info, err = os.Stat(path); err == nil && !info.IsDir() {
			err = fmt.Errorf("not a directory")
		}
	}
	if err == nil {
		_, err = os.ReadDir(path)
	}
	if err != nil {
		return "", fmt.Errorf("%w: %s is not a readable directory: %w", ErrInvalidInput, dir, err)
	}
	return path, nil
}

// readRegular reads a regular file of at most limit bytes.
func readRegular(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes", path, limit)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("%s exceeds %d bytes", path, limit)
	}
	return data, err
}

// AddNode adds or replaces the node in `<dir>/node.json` on the admin node
// and signs the next roster version, after a terminal yes.
func AddNode(ctx context.Context, options FleetOptions) error {
	// Default before the closure captures options: the plan needs the Runner.
	if err := options.defaults(); err != nil {
		return err
	}
	return runDirectoryChange(ctx, options, true, func(document state.State, directory string) (fleetChange, error) {
		plan, err := options.planAdd(ctx, document, directory)
		return plan, err
	})
}

// runDirectoryChange runs a fleet change that reads `<dir>`, after checking
// it. A signing change first catches up with the published roster.
func runDirectoryChange(ctx context.Context, options FleetOptions, signing bool, plan func(state.State, string) (fleetChange, error)) error {
	if err := options.defaults(); err != nil {
		return err
	}
	directory, err := inputDirectory(options.Home, options.Dir)
	if err != nil {
		return err
	}
	planned := func(document state.State) (fleetChange, error) {
		return plan(document, directory)
	}
	if signing {
		return runSigningChange(ctx, options, planned)
	}
	return runFleetChange(options, planned)(ctx)
}

func (options FleetOptions) planAdd(ctx context.Context, document state.State, directory string) (signPlan, error) {
	current, err := adminRoster(document)
	if err != nil {
		return signPlan{}, err
	}
	data, err := readRegular(filepath.Join(directory, nodeFile), roster.MaxBytes)
	if err != nil {
		return signPlan{}, fmt.Errorf("%s: %w", nodeFile, err)
	}
	file, err := roster.ParseNodeFile(data)
	if err != nil {
		return signPlan{}, fmt.Errorf("%s: %w", nodeFile, err)
	}
	node := file.Node
	if node.LoginAccount == current.LoginAccount {
		node.LoginAccount = ""
	}
	if document.Node != nil && node.ID == document.Node.ID {
		return signPlan{}, fmt.Errorf("%s describes this admin node; sign its own changes with fleet sign", nodeFile)
	}
	for _, entry := range current.Nodes {
		if entry.Name == node.Name && entry.ID != node.ID {
			return signPlan{}, fmt.Errorf("node name %q is already used by %s; rename one node with node set", node.Name, entry.ID)
		}
	}
	return options.planNext(ctx, current, node, true)
}

// rosterFileLimit is one file of roster-format 1.1 with its size limit.
type rosterFileLimit struct {
	name  string
	limit int64
}

// rosterFileLimits are the three files of roster-format 1.1 in reading order.
var rosterFileLimits = []rosterFileLimit{{rosterFile, roster.MaxBytes}, {signatureFile, roster.MaxSignatureBytes}, {rootFile, maxRootFileBytes}}

// rosterFiles are the three files of roster-format 1.1.
type rosterFiles struct {
	roster, signature, root []byte
}

// readRosterFiles requires exactly the three files, each regular.
func readRosterFiles(directory string) (rosterFiles, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return rosterFiles{}, err
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	want := []string{rootFile, rosterFile, signatureFile}
	if !slices.Equal(names, want) {
		return rosterFiles{}, fmt.Errorf("%s must hold exactly %s; found %s", directory, strings.Join(want, ", "), strings.Join(names, ", "))
	}
	var files rosterFiles
	targets := []*[]byte{&files.roster, &files.signature, &files.root}
	for i, file := range rosterFileLimits {
		if *targets[i], err = readRegular(filepath.Join(directory, file.name), file.limit); err != nil {
			return rosterFiles{}, err
		}
	}
	return files, nil
}

// parseRootFile reads fleet-root.pub: one line `ssh-ed25519 <base64>`, no comment.
func parseRootFile(data []byte) (roster.PublicKey, error) {
	line := strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
	key, err := roster.ParsePublicKey(line, false)
	if err != nil || key.Text != line || key.Type != "ssh-ed25519" {
		return roster.PublicKey{}, fmt.Errorf("%s must be one line `ssh-ed25519 <base64>` without a comment", rootFile)
	}
	return key, nil
}

// trustChangeError is a rejection that fleet accept lifts with flag
// (--repin or --supersede); its text is err's.
type trustChangeError struct {
	flag string
	err  error
}

func (e trustChangeError) Error() string { return e.err.Error() }
func (e trustChangeError) Unwrap() error { return e.err }

// pinMode is how accepting a roster treats its signing root.
type pinMode int

const (
	// pinKept: the signing root is already pinned.
	pinKept pinMode = iota
	// pinFirst: this node pins no fleet yet.
	pinFirst
	// pinRepin: the signing root is not pinned and --repin accepts it.
	pinRepin
)

// acceptPlan is a verified roster that `fleet accept` will save.
type acceptPlan struct {
	data      []byte
	signature string
	received  roster.Roster
	root      roster.PublicKey
	pin       pinMode
	// roots is the roster's root set, which the pins follow; change is how it
	// differs from the pins.
	roots  []string
	change rootChange
	// previous is the accepted roster, if any.
	previous *roster.Roster
	// same is set when the roster is the accepted one: nothing to do.
	same bool
	// allowSupersede is --supersede; superseding is set when the roster forks
	// from the accepted one in a chained fleet and replaces it.
	allowSupersede, superseding bool
	// admin is set when this node signs (it has a root key).
	admin   bool
	warning string
	// stderr receives the age warning (roster-format 2 rule 6).
	stderr io.Writer
	keygen keygen
}

func (options FleetOptions) planAccept(ctx context.Context, document state.State, directory string) (acceptPlan, error) {
	plan, err := options.verifyRoster(ctx, document, directory)
	if err != nil {
		return acceptPlan{}, err
	}
	if err := plan.checkVersion(document.Fleet); err != nil {
		return acceptPlan{}, err
	}
	plan.warning = roster.AgeWarning(plan.received, options.MaxAge, time.Now())
	return plan, nil
}

// checkVersion compares the verified roster with the accepted one, if any,
// and sets same, previous and superseding. An older version is a rollback.
// Two cases are forks: the same version with other bytes, and, in a chained
// fleet (ADR 0010), a version N+1 that does not name the accepted digest as
// previous_sha256. A fork in a chained fleet is accepted only with
// --supersede (plan.allowSupersede); schema 1 and 2 fleets reject it as in
// v0.14.0.
func (plan *acceptPlan) checkVersion(fleet *state.Fleet) error {
	if fleet == nil || fleet.Accepted == nil {
		return nil
	}
	accepted := fleet.Accepted
	if plan.received.Version < accepted.Version {
		return fmt.Errorf("roster version %d is older than the accepted version %d (rollback); rejected", plan.received.Version, accepted.Version)
	}
	previous, err := roster.Parse([]byte(accepted.Roster))
	if err != nil {
		return fmt.Errorf("accepted roster: %w", err)
	}
	digest := rosterDigest(plan.data)
	// A chained fleet: either roster has a publish URL (schema 3).
	chained := previous.Chained() || plan.received.Chained()
	var fork string
	switch {
	case plan.received.Version == accepted.Version && digest != accepted.SHA256:
		fork = fmt.Sprintf("roster version %d differs from the accepted roster of the same version (SHA-256 %s)", accepted.Version, accepted.SHA256)
	case chained && plan.received.Version == accepted.Version+1 && plan.received.PreviousSHA256 != accepted.SHA256:
		fork = fmt.Sprintf("roster version %d was not signed on top of the accepted version %d (SHA-256 %s)", plan.received.Version, accepted.Version, accepted.SHA256)
	}
	switch {
	case fork != "" && chained && plan.allowSupersede:
		plan.superseding = true
	case fork != "" && chained:
		return trustChangeError{flag: "--supersede", err: fmt.Errorf("%s: the fleet forked; rejected. To replace this node's version with it, run fleet accept --supersede <dir>", fork)}
	case fork != "":
		return fmt.Errorf("%s; rejected", fork)
	}
	plan.same = digest == accepted.SHA256
	plan.previous = &previous
	return nil
}

// verifyRoster reads the three files in directory and verifies the roster's
// signature, fleet and roots against the pins of document, without comparing
// versions.
func (options FleetOptions) verifyRoster(ctx context.Context, document state.State, directory string) (acceptPlan, error) {
	files, err := readRosterFiles(directory)
	if err != nil {
		return acceptPlan{}, err
	}
	root, err := parseRootFile(files.root)
	if err != nil {
		return acceptPlan{}, err
	}
	fleet := document.Fleet
	plan := acceptPlan{data: files.roster, root: root, stderr: options.Error, allowSupersede: options.Supersede, admin: fleet.IsAdmin()}
	if fleet == nil {
		plan.pin = pinFirst
	}
	if fleet != nil && fleet.RootKey != nil && fleet.Accepted == nil {
		return acceptPlan{}, fmt.Errorf("fleet init is unfinished on this admin node; rerun fleet init --login-account <name> to sign version 1 instead of accepting a roster")
	}
	if fleet != nil && pinIndex(fleet.Roots, root.Text) < 0 {
		if !options.Repin {
			return acceptPlan{}, trustChangeError{flag: "--repin", err: fmt.Errorf("the roster is signed for root %s, which is not a pinned root of fleet %s; rejected. "+
				"If the admin node added this root in a version this node missed, compare the fingerprint with fleet show there and run fleet accept --repin <dir>", root.Fingerprint, fleet.ID)}
		}
		plan.pin = pinRepin
	}
	plan.signature = strings.ReplaceAll(string(files.signature), "\r\n", "\n")
	if !roster.ValidSignature(plan.signature) {
		return acceptPlan{}, fmt.Errorf("%s is not an SSH signature; rejected", signatureFile)
	}
	if plan.keygen, err = resolveKeygen(ctx, options.Runner); err != nil {
		return acceptPlan{}, err
	}
	// Only public data goes here, so the system temporary directory serves
	// and a dry run initializes no storage.
	workspace, err := os.MkdirTemp("", "ssh-keyflow-accept-")
	if err != nil {
		return acceptPlan{}, err
	}
	defer os.RemoveAll(workspace)
	if output, err := plan.keygen.verify(ctx, workspace, root.Text, plan.data, plan.signature); err != nil {
		if plan.keygen.signedByKey(ctx, workspace, root.Text, plan.signature) {
			return acceptPlan{}, fmt.Errorf("%s: %s does not match its signature by root %s (modified or damaged): %w (%s); rejected", plan.keygen, rosterFile, root.Fingerprint, err, output)
		}
		return acceptPlan{}, fmt.Errorf("%s: %s is not a valid signature by root %s: %w (%s); rejected", plan.keygen, signatureFile, root.Fingerprint, err, output)
	}
	if plan.received, err = roster.Parse(plan.data); err != nil {
		return acceptPlan{}, fmt.Errorf("%s: %w; rejected", rosterFile, err)
	}
	if fleet != nil && plan.received.FleetID != fleet.ID {
		return acceptPlan{}, fmt.Errorf("the roster is for fleet %s, but this node pins fleet %s; rejected", plan.received.FleetID, fleet.ID)
	}
	plan.roots = plan.received.RootSet(root.Text)
	if !slices.Contains(plan.roots, root.Text) {
		return acceptPlan{}, fmt.Errorf("roster version %d does not list its signing root %s among its roots; rejected", plan.received.Version, root.Fingerprint)
	}
	if plan.change, err = compareRoots(fleet, plan.roots); err != nil {
		return acceptPlan{}, err
	}
	return plan, nil
}

func (plan acceptPlan) settled() bool { return plan.same }

func (plan acceptPlan) describe(output io.Writer) error {
	if plan.warning != "" {
		if _, err := fmt.Fprintln(plan.stderr, plan.warning); err != nil {
			return err
		}
	}
	received := plan.received
	var text strings.Builder
	if plan.same {
		fmt.Fprintf(&text, "Roster version %d of fleet %s is already accepted; nothing to do.\n", received.Version, received.FleetID)
		_, err := io.WriteString(output, text.String())
		return err
	}
	fmt.Fprintf(&text, "Accept roster version %d of fleet %s, created %s (%d nodes)\nssh-keygen: %s\n", received.Version, received.FleetID, received.CreatedAt, len(received.Nodes), plan.keygen)
	switch plan.pin {
	case pinFirst, pinRepin:
		if plan.pin == pinFirst {
			fmt.Fprintf(&text, "First acceptance: this pins fleet root key %s for fleet %s.\n", plan.root.Fingerprint, received.FleetID)
		} else {
			fmt.Fprintf(&text, "Repin: root %s, which signed this roster, is not pinned on this node. This pins it for fleet %s.\n", plan.root.Fingerprint, received.FleetID)
		}
		for _, key := range plan.change.added {
			if key.Text != plan.root.Text {
				fmt.Fprintf(&text, "The roster also lists root %s, which this pins.\n", key.Fingerprint)
			}
		}
		// Added roots are described above; a first pin removes nothing.
		describeRootChange(&text, rootChange{removed: plan.change.removed, retiresKey: plan.change.retiresKey})
		text.WriteString("Compare the root fingerprints and fleet id with fleet show on the admin node before typing yes.\n")
	default:
		fmt.Fprintf(&text, "Signature verified against pinned root %s.\n", plan.root.Fingerprint)
		describeRootChange(&text, plan.change)
	}
	switch {
	case plan.previous == nil:
		fmt.Fprintf(&text, "Common login account: %s\n", received.LoginAccount)
		for _, node := range received.Nodes {
			describeRosterNode(&text, "  ", node)
		}
	case plan.superseding:
		fmt.Fprintf(&text, "Supersede: roster version %d forks from this node's accepted version %d; this replaces the accepted version with it.\n",
			received.Version, plan.previous.Version)
		if plan.admin {
			describeLost(&text, *plan.previous, received, "redo the changes this node made with fleet add or fleet remove after accepting")
		} else {
			describeChanges(&text, *plan.previous, received)
		}
	default:
		describeChanges(&text, *plan.previous, received)
	}
	text.WriteString("Only state.json changes; no SSH file is written.\n")
	_, err := io.WriteString(output, text.String())
	return err
}

// describeCatchUp describes accepting this version, fetched from publishURL,
// before a signing command signs on top of it.
func (plan acceptPlan) describeCatchUp(text *strings.Builder, publishURL string) {
	fmt.Fprintf(text, "Fetched roster version %d from %s, signed by root %s; this accepts it first and signs on top of it.\n",
		plan.received.Version, publishURL, plan.root.Fingerprint)
	describeRootChange(text, plan.change)
	describeChanges(text, *plan.previous, plan.received)
}

// describeChanges lists how next differs from the accepted roster.
func describeChanges(text *strings.Builder, previous, next roster.Roster) {
	fmt.Fprintf(text, "Changes since accepted version %d:\n", previous.Version)
	before := map[string]roster.Node{}
	for _, node := range previous.Nodes {
		before[node.ID] = node
	}
	changed := false
	if previous.LoginAccount != next.LoginAccount {
		fmt.Fprintf(text, "  Common login account: %s -> %s\n", previous.LoginAccount, next.LoginAccount)
		changed = true
	}
	for _, node := range next.Nodes {
		old, found := before[node.ID]
		delete(before, node.ID)
		switch {
		case !found:
			describeRosterNode(text, "  added: ", node)
		case !reflect.DeepEqual(old, node):
			describeRosterNode(text, "  was: ", old)
			describeRosterNode(text, "  now: ", node)
		default:
			continue
		}
		changed = true
	}
	for _, node := range previous.Nodes {
		if _, removed := before[node.ID]; removed {
			fmt.Fprintf(text, "  removed: %s %s\n", node.Name, node.ID)
			changed = true
		}
	}
	if !changed {
		text.WriteString("  none; the roster was re-signed\n")
	}
}

// describeLost lists the nodes this node's version mine and another admin
// node's version published disagree on, under a header ending with
// instruction (what to redo). Without their common version it cannot tell
// which admin made each change, so it lists both sides for the user to redo
// the lost ones.
func describeLost(text *strings.Builder, mine, published roster.Roster, instruction string) {
	fmt.Fprintf(text, "Nodes that differ between this node's version %d and version %d; %s:\n", mine.Version, published.Version, instruction)
	theirs := map[string]roster.Node{}
	for _, node := range published.Nodes {
		theirs[node.ID] = node
	}
	var onlyMine, onlyTheirs, differs strings.Builder
	for _, node := range mine.Nodes {
		other, found := theirs[node.ID]
		delete(theirs, node.ID)
		switch {
		case !found:
			describeRosterNode(&onlyMine, "    ", node)
		case !reflect.DeepEqual(other, node):
			describeRosterNode(&differs, "    this node's version: ", node)
			describeRosterNode(&differs, "    replaced by: ", other)
		}
	}
	for _, node := range published.Nodes {
		if _, missing := theirs[node.ID]; missing {
			describeRosterNode(&onlyTheirs, "    ", node)
		}
	}
	changed := false
	for _, group := range []struct{ title, body string }{
		{"Only in this node's version (added here, or removed by the other admin node):", onlyMine.String()},
		{fmt.Sprintf("Only in version %d (removed here, or added by the other admin node):", published.Version), onlyTheirs.String()},
		{"Changed:", differs.String()},
	} {
		if group.body != "" {
			fmt.Fprintf(text, "  %s\n%s", group.title, group.body)
			changed = true
		}
	}
	if previous, next := mine.LoginAccount, published.LoginAccount; previous != next {
		fmt.Fprintf(text, "  Common login account: %s -> %s\n", previous, next)
		changed = true
	}
	if !changed {
		text.WriteString("  none; no node change is lost\n")
	}
}

func (plan acceptPlan) label() string {
	if plan.superseding {
		return fmt.Sprintf("Type yes to replace this node's roster version %d with version %d:", plan.previous.Version, plan.received.Version)
	}
	if plan.pin != pinKept {
		return fmt.Sprintf("Type yes to pin root %s and accept roster version %d:", plan.root.Fingerprint, plan.received.Version)
	}
	return fmt.Sprintf("Type yes to accept roster version %d:", plan.received.Version)
}

// acceptInto makes the verified roster fleet's accepted roster; the pins
// follow its roots. It does not save.
func (plan acceptPlan) acceptInto(fleet *state.Fleet) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if err := followRoots(fleet, plan.roots, now); err != nil {
		return err
	}
	fleet.Accept(&state.Accepted{Version: plan.received.Version, SHA256: rosterDigest(plan.data), Roster: string(plan.data),
		Signature: plan.signature, AcceptedAt: now})
	return nil
}

func (plan acceptPlan) apply(_ context.Context, options FleetOptions, store *state.LockedStore, document *state.State) error {
	if plan.pin == pinFirst {
		document.Fleet = &state.Fleet{ID: plan.received.FleetID}
	}
	if err := plan.acceptInto(document.Fleet); err != nil {
		return err
	}
	if err := store.Save(*document); err != nil {
		return err
	}
	pinned := ""
	if plan.change.any() {
		pinned = fmt.Sprintf(" Pinned fleet roots: %s.", strings.Join(pinnedFingerprints(*document.Fleet), ", "))
	}
	_, err := fmt.Fprintf(options.Output, "Accepted roster version %d (%d nodes, SHA-256 %s).%s\n", plan.received.Version, len(plan.received.Nodes), document.Fleet.Accepted.SHA256, pinned)
	return err
}

// AcceptFleet verifies the roster in `<dir>` against the pinned fleet root
// keys (or, on first acceptance, the root the user confirms) and saves it
// after a terminal yes. Any failure changes nothing.
func AcceptFleet(ctx context.Context, options FleetOptions) error {
	if err := options.requireMaxAge(); err != nil {
		return err
	}
	// Default before the closure captures options: the plan needs the Runner.
	if err := options.defaults(); err != nil {
		return err
	}
	return runDirectoryChange(ctx, options, false, func(document state.State, directory string) (fleetChange, error) {
		plan, err := options.planAccept(ctx, document, directory)
		return plan, err
	})
}
