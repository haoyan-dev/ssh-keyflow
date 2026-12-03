package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// NodeUpdate holds the fields given to `node update`; a nil field was not
// given and keeps its stored value. A given list replaces the stored one,
// and a given Key replaces all stored client keys.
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
	if update.Name == nil && update.Roles == nil && update.Key == nil && update.Addresses == nil &&
		update.Port == nil && update.LoginAccount == nil && update.SSHDConfig == nil {
		return invalid("give at least one of --name, --roles, --key, --addresses, --port, --login-account or --sshd-config")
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
// a role the result lacks are dropped; a given role-specific flag without
// its role is a usage error. A stored sshd config equal to the platform's
// default counts as the default, which need not exist.
func (update NodeUpdate) request(stored state.Node) (NodeRequest, error) {
	request := NodeRequest{Name: stored.Name, Roles: slices.Clone(stored.Roles), Addresses: slices.Clone(stored.Addresses),
		Port: stored.Port, LoginAccount: stored.LoginAccount, SSHDConfig: stored.SSHDConfig, DryRun: update.DryRun, SSHDir: update.SSHDir,
		keptKeys: slices.Clone(stored.ClientKeyIDs)}
	if _, standard := defaultSSHDConfig(update.SSHDir); request.SSHDConfig != "" && samePath(request.SSHDConfig, standard) {
		request.SSHDConfig = ""
	}
	if update.Roles != nil {
		roles, err := roster.Roles(*update.Roles)
		if err != nil {
			return request, invalid("--roles: %v", err)
		}
		request.Roles = roles
	}
	if !slices.Contains(request.Roles, roster.RoleClient) {
		request.keptKeys = nil
	}
	if !hasRemote(request.Roles) {
		if update.Addresses != nil || update.Port != nil || update.LoginAccount != nil || update.SSHDConfig != nil {
			// Validate misses an empty value, which is still a given flag.
			return request, invalid("--addresses, --port, --login-account and --sshd-config need the remote role")
		}
		request.Addresses, request.Port, request.LoginAccount, request.SSHDConfig = nil, 0, "", ""
	}
	if update.Name != nil {
		request.Name = *update.Name
	}
	if update.Key != nil {
		request.Key, request.keptKeys = *update.Key, nil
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
	Error   io.Writer
	Update  NodeUpdate
	Confirm func(string) (bool, error)
	// RequireTerminal, if set, runs once a change is known to need a prompt,
	// so an unchanged result needs no terminal.
	RequireTerminal func() error
}

var errNoNode = textout.Refuse("no node description", noNodeStep)

// updatePlan merges the update into the stored node and plans the result.
// It reports whether the result equals the stored node.
func updatePlan(home string, update NodeUpdate, document state.State) (nodePlan, bool, error) {
	if document.Node == nil {
		return nodePlan{}, false, errNoNode
	}
	stored := *document.Node
	request, err := update.request(stored)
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
	if samePath(plan.node.SSHDConfig, stored.SSHDConfig) {
		plan.node.SSHDConfig = stored.SSHDConfig
	}
	return plan, sameNode(plan.node, stored), nil
}

func sameNode(a, b state.Node) bool {
	return a.Name == b.Name && slices.Equal(a.Roles, b.Roles) && a.LoginAccount == b.LoginAccount &&
		slices.Equal(a.Addresses, b.Addresses) && a.Port == b.Port && slices.Equal(a.ClientKeyIDs, b.ClientKeyIDs) &&
		slices.Equal(a.HostKeys, b.HostKeys) && a.SSHDConfig == b.SSHDConfig
}

// describeUpdate prints the description with each changed field as
// old -> new and each unchanged field once.
func (plan nodePlan) describeUpdate(output io.Writer, document state.State) error {
	previous := *document.Node
	text := planText{summary: fmt.Sprintf("Update this machine's node description %s (%q)", previous.ID, previous.Name)}
	listed := listedFields{}.with(previous.Roles, previous.ClientKeyIDs, previous.HostKeys).with(plan.node.Roles, plan.node.ClientKeyIDs, plan.node.HostKeys)
	lines := changedFields(nodeFields(document, previous, listed), nodeFields(document, plan.node, listed))
	text.sections = append([]textout.Section{{Title: "Node", Lines: lines}}, plan.hostKeySections()...)
	text.closing = []string{"Only state.json changes; no SSH file is written."}
	return text.write(output)
}

// nodeFields lists a node's fields in plan order, the role-specific ones as
// listed says. Host keys are shown by fingerprint, and an unset login
// account as the accepted roster's common account.
func nodeFields(document state.State, node state.Node, listed listedFields) []planField {
	var keys []string
	for _, id := range node.ClientKeyIDs {
		shown := id
		for _, key := range document.Keys {
			if key.ID == id {
				shown = fmt.Sprintf("%q [%s] %s", key.Name, key.ID, key.Fingerprint)
			}
		}
		keys = append(keys, shown)
	}
	fields := []planField{{label: "Name", values: []string{node.Name}}, {label: "Roles", values: []string{strings.Join(node.Roles, ",")}}}
	if listed.clientKeys {
		fields = append(fields, planField{label: "Client keys", values: keys, list: true})
	}
	if listed.remote {
		var port, account, config []string
		if hasRemote(node.Roles) {
			port = []string{fmt.Sprint(effectivePort(node.Port))}
			account = []string{accountValue(node.LoginAccount, commonAccount(document))}
			config = []string{node.SSHDConfig}
		}
		fields = append(fields, planField{label: "Addresses", values: addressValues(node.Addresses)}, planField{label: "Port", values: port},
			planField{label: "Login account", values: account}, planField{label: "sshd config", values: config})
	}
	if listed.hostKeys {
		fields = append(fields, planField{label: "Host keys", values: keyFingerprints(node.HostKeys, true), list: true})
	}
	return fields
}

const unchangedNode = "The node description is unchanged; nothing to save.\n"

// rosterReminder tells how a saved change reaches the roster, by node type.
// A node outside any fleet gets none.
func rosterReminder(fleet *state.Fleet) string {
	switch {
	case fleet == nil:
		return ""
	case unfinishedInit(fleet):
		return textout.Guidance("No roster is signed yet.", finishInitStep)
	case fleet.IsAdmin():
		return textout.Guidance("The roster is not changed.",
			"here: ssh-keyflow fleet sign",
			"here: ssh-keyflow fleet export --out <dir>",
			"on the nodes: ssh-keyflow fleet accept <dir> (or ssh-keyflow fleet sync <url>)",
			"on the nodes: ssh-keyflow fleet apply")
	default:
		return textout.Guidance("The roster is not changed. Other nodes see the change after accepting the new roster and running fleet apply. With fleet join, both nodes need v0.17.0 or later.",
			"on the admin node: ssh-keyflow fleet approve",
			"then, here: ssh-keyflow fleet join <host[:port]>",
			"or, without fleet approve, here: ssh-keyflow node export --out <dir>",
			"then, on the admin node, with a copy of the directory: ssh-keyflow fleet add <dir>",
			"then, either way, on the admin node: ssh-keyflow fleet export --out <dir>",
			"then, on the nodes without the new version: ssh-keyflow fleet accept <dir> (or ssh-keyflow fleet sync <url>)",
			"then, on every node: ssh-keyflow fleet apply")
	}
}

// UpdateNode changes the given fields of this machine's node description
// after a terminal yes, keeping the other fields and the node id. It never
// creates a description. With DryRun it prints the plan and writes nothing.
func UpdateNode(options NodeUpdateOptions) error {
	if options.Home == "" {
		return errors.New("Home is required")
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
			_, err = io.WriteString(options.Output, unchangedNode)
		} else {
			err = plan.describeUpdate(options.Output, document)
		}
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(options.Output, "Dry run: no changes made.")
		return err
	}
	if unchanged {
		_, err := io.WriteString(options.Output, unchangedNode)
		return err
	}
	if options.RequireTerminal != nil {
		if err := options.RequireTerminal(); err != nil {
			return err
		}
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
		if err := saveNode(store, document, node); err != nil {
			return err
		}
		_, err = fmt.Fprintf(options.Output, "Node description %s updated.\n%s", node.ID, rosterReminder(document.Fleet))
		return err
	})
}
