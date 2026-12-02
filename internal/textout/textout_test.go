package textout

import (
	"slices"
	"strings"
	"testing"
)

func lines(s ...string) string { return strings.Join(s, "\n") + "\n" }

func equal(t *testing.T, name string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s:\n%q\nwant\n%q", name, got, want)
	}
}

func TestSections(t *testing.T) {
	got := Sections(
		Section{Title: "Fleet", Lines: Fields(
			Field{"ID", "fleet-1"},
			Field{"Version", "3"},
		)},
		Section{Title: "Empty"},
		Section{Title: "Notes", Lines: []string{"first", "", "   ", "second"}},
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

func TestSectionsEscapes(t *testing.T) {
	got := Sections(Section{Title: "A\tB", Lines: []string{"x\x1b[31my"}})
	if want := lines(`A\tB`, `  x\x1b[31my`); got != want {
		t.Fatalf("Sections = %q, want %q", got, want)
	}
}

func TestFields(t *testing.T) {
	equal(t, "Fields", Fields(
		Field{"Name", "ノード一"},
		Field{"名前", "alpha"},
		Field{"Publish URL", "https://example.test/fleet/"},
		Field{"Empty", ""},
	), []string{
		"Name         ノード一",
		"名前         alpha",
		"Publish URL  https://example.test/fleet/",
		"Empty        (none)",
	})
	equal(t, "Fields()", Fields(), []string{})
}

func TestFieldsKeepTrailingSpaces(t *testing.T) {
	equal(t, "Fields", Fields(Field{"A", "v  "}, Field{"Long", "w"}), []string{
		"A     v  ",
		"Long  w",
	})
}

func TestTableAlignsByDisplayWidth(t *testing.T) {
	long := "SHA256:" + strings.Repeat("A", 43)
	equal(t, "Table", Table([]string{"Name", "Roles", "Fingerprint"},
		[]string{"ノード", "client,remote", long},
		[]string{"ｆｕｌｌ", "client"},
		[]string{"cafe\u0301", "", "x"},
		[]string{"longer-name", "", ""},
	), []string{
		"NAME         ROLES          FINGERPRINT",
		"ノード       client,remote  " + long,
		"ｆｕｌｌ     client",
		"café" + strings.Repeat(" ", 7+2+13+2) + "x",
		"longer-name",
	})
}

func TestTableEscapesControlCharacters(t *testing.T) {
	equal(t, "Table", Table([]string{"Name", "Note"},
		[]string{"a\tb", "\x1b[2J"},
		[]string{"ab", "\u202eevil\xff"},
	), []string{
		`NAME  NOTE`,
		`a\tb  \x1b[2J`,
		`ab    \u202eevil\xff`,
	})
}

func TestTableExtraCellsAndTrailingSpaces(t *testing.T) {
	equal(t, "Table", Table([]string{"Name"},
		[]string{"a", "extra", "more  "},
		[]string{"bb"},
	), []string{
		"NAME",
		"a     extra  more  ",
		"bb",
	})
}

func TestTableEmpty(t *testing.T) {
	equal(t, "Table()", Table([]string{"Name"}), []string{"(none)"})
	equal(t, "MarkedTable()", MarkedTable([]string{"Name"}), []string{"(none)"})
}

func TestMarkedTable(t *testing.T) {
	equal(t, "MarkedTable", MarkedTable([]string{"Name", "Node ID"},
		Row{Cells: []string{"alpha", "n-1"}},
		Row{Marked: true, Cells: []string{"β", "n-2"}},
		Row{},
	), []string{
		"   NAME   NODE ID",
		"   alpha  n-1",
		"*  β      n-2",
		"",
	})
}

func TestRows(t *testing.T) {
	equal(t, "Rows", Rows(
		[]string{"ssh beta", "-> admin@beta.example:22"},
		[]string{"ssh 東京", "-> admin@tokyo.example:2222"},
	), []string{
		"ssh beta  -> admin@beta.example:22",
		"ssh 東京  -> admin@tokyo.example:2222",
	})
	equal(t, "Rows()", Rows(), []string{})
}

func TestChange(t *testing.T) {
	for _, c := range []struct{ old, new, want string }{
		{"alpha", "beta", "alpha -> beta"},
		{"same", "same", "same"},
		{"", "x", " -> x"},
		{"a\tb", "a b", `a\tb -> a b`},
	} {
		if got := Change(c.old, c.new); got != c.want {
			t.Errorf("Change(%q, %q) = %q, want %q", c.old, c.new, got, c.want)
		}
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
	if got := Guidance("bad\x1b", "cmd\n"); got != lines(`bad\x1b`, "Next:", `  1. cmd\n`) {
		t.Fatalf("Guidance escaping = %q", got)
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

func TestGuidanceError(t *testing.T) {
	err := GuidanceError("Refused.", "ssh-keyflow fleet show")
	if want := "Refused.\nNext:\n  1. ssh-keyflow fleet show"; err.Error() != want {
		t.Fatalf("GuidanceError = %q, want %q", err.Error(), want)
	}
}

func TestDisplayWidth(t *testing.T) {
	for _, c := range []struct {
		s    string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"ノード", 6},
		{"ｆ", 2},
		{"e\u0301", 1},
		{"한글", 4},
	} {
		if got := displayWidth(c.s); got != c.want {
			t.Errorf("displayWidth(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}
