package app_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
)

// serve runs handler on a local TLS server and returns the /fleet/ URL, a
// client that trusts it and the number of requests served.
func serve(t *testing.T, handler http.Handler) (string, *http.Client, *atomic.Int64) {
	t.Helper()
	var requests atomic.Int64
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		handler.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)
	return server.URL + "/fleet/", server.Client(), &requests
}

// serveDir serves dir at /fleet/.
func serveDir(t *testing.T, dir string) (string, *http.Client, *atomic.Int64) {
	t.Helper()
	return serve(t, http.StripPrefix("/fleet/", http.FileServer(http.Dir(dir))))
}

// syncOptions syncs home from url with client; it fails the test if sync
// prompts or asks for a terminal.
func syncOptions(t *testing.T, home, url string, client *http.Client) (app.SyncOptions, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	options, out, errs := acceptOptions(t, home, "", false)
	options.Confirm = noPrompt(t)
	options.RequireTerminal = func() error { t.Error("fleet sync asked for a terminal"); return errors.New("no terminal") }
	return app.SyncOptions{FleetOptions: options, URL: url, Client: client}, out, errs
}

// syncedHome is a node that accepted version 5 of signer's fleet.
func syncedHome(t *testing.T, signer testSigner) string {
	t.Helper()
	home := tempHome(t)
	accept, out, _ := acceptOptions(t, home, rosterDir(t, signer, testRoster(t, 5, now())), true)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, out)
	}
	return home
}

func TestFleetSyncAcceptsANewerVersionWithoutAPrompt(t *testing.T) {
	signer := newSigner(t)
	home := syncedHome(t, signer)
	url, client, _ := serveDir(t, rosterDir(t, signer, testRoster(t, 6, now())))

	// A dry run fetches and verifies only.
	options, out, _ := syncOptions(t, home, strings.TrimSuffix(url, "/"), client)
	options.DryRun = true
	before := read(t, statePath(home))
	if err := app.SyncFleet(context.Background(), options); err != nil || !strings.Contains(out.String(), "Dry run: no changes made.") ||
		!bytes.Equal(before, read(t, statePath(home))) {
		t.Fatal(err, out)
	}

	options, out, _ = syncOptions(t, home, url, client)
	if err := app.SyncFleet(context.Background(), options); err != nil {
		t.Fatal(err, out)
	}
	for _, want := range []string{"Changes since accepted version 5:", "Accepted roster version 6", "Run fleet apply to write the roster"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	if load(t, home).Fleet.Accepted.Version != 6 {
		t.Fatal("version 6 not accepted")
	}

	// The same version again changes nothing.
	before = read(t, statePath(home))
	options, out, _ = syncOptions(t, home, url, client)
	if err := app.SyncFleet(context.Background(), options); err != nil || !strings.Contains(out.String(), "already accepted; nothing to do") ||
		!bytes.Equal(before, read(t, statePath(home))) {
		t.Fatal(err, out)
	}

	// A redirect to another https:// path is followed.
	mux := http.NewServeMux()
	mux.HandleFunc("/old/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, strings.Replace(request.URL.Path, "/old/", "/fleet/", 1), http.StatusMovedPermanently)
	})
	dir := rosterDir(t, signer, testRoster(t, 7, now()))
	mux.Handle("/fleet/", http.StripPrefix("/fleet/", http.FileServer(http.Dir(dir))))
	url, client, _ = serve(t, mux)
	options, out, _ = syncOptions(t, home, strings.Replace(url, "/fleet/", "/old/", 1), client)
	if err := app.SyncFleet(context.Background(), options); err != nil || load(t, home).Fleet.Accepted.Version != 7 {
		t.Fatal(err, out)
	}

	// Exactly maxRedirects (5) hops are followed; one more is refused.
	hops := http.NewServeMux()
	hops.HandleFunc("/hop/", func(writer http.ResponseWriter, request *http.Request) {
		var left int
		var name string
		if _, err := fmt.Sscanf(strings.Replace(strings.TrimPrefix(request.URL.Path, "/hop/"), "/", " ", 1), "%d %s", &left, &name); err != nil {
			http.NotFound(writer, request)
			return
		}
		target := fmt.Sprintf("/hop/%d/%s", left-1, name)
		if left == 1 {
			target = "/fleet/" + name
		}
		http.Redirect(writer, request, target, http.StatusFound)
	})
	hops.Handle("/fleet/", http.StripPrefix("/fleet/", http.FileServer(http.Dir(rosterDir(t, signer, testRoster(t, 8, now()))))))
	url, client, _ = serve(t, hops)
	options, out, _ = syncOptions(t, home, strings.Replace(url, "/fleet/", "/hop/6/", 1), client)
	if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "more than 5 redirects") {
		t.Fatal(err, out)
	}
	options, out, _ = syncOptions(t, home, strings.Replace(url, "/fleet/", "/hop/5/", 1), client)
	if err := app.SyncFleet(context.Background(), options); err != nil || load(t, home).Fleet.Accepted.Version != 8 {
		t.Fatal(err, out)
	}
}

func TestFleetSyncRejectsAndChangesNothing(t *testing.T) {
	signer, other := newSigner(t), newSigner(t)
	home := syncedHome(t, signer)
	otherFleet := bytes.Replace(testRoster(t, 6, now()), []byte(testFleetID), []byte("fleet-"+strings.Repeat("ab", 16)), 1)
	tampered := func(t *testing.T) string {
		dir := rosterDir(t, signer, testRoster(t, 6, now()))
		write(t, filepath.Join(dir, "roster.json"), strings.Replace(string(testRoster(t, 6, now())), "laptop", "laptoq", 1))
		return dir
	}
	oversized := func(name string) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if strings.HasSuffix(request.URL.Path, name) {
				writer.Write(bytes.Repeat([]byte("a"), roster.MaxBytes+1))
				return
			}
			http.NotFound(writer, request)
		})
	}
	for name, test := range map[string]struct {
		handler func(*testing.T) http.Handler
		want    string
	}{
		"unknown root": {func(t *testing.T) http.Handler {
			return http.FileServer(http.Dir(rosterDir(t, other, testRoster(t, 6, now()))))
		}, "is not a pinned root"},
		"bad signature": {func(t *testing.T) http.Handler {
			return http.FileServer(http.Dir(rosterDir(t, other, testRoster(t, 6, now()), signer.key.Text+"\n")))
		}, "is not a valid signature by root"},
		"modified roster": {func(t *testing.T) http.Handler { return http.FileServer(http.Dir(tampered(t))) }, "does not match its signature"},
		"same version, other bytes": {func(t *testing.T) http.Handler {
			return http.FileServer(http.Dir(rosterDir(t, signer, testRoster(t, 5, "2026-01-02T00:00:00Z"))))
		}, "differs from the accepted roster of the same version"},
		"other fleet": {func(t *testing.T) http.Handler { return http.FileServer(http.Dir(rosterDir(t, signer, otherFleet))) }, "is for fleet"},
		"rollback": {func(t *testing.T) http.Handler {
			return http.FileServer(http.Dir(rosterDir(t, signer, testRoster(t, 4, now()))))
		}, "older than the accepted version 5"},
		"not found": {func(*testing.T) http.Handler { return http.NotFoundHandler() }, "404 Not Found"},
		"oversized": {func(*testing.T) http.Handler { return oversized("roster.json") }, "exceeds"},
		"redirect to http": {func(*testing.T) http.Handler {
			return http.RedirectHandler("http://keys.invalid/fleet/roster.json", http.StatusFound)
		}, "is not https://"},
		"redirect loop": {func(*testing.T) http.Handler {
			return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				http.Redirect(writer, request, request.URL.Path+"x", http.StatusFound)
			})
		}, "more than 5 redirects"},
	} {
		t.Run(name, func(t *testing.T) {
			before := read(t, statePath(home))
			url, client, _ := serve(t, http.StripPrefix("/fleet/", test.handler(t)))
			for _, dryRun := range []bool{true, false} {
				options, out, _ := syncOptions(t, home, url, client)
				options.DryRun = dryRun
				if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), test.want) {
					t.Fatalf("dry run %t: expected %q, got %v %s", dryRun, test.want, err, out)
				}
			}
			if !bytes.Equal(before, read(t, statePath(home))) {
				t.Fatal("a rejected sync changed state")
			}
		})
	}

	// A server that stops sending the body hits the per-file time limit.
	app.SetFetchTimeout(t, 200*time.Millisecond)
	url, client, _ := serve(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Length", "100")
		writer.WriteHeader(http.StatusOK)
		writer.(http.Flusher).Flush()
		select {
		case <-request.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	options, _, _ := syncOptions(t, home, url, client)
	if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatal(err)
	}
}

func TestFleetSyncRefusesUnpinnedAndAdminNodes(t *testing.T) {
	signer := newSigner(t)
	url, client, requests := serveDir(t, rosterDir(t, signer, testRoster(t, 6, now())))

	bare := tempHome(t)
	options, _, _ := syncOptions(t, bare, url, client)
	if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "pins no fleet") {
		t.Fatal(err)
	}
	admin, _ := joinAdmin(t)
	before := read(t, statePath(admin))
	options, _, _ = syncOptions(t, admin, url, client)
	if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "admin node") {
		t.Fatal(err)
	}
	if requests.Load() != 0 || !bytes.Equal(before, read(t, statePath(admin))) {
		t.Fatal("a refused sync made a request or changed state", requests.Load())
	}
}

func TestCheckSyncURL(t *testing.T) {
	for _, bad := range []string{"", "http://keys.example/", "keys.example/fleet", "https:///fleet", "https://u@keys.example/", "https://keys.example/?a", "https://keys.example/?", "https://keys.example/#x"} {
		if err := app.CheckSyncURL(bad); !errors.Is(err, app.ErrInvalidInput) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	for _, good := range []string{"https://keys.example", "https://keys.example/fleet", "https://keys.example:8443/a/b/"} {
		if err := app.CheckSyncURL(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
}
