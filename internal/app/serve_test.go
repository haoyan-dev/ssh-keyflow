package app_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

	// A newer accepted version is served without a restart.
	accept, acceptOut, _ := acceptOptions(t, home, rosterDir(t, signer, testRoster(t, 6, now())), true)
	if err := app.AcceptFleet(context.Background(), accept); err != nil {
		t.Fatal(err, acceptOut)
	}
	if status, body := request(t, http.MethodGet, url+"roster.json"); status != http.StatusOK || !bytes.Equal(body, testRoster(t, 6, now())) {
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
	dir := rosterDir(t, signer, testRoster(t, 6, now()))
	write(t, filepath.Join(dir, "roster.json"), strings.Replace(string(testRoster(t, 6, now())), "laptop", "laptoq", 1))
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
	plain.Handle("/fleet/", http.StripPrefix("/fleet/", http.FileServer(http.Dir(rosterDir(t, signer, testRoster(t, 6, now()))))))
	server := httptest.NewServer(plain)
	defer server.Close()
	options, out, _ = syncOptions(t, home, server.URL+"/old/", nil)
	if err := app.SyncFleet(context.Background(), options); err != nil || load(t, home).Fleet.Accepted.Version != 6 {
		t.Fatal(err, out)
	}

	// An https:// URL never follows a redirect to a reachable http:// server.
	var reached bool
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		reached = true
		http.FileServer(http.Dir(rosterDir(t, signer, testRoster(t, 7, now())))).ServeHTTP(writer, request)
	}))
	defer target.Close()
	url, client, _ := serve(t, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, target.URL+strings.TrimPrefix(request.URL.Path, "/fleet"), http.StatusFound)
	}))
	before = read(t, statePath(home))
	options, out, _ = syncOptions(t, home, url, client)
	if err := app.SyncFleet(context.Background(), options); err == nil || !strings.Contains(err.Error(), "is refused: it is not https://") {
		t.Fatal(err, out)
	}
	if reached || !bytes.Equal(before, read(t, statePath(home))) {
		t.Fatal("an https:// sync followed a redirect to http:// or changed state")
	}
}
