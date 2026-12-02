package app

import (
	"fmt"
	"slices"
	"strings"

	"ssh-keyflow/internal/roster"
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

// addressValues is a node's addresses as one value joined by ", ", or no
// value without addresses.
func addressValues(addresses []string) []string {
	if len(addresses) == 0 {
		return nil
	}
	return []string{strings.Join(addresses, ", ")}
}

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
