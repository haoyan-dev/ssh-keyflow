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
		return fmt.Errorf("%w; cannot check %s for a version another admin node signed. Publish this node's version there with fleet export, or rerun with --offline to sign without checking; nothing was changed", err, publishURL)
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
		return nil, fmt.Errorf("the accepted roster changed while fetching %s; run the command again; nothing was changed", publishURL)
	}
	fetched, err := options.withoutTrustChanges().verifyRoster(ctx, document, workspace)
	if err != nil {
		return nil, fmt.Errorf("the roster published at %s: %w", publishURL, err)
	}
	accepted := document.Fleet.Accepted
	change := caughtUp{publishURL: publishURL}
	if fetched.received.Version < accepted.Version {
		if change.notice, err = olderPublished(fetched, accepted, publishURL); err != nil {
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
				return nil, fmt.Errorf("roster version %d published at %s retires this node's signing key; run fleet sync %s to accept it; nothing was changed",
					fetched.received.Version, publishURL, publishURL)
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

// olderPublished is the notice for a published version older than this
// node's accepted version: this node has unpublished versions. Only the
// version just before the accepted one can be checked, because the accepted
// roster's previous_sha256 is its digest. If the published one is not that
// version, another admin node published it from another version, and
// signing on top of this node's version would drop its changes: refuse
// (ticket 06). An older published version cannot be checked: warn.
func olderPublished(fetched acceptPlan, accepted *state.Accepted, publishURL string) (string, error) {
	own, err := roster.Parse([]byte(accepted.Roster))
	if err != nil {
		return "", fmt.Errorf("accepted roster: %w; nothing was changed", err)
	}
	published := fetched.received.Version
	if published != accepted.Version-1 || own.PreviousSHA256 == "" {
		return fmt.Sprintf("Warning: the version published at %s is %d, older than this node's accepted version %d, and cannot be checked against this node's versions. If another admin node published it, signing here drops its changes. Publish this node's version there with fleet export.\n",
			publishURL, published, accepted.Version), nil
	}
	if rosterDigest(fetched.data) != own.PreviousSHA256 {
		return "", fmt.Errorf("the roster published at %s: roster version %d is not this node's version %d (SHA-256 %s); another admin node published it from another version, and signing on top of this node's version %d would drop its changes. Publish this node's version %d there with fleet export first: nodes on the published version then reject it as a fork, and fleet accept --supersede on the other admin node lists the changes to redo; nothing was changed",
			publishURL, published, published, own.PreviousSHA256, accepted.Version, accepted.Version)
	}
	return fmt.Sprintf("The version published at %s is %d, older than this node's accepted version %d; publish this node's version there with fleet export.\n",
		publishURL, published, accepted.Version), nil
}

// forkError adds to a fork rejection where to get the published files.
func forkError(err error, publishURL string) error {
	return fmt.Errorf("the roster published at %s: %w (another admin node signed from another version; download %s, %s and %s from there into <dir> first); nothing was changed",
		publishURL, err, rosterFile, signatureFile, rootFile)
}

// caughtUp is a signing change planned after the fetch before signing; with
// fetched set it accepts that version first and signs on top of it.
type caughtUp struct {
	fleetChange
	publishURL string
	fetched    *acceptPlan
	notice     string
}

func (change caughtUp) describe(output io.Writer) error {
	var text strings.Builder
	text.WriteString(change.notice)
	if change.fetched != nil {
		change.fetched.describeCatchUp(&text, change.publishURL)
	}
	if _, err := io.WriteString(output, text.String()); err != nil {
		return err
	}
	return change.fleetChange.describe(output)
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
	return fmt.Sprintf("After signing, publish this version at %s with fleet export before any admin node signs again.\n", next.PublishURL)
}
