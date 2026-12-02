package app

import (
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/textout"
)

// Plans of state-changing commands (output-readability ticket 04): a
// one-line summary, then sections, then the closing lines; the caller prints
// the "Type yes" prompt last. A replacement shows each changed field as
// old -> new and unchanged fields once. Values are never shortened.

// planText is a plan before it is rendered.
type planText struct {
	summary  string
	sections []textout.Section
	closing  []string
}

func (plan planText) write(output io.Writer) error {
	_, err := io.WriteString(output, textout.Plan(plan.summary, plan.sections, plan.closing...))
	return err
}

// planField is one labelled field of a plan; a list field has one value per
// item, and no values shows as (none).
type planField struct {
	label  string
	values []string
}

// shownFields lists fields one value per line; the later values of a list
// leave the label blank so they align under the first.
func shownFields(fields []planField) []string {
	var list []textout.Field
	for _, field := range fields {
		list = append(list, field.lines()...)
	}
	return textout.Fields(list...)
}

// lines is the field one value per line; an empty field is one line.
func (field planField) lines() []textout.Field {
	if len(field.values) == 0 {
		return []textout.Field{{Label: field.label}}
	}
	list := make([]textout.Field, len(field.values))
	for index, value := range field.values {
		list[index].Value = value
		if index == 0 {
			list[index].Label = field.label
		}
	}
	return list
}

// changedFields lists the fields of a replacement: a changed field as
// old -> new (a list joined by ", "), an unchanged one as in shownFields.
// Both lists have the same labels in the same order.
func changedFields(before, after []planField) []string {
	var list []textout.Field
	for index, field := range after {
		old := before[index]
		if slices.Equal(old.values, field.values) {
			list = append(list, field.lines()...)
			continue
		}
		list = append(list, textout.Field{Label: field.label, Value: textout.Change(joined(old.values), joined(field.values))})
	}
	return textout.Fields(list...)
}

func joined(values []string) string {
	if len(values) == 0 {
		return textout.None
	}
	return strings.Join(values, ", ")
}

// rosterNodeFields are a roster node's fields in plan order. The ports,
// addresses and login account of a node without the remote role are (none).
func rosterNodeFields(node roster.Node) []planField {
	remote := slices.Contains(node.Roles, roster.RoleRemote)
	var account, port []string
	if remote {
		shown := roster.DefaultPort
		if node.Port != 0 {
			shown = node.Port
		}
		port = []string{fmt.Sprint(shown)}
		account = []string{"(the fleet's common account)"}
	}
	if node.LoginAccount != "" {
		account = []string{node.LoginAccount}
	}
	return []planField{
		{"Name", []string{node.Name}},
		{"ID", []string{node.ID}},
		{"Roles", []string{strings.Join(node.Roles, ",")}},
		{"Addresses", node.Addresses},
		{"Port", port},
		{"Login account", account},
		{"Client keys", keyFingerprints(node.ClientKeys, false)},
		{"Host keys", keyFingerprints(node.HostKeys, true)},
	}
}

// keyFingerprints shows public key lines as type and full fingerprint.
func keyFingerprints(lines []string, host bool) []string {
	var shown []string
	for _, line := range lines {
		if key, err := roster.ParsePublicKey(line, host); err == nil {
			shown = append(shown, key.Type+" "+key.Fingerprint)
		} else {
			shown = append(shown, fmt.Sprintf("unreadable (%v); compare with --json", err))
		}
	}
	return shown
}

// nodeSection shows a roster node under title.
func nodeSection(title string, node roster.Node) textout.Section {
	return textout.Section{Title: title, Lines: shownFields(rosterNodeFields(node))}
}

// replacedNodeSection shows the replacement of a roster node under title.
func replacedNodeSection(title string, before, after roster.Node) textout.Section {
	return textout.Section{Title: title, Lines: changedFields(rosterNodeFields(before), rosterNodeFields(after))}
}

// rosterChangeSections lists how the nodes of next differ from previous, one
// section per added, replaced or removed node; prefix starts each title. The
// caller shows the version and common login account.
func rosterChangeSections(prefix string, previous, next roster.Roster) []textout.Section {
	var sections []textout.Section
	before := map[string]roster.Node{}
	for _, node := range previous.Nodes {
		before[node.ID] = node
	}
	for _, node := range next.Nodes {
		old, found := before[node.ID]
		delete(before, node.ID)
		switch {
		case !found:
			sections = append(sections, nodeSection(prefix+"Adds node "+node.Name, node))
		case !reflect.DeepEqual(old, node):
			sections = append(sections, replacedNodeSection(prefix+"Replaces node "+node.Name, old, node))
		}
	}
	for _, node := range previous.Nodes {
		if _, removed := before[node.ID]; removed {
			sections = append(sections, nodeSection(prefix+"Removes node "+node.Name, node))
		}
	}
	if len(sections) == 0 {
		none := "None; the roster was re-signed."
		if previous.LoginAccount != next.LoginAccount {
			none = "None."
		}
		sections = append(sections, textout.Section{Title: prefix + "Node changes", Lines: []string{none}})
	}
	return sections
}

// lostSections lists the nodes this node's version mine and another admin
// node's version published disagree on, for a supersede on an admin node.
// Without their common version it cannot tell which admin made each change,
// so it lists both sides for the user to redo the lost ones.
func lostSections(mine, published roster.Roster) []textout.Section {
	theirs := map[string]roster.Node{}
	for _, node := range published.Nodes {
		theirs[node.ID] = node
	}
	var sections []textout.Section
	for _, node := range mine.Nodes {
		other, found := theirs[node.ID]
		delete(theirs, node.ID)
		switch {
		case !found:
			sections = append(sections, nodeSection(fmt.Sprintf("Only in this node's version %d: node %s (added here, or removed by the other admin node)", mine.Version, node.Name), node))
		case !reflect.DeepEqual(other, node):
			sections = append(sections, replacedNodeSection(fmt.Sprintf("Changed: node %s (this node's version %d -> version %d)", node.Name, mine.Version, published.Version), node, other))
		}
	}
	for _, node := range published.Nodes {
		if _, missing := theirs[node.ID]; missing {
			sections = append(sections, nodeSection(fmt.Sprintf("Only in version %d: node %s (removed here, or added by the other admin node)", published.Version, node.Name), node))
		}
	}
	if len(sections) == 0 {
		sections = append(sections, textout.Section{Title: fmt.Sprintf("Differences between this node's version %d and version %d", mine.Version, published.Version),
			Lines: []string{"None; no node change is lost."}})
	}
	return sections
}

// rootChangeFields are the pins a root set adds and removes.
func rootChangeFields(change rootChange, skip string) []textout.Field {
	var fields []textout.Field
	for _, key := range change.added {
		if key.Text != skip {
			fields = append(fields, textout.Field{Label: "Pins root", Value: key.Fingerprint + ", listed by the roster"})
		}
	}
	for _, key := range change.removed {
		fields = append(fields, textout.Field{Label: "Unpins root", Value: key.Fingerprint + ", no longer listed by the roster"})
	}
	return fields
}

// retiredKeyNote is the closing line when a root set retires this node's
// signing key.
const retiredKeyNote = "This node's signing key is retired: this node stops signing (run fleet root use with a listed root to sign again)."
