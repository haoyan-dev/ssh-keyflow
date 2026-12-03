package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"ssh-keyflow/internal/pake"
	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// Join protocol defaults (fleet join spec, phase 3).
const (
	// JoinPort is the default TCP port of fleet approve and fleet join.
	JoinPort = 7422
	// decisionTimeout bounds a wait on the other side's user: the admin's
	// review, yes and passphrase, or the new node's yes.
	decisionTimeout = 15 * time.Minute
	dialTimeout     = 30 * time.Second
)

// JoinOptions runs `fleet approve` (admin node) and `fleet join` (new node).
type JoinOptions struct {
	FleetOptions
	// Listen is the TCP address fleet approve listens on.
	Listen string
	// Address is the host[:port] fleet join connects to.
	Address string
	// Timeout is how long fleet approve waits for the connection.
	Timeout time.Duration
	// Code replaces the random one-time code; tests only.
	Code string
	// Ready, if set, receives the listening address; tests only.
	Ready func(net.Addr)
}

type joinRequest struct {
	// Node is node.json, base64, as node export writes it.
	Node string `json:"node"`
	// FleetID is the fleet the node pins, sent only by a node that pins one
	// to update its entry (v0.17.0). Older admin nodes reject the field.
	FleetID string `json:"fleet_id,omitempty"`
}

type joinDecision struct {
	Roster    string `json:"roster,omitempty"`
	Signature string `json:"signature,omitempty"`
	Root      string `json:"root,omitempty"`
	Refused   string `json:"refused,omitempty"`
}

type joinResult struct {
	Accepted bool `json:"accepted"`
}

func sendJSON(channel *pake.Channel, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return channel.Send(data)
}

func receiveJSON(channel *pake.Channel, timeout time.Duration, value any) error {
	data, err := channel.ReceiveWithin(timeout)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return fmt.Errorf("unreadable message from the other side: %w", err)
	}
	if decoder.More() {
		return fmt.Errorf("unreadable message from the other side: data after the JSON value")
	}
	return nil
}

// listsNode reports whether nodes has the node id.
func listsNode(nodes []roster.Node, id string) bool {
	return slices.ContainsFunc(nodes, func(node roster.Node) bool { return node.ID == id })
}

// refusalReason is the part of err sent to the new node: its first line and,
// for a refusal, its next steps, without detail lines. The joining node
// prints the steps under its own reason (textout.ParseGuidance).
func refusalReason(err error) string {
	if errors.Is(err, ErrCancelled) {
		return "the admin declined"
	}
	reason, steps := textout.Steps(err)
	return textout.GuidanceError(reason, steps...).Error()
}

// handshakeError names the cause of a failed handshake for this side's user.
func handshakeError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, pake.ErrWrongCode) {
		return textout.Refuse("wrong code", "for a new code, start fleet approve again: ssh-keyflow fleet approve")
	}
	return fmt.Errorf("join handshake failed: %w", err)
}

// localAddresses are this machine's non-loopback unicast addresses.
func localAddresses() []string {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var list []string
	for _, address := range addresses {
		network, ok := address.(*net.IPNet)
		if !ok || network.IP.IsLoopback() || network.IP.IsLinkLocalUnicast() || !network.IP.IsGlobalUnicast() {
			continue
		}
		list = append(list, network.IP.String())
	}
	slices.Sort(list)
	return list
}

// acceptOne waits up to timeout (or until ctx ends) for one connection.
func acceptOne(ctx context.Context, listener net.Listener, timeout time.Duration) (net.Conn, error) {
	done := make(chan struct{})
	defer close(done)
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	expired := make(chan bool, 1)
	go func() {
		select {
		case <-ctx.Done():
			expired <- false
			listener.Close()
		case <-timer.C:
			expired <- true
			listener.Close()
		case <-done:
		}
	}()
	conn, err := listener.Accept()
	if err != nil {
		select {
		case timedOut := <-expired:
			if timedOut {
				return nil, fmt.Errorf("no node joined within %s; nothing was changed", timeout)
			}
			return nil, ctx.Err()
		default:
			return nil, err
		}
	}
	return conn, nil
}

// ApproveJoin is `fleet approve`: it serves one fleet join over TCP. After
// the handshake it shows the `fleet add` plan for the received node, signs
// the next roster version after a yes and the passphrase, and sends the
// roster, its signature and the root public key. Any refusal is sent to the
// new node and changes nothing.
func ApproveJoin(ctx context.Context, options JoinOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	if options.Timeout <= 0 {
		return fmt.Errorf("Timeout is required")
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	if _, err := adminRoster(document); err != nil {
		return err
	}
	code := options.Code
	if code == "" {
		if code, err = pake.NewCode(); err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp", options.Listen)
	if err != nil {
		return fmt.Errorf("cannot listen on %s: %w", options.Listen, err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	var text strings.Builder
	fmt.Fprintf(&text, "Listening on TCP port %d for one fleet join, for up to %s.\n", port, options.Timeout)
	if addresses := localAddresses(); len(addresses) > 0 {
		fmt.Fprintf(&text, "Addresses of this machine: %s\n", strings.Join(addresses, ", "))
	}
	fmt.Fprintf(&text, "One-time code: %s\n", pake.FormatCode(code))
	fmt.Fprintf(&text, "On the new node, or on a node of this fleet to update its entry, run fleet join <address>:%d and type the code. The code serves one connection; a wrong code ends this approval.\n", port)
	if _, err := io.WriteString(options.Output, text.String()); err != nil {
		return err
	}
	if options.Ready != nil {
		options.Ready(listener.Addr())
	}
	conn, err := acceptOne(ctx, listener, options.Timeout)
	if err != nil {
		return err
	}
	listener.Close()
	defer conn.Close()
	// Cancellation ends a blocked handshake or wait.
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	channel, err := pake.Handshake(conn, pake.B, code, pake.ReadTimeout)
	if err != nil {
		return handshakeError(ctx, err)
	}
	// Shown only after the code matched: a wrong code shows nothing.
	if _, err := fmt.Fprintf(options.Output, "Authenticated connection from %s.\n", conn.RemoteAddr()); err != nil {
		return err
	}
	var request joinRequest
	if err := receiveJSON(channel, pake.ReadTimeout, &request); err != nil {
		return err
	}
	signed, err := options.approve(ctx, document.Fleet.ID, request)
	if err != nil {
		if sendErr := sendJSON(channel, joinDecision{Refused: refusalReason(err)}); sendErr != nil {
			return textout.Wrapf("%w; the refusal could not be sent: %w", err, sendErr)
		}
		return err
	}
	fleet := signed.Fleet
	root, err := acceptedSigner(*fleet)
	if err != nil {
		return err
	}
	if err := sendJSON(channel, joinDecision{Roster: base64.StdEncoding.EncodeToString([]byte(fleet.Accepted.Roster)),
		Signature: base64.StdEncoding.EncodeToString([]byte(fleet.Accepted.Signature)), Root: root.PublicKey}); err != nil {
		return &textout.Refusal{
			Reason: fmt.Sprintf("roster version %d is signed, but sending it failed: %v", fleet.Accepted.Version, err),
			Steps: []string{
				"here: ssh-keyflow fleet export --out <dir>",
				"on the node, with a copy of the directory: ssh-keyflow fleet accept <dir>",
			},
			Err: err,
		}
	}
	var result joinResult
	var report string
	switch err := receiveJSON(channel, decisionTimeout, &result); {
	case err != nil:
		report = fmt.Sprintf("Sent roster version %d; the new node did not report whether it accepted it (%v).\n", fleet.Accepted.Version, err)
	case result.Accepted:
		report = fmt.Sprintf("The new node accepted roster version %d.\n", fleet.Accepted.Version)
	default:
		report = fmt.Sprintf("Sent roster version %d; the new node did not accept it.\n", fleet.Accepted.Version)
	}
	// The version is signed whatever the node did, on a first join or an
	// update; other nodes and admin nodes get it from the publish URL.
	// Not adminPublishURL: its error says nothing was changed, but the
	// version is already signed and sent here.
	var publishURL string
	var publishErr error
	if next, err := roster.Parse([]byte(fleet.Accepted.Roster)); err != nil {
		publishErr = fmt.Errorf("roster version %d is signed and sent, but it cannot be read back to show its publish URL: %w", fleet.Accepted.Version, err)
	} else {
		publishURL = next.PublishURL
	}
	if publishURL != "" {
		report += fmt.Sprintf("Publish roster version %d at %s with ssh-keyflow fleet export --out <dir> before any admin node signs again.\n", fleet.Accepted.Version, publishURL)
	}
	if _, err := io.WriteString(options.Output, report); err != nil {
		return err
	}
	return publishErr
}

// approve runs the `fleet add` plan on the received node description in a
// private temporary directory and returns the state it signed. A node that
// pins a fleet sends its id to update its entry; another fleet is refused
// before any plan is shown.
func (options JoinOptions) approve(ctx context.Context, fleetID string, request joinRequest) (state.State, error) {
	if request.FleetID != "" && request.FleetID != fleetID {
		return state.State{}, textout.Refuse(fmt.Sprintf("the joining node pins another fleet (%s, not %s)", request.FleetID, fleetID),
			fmt.Sprintf("on the joining node, to join fleet %s: ssh-keyflow fleet leave", fleetID))
	}
	data, err := base64.StdEncoding.DecodeString(request.Node)
	if err != nil || len(data) == 0 {
		return state.State{}, fmt.Errorf("the new node sent no readable node description")
	}
	file, err := roster.ParseNodeFile(data)
	if err != nil {
		return state.State{}, fmt.Errorf("%s: %w", nodeFile, err)
	}
	workspace, err := fleetWorkspace(options.Home, ".approve-")
	if err != nil {
		return state.State{}, err
	}
	defer os.RemoveAll(workspace)
	if err := createFile(filepath.Join(workspace, nodeFile), data, 0600); err != nil {
		return state.State{}, err
	}
	fleet := options.FleetOptions
	if err := runSigningChange(ctx, fleet, func(document state.State) (fleetChange, error) {
		return fleet.planAdd(ctx, document, workspace)
	}); err != nil {
		return state.State{}, err
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return state.State{}, err
	}
	signed, err := roster.Parse([]byte(document.Fleet.Accepted.Roster))
	if err != nil || !listsNode(signed.Nodes, file.Node.ID) {
		return state.State{}, textout.Refuse("the accepted roster changed while signing and does not list the new node",
			"here: ssh-keyflow fleet show",
			"here: ssh-keyflow fleet approve")
	}
	return document, nil
}

// joinAddress adds the default port to a host without one.
func joinAddress(address string) (string, error) {
	invalid := fmt.Errorf("%w: %q is not a host or host:port", ErrInvalidInput, address)
	host, port, err := net.SplitHostPort(address)
	if err == nil {
		if number, err := strconv.Atoi(port); err != nil || number < 1 || number > 65535 {
			return "", fmt.Errorf("%w: port %q is not 1 to 65535", ErrInvalidInput, port)
		}
	} else {
		host, port = address, strconv.Itoa(JoinPort)
		if inner, ok := strings.CutPrefix(address, "["); ok {
			if inner, ok = strings.CutSuffix(inner, "]"); !ok || net.ParseIP(inner) == nil {
				return "", invalid
			}
			host = inner
		}
	}
	if host == "" || strings.ContainsAny(host, " /[]") || (strings.Contains(host, ":") && net.ParseIP(host) == nil) {
		return "", invalid
	}
	return net.JoinHostPort(host, port), nil
}

// CheckJoinAddress rejects a malformed `fleet join` address as a usage error.
func CheckJoinAddress(address string) error {
	_, err := joinAddress(address)
	return err
}

// JoinFleet is `fleet join`: it connects to fleet approve, authenticates with
// the one-time code read from Input, sends this node's description, and runs
// the `fleet accept` plan on the roster it receives, pinning the root after
// a yes. On a node that pins a fleet it sends the fleet id, so the admin node
// replaces its entry, and accepts the new version under the pinned roots. It
// never writes SSH files.
func JoinFleet(ctx context.Context, options JoinOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	if err := options.requireMaxAge(); err != nil {
		return err
	}
	address, err := joinAddress(options.Address)
	if err != nil {
		return err
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	node, err := rosterNode(document, "")
	if err != nil {
		return err
	}
	// A node that pins a fleet updates its entry there (v0.17.0); one that
	// signs changes its entry itself.
	pinned := ""
	if fleet := document.Fleet; fleet != nil {
		if unfinishedInit(fleet) {
			return errUnfinishedInit
		}
		if fleet.IsAdmin() {
			return textout.Refuse(fmt.Sprintf("this node signs fleet %s", fleet.ID), "change its own entry instead of fleet join: ssh-keyflow fleet sign")
		}
		pinned = fleet.ID
	}
	data, err := roster.NodeFile{Format: roster.NodeFormat, Schema: roster.NodeSchema, Node: node}.Marshal()
	if err != nil {
		return fmt.Errorf("node description: %w", err)
	}
	if _, err := fmt.Fprintln(options.Output, "Type the one-time code shown by fleet approve:"); err != nil {
		return err
	}
	typed, err := readLine(options.Input)
	if err != nil {
		return err
	}
	code, err := pake.ParseCode(typed)
	if err != nil {
		return err
	}
	dialer := net.Dialer{Timeout: dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("cannot connect to fleet approve at %s: %w", address, err)
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	channel, err := pake.Handshake(conn, pake.A, code, pake.ReadTimeout)
	if err != nil {
		return handshakeError(ctx, err)
	}
	if err := sendJSON(channel, joinRequest{Node: base64.StdEncoding.EncodeToString(data), FleetID: pinned}); err != nil {
		return err
	}
	sent := "Sent this node's description; the admin node compares it before approving."
	if pinned != "" {
		sent = fmt.Sprintf("Sent this node's description as an update of its entry in fleet %s; the admin node compares it with the entry before approving.", pinned)
	}
	text := textout.Plan(sent, []textout.Section{nodeSection("This node", node, commonAccount(document))}, "Waiting for the admin node...")
	if _, err := io.WriteString(options.Output, text); err != nil {
		return err
	}
	var decision joinDecision
	if err := receiveJSON(channel, decisionTimeout, &decision); err != nil {
		if pinned != "" && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
			return &textout.Refusal{
				Reason: fmt.Sprintf("the admin node closed the connection without a decision (%v); if it runs a version before v0.17.0, it cannot read an update of a joined node; nothing was changed", err),
				Steps: []string{
					"on the admin node: upgrade SSH KeyFlow",
					"or, to update this node's entry without fleet join, here: ssh-keyflow node export --out <dir>",
					"then, on the admin node, with a copy of the directory: ssh-keyflow fleet add <dir>",
					"then, on the admin node: ssh-keyflow fleet export --out <dir>",
					"then, here, with a copy of that directory: ssh-keyflow fleet accept <dir>",
				},
				Err: err,
			}
		}
		return err
	}
	if decision.Refused != "" {
		reason, steps := textout.ParseGuidance(decision.Refused)
		return textout.Refuse(fmt.Sprintf("the admin node refused this node: %s; nothing was changed", reason), steps...)
	}
	acceptErr := options.acceptJoined(ctx, node.ID, pinned, decision)
	if err := sendJSON(channel, joinResult{Accepted: acceptErr == nil}); err != nil && acceptErr == nil {
		fmt.Fprintf(options.Error, "warning: could not tell the admin node that this node accepted: %v\n", err)
	}
	if acceptErr != nil {
		return acceptErr
	}
	_, err = fmt.Fprintln(options.Output, "Run fleet apply to write the roster to this node's SSH files.")
	return err
}

// acceptJoined writes the received files to a new temporary directory and
// runs the `fleet accept` plan on it, requiring this node in the roster. A
// node that pinned fleet pinned when it connected accepts under its pinned
// roots: it never re-pins or supersedes.
func (options JoinOptions) acceptJoined(ctx context.Context, id, pinned string, decision joinDecision) error {
	data, err := base64.StdEncoding.DecodeString(decision.Roster)
	if err != nil {
		return fmt.Errorf("the admin node sent an unreadable roster: %w", err)
	}
	signature, err := base64.StdEncoding.DecodeString(decision.Signature)
	if err != nil {
		return fmt.Errorf("the admin node sent an unreadable signature: %w", err)
	}
	// Only public data goes here, as in fleet accept.
	workspace, err := os.MkdirTemp("", "ssh-keyflow-join-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workspace)
	for _, file := range []exportFile{{rosterFile, data}, {signatureFile, signature}, {rootFile, []byte(decision.Root + "\n")}} {
		if err := createFile(filepath.Join(workspace, file.name), file.data, 0600); err != nil {
			return err
		}
	}
	fleet := options.FleetOptions.withoutTrustChanges()
	return runFleetChange(fleet, func(document state.State) (fleetChange, error) {
		switch current := document.Fleet; {
		case pinned == "" && current != nil:
			return nil, fmt.Errorf("this node pinned fleet %s during the join; nothing was changed", current.ID)
		case pinned != "" && (current == nil || current.ID != pinned || current.IsAdmin()):
			return nil, fmt.Errorf("this node's fleet changed during the join; nothing was changed")
		}
		if pinned != "" {
			// Checked before the signature, to name the remedy.
			if received, err := roster.Parse(data); err == nil && received.FleetID != pinned {
				return nil, textout.Refuse(fmt.Sprintf("the admin node sent a roster of fleet %s, but this node pins fleet %s; rejected; nothing was changed", received.FleetID, pinned),
					fmt.Sprintf("to join fleet %s: ssh-keyflow fleet leave", received.FleetID))
			}
		}
		plan, err := fleet.planAccept(ctx, document, workspace)
		var trust trustChangeError
		if pinned != "" && errors.As(err, &trust) {
			return nil, joinTrustChange(data, document, trust)
		}
		if err != nil {
			return nil, err
		}
		if !listsNode(plan.received.Nodes, id) {
			return nil, fmt.Errorf("roster version %d does not list this node %s; rejected", plan.received.Version, id)
		}
		return plan, nil
	})(ctx)
}

// joinTrustChange explains, for an update, a received version that only
// fleet accept --repin or --supersede accepts: fleet join never changes
// trust, so the user gets the files and decides there.
func joinTrustChange(data []byte, document state.State, trust trustChangeError) error {
	version := "the new version"
	if received, err := roster.Parse(data); err == nil {
		version = fmt.Sprintf("version %d", received.Version)
	}
	source := "get the files, on the admin node: ssh-keyflow fleet export --out <dir>"
	if accepted := document.Fleet.Accepted; accepted != nil {
		if current, err := roster.Parse([]byte(accepted.Roster)); err == nil && current.PublishURL != "" {
			source += fmt.Sprintf(" (or download %s, %s and %s from %s into <dir> once it is published)", rosterFile, signatureFile, rootFile, current.PublishURL)
		}
	}
	reason, steps := textout.Steps(trust.err)
	return &textout.Refusal{
		Reason: fmt.Sprintf("the admin node signed roster %s, but fleet join never accepts a version that needs fleet accept %s: %s; nothing was changed", version, trust.flag, reason),
		Steps:  append([]string{source}, steps...),
		Err:    trust.err,
	}
}
