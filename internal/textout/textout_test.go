package textout

import (
	"slices"
	"strings"
	"testing"
)

func lines(s ...string) string { return strings.Join(s, "\n") + "\n" }

func TestSections(t *testing.T) {
	got := Sections(
		Section{Title: "Fleet", Lines: Fields(
			Field{"ID", "fleet-1"},
			Field{"Version", "3"},
		)},
		Section{Title: "Empty"},
		Section{Title: "Notes", Lines: []string{"first", "", "second"}},
	)
	want := lines(
		"Fleet",
		"  ID       fleet-1",
		"  Version  3",
		"",
		"Empty",
		"",
		"Notes",
		"  first",
		"",
		"  second",
	)
	if got != want {
		t.Fatalf("Sections:\n%q\nwant\n%q", got, want)
	}
	if got := Sections(); got != "" {
		t.Fatalf("Sections() = %q, want empty", got)
	}
}

func TestFields(t *testing.T) {
	got := Fields(
		Field{"Name", "ノード一"},
		Field{"名前", "alpha"},
		Field{"Publish URL", "https://example.test/fleet/"},
		Field{"Empty", ""},
	)
	want := []string{
		"Name         ノード一",
		"名前           alpha",
		"Publish URL  https://example.test/fleet/",
		"Empty",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Fields:\n%q\nwant\n%q", got, want)
	}
	if got := Fields(); len(got) != 0 {
		t.Fatalf("Fields() = %q, want none", got)
	}
}

func TestTable(t *testing.T) {
	long := "SHA256:" + strings.Repeat("A", 43)
	got := Table([]string{"Name", "Roles", "Fingerprint"},
		[]string{"ノード", "client,remote", long},
		[]string{"b", "client"},
		[]string{"longer-name", "", "x"},
	)
	want := []string{
		"NAME         ROLES          FINGERPRINT",
		"ノード          client,remote  " + long,
		"b            client",
		"longer-name                 x",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Table:\n%q\nwant\n%q", got, want)
	}
}

func TestTableEmpty(t *testing.T) {
	if got := Table([]string{"Name"}); !slices.Equal(got, []string{"(none)"}) {
		t.Fatalf("Table() = %q", got)
	}
	if got := MarkedTable([]string{"Name"}); !slices.Equal(got, []string{"(none)"}) {
		t.Fatalf("MarkedTable() = %q", got)
	}
}

func TestMarkedTable(t *testing.T) {
	got := MarkedTable([]string{"Name", "Node ID"},
		Row{Cells: []string{"alpha", "n-1"}},
		Row{Marked: true, Cells: []string{"β", "n-2"}},
	)
	want := []string{
		"   NAME   NODE ID",
		"   alpha  n-1",
		"*  β      n-2",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("MarkedTable:\n%q\nwant\n%q", got, want)
	}
}

func TestGuidance(t *testing.T) {
	got := Guidance("This node already pins fleet f-1.",
		"ssh-keyflow fleet show",
		"ssh-keyflow fleet leave",
	)
	want := lines(
		"This node already pins fleet f-1.",
		"Next:",
		"  1. ssh-keyflow fleet show",
		"  2. ssh-keyflow fleet leave",
	)
	if got != want {
		t.Fatalf("Guidance:\n%q\nwant\n%q", got, want)
	}
	if got := Guidance("Nothing to do."); got != "Nothing to do.\n" {
		t.Fatalf("Guidance without steps = %q", got)
	}
}

func TestGuidanceAlignsNumbers(t *testing.T) {
	steps := make([]string, 10)
	for i := range steps {
		steps[i] = "step"
	}
	got := strings.Split(Guidance("Reason.", steps...), "\n")
	if got[2] != "   1. step" || got[11] != "  10. step" {
		t.Fatalf("Guidance numbering: %q", got)
	}
}
