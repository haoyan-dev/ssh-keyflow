package app

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/textout"
)

// NoRosterText is the text view of `fleet show` before any roster is accepted.
var NoRosterText = textout.Guidance("No accepted roster yet.",
	"On the admin node: fleet init --login-account <name>",
	"On another node: fleet join <host[:port]> (with fleet approve on the admin node)")

// DescribeRoster is the text view of `fleet show`, with the roster's age at
// now: the fleet, its roots, the nodes with this node marked "*", the SSH
// aliases fleet apply writes on this node, then each node's details.
func DescribeRoster(record FleetRecord, now time.Time) string {
	parsed := record.Parsed
	age := "age unknown"
	if created, err := time.Parse(roster.TimeLayout, parsed.CreatedAt); err == nil {
		age = fmt.Sprintf("%d days old", int(now.Sub(created).Hours()/24))
	}
	fields := []textout.Field{
		{Label: "ID", Value: parsed.FleetID},
		{Label: "Version", Value: strconv.FormatInt(parsed.Version, 10)},
		{Label: "Created", Value: fmt.Sprintf("%s (%s)", parsed.CreatedAt, age)},
		{Label: "SHA-256", Value: record.SHA256},
		{Label: "Login account", Value: parsed.LoginAccount},
	}
	if parsed.Chained() {
		fields = append(fields, textout.Field{Label: "Publish URL", Value: parsed.PublishURL})
	}
	fields = append(fields, textout.Field{Label: "Admin node", Value: yesNo(record.IsAdmin, "yes (this node holds the fleet root key)", "no")})
	roots := []string{}
	for _, root := range record.Roots {
		roots = append(roots, root.Fingerprint)
	}
	if len(roots) == 0 {
		roots = []string{textout.None}
	}
	rows := []textout.Row{}
	for _, node := range parsed.Nodes {
		addresses := "-"
		if len(node.Addresses) > 0 {
			addresses = strings.Join(node.Addresses, ",")
		}
		rows = append(rows, textout.Row{Marked: record.Self != "" && node.ID == record.Self,
			Cells: []string{node.Name, strings.Join(node.Roles, ","), addresses, node.ID}})
	}
	sections := []textout.Section{
		{Title: "Fleet", Lines: textout.Fields(fields...)},
		{Title: "Roots", Lines: roots},
		{Title: fmt.Sprintf("Nodes (%d; * this node)", len(parsed.Nodes)), Lines: textout.MarkedTable([]string{"Name", "Roles", "Addresses", "ID"}, rows...)},
		{Title: "SSH aliases on this node (after fleet apply)", Lines: aliasLines(parsed, record.Self)},
	}
	for _, node := range parsed.Nodes {
		title := "Node " + node.Name
		if record.Self != "" && node.ID == record.Self {
			title += " (this node)"
		}
		sections = append(sections, textout.Section{Title: title, Lines: textout.Fields(rosterNodeFields(parsed, node)...)})
	}
	return textout.Sections(sections...)
}

// aliasLines are the `ssh <name>  -> <user>@<host>:<port>` lines of the SSH
// aliases fleet apply writes on the node self (clientBodies), or one line
// saying why there are none.
func aliasLines(current roster.Roster, self string) []string {
	if self == "" {
		return []string{"None: this machine has no node description, so fleet apply writes no aliases."}
	}
	index := slices.IndexFunc(current.Nodes, func(node roster.Node) bool { return node.ID == self })
	if index < 0 {
		return []string{fmt.Sprintf("None: this node is not in roster version %d, so fleet apply writes no aliases.", current.Version)}
	}
	if !slices.Contains(current.Nodes[index].Roles, roster.RoleClient) {
		return []string{"None: this node lacks the client role, so fleet apply writes no aliases."}
	}
	var rows [][]string
	for _, node := range current.Nodes {
		if node.ID == self || !slices.Contains(node.Roles, roster.RoleRemote) {
			continue
		}
		rows = append(rows, []string{"ssh " + node.Name, "-> " + loginAccount(current, node) + "@" + net.JoinHostPort(node.Addresses[0], strconv.Itoa(effectivePort(node.Port)))})
	}
	if len(rows) == 0 {
		return []string{"None: no other node has the remote role."}
	}
	return textout.Rows(rows...)
}

// rosterNodeFields are a roster node's connection details and keys.
func rosterNodeFields(current roster.Roster, node roster.Node) []textout.Field {
	var fields []textout.Field
	if slices.Contains(node.Roles, roster.RoleRemote) {
		fields = append(fields,
			textout.Field{Label: "Addresses", Value: strings.Join(node.Addresses, ", ")},
			textout.Field{Label: "Port", Value: strconv.Itoa(effectivePort(node.Port))},
			textout.Field{Label: "Login account", Value: loginAccount(current, node)})
	}
	for _, line := range node.ClientKeys {
		fields = append(fields, textout.Field{Label: "Client key", Value: describeKey(line, false)})
	}
	for _, line := range node.HostKeys {
		fields = append(fields, textout.Field{Label: "Host key", Value: describeKey(line, true)})
	}
	if len(fields) == 0 {
		fields = append(fields, textout.Field{Label: "Keys", Value: ""})
	}
	return fields
}

// describeKey is a public key line as "<type> <fingerprint>".
func describeKey(line string, host bool) string {
	key, err := roster.ParsePublicKey(line, host)
	if err != nil {
		return fmt.Sprintf("unreadable (%v); compare with --json", err)
	}
	return key.Type + " " + key.Fingerprint
}

// effectivePort is port, or the default SSH port when it is zero.
func effectivePort(port int) int {
	if port == 0 {
		return roster.DefaultPort
	}
	return port
}

func yesNo(value bool, yes, no string) string {
	if value {
		return yes
	}
	return no
}
