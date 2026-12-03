package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// rename moves a root key file out of fleet/; tests replace it to fail a move.
var rename = os.Rename

// saveLeave saves the state after the moves; tests replace it to fail the save.
var saveLeave = func(store *state.LockedStore, document state.State) error { return store.Save(document) }

// leaveMove is one root key file `fleet leave` moves out of fleet/.
type leaveMove struct {
	from, to string
}

// leavePlan is what `fleet leave` will do: drop the fleet from state and move
// the root key files kept in fleet/ into a new left-<fleet-id>-<time>/.
type leavePlan struct {
	// none is set when this node pins no fleet; nothing is left.
	none    bool
	fleetID string
	version int64
	// keyDir is the new directory the moves go to ("" when nothing moves).
	keyDir string
	moves  []leaveMove
	// kept are root key files outside fleet/, named but never moved; missing
	// are root key files in fleet/ that no longer exist.
	kept, missing []string
	// abandoned is set when this is the only admin of a multi-node fleet.
	abandoned bool
	// member is this node's roster name when another node should run fleet
	// remove for it; signer says which node that is.
	member, signer string
	notes          []string
}

func (plan leavePlan) settled() bool { return plan.none }

func (plan leavePlan) label() string {
	return fmt.Sprintf("Type yes to leave fleet %s:", plan.fleetID)
}

func (plan leavePlan) describe(output io.Writer) error {
	if plan.none {
		_, err := fmt.Fprintln(output, "This node pins no fleet; nothing to leave.")
		return err
	}
	text := planText{summary: fmt.Sprintf("Leave fleet %s: remove it from this node's state", plan.fleetID)}
	keyFiles := len(plan.moves) + len(plan.kept) + len(plan.missing)
	removed := []string{"Pinned roots"}
	if plan.version > 0 {
		removed = append(removed, fmt.Sprintf("Accepted roster version %d", plan.version))
	}
	if keyFiles > 0 {
		removed = append(removed, "Root key")
	}
	text.sections = []textout.Section{
		{Title: "Removed from state", Lines: removed},
		{Title: "Kept", Lines: []string{"Keys, the node description and key creations"}},
	}
	if keyFiles > 0 {
		var rows [][]string
		for _, move := range plan.moves {
			rows = append(rows, []string{move.from, "moved"})
		}
		for _, path := range plan.missing {
			rows = append(rows, []string{path, "already missing; nothing to move"})
		}
		for _, path := range plan.kept {
			rows = append(rows, []string{path, "outside the fleet directory; not moved: secure or delete it yourself"})
		}
		lines := textout.Table([]string{"File", "Action"}, rows...)
		if plan.keyDir != "" {
			lines = append(lines, "", "Moved files go to "+plan.keyDir+"; they are never deleted.")
		}
		text.sections = append(text.sections, textout.Section{Title: "Root key files", Lines: lines})
	}
	if len(plan.notes) > 0 {
		text.sections = append(text.sections, textout.Section{Title: "Notes", Lines: plan.notes})
	}
	if plan.abandoned {
		text.closing = append(text.closing, fmt.Sprintf("--abandon-fleet: this node is the only one that can sign fleet %s; after leaving, the fleet can no longer be signed and its other nodes keep their last roster.", plan.fleetID))
	}
	if plan.member != "" {
		text.closing = append(text.closing, plan.memberNote())
	}
	text.closing = append(text.closing, "Afterwards ssh-keyflow fleet init --login-account <name> creates a new fleet and ssh-keyflow fleet join <host[:port]> joins an existing one.",
		"No SSH file is written and no other node is contacted.")
	return text.write(output)
}

// memberNote says which node should drop this one from the roster.
func (plan leavePlan) memberNote() string {
	return fmt.Sprintf("Leaving does not change the roster: run ssh-keyflow fleet remove %s on %s so other nodes drop this node.", plan.member, plan.signer)
}

// within reports whether path is inside directory.
func within(directory, path string) bool {
	relative, err := filepath.Rel(directory, path)
	return err == nil && relative != "." && relative != ".." && !filepath.IsAbs(relative) &&
		!strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func (options FleetOptions) planLeave(document state.State) (leavePlan, error) {
	fleet := document.Fleet
	if fleet == nil {
		return leavePlan{none: true}, nil
	}
	plan := leavePlan{fleetID: fleet.ID}
	var current roster.Roster
	if fleet.Accepted != nil {
		var err error
		if current, err = roster.Parse([]byte(fleet.Accepted.Roster)); err != nil {
			return leavePlan{}, fmt.Errorf("accepted roster: %w", err)
		}
		plan.version = current.Version
	}

	// fleet apply output goes first: leave never writes SSH files.
	remove := options
	remove.Remove, remove.OverwriteEdited, remove.MaxAge = true, false, 0
	applied, err := remove.planApply(document)
	if err != nil {
		return leavePlan{}, textout.Wrapf("fleet apply --remove cannot plan the removal of this node's fleet entries: %w; nothing was saved", err)
	}
	if !applied.settled() {
		paths := make([]string, 0, len(applied.files))
		for _, change := range applied.files {
			paths = append(paths, change.Before.Path)
		}
		return leavePlan{}, textout.Refuse(fmt.Sprintf("fleet apply output is still in %s; nothing was saved", strings.Join(paths, ", ")),
			"here: ssh-keyflow fleet apply --remove",
			"then, here: ssh-keyflow fleet leave")
	}
	plan.notes = applied.notes

	self := ""
	if document.Node != nil {
		self = document.Node.ID
	}
	others := slices.ContainsFunc(current.Nodes, func(node roster.Node) bool { return node.ID != self })
	listed := slices.IndexFunc(current.Nodes, func(node roster.Node) bool { return self != "" && node.ID == self })
	if key := fleet.RootKey; key != nil {
		otherRoot := slices.ContainsFunc(fleet.Roots, func(root state.Root) bool { return root.Fingerprint != key.Fingerprint })
		if others && !otherRoot {
			if !options.AbandonFleet {
				return leavePlan{}, textout.Refuse(fmt.Sprintf("this node is the only one that can sign fleet %s: roster version %d lists other nodes and no other root is pinned; nothing was saved", fleet.ID, current.Version),
					"here: ssh-keyflow fleet root add <public-key-file> (or, to leave anyway: ssh-keyflow fleet leave --abandon-fleet)",
					"then, here: ssh-keyflow fleet export --out <dir>",
					"then, on another node, with a copy of the directory: ssh-keyflow fleet accept <dir>",
					"then, on that node: ssh-keyflow fleet root use <private-key-file>",
					"then, here: ssh-keyflow fleet leave")
			}
			plan.abandoned = true
		}
		directory, err := fleetDirectory(options.Home)
		if err != nil {
			return leavePlan{}, err
		}
		plan.keyDir = filepath.Join(directory, "left-"+fleet.ID+"-"+time.Now().UTC().Format("20060102T150405Z"))
		for _, path := range []string{key.PrivatePath, key.PublicPath} {
			switch _, err := os.Lstat(path); {
			case os.IsNotExist(err):
				plan.missing = append(plan.missing, path)
			case !within(directory, path):
				plan.kept = append(plan.kept, path)
			case err != nil:
				return leavePlan{}, err
			default:
				plan.moves = append(plan.moves, leaveMove{from: path, to: filepath.Join(plan.keyDir, filepath.Base(path))})
			}
		}
		if len(plan.moves) == 0 {
			plan.keyDir = ""
		} else if err := plainDirectory(directory); err != nil {
			// within compares paths as text; a linked fleet/ would move the
			// root key wherever the link points.
			return leavePlan{}, fmt.Errorf("%w; nothing was saved", err)
		}
	}
	// Whoever can still sign should drop this node from the roster: the
	// admin node for a member, another root holder for an admin. With
	// --abandon-fleet nobody can.
	if listed >= 0 && others && !plan.abandoned {
		plan.member, plan.signer = current.Nodes[listed].Name, "the admin node"
		if fleet.RootKey != nil {
			plan.signer = "a node that can still sign the fleet"
		}
	}
	return plan, nil
}

// moveKeys moves the root key files into a new keyDir; on failure it moves
// back what it moved and removes keyDir.
func (plan leavePlan) moveKeys() error {
	if len(plan.moves) == 0 {
		return nil
	}
	if err := plainDirectory(filepath.Dir(plan.keyDir)); err != nil {
		return err
	}
	if err := os.Mkdir(plan.keyDir, 0700); err != nil {
		return err
	}
	for index, move := range plan.moves {
		if err := rename(move.from, move.to); err != nil {
			return errors.Join(fmt.Errorf("could not move %s: %w", move.from, err), plan.restoreKeys(index))
		}
	}
	return nil
}

// restoreKeys moves the first count moves back and removes keyDir.
func (plan leavePlan) restoreKeys(count int) error {
	var failures []error
	for _, move := range slices.Backward(plan.moves[:count]) {
		if err := os.Rename(move.to, move.from); err != nil {
			failures = append(failures, fmt.Errorf("requires review: %s could not be moved back to %s: %w", move.to, move.from, err))
		}
	}
	if len(failures) == 0 {
		if err := os.Remove(plan.keyDir); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (plan leavePlan) apply(_ context.Context, options FleetOptions, store *state.LockedStore, document *state.State) error {
	if err := plan.moveKeys(); err != nil {
		return fmt.Errorf("%w; nothing was saved", err)
	}
	document.Fleet = nil
	if err := saveLeave(store, *document); err != nil {
		if restore := plan.restoreKeys(len(plan.moves)); restore != nil {
			return errors.Join(fmt.Errorf("state was not saved: %w", err), restore)
		}
		return fmt.Errorf("%w; the root key files were moved back and nothing was saved", err)
	}
	// Guidance without steps is one escaped line.
	text := textout.Guidance(fmt.Sprintf("Left fleet %s.", plan.fleetID))
	if plan.keyDir != "" {
		text += textout.Guidance(fmt.Sprintf("Root key files moved to %s.", plan.keyDir))
	}
	for _, path := range plan.kept {
		text += textout.Guidance(fmt.Sprintf("Root key file %s was not moved; secure or delete it yourself.", path))
	}
	if plan.member != "" {
		text += textout.Guidance(plan.memberNote())
	}
	_, err := io.WriteString(options.Output, text)
	return err
}

// LeaveFleet is `fleet leave`: after a terminal yes, it removes the fleet
// from state and moves the root key files kept in fleet/ into a new
// fleet/left-<fleet-id>-<UTC time>/. It refuses while fleet apply output is
// present and, without AbandonFleet, on the only admin of a multi-node fleet.
// It never writes SSH files.
func LeaveFleet(ctx context.Context, options FleetOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	return runFleetChange(options, func(document state.State) (fleetChange, error) {
		plan, err := options.planLeave(document)
		return plan, err
	})(ctx)
}
