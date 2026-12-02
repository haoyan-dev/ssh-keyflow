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

// shownAccount is accountValue for fleet show and node show: an own account
// equal to the common one shows as the common one. Plans use accountValue, so
// that setting or clearing such an own account still shows as a change.
func shownAccount(own, common string) string {
	if own == common {
		own = ""
	}
	return accountValue(own, common)
}

// counted is count with noun, in the plural unless count is 1.
func counted(count int, noun string) string {
	if count != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", count, noun)
}

// listedFields is which role-specific fields a view or plan lists for a
// node, by its descriptions (in a plan, the old and the new one): the
// remote-only fields (addresses, port, login account, sshd config) when one
// has the remote role, Host keys then too or when one has host keys, and
// Client keys when one has the client role or client keys.
// A listed field is (none) for a description without it.
type listedFields struct{ remote, clientKeys, hostKeys bool }

// with adds a description with roles, client keys (or their ids) and host keys.
func (listed listedFields) with(roles, clientKeys, hostKeys []string) listedFields {
	listed.clientKeys = listed.clientKeys || slices.Contains(roles, roster.RoleClient) || len(clientKeys) > 0
	listed.remote = listed.remote || hasRemote(roles)
	listed.hostKeys = listed.hostKeys || listed.remote || len(hostKeys) > 0
	return listed
}

// noRosterSteps are the next steps on a node without an accepted roster for a
// command that works after starting or joining a fleet, then followUp, the
// command to run after that ("" for none).
func noRosterSteps(followUp string) []string {
	steps := joinSteps(followUp)
	steps[0] = "or, " + steps[0]
	return append([]string{"to start a fleet, here: " + fleetInitCommand}, steps...)
}

// joinSteps are noRosterSteps for a command that only makes sense in a fleet
// another node started.
func joinSteps(followUp string) []string {
	steps := []string{
		"to join a fleet, on its admin node: ssh-keyflow fleet approve",
		"then, here: ssh-keyflow fleet join <host[:port]>",
		"or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>",
	}
	if followUp != "" {
		// Says when, so it does not read as part of the last alternative.
		steps = append(steps, "then, once this node has accepted a roster, here: "+followUp)
	}
	return steps
}

// fleetInitCommand starts a fleet, or finishes an unfinished fleet init.
const fleetInitCommand = "ssh-keyflow fleet init --login-account <name>"

// errUnfinishedInit refuses on a node whose fleet init pinned the root key but
// did not sign version 1; such a node cannot join a fleet.
var errUnfinishedInit = textout.Refuse("fleet init is unfinished", finishInitStep)

const finishInitStep = "to sign version 1, here: " + fleetInitCommand

// unfinishedInit reports whether fleet init pinned the root key but did not
// sign version 1.
func unfinishedInit(fleet *state.Fleet) bool { return fleet.IsAdmin() && fleet.Accepted == nil }

// ownEntrySteps bring this node's entry in the roster up to date, then run
// fleet apply; first starts the first step ("then, " after another one). A
// node that signs does so itself, since fleet add refuses its own entry.
func ownEntrySteps(fleet *state.Fleet, first string) []string {
	if fleet.IsAdmin() {
		return []string{
			first + "here: ssh-keyflow fleet sign",
			"then, here: ssh-keyflow fleet apply",
		}
	}
	return []string{
		first + "here: ssh-keyflow node export --out <dir>",
		"then, on the admin node, with a copy of the directory: ssh-keyflow fleet add <dir>",
		"then, on the admin node: ssh-keyflow fleet export --out <dir>",
		"then, here, with a copy of that directory: ssh-keyflow fleet accept <dir>",
		"then, here: ssh-keyflow fleet apply",
	}
}

// noNodeStep is the next step on a machine without a node description.
const noNodeStep = "here: ssh-keyflow node set --name <name> --roles client --key <key> (or, to accept connections too: ssh-keyflow node set --name <name> --roles client,remote --key <key> --addresses <host>)"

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
