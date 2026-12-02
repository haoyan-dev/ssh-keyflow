package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/sshd"
	"ssh-keyflow/internal/state"
)

// NodeUpdate holds the fields given to `node update`; a nil field was not
// given and keeps its stored value. A given list replaces the stored one.
type NodeUpdate struct {
	Name         *string
	Roles        *[]string
	Key          *string
	Addresses    *[]string
	Port         *int
	LoginAccount *string
	SSHDConfig   *string
	DryRun       bool
	// SSHDir overrides sshd's directory for Include and default host keys (tests).
	SSHDir string
}

// check looks at the flags alone, before any file is read. Failures are usage errors.
func (update NodeUpdate) check() error {
	invalid := func(format string, arguments ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, arguments...))
	}
	if update.Name == nil && update.Roles == nil && update.Key == nil && update.Addresses == nil &&
		update.Port == nil && update.LoginAccount == nil && update.SSHDConfig == nil {
		return invalid("give at least one of --name, --roles, --key, --addresses, --port, --login-account and --sshd-config")
	}
	if update.Name != nil && *update.Name == "" {
		return invalid("--name cannot be empty")
	}
	if update.Roles != nil && strings.Join(*update.Roles, "") == "" {
		return invalid("--roles cannot be empty")
	}
	if update.Key != nil && *update.Key == "" {
		return invalid("--key cannot be empty")
	}
	if update.Addresses != nil && strings.Join(*update.Addresses, "") == "" {
		return invalid("--addresses cannot be empty")
	}
	if update.Port != nil && (*update.Port < 1 || *update.Port > 65535) {
		return invalid("--port must be 1-65535")
	}
	return nil
}

// request lays the given fields over the stored node. The stored fields of
// a role the result lacks are dropped; given ones are kept so that Validate
// names the flag that needs the role. A stored sshd config equal to the
// platform's default counts as the default, which need not exist.
func (update NodeUpdate) request(stored state.Node) (NodeRequest, error) {
	request := NodeRequest{Name: stored.Name, Roles: slices.Clone(stored.Roles), Addresses: slices.Clone(stored.Addresses),
		Port: stored.Port, LoginAccount: stored.LoginAccount, SSHDConfig: stored.SSHDConfig, DryRun: update.DryRun, SSHDir: update.SSHDir}
	if len(stored.ClientKeyIDs) > 0 {
		request.Key = stored.ClientKeyIDs[0]
	}
	if request.SSHDConfig != "" {
		dir := update.SSHDir
		if dir == "" {
			dir = sshd.Directory()
		}
		standard, err := filepath.Abs(filepath.Join(dir, "sshd_config"))
		if err != nil {
			return request, err
		}
		if request.SSHDConfig == standard {
			request.SSHDConfig = ""
		}
	}
	if update.Roles != nil {
		request.Roles = slices.Clone(*update.Roles)
	}
	if !slices.Contains(request.Roles, roster.RoleClient) {
		request.Key = ""
	}
	if !slices.Contains(request.Roles, roster.RoleRemote) {
		if update.Addresses != nil || update.Port != nil || update.LoginAccount != nil || update.SSHDConfig != nil {
			// Validate misses an empty value, which is still a given flag.
			return request, fmt.Errorf("%w: --addresses, --port, --login-account and --sshd-config need the remote role", ErrInvalidInput)
		}
		request.Addresses, request.Port, request.LoginAccount, request.SSHDConfig = nil, 0, "", ""
	}
	if update.Name != nil {
		request.Name = *update.Name
	}
	if update.Key != nil {
		request.Key = *update.Key
	}
	if update.Addresses != nil {
		request.Addresses = slices.Clone(*update.Addresses)
	}
	if update.Port != nil {
		request.Port = *update.Port
	}
	if update.LoginAccount != nil {
		request.LoginAccount = *update.LoginAccount
	}
	if update.SSHDConfig != nil {
		request.SSHDConfig = *update.SSHDConfig
	}
	return request, nil
}

// NodeUpdateOptions runs `node update`.
type NodeUpdateOptions struct {
	Home   string
	Output io.Writer
	// Error receives the migration notice of a dry run.
	Error  io.Writer
	Update NodeUpdate
	// Terminal reports whether a real terminal can confirm. It matters only
	// when something would change, so an unchanged result needs none.
	Terminal bool
	Confirm  func(string) (bool, error)
}

// ErrNoTerminal is returned when a change needs a confirmation that no terminal can give.
var ErrNoTerminal = errors.New("this operation requires a real terminal for explicit confirmation; --dry-run needs none")

// updatePlan merges the update into the stored node and plans the result.
// It reports whether the result equals the stored node.
func updatePlan(home string, update NodeUpdate, document state.State) (nodePlan, bool, error) {
	if document.Node == nil {
		return nodePlan{}, false, fmt.Errorf("no node description; run node set first")
	}
	request, err := update.request(*document.Node)
	if err != nil {
		return nodePlan{}, false, err
	}
	if err := request.Validate(); err != nil {
		return nodePlan{}, false, err
	}
	plan, err := request.plan(home, document)
	if err != nil {
		return nodePlan{}, false, err
	}
	return plan, sameNode(plan.node, *document.Node), nil
}

func sameNode(a, b state.Node) bool {
	return a.Name == b.Name && slices.Equal(a.Roles, b.Roles) && a.LoginAccount == b.LoginAccount &&
		slices.Equal(a.Addresses, b.Addresses) && a.Port == b.Port && slices.Equal(a.ClientKeyIDs, b.ClientKeyIDs) &&
		slices.Equal(a.HostKeys, b.HostKeys) && a.SSHDConfig == b.SSHDConfig
}

// describeUpdate prints each changed field as old -> new.
func (plan nodePlan) describeUpdate(output io.Writer, document state.State) error {
	previous := *document.Node
	var text strings.Builder
	fmt.Fprintf(&text, "Update this machine's node description %s (%q)\n", previous.ID, previous.Name)
	before, after := nodeFields(document, previous), nodeFields(document, plan.node)
	for index, field := range after {
		if field[1] != before[index][1] {
			fmt.Fprintf(&text, "%s: %s -> %s\n", field[0], before[index][1], field[1])
		}
	}
	for _, path := range plan.skipped {
		fmt.Fprintf(&text, "Not found, skipped: %s\n", path)
	}
	text.WriteString("Only state.json changes; no SSH file is written.\n")
	_, err := io.WriteString(output, text.String())
	return err
}

// nodeFields lists a node's fields as label and shown value, in plan order.
// Host keys are shown by fingerprint.
func nodeFields(document state.State, node state.Node) [][2]string {
	const none = "(none)"
	list := func(items []string) string {
		if len(items) == 0 {
			return none
		}
		return strings.Join(items, ", ")
	}
	keys := []string{}
	for _, id := range node.ClientKeyIDs {
		shown := id
		for _, key := range document.Keys {
			if key.ID == id {
				shown = fmt.Sprintf("%q [%s] %s", key.Name, key.ID, key.Fingerprint)
			}
		}
		keys = append(keys, shown)
	}
	hostKeys := []string{}
	for _, line := range node.HostKeys {
		if key, err := roster.ParsePublicKey(line, true); err == nil {
			hostKeys = append(hostKeys, key.Type+" "+key.Fingerprint)
		} else {
			hostKeys = append(hostKeys, "unreadable")
		}
	}
	port, account, config := none, none, none
	if slices.Contains(node.Roles, roster.RoleRemote) {
		port = fmt.Sprint(roster.DefaultPort)
		if node.Port != 0 {
			port = fmt.Sprint(node.Port)
		}
		account = "(the fleet's common account)"
		if node.LoginAccount != "" {
			account = node.LoginAccount
		}
		config = node.SSHDConfig
	}
	return [][2]string{
		{"Name", node.Name}, {"Roles", strings.Join(node.Roles, ",")}, {"Client key", list(keys)},
		{"Addresses", list(node.Addresses)}, {"Port", port}, {"Login account", account},
		{"sshd config", config}, {"Host keys", list(hostKeys)},
	}
}

const unchangedNode = "The node description is unchanged; nothing to save.\n"

// UpdateNode changes the given fields of this machine's node description
// after a terminal yes, keeping the other fields and the node id. It never
// creates a description. With DryRun it prints the plan and writes nothing.
func UpdateNode(options NodeUpdateOptions) error {
	if options.Home == "" {
		return fmt.Errorf("Home is required")
	}
	if options.Output == nil {
		options.Output = os.Stdout
	}
	if options.Error == nil {
		options.Error = os.Stderr
	}
	update := options.Update
	if err := update.check(); err != nil {
		return err
	}
	document, err := state.Load(options.Home)
	if err != nil {
		return err
	}
	plan, unchanged, err := updatePlan(options.Home, update, document)
	if err != nil {
		return err
	}
	if update.DryRun {
		if err := migrationNotice(options.Error, document); err != nil {
			return err
		}
		if unchanged {
			_, err := io.WriteString(options.Output, unchangedNode)
			return err
		}
		if err := plan.describeUpdate(options.Output, document); err != nil {
			return err
		}
		_, err = fmt.Fprintln(options.Output, "Dry run: no changes made.")
		return err
	}
	if unchanged {
		_, err := io.WriteString(options.Output, unchangedNode)
		return err
	}
	if !options.Terminal {
		return ErrNoTerminal
	}
	if err := state.CheckWritable(options.Home); err != nil {
		return err
	}
	return state.WithLock(options.Home, func(store *state.LockedStore) error {
		document, err := store.Load()
		if err != nil {
			return err
		}
		plan, unchanged, err := updatePlan(options.Home, update, document)
		if err != nil {
			return err
		}
		if unchanged {
			_, err := io.WriteString(options.Output, unchangedNode)
			return err
		}
		if err := migrationNotice(options.Output, document); err != nil {
			return err
		}
		if err := plan.describeUpdate(options.Output, document); err != nil {
			return err
		}
		if _, err := prompt(Options{Output: options.Output, Confirm: options.Confirm}, "Type yes to save this node description:"); err != nil {
			return err
		}
		node := plan.node
		node.ID = document.Node.ID
		node.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		document.Node = &node
		if err := store.Save(document); err != nil {
			return err
		}
		_, err = fmt.Fprintf(options.Output, "Node description %s updated.\n"+
			"The roster is not changed: on the admin node, run fleet sign; on another node, run node export, then fleet add on the admin node.\n", node.ID)
		return err
	})
}
