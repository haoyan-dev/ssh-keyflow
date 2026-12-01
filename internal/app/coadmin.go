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

// adminPublishURL is the publish_url of an admin node's accepted roster, or ""
// when there is none or the node cannot sign (the plan reports why).
func adminPublishURL(document state.State) string {
	fleet := document.Fleet
	if fleet == nil || fleet.RootKey == nil || fleet.Accepted == nil {
		return ""
	}
	accepted, err := roster.Parse([]byte(fleet.Accepted.Roster))
	if err != nil {
		return ""
	}
	return accepted.PublishURL
}

// runSigningChange runs a signing command's change. With a publish_url it
// first fetches the published export (unless --offline) and plans on top of
// a newer chained version; a failed fetch refuses.
func runSigningChange(ctx context.Context, options FleetOptions, plan func(state.State) (fleetChange, error)) error {
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	published := adminPublishURL(document)
	if published == "" {
		return runFleetChange(options, plan)(ctx)
	}
	if options.Offline {
		if _, err := fmt.Fprintf(options.Error, "warning: --offline: the version published at %s is not checked; if another admin node signed a newer version there, this version forks the fleet and one of the two must be superseded\n", published); err != nil {
			return err
		}
		return runFleetChange(options, plan)(ctx)
	}
	base, err := url.Parse(published)
	if err != nil {
		return err
	}
	workspace, err := fetchExport(ctx, options.Client, base)
	if err != nil {
		return fmt.Errorf("%w; cannot check %s for a version another admin node signed. Publish this node's version there with fleet export, or rerun with --offline to sign without checking; nothing was changed", err, published)
	}
	defer os.RemoveAll(workspace)
	return runFleetChange(options, func(document state.State) (fleetChange, error) {
		return options.catchUp(ctx, document, published, workspace, plan)
	})(ctx)
}

// catchUp compares the export fetched from published with the accepted
// roster and plans the signing change on top of the newer one.
func (options FleetOptions) catchUp(ctx context.Context, document state.State, published, workspace string, plan func(state.State) (fleetChange, error)) (fleetChange, error) {
	if adminPublishURL(document) != published {
		return nil, fmt.Errorf("the accepted roster changed while fetching %s; run the command again; nothing was changed", published)
	}
	check := options
	check.Repin, check.Supersede = false, false
	fetched, err := check.verifyRoster(ctx, document, workspace)
	if err != nil {
		return nil, fmt.Errorf("the roster published at %s: %w", published, err)
	}
	accepted := document.Fleet.Accepted
	change := caughtUp{published: published}
	if fetched.received.Version < accepted.Version {
		change.notice = fmt.Sprintf("The version published at %s is %d, older than this node's accepted version %d; publish this node's version there with fleet export.\n",
			published, fetched.received.Version, accepted.Version)
	} else {
		if err := fetched.checkVersion(document.Fleet); err != nil {
			return nil, forkError(err, published)
		}
		if fetched.same {
			change.notice = fmt.Sprintf("Roster version %d published at %s is this node's accepted version.\n", accepted.Version, published)
		} else {
			fleet := *document.Fleet
			if err := fetched.acceptInto(&fleet); err != nil {
				return nil, err
			}
			if fleet.RootKey == nil {
				return nil, fmt.Errorf("roster version %d published at %s retires this node's signing key; run fleet sync %s to accept it; nothing was changed",
					fetched.received.Version, published, published)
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

// forkError adds to a fork rejection where to get the published files.
func forkError(err error, published string) error {
	return fmt.Errorf("%w. Another admin node signed this fleet's roster from another version: download %s, %s and %s from %s into <dir> and run fleet accept --supersede <dir>; nothing was changed",
		err, rosterFile, signatureFile, rootFile, published)
}

// caughtUp is a signing change planned after the fetch before signing; with
// fetched set it accepts that version first and signs on top of it.
type caughtUp struct {
	fleetChange
	published string
	fetched   *acceptPlan
	notice    string
}

func (change caughtUp) describe(output io.Writer) error {
	var text strings.Builder
	text.WriteString(change.notice)
	if fetched := change.fetched; fetched != nil {
		fmt.Fprintf(&text, "Fetched roster version %d from %s, signed by root %s; this accepts it first and signs on top of it.\n",
			fetched.received.Version, change.published, fetched.root.Fingerprint)
		describeRootChange(&text, fetched.change)
		describeChanges(&text, *fetched.previous, fetched.received)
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
	if next.PublishURL == "" {
		return ""
	}
	return fmt.Sprintf("After signing, publish this version at %s with fleet export before any admin node signs again.\n", next.PublishURL)
}
