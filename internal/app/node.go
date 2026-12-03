package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/sshd"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// NodeRequest describes this machine as a node. Each `node set` gives the
// whole description; the node id is kept across runs.
type NodeRequest struct {
	Name         string
	Roles        []string
	Key          string
	Addresses    []string
	Port         int
	LoginAccount string
	SSHDConfig   string
	DryRun       bool
	// SSHDir overrides sshd's directory for Include and default host keys (tests).
	SSHDir string
	// keptKeys are the saved client key ids that `node update` without --key
	// keeps, in place of Key.
	keptKeys []string
}

// invalid returns a usage error.
func invalid(format string, arguments ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, arguments...))
}

// defaultSSHDConfig returns sshd's directory (sshDir, or the platform's
// when empty) and the absolute path of its default sshd_config.
func defaultSSHDConfig(sshDir string) (string, string) {
	if sshDir == "" {
		sshDir = sshd.Directory()
	}
	config := filepath.Join(sshDir, "sshd_config")
	if absolute, err := filepath.Abs(config); err == nil {
		config = absolute
	}
	return sshDir, config
}

// samePath compares file paths, ignoring case on Windows.
func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// saveNode stores node as this machine's description with a new updated_at.
func saveNode(store *state.LockedStore, document state.State, node state.Node) error {
	node.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	document.Node = &node
	return store.Save(document)
}

// Validate checks the flags alone, before any file is read. Failures are usage errors.
func (request *NodeRequest) Validate() error {
	if !roster.ValidName(request.Name) {
		return invalid("--name must be one lowercase DNS label (a-z, 0-9, -; at most 63 characters)")
	}
	roles, err := roster.Roles(request.Roles)
	if err != nil {
		return invalid("--roles: %v", err)
	}
	request.Roles = roles
	client, remote := slices.Contains(roles, roster.RoleClient), hasRemote(roles)
	if client != (request.Key != "" || len(request.keptKeys) > 0) {
		return invalid("--key is required for, and only allowed with, the client role")
	}
	if !remote && (len(request.Addresses) > 0 || request.Port != 0 || request.LoginAccount != "" || request.SSHDConfig != "") {
		return invalid("--addresses, --port, --login-account and --sshd-config need the remote role")
	}
	if !remote {
		return nil
	}
	if len(request.Addresses) == 0 || len(request.Addresses) > roster.MaxAddresses {
		return invalid("the remote role needs 1 to %d --addresses", roster.MaxAddresses)
	}
	for _, address := range request.Addresses {
		if !roster.ValidAddress(address) {
			return invalid("--addresses: %q is not a lowercase DNS name or canonical IP address (no port, no brackets)", address)
		}
	}
	addresses := slices.Clone(request.Addresses)
	slices.Sort(addresses)
	if len(slices.Compact(addresses)) != len(request.Addresses) {
		return invalid("--addresses lists an address twice")
	}
	request.Addresses = addresses
	if request.Port < 0 || request.Port > 65535 {
		return invalid("--port must be 1-65535")
	}
	if request.Port == roster.DefaultPort {
		request.Port = 0
	}
	if request.LoginAccount != "" && !roster.ValidAccount(request.LoginAccount) {
		return invalid("--login-account: letters, digits, '.', '_' and '-', at most 64 characters")
	}
	return nil
}

// NodeOptions runs `node set`.
type NodeOptions struct {
	Home   string
	Output io.Writer
	// Error receives the migration notice of a dry run, which writes nothing
	// and so is not confirmed (contract: notices of read-only paths go to stderr).
	Error   io.Writer
	Request NodeRequest
	Confirm func(string) (bool, error)
}

type nodePlan struct {
	node     state.Node
	hostKeys []sshd.HostKey
	skipped  []string
}

// clientKeyID is the id of the managed key reference, checked for use as a
// client key.
func clientKeyID(document state.State, reference string) (string, error) {
	key, err := usableKey(document, reference)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(key.PublicPath)
	if err != nil {
		return "", err
	}
	if _, err := roster.ParsePublicKey(string(data), false); err != nil {
		return "", fmt.Errorf("managed key %q cannot be a client key: %w", key.Name, err)
	}
	return key.ID, nil
}

func (request NodeRequest) plan(home string, document state.State) (nodePlan, error) {
	node := state.Node{Name: request.Name, Roles: request.Roles, LoginAccount: request.LoginAccount, Addresses: request.Addresses, Port: request.Port}
	plan := nodePlan{}
	if request.Key != "" {
		id, err := clientKeyID(document, request.Key)
		if err != nil {
			return plan, err
		}
		node.ClientKeyIDs = []string{id}
	}
	for _, kept := range request.keptKeys {
		id, err := clientKeyID(document, kept)
		if err != nil {
			return plan, &textout.Refusal{Reason: err.Error(), Err: err,
				Steps: []string{
					"to keep the saved client keys, here: restore this key's files, then rerun the same command",
					"or, to replace all of them with another usable managed key, here: rerun the same command with --key <key>",
				}}
		}
		node.ClientKeyIDs = append(node.ClientKeyIDs, id)
	}
	if hasRemote(request.Roles) {
		dir, standard := defaultSSHDConfig(request.SSHDir)
		config, required := request.SSHDConfig, true
		if config == "" {
			config, required = standard, false
		}
		config, err := filepath.Abs(expandPath(home, config))
		if err != nil {
			return plan, err
		}
		keys, skipped, err := sshd.ReadHostKeys(config, dir, required)
		if err != nil {
			return plan, err
		}
		plan.hostKeys, plan.skipped = keys, skipped
		for _, key := range keys {
			node.HostKeys = append(node.HostKeys, key.Key.Text)
		}
		slices.Sort(node.HostKeys)
		node.SSHDConfig = config
	}
	if document.Node != nil {
		node.ID = document.Node.ID
	}
	plan.node = node
	return plan, nil
}

// describe prints the `node set` plan: the new description, or the
// replacement of document's description with changed fields as old -> new.
func (plan nodePlan) describe(output io.Writer, document state.State) error {
	text := planText{summary: "Set this machine's node description (new node id)"}
	lines := shownFields(nodeFields(document, plan.node, listedFields{}.with(plan.node.Roles, plan.node.ClientKeyIDs, plan.node.HostKeys)))
	if previous := document.Node; previous != nil {
		text.summary = fmt.Sprintf("Replace this machine's node description %s (%q)", previous.ID, previous.Name)
		listed := listedFields{}.with(previous.Roles, previous.ClientKeyIDs, previous.HostKeys).with(plan.node.Roles, plan.node.ClientKeyIDs, plan.node.HostKeys)
		lines = changedFields(nodeFields(document, *previous, listed), nodeFields(document, plan.node, listed))
	}
	text.sections = append([]textout.Section{{Title: "Node", Lines: lines}}, plan.hostKeySections()...)
	text.closing = []string{"Only state.json changes; no SSH file is written."}
	return text.write(output)
}

// hostKeySections lists the host key files read from sshd's configuration
// for the remote role, and those skipped because they do not exist.
func (plan nodePlan) hostKeySections() []textout.Section {
	if !hasRemote(plan.node.Roles) {
		return nil
	}
	var rows [][]string
	for _, key := range plan.hostKeys {
		rows = append(rows, []string{key.Path, key.Key.Type + " " + key.Key.Fingerprint})
	}
	for _, path := range plan.skipped {
		rows = append(rows, []string{path, "not found, skipped"})
	}
	return []textout.Section{{Title: "Host key files", Lines: textout.Table([]string{"File", "Key"}, rows...)}}
}

// SetNode creates or replaces this machine's node description after a
// terminal yes. With DryRun it prints the plan and never initializes storage.
func SetNode(options NodeOptions) error {
	if options.Home == "" {
		return fmt.Errorf("Home is required")
	}
	if options.Output == nil {
		options.Output = os.Stdout
	}
	if options.Error == nil {
		options.Error = os.Stderr
	}
	request := options.Request
	if err := request.Validate(); err != nil {
		return err
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	if options.Request.DryRun {
		if err := migrationNotice(options.Error, document); err != nil {
			return err
		}
		plan, err := request.plan(options.Home, document)
		if err != nil {
			return err
		}
		if err := plan.describe(options.Output, document); err != nil {
			return err
		}
		_, err = fmt.Fprintln(options.Output, "Dry run: no changes made.")
		return err
	}
	if _, err := request.plan(options.Home, document); err != nil {
		return err
	}
	if err := state.CheckWritable(options.Home); err != nil {
		return err
	}
	return state.WithLock(options.Home, func(store *state.LockedStore) error {
		document, err := store.Load()
		if err != nil {
			return err
		}
		if err := migrationNotice(options.Output, document); err != nil {
			return err
		}
		plan, err := request.plan(options.Home, document)
		if err != nil {
			return err
		}
		if err := plan.describe(options.Output, document); err != nil {
			return err
		}
		if _, err := prompt(Options{Output: options.Output, Confirm: options.Confirm}, "Type yes to save this node description:"); err != nil {
			return err
		}
		node := plan.node
		if node.ID == "" {
			if node.ID, err = newID("node"); err != nil {
				return err
			}
		}
		if err := saveNode(store, document, node); err != nil {
			return err
		}
		_, err = fmt.Fprintf(options.Output, "Node description saved as %s.\n", node.ID)
		return err
	})
}

// NodeView is the automation-facing `node show --json` document.
type NodeView struct {
	Node    *RosterNode `json:"node"`
	IsAdmin bool        `json:"is_admin"`
	// CommonAccount is the accepted roster's common login account, for the
	// text view only; empty without an accepted roster.
	CommonAccount string `json:"-"`
}

// RosterNode is a node in roster form (roster-format.md 1.2): client keys
// as public key text instead of managed key ids.
type RosterNode struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Roles        []string `json:"roles"`
	LoginAccount string   `json:"login_account,omitempty"`
	Addresses    []string `json:"addresses,omitempty"`
	Port         int      `json:"port,omitempty"`
	ClientKeys   []string `json:"client_keys,omitempty"`
	HostKeys     []string `json:"host_keys,omitempty"`
}

// ShowNode reads this machine's node description without initializing
// storage or migrating state. Review holds notes for stderr.
func ShowNode(home string) (NodeView, string, error) {
	if home == "" {
		return NodeView{}, "", fmt.Errorf("Home is required")
	}
	document, err := state.Load(home)
	if err != nil {
		return NodeView{}, "", err
	}
	review := ""
	if document.Migration != nil {
		review = document.Migration.Notice()
	}
	view := NodeView{IsAdmin: document.Fleet != nil && document.Fleet.RootKey != nil, CommonAccount: commonAccount(document)}
	if document.Node == nil {
		return view, review, nil
	}
	node := document.Node
	shown := RosterNode{ID: node.ID, Name: node.Name, Roles: node.Roles, LoginAccount: node.LoginAccount,
		Addresses: node.Addresses, Port: node.Port, HostKeys: node.HostKeys}
	for _, id := range node.ClientKeyIDs {
		text, err := PublicKey(home, id)
		if err != nil {
			return NodeView{}, "", fmt.Errorf("client key %s: %w", id, err)
		}
		shown.ClientKeys = append(shown.ClientKeys, text)
	}
	slices.Sort(shown.ClientKeys)
	view.Node = &shown
	return view, review, nil
}
