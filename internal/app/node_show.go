package app

import (
	"strconv"
	"strings"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/textout"
)

// NoNodeText is the text view of `node show` before any node description.
var NoNodeText = textout.Guidance("No node description yet.",
	"ssh-keyflow node set --name <name> --roles <roles>")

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
		textout.Field{Label: "Admin node", Value: yesNo(view.IsAdmin, adminYes, "no")},
	)}}

	client := textout.Section{Title: "Client role"}
	if roles[roster.RoleClient] {
		client.Lines = shownFields([]planField{{"Client keys", keyFingerprints(node.ClientKeys, false)}})
	} else {
		client.Lines = []string{"Not set: this node does not connect to other nodes; fleet apply writes no SSH aliases here."}
	}

	remote := textout.Section{Title: "Remote role"}
	if roles[roster.RoleRemote] {
		account := node.LoginAccount
		switch {
		case account != "":
		case view.CommonAccount != "":
			account = view.CommonAccount + " " + commonAccountNote
		default:
			account = commonAccountNote
		}
		remote.Lines = shownFields([]planField{
			{"Addresses", addressValues(node.Addresses)},
			{"Port", []string{strconv.Itoa(effectivePort(node.Port))}},
			{"Login account", []string{account}},
			{"Host keys", keyFingerprints(node.HostKeys, true)},
		})
	} else {
		withRemote, _ := roster.Roles(append(append([]string{}, node.Roles...), roster.RoleRemote))
		remote.Lines = []string{
			"Not set: other nodes cannot connect to this node.",
			"to accept connections: ssh-keyflow node update --roles " + strings.Join(withRemote, ",") + " --addresses <host>",
		}
	}
	return textout.Sections(append(sections, client, remote)...)
}
