package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"ssh-keyflow/internal/state"
)

// ServePort is the default TCP port of fleet serve, next to JoinPort (ADR 0011).
const ServePort = 7423

// ServeOptions runs `fleet serve`, which changes no state.
type ServeOptions struct {
	Home string
	// Listen is the TCP address to listen on.
	Listen string
	// Output receives the sync URLs; Error the migration notice and one line
	// per request.
	Output io.Writer
	Error  io.Writer
	// Ready, if set, receives the listening address; tests only.
	Ready func(net.Addr)
}

// ServeRoster is `fleet serve`: it serves the accepted roster version's
// three fleet export files over plain HTTP, byte for byte as fleet export
// writes them, until ctx ends. The files are read from the state on each
// request, so a newer accepted or signed version is served without a
// restart. Only GET and HEAD of /roster.json, /roster.json.sig and
// /fleet-root.pub are answered; other methods get 405 and other paths 404.
// When a request or the periodic check finds that this node no longer has
// an accepted roster (it left its fleet), it stops gracefully and returns
// ErrLeftFleet; a state that cannot be read gets 500 and serving goes on.
func ServeRoster(ctx context.Context, options ServeOptions) error {
	if options.Home == "" {
		return fmt.Errorf("Home is required")
	}
	if options.Output == nil {
		options.Output = os.Stdout
	}
	if options.Error == nil {
		options.Error = os.Stderr
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	if err := migrationNotice(options.Error, document); err != nil {
		return err
	}
	if _, _, err := fleetExportFiles(document, "serve"); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", options.Listen)
	if err != nil {
		return fmt.Errorf("cannot listen on %s: %w", options.Listen, err)
	}
	defer listener.Close()
	if _, err := io.WriteString(options.Output, serveBanner(document, listener.Addr().(*net.TCPAddr))); err != nil {
		return err
	}
	requestLog := &serveLog{writer: options.Error}
	// serving ends on the caller's cancellation, or with ErrLeftFleet when a
	// request or the idle check finds that this node left its fleet.
	// Deferred first so it runs last: the checker has ended before return.
	var checker sync.WaitGroup
	defer checker.Wait()
	serving, end := context.WithCancelCause(ctx)
	defer end(nil)
	// left ends serving with ErrLeftFleet, which the caller reports as the
	// one stderr line; after a cancellation it does nothing.
	var leaveOnce sync.Once
	left := func() {
		leaveOnce.Do(func() {
			if serving.Err() != nil {
				return
			}
			end(ErrLeftFleet)
		})
	}
	server := &http.Server{
		Handler:           rosterHandler(options.Home, requestLog, left),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(requestLog, "", 0),
	}
	interval := serveCheckInterval
	checker.Add(1)
	go func() {
		defer checker.Done()
		checkStillInFleet(serving, options.Home, interval, left)
	}()
	// On cancellation or leaving, let running requests finish (and log)
	// before closing.
	stopped := make(chan struct{})
	stop := context.AfterFunc(serving, func() {
		defer close(stopped)
		shutdown, cancel := context.WithTimeout(context.Background(), serveShutdownTimeout)
		defer cancel()
		// A timed-out Shutdown leaves Close to end the remaining requests.
		_ = server.Shutdown(shutdown)
		_ = server.Close()
	})
	defer stop()
	if options.Ready != nil {
		options.Ready(listener.Addr())
	}
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	// Only the stop above closes the server.
	<-stopped
	if cause := context.Cause(serving); errors.Is(cause, ErrLeftFleet) {
		return cause
	}
	return nil
}

// ErrLeftFleet ends fleet serve when this node no longer has an accepted
// roster, such as after fleet leave (exit 1).
var ErrLeftFleet = errors.New("this node no longer has an accepted roster (it left its fleet); fleet serve stopped")

// serveShutdownTimeout bounds how long fleet serve waits for running requests
// when it stops.
const serveShutdownTimeout = 5 * time.Second

// serveCheckInterval is how often fleet serve checks, without a request,
// that this node still has an accepted roster; tests shorten it.
var serveCheckInterval = 30 * time.Second

// checkStillInFleet calls left once the state at home, read successfully
// every interval, has no accepted roster. A state that cannot be read is
// skipped, as a request answers it with 500 and keeps serving.
func checkStillInFleet(ctx context.Context, home string, interval time.Duration, left func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			if document, err := state.Load(home); err == nil && !hasAcceptedRoster(document) {
				left()
				return
			}
		}
	}
}

// hasAcceptedRoster reports whether document pins a fleet with an accepted
// roster; fleet leave removes both.
func hasAcceptedRoster(document state.State) bool {
	return document.Fleet != nil && document.Fleet.Accepted != nil
}

// serveLog writes one line per request or net/http message to the same
// writer, each starting with the UTC time.
type serveLog struct {
	mutex  sync.Mutex
	writer io.Writer
}

func (l *serveLog) line(format string, arguments ...any) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	fmt.Fprintf(l.writer, "%s "+format+"\n", append([]any{time.Now().UTC().Format(time.RFC3339)}, arguments...)...)
}

// Write takes one log.Logger message from net/http. It is quoted, so a
// multi-line message stays on one timestamped line and control characters
// (such as terminal escapes from a client's request) are escaped.
func (l *serveLog) Write(message []byte) (int, error) {
	l.line("%s", strconv.Quote(strings.TrimSuffix(string(message), "\n")))
	return len(message), nil
}

// serveBanner tells the user the URLs for fleet sync: one per local address
// when listening on every interface, as fleet approve lists them.
func serveBanner(document state.State, address *net.TCPAddr) string {
	port := strconv.Itoa(address.Port)
	var hosts []string
	if address.IP.IsUnspecified() {
		hosts = localAddresses()
	} else {
		hosts = []string{address.IP.String()}
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Serving the accepted roster of fleet %s (now version %d) over HTTP on TCP port %s, read from this node's state on each request.\n",
		document.Fleet.ID, document.Fleet.Accepted.Version, port)
	if len(hosts) == 0 {
		fmt.Fprintf(&text, "On other nodes, run fleet sync http://<address-of-this-machine>:%s/\n", port)
	} else {
		text.WriteString("On other nodes, run fleet sync with one of:\n")
		for _, host := range hosts {
			fmt.Fprintf(&text, "  http://%s/\n", net.JoinHostPort(host, port))
		}
	}
	fmt.Fprintf(&text, "If they cannot connect, allow incoming TCP port %s in this machine's firewall.\n", port)
	text.WriteString("Anyone who can reach this port can read the roster's node names, addresses and public keys; use it on a trusted network. The signature still protects the roster from changes.\n")
	text.WriteString("Press Ctrl+C to stop.\n")
	return text.String()
}

// serveContentTypes are the Content-Type of each served file.
var serveContentTypes = map[string]string{
	rosterFile:    "application/json",
	signatureFile: "text/plain; charset=utf-8",
	rootFile:      "text/plain; charset=utf-8",
}

// beforeServe runs at the start of each request; tests hold a request in
// flight with it.
var beforeServe = func() {}

// rosterHandler answers GET and HEAD of the three files from the state at
// home, logging one line per request. A request that finds no accepted
// roster is answered with 404 and then calls left.
func rosterHandler(home string, requestLog *serveLog, left func()) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		beforeServe()
		status, gone := serveFile(home, writer, request, requestLog)
		requestLog.line("%s %s %q %d", request.RemoteAddr, request.Method, request.URL.Path, status)
		if gone {
			left()
		}
	})
}

// serveFile writes one response and returns its status, and whether the
// state it read has no accepted roster. An accepted roster it cannot export
// is logged to requestLog.
func serveFile(home string, writer http.ResponseWriter, request *http.Request, requestLog *serveLog) (int, bool) {
	header := writer.Header()
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		header.Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return http.StatusMethodNotAllowed, false
	}
	name := strings.TrimPrefix(request.URL.Path, "/")
	contentType, known := serveContentTypes[name]
	if !known {
		http.NotFound(writer, request)
		return http.StatusNotFound, false
	}
	document, err := state.Load(home)
	if err != nil {
		// A transient read failure: answer 500 and keep serving.
		http.Error(writer, "cannot read this node's state", http.StatusInternalServerError)
		return http.StatusInternalServerError, false
	}
	if !hasAcceptedRoster(document) {
		// The node left its fleet while serving; the caller stops.
		http.NotFound(writer, request)
		return http.StatusNotFound, true
	}
	files, _, err := fleetExportFiles(document, "serve")
	if err != nil {
		// Such as a signing root missing from the pins; the app never writes
		// such a state.
		requestLog.line("cannot export the accepted roster: %s", strconv.Quote(err.Error()))
		http.Error(writer, "cannot export this node's roster", http.StatusInternalServerError)
		return http.StatusInternalServerError, false
	}
	for _, file := range files {
		if file.name == name {
			header.Set("Content-Type", contentType)
			header.Set("Content-Length", strconv.Itoa(len(file.data)))
			writer.WriteHeader(http.StatusOK)
			if request.Method == http.MethodGet {
				_, _ = writer.Write(file.data)
			}
			return http.StatusOK, false
		}
	}
	http.NotFound(writer, request)
	return http.StatusNotFound, false
}
