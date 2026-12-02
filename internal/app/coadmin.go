package app

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// Co-admin nodes (ADR 0010): when the accepted roster has a publish_url,
// every signing command on an admin node first fetches the published export
// and signs on top of a newer chained version.

// adminPublishURL is the publish_url of an admin node's accepted roster. It
// is "" when the node is not an admin node, has accepted no roster (the plan
// reports why it cannot sign) or the roster has no publish_url.
func adminPublishURL(document state.State) (string, error) {
	fleet := document.Fleet
	if !fleet.IsAdmin() || fleet.Accepted == nil {
		return "", nil
	}
	accepted, err := roster.Parse([]byte(fleet.Accepted.Roster))
	if err != nil {
		return "", fmt.Errorf("accepted roster: %w; nothing was changed", err)
	}
	return accepted.PublishURL, nil
}

// withoutTrustChanges is options for accepting a fetched roster
// automatically: it never pins a new root or supersedes a fork.
func (options FleetOptions) withoutTrustChanges() FleetOptions {
	options.Repin, options.Supersede = false, false
	return options
}

// runSigningChange runs a signing command's change. With a publish_url it
// first fetches the published export (unless --offline) and plans on top of
// a newer chained version; a failed fetch refuses.
func runSigningChange(ctx context.Context, options FleetOptions, plan func(state.State) (fleetChange, error)) error {
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	publishURL, err := adminPublishURL(document)
	if err != nil {
		return err
	}
	if publishURL == "" {
		return runFleetChange(options, plan)(ctx)
	}
	if options.Offline {
		if _, err := fmt.Fprintf(options.Error, "warning: --offline: the version published at %s is not checked; if another admin node signed a newer version there, this version forks the fleet and one of the two must be superseded\n", publishURL); err != nil {
			return err
		}
		return runFleetChange(options, plan)(ctx)
	}
	base, err := url.Parse(publishURL)
	if err != nil {
		return err
	}
	workspace, err := fetchExport(ctx, options.Client, base)
	if err != nil {
		return &textout.Refusal{
			Reason: fmt.Sprintf("%v; cannot check %s for a version another admin node signed; nothing was changed", err, publishURL),
			Steps: []string{
				"publish this node's version there: ssh-keyflow fleet export --out <dir> (or, to sign without checking, rerun the same command with --offline, such as ssh-keyflow fleet sign --offline)",
			},
			Err: err,
		}
	}
	defer os.RemoveAll(workspace)
	return runFleetChange(options, func(document state.State) (fleetChange, error) {
		return options.catchUp(ctx, document, publishURL, workspace, plan)
	})(ctx)
}

// catchUp compares the export fetched from publishURL into workspace with
// the accepted roster and plans the signing change on top of the newer one.
func (options FleetOptions) catchUp(ctx context.Context, document state.State, publishURL, workspace string, plan func(state.State) (fleetChange, error)) (fleetChange, error) {
	current, err := adminPublishURL(document)
	if err != nil {
		return nil, err
	}
	if current != publishURL {
		return nil, textout.Refuse(fmt.Sprintf("the accepted roster changed while fetching %s; nothing was changed", publishURL), "here: rerun the same command")
	}
	fetched, err := options.withoutTrustChanges().verifyRoster(ctx, document, workspace)
	if err != nil {
		return nil, fmt.Errorf("the roster published at %s: %w", publishURL, err)
	}
	accepted := document.Fleet.Accepted
	change := caughtUp{publishURL: publishURL}
	if fetched.received.Version < accepted.Version {
		if change.notice, err = checkOlderPublished(options.Home, fetched.received, rosterDigest(fetched.data), accepted, publishURL); err != nil {
			return nil, err
		}
	} else {
		if err := fetched.checkVersion(document.Fleet); err != nil {
			return nil, forkError(err, publishURL)
		}
		if fetched.same {
			change.notice = fmt.Sprintf("Roster version %d published at %s is this node's accepted version.\n", accepted.Version, publishURL)
		} else {
			fleet := *document.Fleet
			if err := fetched.acceptInto(&fleet); err != nil {
				return nil, err
			}
			if !fleet.IsAdmin() {
				return nil, textout.Refuse(fmt.Sprintf("roster version %d published at %s retires this node's signing key; nothing was changed", fetched.received.Version, publishURL),
					"to accept it: ssh-keyflow fleet sync "+publishURL)
			}
			document.Fleet = &fleet
			change.fetched = &fetched
		}
	}
	if change.fleetChange, err = plan(document); err != nil {
		return nil, err
	}
	return change, nil
}

// checkOlderPublished returns the notice for a published version older than
// this node's accepted version, which means this node has unpublished
// versions, or refuses. The version of that number that the accepted roster
// descends from is found through previous_sha256: the accepted roster names
// the version before it, and the chain record (state.ChainFile) the earlier
// ones. A published version with another digest was published by another
// admin node from another version, and signing on top of this node's version
// would lose its changes: a fork, refused. When the chain cannot be followed
// that far, it cannot be checked: warn.
//
// The remedy depends on the distance. One version behind, nodes on the
// published version reject this node's version as a fork once it is
// published, and the other admin node can supersede. Two or more behind,
// they accept it without a chain check, so the refusal lists the nodes the
// versions disagree on for this node to redo the other admin node's changes
// after publishing.
func checkOlderPublished(home string, published roster.Roster, digest string, accepted *state.Accepted, publishURL string) (string, error) {
	version := published.Version
	older := fmt.Sprintf("version published at %s is %d, older than this node's accepted version %d", publishURL, version, accepted.Version)
	ancestor, ok := state.AncestorDigest(home, accepted, version)
	if !ok {
		return fmt.Sprintf("warning: the %s, and cannot be checked against the versions this node recorded. If another admin node published it, signing here loses its changes. Publish this node's version there with ssh-keyflow fleet export --out <dir>.\n", older), nil
	}
	if digest == ancestor {
		return fmt.Sprintf("The %s; publish this node's version there with ssh-keyflow fleet export --out <dir>.\n", older), nil
	}
	fork := fmt.Sprintf("the %s, but it is not the version %d that version %d descends from (SHA-256 %s): the fleet forked; rejected. Another admin node published it from another version, and signing on top of this node's version would lose its changes.",
		older, version, accepted.Version, ancestor)
	if version == accepted.Version-1 {
		return "", textout.Refuse(strings.TrimSuffix(fork, ".")+"; nothing was changed",
			fmt.Sprintf("publish this node's version %d there first: ssh-keyflow fleet export --out <dir>", accepted.Version),
			"on the other admin node (nodes on the published version then reject this node's version as a fork): ssh-keyflow fleet accept --supersede <dir>, which lists the changes to redo")
	}
	mine, err := roster.Parse([]byte(accepted.Roster))
	if err != nil {
		return "", fmt.Errorf("accepted roster: %w; nothing was changed", err)
	}
	return "", lostChangesRefusal(fmt.Sprintf("%s Nodes on the published version accept this node's version %d without a fork error, because it is two or more ahead; nothing was changed", fork, accepted.Version),
		mine, published)
}

// lostChangesRefusal refuses signing on top of this node's version mine
// while another admin node's version published, two or more behind, has
// changes it would lose. The sections list what differs: the nodes, the
// common login account or both; node differences also add a step to redo
// them. With neither, the section says that no
// node change is lost.
func lostChangesRefusal(reason string, mine, published roster.Roster) error {
	steps := []string{"publish it there: ssh-keyflow fleet export --out <dir>"}
	differences := nodeDifferences(mine, published)
	if len(differences) > 0 {
		steps = append(steps, "then redo the other admin node's changes listed below: ssh-keyflow fleet add <dir> (or ssh-keyflow fleet remove <node-name-or-id>)")
	}
	if mine.LoginAccount != published.LoginAccount {
		differences = append(differences, textout.Section{Title: "Common login account",
			Lines: textout.Fields(
				textout.Field{Label: fmt.Sprintf("This node's version %d", mine.Version), Value: mine.LoginAccount},
				textout.Field{Label: fmt.Sprintf("Published version %d", published.Version), Value: published.LoginAccount})})
	}
	if len(differences) == 0 {
		differences = lostSections(mine, published)
	}
	return &textout.Refusal{
		Reason: reason,
		Steps:  steps,
		Detail: "\n" + strings.TrimSuffix(textout.Sections(differences...), "\n"),
	}
}

// forkError adds to a fork rejection where to get the published files, as
// the first of its steps.
func forkError(err error, publishURL string) error {
	reason, steps := textout.Steps(err)
	return &textout.Refusal{
		Reason: fmt.Sprintf("the roster published at %s: %s (another admin node signed from another version); nothing was changed", publishURL, reason),
		Steps:  append([]string{fmt.Sprintf("here: download %s, %s and %s from there into <dir>", rosterFile, signatureFile, rootFile)}, steps...),
		Err:    err,
	}
}

// caughtUp is a signing change planned after the fetch before signing; with
// fetched set it accepts that version first and signs on top of it.
type caughtUp struct {
	fleetChange
	publishURL string
	fetched    *acceptPlan
	notice     string
}

// textPlan is a signing change whose plan a catch-up extends.
type textPlan interface {
	text() planText
}

// describe prints the signing plan with the catch-up sections, or the
// notice about the published version, after its summary.
func (change caughtUp) describe(output io.Writer) error {
	inner, ok := change.fleetChange.(textPlan)
	if !ok {
		return fmt.Errorf("internal error: %T has no plan text", change.fleetChange)
	}
	text := inner.text()
	var sections []textout.Section
	if change.notice != "" {
		sections = append(sections, textout.Section{Title: "Published version", Lines: []string{strings.TrimSuffix(change.notice, "\n")}})
	}
	if change.fetched != nil {
		sections = append(sections, change.fetched.catchUpSections(change.publishURL)...)
	}
	text.sections = append(sections, text.sections...)
	return text.write(output)
}

func (change caughtUp) apply(ctx context.Context, options FleetOptions, store *state.LockedStore, document *state.State) error {
	if change.fetched != nil {
		if err := change.fetched.acceptInto(document.Fleet); err != nil {
			return err
		}
	}
	return change.fleetChange.apply(ctx, options, store, document)
}

// publishNote is the reminder after a version with a publish URL is planned.
func publishNote(next roster.Roster) string {
	if !next.Chained() {
		return ""
	}
	return fmt.Sprintf("After signing, publish this version at %s with ssh-keyflow fleet export --out <dir> before any admin node signs again.", next.PublishURL)
}
