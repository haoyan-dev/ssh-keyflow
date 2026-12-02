package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// Fleet sync phase 5: the roster carries the fleet roots, pins follow each
// accepted or signed roster, and the admin node adds and retires roots and
// removes nodes.

// acceptedSigner is the pinned root that signed the accepted roster, read from
// the stored signature (export and join send it as fleet-root.pub).
func acceptedSigner(fleet state.Fleet) (state.Root, error) {
	if fleet.Accepted == nil {
		return state.Root{}, fmt.Errorf("no accepted roster")
	}
	key, err := roster.SignatureKey(fleet.Accepted.Signature)
	if err == nil {
		for _, root := range fleet.Roots {
			if root.PublicKey == key {
				return root, nil
			}
		}
	}
	return state.Root{}, fmt.Errorf("requires review: the accepted roster's signature names no pinned root")
}

// pinnedKeys are the public keys of the pinned roots.
func pinnedKeys(fleet state.Fleet) []string {
	keys := make([]string, 0, len(fleet.Roots))
	for _, root := range fleet.Roots {
		keys = append(keys, root.PublicKey)
	}
	return keys
}

// pinnedFingerprints are the fingerprints of the pinned roots.
func pinnedFingerprints(fleet state.Fleet) []string {
	fingerprints := make([]string, 0, len(fleet.Roots))
	for _, root := range fleet.Roots {
		fingerprints = append(fingerprints, root.Fingerprint)
	}
	return fingerprints
}

// pinIndex is the index of the pin of public key line in pins, or -1.
func pinIndex(pins []state.Root, line string) int {
	return slices.IndexFunc(pins, func(pin state.Root) bool { return pin.PublicKey == line })
}

// rootChange is how a root set differs from the pins.
type rootChange struct {
	added, removed []roster.PublicKey
	// retiresKey is set when this node's signing key is not in the set.
	retiresKey bool
}

func (change rootChange) any() bool {
	return len(change.added) > 0 || len(change.removed) > 0
}

// compareRoots compares set with the pins of fleet (nil: no pins yet).
func compareRoots(fleet *state.Fleet, set []string) (rootChange, error) {
	var change rootChange
	var pins []state.Root
	if fleet != nil {
		pins = fleet.Roots
	}
	for _, line := range set {
		if pinIndex(pins, line) < 0 {
			key, err := roster.ParsePublicKey(line, false)
			if err != nil {
				return rootChange{}, fmt.Errorf("fleet root: %w; nothing was saved", err)
			}
			change.added = append(change.added, key)
		}
	}
	for _, pin := range pins {
		if !slices.Contains(set, pin.PublicKey) {
			change.removed = append(change.removed, roster.PublicKey{Text: pin.PublicKey, Fingerprint: pin.Fingerprint, Type: "ssh-ed25519"})
			if fleet.RootKey != nil && fleet.RootKey.Fingerprint == pin.Fingerprint {
				change.retiresKey = true
			}
		}
	}
	return change, nil
}

// followRoots sets the pins of fleet to set, keeping pinned_at of existing
// pins, and drops the signing key when its root is no longer pinned.
func followRoots(fleet *state.Fleet, set []string, now string) error {
	roots := make([]state.Root, 0, len(set))
	for _, line := range set {
		if index := pinIndex(fleet.Roots, line); index >= 0 {
			roots = append(roots, fleet.Roots[index])
			continue
		}
		key, err := roster.ParsePublicKey(line, false)
		if err != nil {
			return fmt.Errorf("fleet root: %w; nothing was saved", err)
		}
		roots = append(roots, state.Root{PublicKey: key.Text, Fingerprint: key.Fingerprint, PinnedAt: now})
	}
	fleet.Roots = roots
	if key := fleet.RootKey; key != nil && !slices.ContainsFunc(roots, func(pin state.Root) bool { return pin.Fingerprint == key.Fingerprint }) {
		fleet.RootKey = nil
	}
	return nil
}

// rosterEdit is the next roster `fleet remove`, `fleet root add` or
// `fleet root retire` signs.
type rosterEdit struct {
	next   roster.Roster
	keygen keygen
	// sections and notes describe the change; action completes the prompt.
	sections []textout.Section
	notes    []string
	action   string
}

// editChange plans a roster edit from the admin's current roster and the
// root this node signs with.
type editChange func(document state.State, current roster.Roster, signing state.Root) (rosterEdit, error)

// planEdit applies change to the admin's current roster and checks the next
// version.
func (options FleetOptions) planEdit(ctx context.Context, document state.State, change editChange) (rosterEdit, error) {
	current, err := adminRoster(document)
	if err != nil {
		return rosterEdit{}, err
	}
	signing, err := ownSigningRoot(*document.Fleet)
	if err != nil {
		return rosterEdit{}, err
	}
	edit, err := change(document, current, signing)
	if err != nil {
		return rosterEdit{}, err
	}
	edit.next = chainNext(edit.next, document.Fleet.Accepted.SHA256)
	edit.next.Version = current.Version + 1
	edit.next.CreatedAt = time.Now().UTC().Format(roster.TimeLayout)
	if err := edit.next.Validate(); err != nil {
		return rosterEdit{}, fmt.Errorf("roster version %d: %w", edit.next.Version, err)
	}
	if edit.keygen, err = resolveKeygen(ctx, options.Runner); err != nil {
		return rosterEdit{}, err
	}
	return edit, nil
}

func (edit rosterEdit) text() planText {
	// A schema 1 roster has one root: the signing root.
	roots := max(len(edit.next.Roots), 1)
	text := planText{summary: fmt.Sprintf("Sign roster version %d of fleet %s (%s, %s)", edit.next.Version, edit.next.FleetID, counted(len(edit.next.Nodes), "node"), counted(roots, "root"))}
	text.sections = append(slices.Clone(edit.sections), signingSection(edit.keygen))
	text.closing = append(slices.Clone(edit.notes), publishNote(edit.next), "No SSH file is written.")
	return text
}

func (edit rosterEdit) describe(output io.Writer) error { return edit.text().write(output) }

func (edit rosterEdit) label() string {
	return fmt.Sprintf("Type yes to %s and sign roster version %d:", edit.action, edit.next.Version)
}

func (edit rosterEdit) apply(ctx context.Context, options FleetOptions, store *state.LockedStore, document *state.State) error {
	return sign(ctx, options, edit.keygen, store, document, edit.next)
}

// runEdit runs a roster edit on the admin node.
func runEdit(ctx context.Context, options FleetOptions, change editChange) error {
	if err := options.defaults(); err != nil {
		return err
	}
	return runSigningChange(ctx, options, func(document state.State) (fleetChange, error) {
		edit, err := options.planEdit(ctx, document, change)
		return edit, err
	})
}

// RemoveNode is `fleet remove <node>`: it signs the next roster version
// without the node named or identified by Target, after a terminal yes.
func RemoveNode(ctx context.Context, options FleetOptions) error {
	return runEdit(ctx, options, func(document state.State, current roster.Roster, _ state.Root) (rosterEdit, error) {
		index := slices.IndexFunc(current.Nodes, func(node roster.Node) bool { return node.ID == options.Target || node.Name == options.Target })
		if index < 0 {
			return rosterEdit{}, textout.Refuse(fmt.Sprintf("roster version %d has no node named or identified %q", current.Version, options.Target), "to list the nodes, here: ssh-keyflow fleet show")
		}
		node := current.Nodes[index]
		if document.Node != nil && node.ID == document.Node.ID {
			return rosterEdit{}, fmt.Errorf("node %s is this admin node, which every roster it signs lists; it cannot remove itself", node.Name)
		}
		next := current
		next.Nodes = slices.Delete(slices.Clone(current.Nodes), index, index+1)
		return rosterEdit{next: next, sections: []textout.Section{nodeSection("Removes node "+node.Name, node, current.LoginAccount)},
			notes:  []string{"Each node that accepts this version and runs fleet apply removes the node's keys and host entries. To add it back, use ssh-keyflow fleet add <dir>."},
			action: "remove node " + node.Name}, nil
	})
}

// AddRoot is `fleet root add <public-key-file>`: it signs the next roster
// version listing one more root, after a terminal yes. Only a public key is
// read.
func AddRoot(ctx context.Context, options FleetOptions) error {
	return runEdit(ctx, options, func(_ state.State, current roster.Roster, signing state.Root) (rosterEdit, error) {
		key, err := readPublicKeyFile(expandPath(options.Home, options.Target), "here, with its .pub file: ssh-keyflow fleet root add <public-key-file>")
		if err != nil {
			return rosterEdit{}, err
		}
		set := current.RootSet(signing.PublicKey)
		switch {
		case slices.Contains(set, key.Text):
			return rosterEdit{}, fmt.Errorf("root %s is already a root of fleet %s", key.Fingerprint, current.FleetID)
		case len(set) >= roster.MaxRoots:
			return rosterEdit{}, textout.Refuse(fmt.Sprintf("fleet %s already has %d roots, the most a roster lists", current.FleetID, roster.MaxRoots),
				"retire one first: ssh-keyflow fleet root retire <fingerprint>")
		}
		roots := textout.Section{Title: "Roots", Lines: textout.Fields(
			textout.Field{Label: "Adds root", Value: key.Fingerprint},
			textout.Field{Label: "Signing root", Value: signing.Fingerprint + " (unchanged; this node keeps signing with it)"},
		)}
		notes := []string{"Every node that accepts this version pins the added root.",
			"Compare the fingerprint with ssh-keygen -lf on the machine that holds its private key before typing yes."}
		return rosterEdit{next: current.WithRoots(append(set, key.Text), signing.PublicKey), sections: []textout.Section{roots}, notes: notes,
			action: "add root " + key.Fingerprint}, nil
	})
}

// RetireRoot is `fleet root retire <fingerprint>`: it signs the next roster
// version without the root, after a terminal yes.
func RetireRoot(ctx context.Context, options FleetOptions) error {
	return runEdit(ctx, options, func(_ state.State, current roster.Roster, signing state.Root) (rosterEdit, error) {
		set := current.RootSet(signing.PublicKey)
		index := slices.IndexFunc(set, func(line string) bool {
			key, err := roster.ParsePublicKey(line, false)
			return err == nil && key.Fingerprint == options.Target
		})
		switch {
		case index < 0:
			return rosterEdit{}, textout.Refuse(fmt.Sprintf("root %s is not a root of fleet %s", options.Target, current.FleetID), "to list the roots, here: ssh-keyflow fleet show")
		case options.Target == signing.Fingerprint:
			return rosterEdit{}, textout.Refuse(fmt.Sprintf("root %s signs on this node", signing.Fingerprint),
				"first, with another root's private key: ssh-keyflow fleet root use <private-key-file>")
		}
		roots := textout.Section{Title: "Roots", Lines: textout.Fields(
			textout.Field{Label: "Retires root", Value: options.Target},
			textout.Field{Label: "Signing root", Value: signing.Fingerprint + " (unchanged)"},
		)}
		notes := []string{"Every node that accepts this version unpins the retired root; a roster it signs is then rejected."}
		return rosterEdit{next: current.WithRoots(slices.Delete(set, index, index+1), signing.PublicKey), sections: []textout.Section{roots}, notes: notes,
			action: "retire root " + options.Target}, nil
	})
}

// publishURL checks a `fleet publish-url set` URL as fleet sync does, but
// https:// only (ADR 0011), adds the trailing slash and requires the
// canonical publish_url form.
func publishURL(raw string) (string, error) {
	parsed, err := exportURL(raw, false)
	if err != nil {
		return "", err
	}
	value := parsed.String()
	if !roster.ValidPublishURL(value) {
		return "", fmt.Errorf("%w: %q is not a publish URL: it must be an https:// URL in canonical form, at most %d bytes", ErrInvalidInput, raw, roster.MaxPublishURLBytes)
	}
	return value, nil
}

// CheckPublishURL rejects a malformed `fleet publish-url set` URL as a usage
// error.
func CheckPublishURL(raw string) error {
	_, err := publishURL(raw)
	return err
}

// SetPublishURL is `fleet publish-url set <url>`: it signs the next roster
// version with publish_url set to Target, after a terminal yes. The roster
// becomes schema 3.
func SetPublishURL(ctx context.Context, options FleetOptions) error {
	value, err := publishURL(options.Target)
	if err != nil {
		return err
	}
	return runEdit(ctx, options, func(_ state.State, current roster.Roster, _ state.Root) (rosterEdit, error) {
		if current.PublishURL == value {
			return rosterEdit{}, fmt.Errorf("%s is already the publish URL of fleet %s", value, current.FleetID)
		}
		next := current
		next.PublishURL = value
		old := current.PublishURL
		var notes []string
		if old == "" {
			old = textout.None
			notes = append(notes, "The roster becomes schema 3, which older SSH KeyFlow rejects with \"upgrade SSH KeyFlow\": upgrade every node first.")
		}
		notes = append(notes, "From this version on, every signing command on an admin node first fetches the export published there, and each signed version must be published there with ssh-keyflow fleet export --out <dir>.")
		section := textout.Section{Title: "Publish URL", Lines: []string{textout.Change(old, value)}}
		return rosterEdit{next: next, sections: []textout.Section{section}, notes: notes, action: "set the publish URL"}, nil
	})
}

// readPublicKeyFile reads one Ed25519 public key line; a comment is allowed
// and dropped. A private key is refused without being shown, with next as the
// next step.
func readPublicKeyFile(path, next string) (roster.PublicKey, error) {
	data, err := readRegular(path, maxRootFileBytes)
	if err != nil {
		return roster.PublicKey{}, err
	}
	if bytes.Contains(data, []byte("PRIVATE KEY")) {
		return roster.PublicKey{}, textout.Refuse(fmt.Sprintf("%s is a private key", path), next)
	}
	key, err := roster.ParsePublicKey(strings.TrimSpace(string(data)), false)
	if err != nil || key.Type != "ssh-ed25519" {
		return roster.PublicKey{}, fmt.Errorf("%s must hold one ssh-ed25519 public key line", path)
	}
	return key, nil
}

var fingerprintPattern = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/]{43}$`)

// CheckFingerprint rejects a malformed `fleet root retire` fingerprint as a
// usage error.
func CheckFingerprint(text string) error {
	if !fingerprintPattern.MatchString(text) {
		return fmt.Errorf("%w: %q is not a SHA256:<base64> key fingerprint, as fleet show prints it", ErrInvalidInput, text)
	}
	return nil
}

// errUnprotected is the probe result of a key that opens with an empty
// passphrase.
var errUnprotected = errors.New("an empty passphrase is refused: the fleet root key must be passphrase-protected")

// probeProtected confirms the private key at path is passphrase-protected:
// opening it with an empty passphrase must fail with the wrong-passphrase
// error. The key is never read by this process.
func (k keygen) probeProtected(ctx context.Context, path string) error {
	var probe bytes.Buffer
	if err := k.run(ctx, Command{Args: []string{"-y", "-P", "", "-f", path}, Stdin: strings.NewReader(""), Stdout: io.Discard, Stderr: &probe}); err == nil {
		return errUnprotected
	} else if !strings.Contains(probe.String(), "incorrect passphrase") {
		return fmt.Errorf("could not confirm %s is passphrase-protected: %w (%s)", path, err, strings.TrimSpace(probe.String()))
	}
	return nil
}

// rootUsePlan makes a pinned root's private key this node's signing key.
type rootUsePlan struct {
	fleetID string
	key     state.RootKey
	// previous is the signing key it replaces, if any.
	previous *state.RootKey
	same     bool
	keygen   keygen
}

func (options FleetOptions) planRootUse(ctx context.Context, document state.State) (rootUsePlan, error) {
	fleet := document.Fleet
	switch {
	case fleet.IsAdmin() && fleet.Accepted == nil:
		return rootUsePlan{}, errUnfinishedInit
	case fleet == nil || fleet.Accepted == nil:
		return rootUsePlan{}, textout.Refuse("this node has accepted no fleet roster", joinSteps("ssh-keyflow fleet root use <private-key-file>")...)
	}
	private, err := filepath.Abs(expandPath(options.Home, options.Target))
	if err != nil {
		return rootUsePlan{}, err
	}
	public := private + ".pub"
	key, err := readPublicKeyFile(public, "here, with a key whose .pub file holds its public key: ssh-keyflow fleet root use <private-key-file>")
	if err != nil {
		return rootUsePlan{}, err
	}
	if pinIndex(fleet.Roots, key.Text) < 0 {
		return rootUsePlan{}, textout.Refuse(fmt.Sprintf("%s is root %s, which is not a pinned root of fleet %s", public, key.Fingerprint, fleet.ID),
			"on the admin node first: ssh-keyflow fleet root add <public-key-file>")
	}
	if info, err := os.Lstat(private); err != nil || !info.Mode().IsRegular() {
		return rootUsePlan{}, fmt.Errorf("private key missing or not a regular file at %s", private)
	}
	plan := rootUsePlan{fleetID: fleet.ID, key: state.RootKey{Fingerprint: key.Fingerprint, PublicPath: public, PrivatePath: private}, previous: fleet.RootKey}
	if plan.previous != nil && *plan.previous == plan.key {
		plan.same = true
		return plan, nil
	}
	if plan.keygen, err = resolveKeygen(ctx, options.Runner); err != nil {
		return rootUsePlan{}, err
	}
	if err := plan.keygen.probeProtected(ctx, private); err != nil {
		return rootUsePlan{}, fmt.Errorf("%s: %w; nothing was saved", plan.keygen, err)
	}
	return plan, nil
}

func (plan rootUsePlan) settled() bool { return plan.same }

func (plan rootUsePlan) describe(output io.Writer) error {
	if plan.same {
		return planText{summary: fmt.Sprintf("This node already signs fleet %s with root %s at %s; nothing to do.", plan.fleetID, plan.key.Fingerprint, plan.key.PrivatePath)}.write(output)
	}
	text := planText{summary: fmt.Sprintf("Sign fleet %s with root %s on this node", plan.fleetID, plan.key.Fingerprint)}
	oldRoot, oldPath := textout.None, textout.None
	if plan.previous != nil {
		oldRoot, oldPath = plan.previous.Fingerprint, plan.previous.PrivatePath+" (+ .pub)"
		text.closing = append(text.closing, fmt.Sprintf("Root %s stays pinned until ssh-keyflow fleet root retire %s.", plan.previous.Fingerprint, plan.previous.Fingerprint))
	} else {
		text.closing = append(text.closing, "This node becomes an admin node. These commands then sign with this key: ssh-keyflow fleet sign, ssh-keyflow fleet add, ssh-keyflow fleet remove, ssh-keyflow fleet approve, ssh-keyflow fleet root add, ssh-keyflow fleet root retire and ssh-keyflow fleet publish-url set. ssh-keyflow fleet sync accepts other admin nodes' newer versions.")
	}
	text.sections = []textout.Section{{Title: "Signing key", Lines: textout.Fields(
		textout.Field{Label: "Root", Value: textout.Change(oldRoot, plan.key.Fingerprint)},
		textout.Field{Label: "Private key", Value: textout.Change(oldPath, plan.key.PrivatePath+" (+ .pub)")},
		textout.Field{Label: "ssh-keygen", Value: plan.keygen.String()},
	)}}
	text.closing = append(text.closing, "The key is used in place; state keeps only its path and fingerprint.",
		"Nothing is signed now; the next signing command asks for this key's passphrase.",
		"Only state.json changes; no SSH file is written.")
	return text.write(output)
}

func (plan rootUsePlan) label() string {
	return fmt.Sprintf("Type yes to sign with root %s on this node:", plan.key.Fingerprint)
}

func (plan rootUsePlan) apply(_ context.Context, options FleetOptions, store *state.LockedStore, document *state.State) error {
	key := plan.key
	document.Fleet.RootKey = &key
	if err := store.Save(*document); err != nil {
		return err
	}
	_, err := fmt.Fprintf(options.Output, "This node signs fleet %s with root %s.\n", plan.fleetID, key.Fingerprint)
	return err
}

// UseRoot is `fleet root use <private-key-file>`: after a terminal yes, it
// makes the private key of a pinned root this node's signing key. It changes
// state only.
func UseRoot(ctx context.Context, options FleetOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	return runFleetChange(options, func(document state.State) (fleetChange, error) {
		plan, err := options.planRootUse(ctx, document)
		return plan, err
	})(ctx)
}
