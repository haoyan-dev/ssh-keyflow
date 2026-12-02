package app

import (
	"fmt"
	"slices"
	"strings"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// Helpers shared by the text views (fleet show, node show) and the plans.

// commonAccountNote marks a remote node's login account as the fleet's common
// account: alone when the account is not known, or after it (node show).
const commonAccountNote = "(the fleet's common account)"

// adminYes is the "Admin node" value of a node that holds the fleet root key.
const adminYes = "yes (this node holds the fleet root key)"

// describeKey is a public key line as "<type> <fingerprint>".
func describeKey(line string, host bool) string {
	key, err := roster.ParsePublicKey(line, host)
	if err != nil {
		return fmt.Sprintf("unreadable (%v); compare with --json", err)
	}
	return key.Type + " " + key.Fingerprint
}

// keyFingerprints is describeKey for each public key line.
func keyFingerprints(lines []string, host bool) []string {
	var shown []string
	for _, line := range lines {
		shown = append(shown, describeKey(line, host))
	}
	return shown
}

// joined is a list as one value joined by ", ", or (none) when it is empty.
func joined(values []string) string {
	if len(values) == 0 {
		return textout.None
	}
	return strings.Join(values, ", ")
}

// addressValues is a node's addresses as one field value (joined), or no
// value without addresses.
func addressValues(addresses []string) []string {
	if len(addresses) == 0 {
		return nil
	}
	return []string{joined(addresses)}
}

// accountValue is a remote node's login account as the views and plans show
// it: its own account, or the fleet's common account marked as such, or the
// mark alone when the common account is not known.
func accountValue(own, common string) string {
	switch {
	case own != "":
		return own
	case common != "":
		return common + " " + commonAccountNote
	default:
		return commonAccountNote
	}
}

// commonAccount is the common login account of the accepted roster, or ""
// without one.
func commonAccount(document state.State) string {
	if fleet := document.Fleet; fleet != nil && fleet.Accepted != nil {
		if accepted, err := roster.Parse([]byte(fleet.Accepted.Roster)); err == nil {
			return accepted.LoginAccount
		}
	}
	return ""
}

// listedFields is which role-specific fields a view or plan lists for a
// node, by its descriptions (in a plan, the old and the new one): the
// remote-only fields (addresses, port, login account, sshd config) when one
// has the remote role, and Host keys then too or when one has host keys.
// A listed field is (none) for a description without it.
type listedFields struct{ remote, hostKeys bool }

// with adds a description with roles and host keys.
func (listed listedFields) with(roles, hostKeys []string) listedFields {
	listed.remote = listed.remote || hasRemote(roles)
	listed.hostKeys = listed.hostKeys || listed.remote || len(hostKeys) > 0
	return listed
}

// noRosterSteps are the next steps on a node without an accepted roster,
// the same wherever that state stops a command, followed by more.
func noRosterSteps(more ...string) []string {
	return append([]string{
		"to start a fleet, here: ssh-keyflow fleet init --login-account <name>",
		"or, to join a fleet, on its admin node: ssh-keyflow fleet approve",
		"then, here: ssh-keyflow fleet join <host[:port]> (or ssh-keyflow fleet accept <dir>)",
	}, more...)
}

// noNodeStep is the next step on a machine without a node description.
const noNodeStep = "ssh-keyflow node set --name <name> --roles <roles>"

// effectivePort is port, or the default SSH port when it is zero.
func effectivePort(port int) int {
	if port == 0 {
		return roster.DefaultPort
	}
	return port
}

// hasRemote reports whether roles include the remote role.
func hasRemote(roles []string) bool { return slices.Contains(roles, roster.RoleRemote) }

func yesNo(value bool, yes, no string) string {
	if value {
		return yes
	}
	return no
}
