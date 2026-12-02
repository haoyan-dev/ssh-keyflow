package app

import (
	"strconv"
	"strings"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/textout"
)

// NoNodeText is the text view of `node show` before any node description.
var NoNodeText = textout.Guidance("No node description yet.",
	"node set --name <name> --roles <roles>")

// DescribeNode is the text view of `node show`: the description, then a
// section per role. Without the remote role it says that other nodes cannot
// connect to this node and how to add the role.
func DescribeNode(view NodeView) string {
	node := view.Node
	if node == nil {
		return NoNodeText
	}
	roles := map[string]bool{}
	for _, role := range node.Roles {
		roles[role] = true
	}
	sections := []textout.Section{{Title: "Node", Lines: textout.Fields(
		textout.Field{Label: "Name", Value: node.Name},
		textout.Field{Label: "ID", Value: node.ID},
		textout.Field{Label: "Roles", Value: strings.Join(node.Roles, ",")},
		textout.Field{Label: "Admin node", Value: yesNo(view.IsAdmin, "yes (this node holds the fleet root key)", "no")},
	)}}

	client := textout.Section{Title: "Client role"}
	if roles[roster.RoleClient] {
		var fields []textout.Field
		for _, line := range node.ClientKeys {
			fields = append(fields, textout.Field{Label: "Client key", Value: describeKey(line, false)})
		}
		if len(fields) == 0 {
			fields = append(fields, textout.Field{Label: "Client key", Value: ""})
		}
		client.Lines = textout.Fields(fields...)
	} else {
		client.Lines = []string{"Not set: this node does not connect to other nodes; fleet apply writes no SSH aliases here."}
	}

	remote := textout.Section{Title: "Remote role"}
	if roles[roster.RoleRemote] {
		account := node.LoginAccount
		if account == "" {
			account = "(the fleet's common account)"
		}
		fields := []textout.Field{
			{Label: "Addresses", Value: strings.Join(node.Addresses, ", ")},
			{Label: "Port", Value: strconv.Itoa(effectivePort(node.Port))},
			{Label: "Login account", Value: account},
		}
		for _, line := range node.HostKeys {
			fields = append(fields, textout.Field{Label: "Host key", Value: describeKey(line, true)})
		}
		remote.Lines = textout.Fields(fields...)
	} else {
		withRemote, _ := roster.Roles(append(append([]string{}, node.Roles...), roster.RoleRemote))
		remote.Lines = []string{
			"Not set: other nodes cannot connect to this node.",
			"To accept connections: node update --roles " + strings.Join(withRemote, ",") + " --addresses <host>",
		}
	}
	return textout.Sections(append(sections, client, remote)...)
}
