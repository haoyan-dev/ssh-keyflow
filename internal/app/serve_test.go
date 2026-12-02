package app_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ssh-keyflow/internal/app"
)

// serving runs fleet serve for home on a loopback port and returns its base
// URL, its stdout, and a stop function that returns its stderr.
func serving(t *testing.T, home string) (string, string, func() string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	out, errs := &bytes.Buffer{}, &bytes.Buffer{}
	ready, done := make(chan net.Addr, 1), make(chan error, 1)
	go func() {
		done <- app.ServeRoster(ctx, app.ServeOptions{Home: home, Listen: "127.0.0.1:0", Output: out, Error: errs,
			Ready: func(address net.Addr) { ready <- address }})
	}()
	var address net.Addr
	select {
	case address = <-ready:
	case err := <-done:
		cancel()
		t.Fatal("fleet serve ended:", err, errs)
	}
	stopped := false
	stop := func() string {
		if !stopped {
			stopped = true
			cancel()
			if err := <-done; err != nil {
				t.Error("fleet serve:", err)
			}
		}
		return errs.String()
	}
	t.Cleanup(func() { stop() })
	return "http://" + address.String() + "/", out.String(), stop
}

// request sends method to url and returns the status and body.
func request(t *testing.T, method, url string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, body
}

func TestFleetServeServesTheAcceptedExport(t *testing.T) {
	signer := newSigner(t)
	home := syncedHome(t, signer)
	url, out, stop := serving(t, home)
	port := strings.TrimSuffix(url[strings.LastIndex(url, ":")+1:], "/")
	for _, want := range []string{"now version 5", "http://127.0.0.1:" + port + "/", "firewall", "node names, addresses and public keys"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	before := read(t, statePath(home))

	// The three files, byte for byte as fleet export writes them.
	export := exportFleet(t, home)
	for _, name := range []string{"roster.json", "roster.json.sig", "fleet-root.pub"} {
		status, body := request(t, http.MethodGet, url+name)
		if status != http.StatusOK || !bytes.Equal(body, read(t, filepath.Join(export, name))) {
			t.Fatalf("GET %s: %d %q", name, status, body)
		}
		if status, body := request(t, http.MethodHead, url+name); status != http.StatusOK || len(body) != 0 {
			t.Fatalf("HEAD %s: %d %q", name, status, body)
		}
	}

	// Nothing else is served, and other methods are refused.
	for _, path := range []string{"", "fleet/roster.json", "roster.json/", "state.json", "node.json", "ROSTER.JSON", "..%2fstate.json", "roster.json.bak"} {
		if status, _ := request(t, http.MethodGet, url+path); status != http.StatusNotFound {
			t.Errorf("GET /%s: %d", path, status)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions} {
		if status, _ := request(t, method, url+"roster.json"); status != http.StatusMethodNotAllowed {
			t.Errorf("%s /roster.json: %d", method, status)
		}
	}
	if !bytes.Equal(before, read(t, statePath(home))) {
		t.Fatal("fleet serve changed state")
	}

	// A newer accepted version is served without a restart. Built once:
	// created_at has whole seconds, so a second call may differ.
	version6 := testRoster(t, 6, now())
	accept, acceptOut, _ := acceptOptions(t, home, rosterDir(t, signer, version6), true)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, acceptOut)
	}
	if status, body := request(t, http.MethodGet, url+"roster.json"); status != http.StatusOK || !bytes.Equal(body, version6) {
		t.Fatalf("after accepting version 6: %d %s", status, body)
	}

	// Another node syncs that version over http:// with the default client.
	other := syncedHome(t, signer)
	options, syncOut, _ := syncOptions(t, other, url, nil)
	if err := app.SyncFleet(context.Background(), options); err != nil || load(t, other).Fleet.Accepted.Version != 6 {
		t.Fatal(err, syncOut)
	}

	log := stop()
	for _, want := range []string{`GET "/roster.json" 200`, `HEAD "/fleet-root.pub" 200`, `GET "/state.json" 404`, `POST "/roster.json" 405`} {
		if !strings.Contains(log, want) {
			t.Fatalf("request log lacks %q:\n%s", want, log)
		}
	}
}

func TestFleetServeRefusesToStart(t *testing.T) {
	// No accepted roster.
	bare := tempHome(t)
	err := app.ServeRoster(context.Background(), app.ServeOptions{Home: bare, Listen: "127.0.0.1:0", Output: io.Discard, Error: io.Discard,
		Ready: func(net.Addr) { t.Error("fleet serve listened without a roster") }})
	if err == nil || !strings.Contains(err.Error(), "no accepted roster to serve") {
		t.Fatal(err)
	}
	if _, err := os.Stat(statePath(bare)); !os.IsNotExist(err) {
		t.Fatal("fleet serve created state", err)
	}

	// The port is in use.
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	home := syncedHome(t, newSigner(t))
	err = app.ServeRoster(context.Background(), app.ServeOptions{Home: home, Listen: busy.Addr().String(), Output: io.Discard, Error: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "cannot listen on") {
		t.Fatal(err)
	}
}

func TestFleetSyncOverHTTP(t *testing.T) {
	signer := newSigner(t)
	home := syncedHome(t, signer)

	// A tampered file is rejected as over https://.
	version6 := testRoster(t, 6, now())
	dir := rosterDir(t, signer, version6)
	write(t, filepath.Join(dir, "roster.json"), strings.Replace(string(version6), "laptop", "laptoq", 1))
	tampered := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer tampered.Close()
	before := read(t, statePath(home))
	options, out, _ := syncOptions(t, home, tampered.URL, nil)
	if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "does not match its signature") {
		t.Fatal(err, out)
	}
	if !bytes.Equal(before, read(t, statePath(home))) {
		t.Fatal("a rejected sync changed state")
	}

	// An http:// URL may redirect within http://.
	plain := http.NewServeMux()
	plain.HandleFunc("/old/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, strings.Replace(request.URL.Path, "/old/", "/fleet/", 1), http.StatusFound)
	})
	plain.Handle("/fleet/", http.StripPrefix("/fleet/", http.FileServer(http.Dir(rosterDir(t, signer, version6)))))
	server := httptest.NewServer(plain)
	defer server.Close()
	options, out, _ = syncOptions(t, home, server.URL+"/old/", nil)
	if err := app.SyncFleet(context.Background(), options); err != nil || load(t, home).Fleet.Accepted.Version != 6 {
		t.Fatal(err, out)
	}

	// A reachable http:// server holding version 7, which must never be
	// reached after an https:// hop.
	var reached atomic.Bool
	version7 := rosterDir(t, signer, testRoster(t, 7, now()))
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		reached.Store(true)
		http.FileServer(http.Dir(version7)).ServeHTTP(writer, request)
	}))
	defer target.Close()
	// The https:// server redirects /down/ to target and serves version 7
	// at /fleet/.
	secureMux := http.NewServeMux()
	secureMux.HandleFunc("/down/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, target.URL+"/"+strings.TrimPrefix(request.URL.Path, "/down/"), http.StatusFound)
	})
	secureMux.Handle("/fleet/", http.StripPrefix("/fleet/", http.FileServer(http.Dir(version7))))
	secure := httptest.NewTLSServer(secureMux)
	defer secure.Close()
	client := secure.Client()
	// The http:// entry redirects /updown/ to https:///down/ and /up/ to
	// https:///fleet/.
	entryMux := http.NewServeMux()
	entryMux.HandleFunc("/updown/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, secure.URL+"/down/"+strings.TrimPrefix(request.URL.Path, "/updown/"), http.StatusFound)
	})
	entryMux.HandleFunc("/up/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, secure.URL+"/fleet/"+strings.TrimPrefix(request.URL.Path, "/up/"), http.StatusFound)
	})
	entry := httptest.NewServer(entryMux)
	defer entry.Close()

	for name, start := range map[string]string{"https -> http": secure.URL + "/down/", "http -> https -> http": entry.URL + "/updown/"} {
		before = read(t, statePath(home))
		options, out, _ = syncOptions(t, home, start, client)
		if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "is refused: it is not https://") {
			t.Fatal(name, err, out)
		}
		if reached.Load() || !bytes.Equal(before, read(t, statePath(home))) {
			t.Fatal(name, "followed a redirect to http:// after https:// or changed state")
		}
	}

	// http:// -> https:// is followed.
	options, out, _ = syncOptions(t, home, entry.URL+"/up/", client)
	if err := app.SyncFleet(context.Background(), options); err != nil || load(t, home).Fleet.Accepted.Version != 7 || reached.Load() {
		t.Fatal(err, out)
	}
}

// On an admin node, the version fleet sign makes is served without a restart.
func TestFleetServeServesWhatTheAdminSigns(t *testing.T) {
	home := tempHome(t)
	adminNode(t, home)
	runner := newKeygenRunner(t, always("fleet-pass-1"))
	options, out, _ := fleetOptions(home, runner, true)
	if err := app.InitFleet(context.Background(), options); err != nil {
		t.Fatal(err, out)
	}
	url, banner, _ := serving(t, home)
	if !strings.Contains(banner, "now version 1") {
		t.Fatal(banner)
	}
	if status, body := request(t, http.MethodGet, url+"roster.json"); status != http.StatusOK || string(body) != load(t, home).Fleet.Accepted.Roster {
		t.Fatalf("version 1: %d %s", status, body)
	}
	options, out, _ = fleetOptions(home, runner, true)
	if err := app.SignFleet(context.Background(), options); err != nil {
		t.Fatal(err, out)
	}
	signed := load(t, home).Fleet.Accepted
	if signed.Version != 2 {
		t.Fatal("fleet sign did not make version 2")
	}
	for name, want := range map[string]string{"roster.json": signed.Roster, "roster.json.sig": signed.Signature} {
		if status, body := request(t, http.MethodGet, url+name); status != http.StatusOK || string(body) != want {
			t.Fatalf("%s after fleet sign: %d %s", name, status, body)
		}
	}
}

// net/http's own messages stay on one timestamped line with control
// characters escaped, so a client cannot write terminal escapes or a fake
// log line.
func TestFleetServeLogEscapesNetHTTPMessages(t *testing.T) {
	out := app.LogServeMessage("http: TLS handshake error from \x1b[31mred\nforged line\n")
	stamp, rest, _ := strings.Cut(out, " ")
	if _, err := time.Parse(time.RFC3339, stamp); err != nil {
		t.Fatalf("no timestamp: %q", out)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") || strings.ContainsRune(out, '\x1b') ||
		rest != `"http: TLS handshake error from \x1b[31mred\nforged line"`+"\n" {
		t.Fatalf("log line not escaped: %q", out)
	}
}

// Stopping fleet serve lets a request in flight finish and log before
// ServeRoster returns.
func TestFleetServeFinishesRunningRequestsWhenStopped(t *testing.T) {
	home := syncedHome(t, newSigner(t))
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	app.SetBeforeServe(t, func() {
		once.Do(func() { close(entered) })
		<-release
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errs := &bytes.Buffer{}
	ready, done := make(chan net.Addr, 1), make(chan error, 1)
	go func() {
		done <- app.ServeRoster(ctx, app.ServeOptions{Home: home, Listen: "127.0.0.1:0", Output: io.Discard, Error: errs,
			Ready: func(address net.Addr) { ready <- address }})
	}()
	var address net.Addr
	select {
	case address = <-ready:
	case err := <-done:
		t.Fatal("fleet serve ended:", err)
	}
	type result struct {
		status int
		body   []byte
		err    error
	}
	got := make(chan result, 1)
	go func() {
		response, err := http.Get("http://" + address.String() + "/roster.json")
		if err != nil {
			got <- result{err: err}
			return
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		got <- result{response.StatusCode, body, err}
	}()

	<-entered
	cancel()
	select {
	case err := <-done:
		close(release)
		t.Fatal("fleet serve returned with a request in flight:", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	response := <-got
	if response.err != nil || response.status != http.StatusOK || string(response.body) != load(t, home).Fleet.Accepted.Roster {
		t.Fatalf("request in flight: %d %v %q", response.status, response.err, response.body)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if log := errs.String(); !strings.Contains(log, `GET "/roster.json" 200`) {
		t.Fatalf("request in flight not logged before return:\n%s", log)
	}
}


// startServe runs fleet serve for home on a loopback port. It returns the
// base URL, its stderr, a channel closed when ServeRoster returns, and that
// result. Cleanup cancels it and waits, whether or not the test did.
func startServe(t *testing.T, home string) (string, *lockedBuffer, <-chan struct{}, func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	errs := &lockedBuffer{}
	ready, done := make(chan net.Addr, 1), make(chan struct{})
	var result error
	go func() {
		defer close(done)
		result = app.ServeRoster(ctx, app.ServeOptions{Home: home, Listen: "127.0.0.1:0", Output: io.Discard, Error: errs,
			Ready: func(address net.Addr) { ready <- address }})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("fleet serve did not stop within 10 s of cancellation")
		}
	})
	select {
	case address := <-ready:
		return "http://" + address.String() + "/", errs, done, func() error { <-done; return result }
	case <-done:
		t.Fatal("fleet serve ended:", result, errs)
		return "", nil, nil, nil
	}
}

// lockedBuffer is a bytes.Buffer safe to read while fleet serve writes it.
type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(data)
}

func (b *lockedBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.String()
}

// leaveFleet removes the fleet from home's state, as fleet leave does.
func leaveFleet(t *testing.T, home string) {
	t.Helper()
	document := load(t, home)
	document.Fleet = nil
	saveFixture(t, home, document)
}

// After this node leaves its fleet, the next request gets 404 and fleet
// serve stops with ErrLeftFleet (decided by the user, 2026-12-02), letting
// a request in flight finish first. The caller reports ErrLeftFleet; the
// server logs no second line about it.
func TestFleetServeStopsWhenTheNodeLeavesItsFleet(t *testing.T) {
	home := syncedHome(t, newSigner(t))
	entered, release := make(chan struct{}), make(chan struct{})
	var held atomic.Bool
	app.SetBeforeServe(t, func() {
		if held.CompareAndSwap(false, true) {
			close(entered)
			<-release
		}
	})
	url, errs, done, result := startServe(t, home)
	inFlight := make(chan int, 1)
	go func() {
		response, err := http.Get(url + "roster.json.sig")
		if err != nil {
			inFlight <- 0
			return
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		inFlight <- response.StatusCode
	}()
	<-entered

	leaveFleet(t, home)
	if status, _ := request(t, http.MethodGet, url+"roster.json"); status != http.StatusNotFound {
		close(release)
		t.Fatalf("request after leaving: %d", status)
	}
	select {
	case <-done:
		close(release)
		t.Fatal("fleet serve returned with a request in flight:", result())
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if status := <-inFlight; status == 0 {
		t.Fatal("the request in flight did not complete")
	}
	select {
	case <-done:
		if err := result(); !errors.Is(err, app.ErrLeftFleet) || !strings.Contains(err.Error(), "left its fleet") {
			t.Fatal("expected ErrLeftFleet, got", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("fleet serve did not stop after the node left its fleet")
	}
	log := errs.String()
	for _, want := range []string{`GET "/roster.json" 404`, `GET "/roster.json.sig"`} {
		if !strings.Contains(log, want) {
			t.Fatalf("log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "left its fleet") {
		t.Fatalf("the server logged its own line about leaving:\n%s", log)
	}
}

// Without any request, the periodic check stops an idle fleet serve too.
func TestFleetServeStopsWhenIdleAfterLeaving(t *testing.T) {
	app.SetServeCheckInterval(t, 20*time.Millisecond)
	home := syncedHome(t, newSigner(t))
	_, errs, done, result := startServe(t, home)
	select {
	case <-done:
		t.Fatal("fleet serve stopped while in the fleet:", result())
	case <-time.After(100 * time.Millisecond):
	}
	leaveFleet(t, home)
	select {
	case <-done:
		if err := result(); !errors.Is(err, app.ErrLeftFleet) {
			t.Fatal("expected ErrLeftFleet, got", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("an idle fleet serve did not stop after the node left its fleet")
	}
	if strings.Contains(errs.String(), "left its fleet") {
		t.Fatalf("the server logged its own line about leaving:\n%s", errs)
	}
}

// A missing state.json counts as no fleet: 404, then fleet serve stops.
func TestFleetServeStopsWhenStateIsRemoved(t *testing.T) {
	home := syncedHome(t, newSigner(t))
	url, _, done, result := startServe(t, home)
	if err := os.Remove(statePath(home)); err != nil {
		t.Fatal(err)
	}
	if status, _ := request(t, http.MethodGet, url+"roster.json"); status != http.StatusNotFound {
		t.Fatalf("request without state.json: %d", status)
	}
	select {
	case <-done:
		if err := result(); !errors.Is(err, app.ErrLeftFleet) {
			t.Fatal("expected ErrLeftFleet, got", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("fleet serve did not stop without state.json")
	}
}

// A state that cannot be read gets 500 and fleet serve keeps serving.
func TestFleetServeKeepsServingWhenStateIsUnreadable(t *testing.T) {
	app.SetServeCheckInterval(t, 20*time.Millisecond)
	home := syncedHome(t, newSigner(t))
	url, _, done, result := startServe(t, home)
	valid := read(t, statePath(home))
	write(t, statePath(home), "{not json")
	if status, _ := request(t, http.MethodGet, url+"roster.json"); status != http.StatusInternalServerError {
		t.Fatalf("unreadable state: %d", status)
	}
	time.Sleep(100 * time.Millisecond) // several periodic checks
	write(t, statePath(home), string(valid))
	if status, body := request(t, http.MethodGet, url+"roster.json"); status != http.StatusOK || string(body) != load(t, home).Fleet.Accepted.Roster {
		t.Fatalf("after the state is readable again: %d", status)
	}
	select {
	case <-done:
		t.Fatal("fleet serve stopped on an unreadable state:", result())
	default:
	}
}
