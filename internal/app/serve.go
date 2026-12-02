package app

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	server := &http.Server{
		Handler:           rosterHandler(options.Home, options.Error),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	stop := context.AfterFunc(ctx, func() { server.Close() })
	defer stop()
	if options.Ready != nil {
		options.Ready(listener.Addr())
	}
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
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

// rosterHandler answers GET and HEAD of the three files from the state at
// home, logging one line per request to log.
func rosterHandler(home string, log io.Writer) http.Handler {
	var logMutex sync.Mutex
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		status := serveFile(home, writer, request)
		logMutex.Lock()
		defer logMutex.Unlock()
		fmt.Fprintf(log, "%s %s %s %q %d\n", time.Now().UTC().Format(time.RFC3339), request.RemoteAddr, request.Method, request.URL.Path, status)
	})
}

// serveFile writes one response and returns its status.
func serveFile(home string, writer http.ResponseWriter, request *http.Request) int {
	header := writer.Header()
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		header.Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return http.StatusMethodNotAllowed
	}
	name := strings.TrimPrefix(request.URL.Path, "/")
	contentType, known := serveContentTypes[name]
	if !known {
		http.NotFound(writer, request)
		return http.StatusNotFound
	}
	document, err := state.Load(home)
	if err != nil {
		http.Error(writer, "cannot read this node's state", http.StatusInternalServerError)
		return http.StatusInternalServerError
	}
	files, _, err := fleetExportFiles(document, "serve")
	if err != nil {
		// The node left its fleet while serving.
		http.NotFound(writer, request)
		return http.StatusNotFound
	}
	for _, file := range files {
		if file.name == name {
			header.Set("Content-Type", contentType)
			header.Set("Content-Length", strconv.Itoa(len(file.data)))
			writer.WriteHeader(http.StatusOK)
			if request.Method == http.MethodGet {
				writer.Write(file.data)
			}
			return http.StatusOK
		}
	}
	http.NotFound(writer, request)
	return http.StatusNotFound
}
