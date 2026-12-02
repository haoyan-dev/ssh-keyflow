package app

import (
	"ssh-keyflow/internal/state"
	"ssh-keyflow/internal/textout"
)

// DescribeKeys is the text view of `keys list`: the managed key pairs as a
// table, then the unfinished creations when there are any.
func DescribeKeys(document state.State) string {
	keys := make([][]string, 0, len(document.Keys))
	for _, key := range document.Keys {
		keys = append(keys, []string{key.ID, key.Name, key.Fingerprint, key.PublicPath})
	}
	sections := []textout.Section{{Title: "Key pairs", Lines: textout.Table([]string{"ID", "Name", "Fingerprint", "Public path"}, keys...)}}
	if len(document.Creations) > 0 {
		creations := make([][]string, 0, len(document.Creations))
		for _, creation := range document.Creations {
			creations = append(creations, []string{creation.ID, creation.Name, creation.Stage, creation.CreatedAt})
		}
		sections = append(sections, textout.Section{Title: "Unfinished creations (finish one with ssh-keyflow resume --id <id>)",
			Lines: textout.Table([]string{"ID", "Name", "Stage", "Created"}, creations...)})
	}
	return textout.Sections(sections...)
}
