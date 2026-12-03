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
	// list is set for keys: a change shows one value per line on each side.
	list bool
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
// old -> new, or for a list one value per line on each side, and an unchanged
// one as in shownFields.
// Both lists have the same labels in the same order.
func changedFields(before, after []planField) []string {
	var list []textout.Field
	for index, field := range after {
		old := before[index]
		if slices.Equal(old.values, field.values) {
			list = append(list, field.lines()...)
			continue
		}
		if field.list {
			list = append(list, textout.ChangedList(field.label, old.values, field.values)...)
			continue
		}
		list = append(list, textout.Field{Label: field.label, Value: textout.Change(joined(old.values), joined(field.values))})
	}
	return textout.Fields(list...)
}

// planNodeFields are a roster node's fields in plan order, the
// role-specific ones as listed says; common is the roster's common login
// account ("" when not known).
func planNodeFields(node roster.Node, listed listedFields, common string) []planField {
	fields := []planField{
		{label: "Name", values: []string{node.Name}},
		{label: "ID", values: []string{node.ID}},
		{label: "Roles", values: []string{strings.Join(node.Roles, ",")}},
	}
	if listed.remote {
		var account, port []string
		if hasRemote(node.Roles) {
			port = []string{fmt.Sprint(effectivePort(node.Port))}
			account = []string{accountValue(node.LoginAccount, common)}
		} else if node.LoginAccount != "" {
			account = []string{node.LoginAccount}
		}
		fields = append(fields, planField{label: "Addresses", values: addressValues(node.Addresses)}, planField{label: "Port", values: port}, planField{label: "Login account", values: account})
	}
	if listed.clientKeys {
		fields = append(fields, planField{label: "Client keys", values: keyFingerprints(node.ClientKeys, false), list: true})
	}
	if listed.hostKeys {
		fields = append(fields, planField{label: "Host keys", values: keyFingerprints(node.HostKeys, true), list: true})
	}
	return fields
}

// nodeSection shows a roster node with common login account common under
// title.
func nodeSection(title string, node roster.Node, common string) textout.Section {
	listed := listedFields{}.with(node.Roles, node.ClientKeys, node.HostKeys)
	return textout.Section{Title: title, Lines: shownFields(planNodeFields(node, listed, common))}
}

// replacedNodeSection shows the replacement of a roster node under title;
// each side shows its roster's common login account.
func replacedNodeSection(title string, before, after roster.Node, commonBefore, commonAfter string) textout.Section {
	listed := listedFields{}.with(before.Roles, before.ClientKeys, before.HostKeys).with(after.Roles, after.ClientKeys, after.HostKeys)
	return textout.Section{Title: title, Lines: changedFields(planNodeFields(before, listed, commonBefore), planNodeFields(after, listed, commonAfter))}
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
			sections = append(sections, nodeSection(prefix+"Adds node "+node.Name, node, next.LoginAccount))
		case !reflect.DeepEqual(old, node):
			sections = append(sections, replacedNodeSection(prefix+"Replaces node "+node.Name, old, node, previous.LoginAccount, next.LoginAccount))
		}
	}
	for _, node := range previous.Nodes {
		if _, removed := before[node.ID]; removed {
			sections = append(sections, nodeSection(prefix+"Removes node "+node.Name, node, previous.LoginAccount))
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
// node's version published disagree on, for a supersede on an admin node,
// or one section saying there are none.
func lostSections(mine, published roster.Roster) []textout.Section {
	sections := nodeDifferences(mine, published)
	if len(sections) == 0 {
		sections = append(sections, textout.Section{Title: fmt.Sprintf("Differences between this node's version %d and version %d", mine.Version, published.Version),
			Lines: []string{"None; no node change is lost."}})
	}
	return sections
}

// nodeDifferences lists the nodes the versions mine and published disagree
// on, one section each. Without their common version it cannot tell which
// admin made each change, so it lists both sides for the user to redo the
// lost ones.
func nodeDifferences(mine, published roster.Roster) []textout.Section {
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
			sections = append(sections, nodeSection(fmt.Sprintf("Only in this node's version %d: node %s (added here, or removed by the other admin node)", mine.Version, node.Name), node, mine.LoginAccount))
		case !reflect.DeepEqual(other, node):
			sections = append(sections, replacedNodeSection(fmt.Sprintf("Changed: node %s (this node's version %d -> version %d)", node.Name, mine.Version, published.Version), node, other, mine.LoginAccount, published.LoginAccount))
		}
	}
	for _, node := range published.Nodes {
		if _, missing := theirs[node.ID]; missing {
			sections = append(sections, nodeSection(fmt.Sprintf("Only in version %d: node %s (removed here, or added by the other admin node)", published.Version, node.Name), node, published.LoginAccount))
		}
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
const retiredKeyNote = "This node's signing key is retired: this node stops signing (run ssh-keyflow fleet root use <private-key-file> with a listed root to sign again)."
