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

	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// maxRedirects is the most redirects fleet sync follows for one file.
const maxRedirects = 5

// fetchTimeout bounds each file's request and body (fleet static sync
// spec); tests shorten it.
var fetchTimeout = 30 * time.Second

// SyncOptions runs `fleet sync`.
type SyncOptions struct {
	FleetOptions
	// URL is the https:// or http:// directory holding the fleet export files.
	URL string
}

// syncURL checks a `fleet sync` URL, https:// or http:// (ADR 0011), and
// adds the trailing slash.
func syncURL(raw string) (*url.URL, error) {
	return exportURL(raw, true)
}

// exportURL checks an absolute https:// URL (or http:// when allowHTTP) of a
// directory holding the fleet export files, and adds the trailing slash.
func exportURL(raw string, allowHTTP bool) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %q is not a URL: %w", ErrInvalidInput, raw, err)
	}
	schemeOK, schemes := parsed.Scheme == "https", "https://"
	if allowHTTP {
		schemeOK, schemes = schemeOK || parsed.Scheme == "http", "https:// or http://"
	}
	switch {
	case !schemeOK || parsed.Host == "" || parsed.Opaque != "":
		return nil, fmt.Errorf("%w: %q is not an absolute %s URL", ErrInvalidInput, raw, schemes)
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
// at most maxRedirects, each to https:// or http://, and never from https://
// to http:// (ADR 0011).
func syncClient(client *http.Client) *http.Client {
	copied := http.Client{}
	if client != nil {
		copied = *client
	}
	copied.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		// via holds the original request and each redirect so far.
		if len(via) > maxRedirects {
			return fmt.Errorf("more than %d redirects", maxRedirects)
		}
		switch request.URL.Scheme {
		case "https":
		case "http":
			for _, previous := range via {
				if previous.URL.Scheme == "https" {
					return fmt.Errorf("redirect from an https:// URL to %s is refused: it is not https://", request.URL.Redacted())
				}
			}
		default:
			return fmt.Errorf("redirect to %s is not https:// or http://", request.URL.Redacted())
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
		return nil, fmt.Errorf("GET %s: %d bytes exceeds %d bytes", target.Redacted(), response.ContentLength, limit)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", target.Redacted(), err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("GET %s: exceeds %d bytes", target.Redacted(), limit)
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
// (sync never pins). An admin node syncs another admin node's newer version.
func syncable(document state.State) error {
	if fleet := document.Fleet; fleet == nil || fleet.Accepted == nil {
		return textout.Refuse("this node pins no fleet",
			"once: ssh-keyflow fleet join <host[:port]>",
			"or once: ssh-keyflow fleet accept <dir>",
			"then: ssh-keyflow fleet sync <url>")
	}
	return nil
}

// fetchExport fetches the three fleet export files from base into a new
// temporary directory, which the caller removes. Only public data goes
// there, as in fleet accept.
func fetchExport(ctx context.Context, client *http.Client, base *url.URL) (string, error) {
	workspace, err := os.MkdirTemp("", "ssh-keyflow-sync-")
	if err != nil {
		return "", err
	}
	client = syncClient(client)
	for _, file := range rosterFileLimits {
		data, err := fetch(ctx, client, base, file.name, file.limit)
		if err == nil {
			err = createFile(filepath.Join(workspace, file.name), data, 0600)
		}
		if err != nil {
			os.RemoveAll(workspace)
			return "", err
		}
	}
	return workspace, nil
}

// SyncFleet is `fleet sync`: it fetches the fleet export files from an
// https:// or http:// URL and runs the `fleet accept` plan on them, saving
// a newer verified version without a prompt. It never pins a root or writes
// SSH files; any failure saves nothing.
func SyncFleet(ctx context.Context, options SyncOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	if err := options.requireMaxAge(); err != nil {
		return err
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
	workspace, err := fetchExport(ctx, options.Client, base)
	if err != nil {
		return fmt.Errorf("%w; nothing was changed", err)
	}
	defer os.RemoveAll(workspace)
	fleet := options.FleetOptions.withoutTrustChanges()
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
		// Repin is off, so an unpinned signing root is already rejected.
		if plan.pin == pinFirst {
			return nil, errors.New("fleet sync never pins a root")
		}
		return syncPlan{plan}, nil
	})(ctx)
}
