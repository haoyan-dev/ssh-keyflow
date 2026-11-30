package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
)

// HTTP limits of fleet sync (fleet static sync spec).
const (
	fetchTimeout = 30 * time.Second
	maxRedirects = 5
)

// SyncOptions runs `fleet sync`.
type SyncOptions struct {
	FleetOptions
	// URL is the https:// directory holding the fleet export files.
	URL string
	// Client replaces the HTTPS client, such as a TLS test server's; its
	// redirect policy is replaced by sync's.
	Client *http.Client
}

// syncURL checks a `fleet sync` URL and adds the trailing slash.
func syncURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	switch {
	case err != nil:
		return nil, fmt.Errorf("%w: %q is not a URL: %w", ErrInvalidInput, raw, err)
	case parsed.Scheme != "https" || parsed.Host == "" || parsed.Opaque != "":
		return nil, fmt.Errorf("%w: %q is not an absolute https:// URL", ErrInvalidInput, raw)
	case parsed.User != nil:
		return nil, fmt.Errorf("%w: the sync URL must not hold user info", ErrInvalidInput)
	case parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || strings.Contains(raw, "#"):
		return nil, fmt.Errorf("%w: the sync URL must not have a query or fragment", ErrInvalidInput)
	}
	if !strings.HasSuffix(parsed.Path, "/") {
		parsed.Path += "/"
		if parsed.RawPath != "" {
			parsed.RawPath += "/"
		}
	}
	return parsed, nil
}

// CheckSyncURL rejects a malformed `fleet sync` URL as a usage error.
func CheckSyncURL(raw string) error {
	_, err := syncURL(raw)
	return err
}

// syncClient copies client (or a default one) with sync's redirect policy:
// at most maxRedirects, each to https://.
func syncClient(client *http.Client) *http.Client {
	copied := http.Client{}
	if client != nil {
		copied = *client
	}
	copied.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return fmt.Errorf("more than %d redirects", maxRedirects)
		}
		if request.URL.Scheme != "https" {
			return fmt.Errorf("redirect to %s is not https://", request.URL.Redacted())
		}
		return nil
	}
	return &copied
}

// fetch GETs base+name, requiring status 200 and at most limit bytes.
func fetch(ctx context.Context, client *http.Client, base *url.URL, name string, limit int64) ([]byte, error) {
	target := base.ResolveReference(&url.URL{Path: name})
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", target.Redacted(), err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", target.Redacted(), response.Status)
	}
	if response.ContentLength > limit {
		return nil, fmt.Errorf("GET %s: %d bytes is over the %d byte limit", target.Redacted(), response.ContentLength, limit)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", target.Redacted(), err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("GET %s: over the %d byte limit", target.Redacted(), limit)
	}
	return data, nil
}

// syncPlan is an accept plan that fleet sync applies without a prompt.
type syncPlan struct {
	acceptPlan
}

func (plan syncPlan) label() string {
	return fmt.Sprintf("fleet sync accepts verified roster version %d without a prompt.", plan.received.Version)
}

func (plan syncPlan) apply(ctx context.Context, options FleetOptions, store *state.LockedStore, document *state.State) error {
	if err := plan.acceptPlan.apply(ctx, options, store, document); err != nil {
		return err
	}
	_, err := fmt.Fprintln(options.Output, "Run fleet apply to write the roster to this node's SSH files.")
	return err
}

// syncable refuses a node that sync cannot update: one with no pinned fleet
// (sync never pins) and the admin node (it signs the roster).
func syncable(document state.State) error {
	fleet := document.Fleet
	switch {
	case fleet == nil || fleet.Accepted == nil:
		return fmt.Errorf("this node pins no fleet; run fleet join or fleet accept once, then fleet sync")
	case fleet.RootKey != nil:
		return fmt.Errorf("this is the admin node of fleet %s; it signs the roster and has nothing to sync", fleet.ID)
	}
	return nil
}

// SyncFleet is `fleet sync`: it fetches the fleet export files from an
// https:// URL and runs the `fleet accept` plan on them, saving a newer
// verified version without a prompt. It never pins a root or writes SSH
// files; any failure saves nothing.
func SyncFleet(ctx context.Context, options SyncOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	if options.MaxAge <= 0 {
		return fmt.Errorf("MaxAge is required")
	}
	base, err := syncURL(options.URL)
	if err != nil {
		return err
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	if err := syncable(document); err != nil {
		return err
	}
	// Only public data goes here, as in fleet accept.
	workspace, err := os.MkdirTemp("", "ssh-keyflow-sync-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workspace)
	client := syncClient(options.Client)
	for _, file := range []struct {
		name  string
		limit int64
	}{{rosterFile, roster.MaxBytes}, {signatureFile, roster.MaxSignatureBytes}, {rootFile, maxRootFileBytes}} {
		data, err := fetch(ctx, client, base, file.name, file.limit)
		if err != nil {
			return fmt.Errorf("%w; nothing was changed", err)
		}
		if err := createFile(filepath.Join(workspace, file.name), data, 0600); err != nil {
			return err
		}
	}
	fleet := options.FleetOptions
	fleet.RequireTerminal = nil
	fleet.Confirm = func(string) (bool, error) { return true, nil }
	return runFleetChange(fleet, func(document state.State) (fleetChange, error) {
		if err := syncable(document); err != nil {
			return nil, err
		}
		plan, err := fleet.planAccept(ctx, document, workspace)
		if err != nil {
			return nil, err
		}
		if plan.firstPin {
			return nil, errors.New("fleet sync never pins a root")
		}
		return syncPlan{plan}, nil
	})(ctx)
}
