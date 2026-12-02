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
var NoRosterText = textout.Guidance(noRosterReason, noRosterSteps("")...)

// UnfinishedInitText is NoRosterText after an unfinished fleet init.
var UnfinishedInitText = textout.Guidance(noRosterReason, finishInitStep)

const noRosterReason = "No accepted roster yet."

// DescribeRoster is the text view of `fleet show`, with the roster's age at
// now: the fleet, its roots, the nodes with this node marked "*", the SSH
// aliases fleet apply writes on this node, then each node's details.
func DescribeRoster(record FleetRecord, now time.Time) string {
	parsed := record.Parsed
	age := "age unknown"
	if created, err := time.Parse(roster.TimeLayout, parsed.CreatedAt); err == nil {
		age = counted(int(now.Sub(created).Hours()/24), "day") + " old"
	}
	fields := []textout.Field{
		{Label: "ID", Value: parsed.FleetID},
		{Label: "Version", Value: strconv.FormatInt(parsed.Version, 10)},
		{Label: "Created", Value: fmt.Sprintf("%s (%s)", parsed.CreatedAt, age)},
		{Label: "SHA-256", Value: record.SHA256},
		{Label: "Common login account", Value: parsed.LoginAccount},
	}
	if parsed.Chained() {
		fields = append(fields, textout.Field{Label: "Publish URL", Value: parsed.PublishURL})
	}
	fields = append(fields, textout.Field{Label: "Admin node", Value: yesNo(record.IsAdmin, adminYes, "no")})
	roots := []string{}
	for _, root := range record.Roots {
		roots = append(roots, root.Fingerprint)
	}
	if len(roots) == 0 {
		roots = []string{textout.None}
	}
	rows := []textout.Row{}
	for _, node := range parsed.Nodes {
		rows = append(rows, textout.Row{Marked: record.Self != "" && node.ID == record.Self,
			Cells: []string{node.Name, strings.Join(node.Roles, ","), joined(node.Addresses), node.ID}})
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
		sections = append(sections, textout.Section{Title: title, Lines: shownFields(rosterNodeFields(parsed, node))})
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
		if node.ID == self || !hasRemote(node.Roles) {
			continue
		}
		rows = append(rows, []string{"ssh " + node.Name, "-> " + loginAccount(current, node) + "@" + net.JoinHostPort(node.Addresses[0], strconv.Itoa(effectivePort(node.Port)))})
	}
	if len(rows) == 0 {
		return []string{"None: no other node has the remote role."}
	}
	return textout.Rows(rows...)
}

// rosterNodeFields are a roster node's connection details and keys, one
// key per line, the role-specific ones as listedFields says.
func rosterNodeFields(current roster.Roster, node roster.Node) []planField {
	var fields []planField
	listed := listedFields{}.with(node.Roles, node.ClientKeys, node.HostKeys)
	if listed.remote {
		fields = append(fields,
			planField{label: "Addresses", values: addressValues(node.Addresses)},
			planField{label: "Port", values: []string{strconv.Itoa(effectivePort(node.Port))}},
			planField{label: "Login account", values: []string{shownAccount(node.LoginAccount, current.LoginAccount)}})
	}
	if listed.clientKeys {
		fields = append(fields, planField{label: "Client keys", values: keyFingerprints(node.ClientKeys, false)})
	}
	if listed.hostKeys {
		fields = append(fields, planField{label: "Host keys", values: keyFingerprints(node.HostKeys, true)})
	}
	return fields
}
