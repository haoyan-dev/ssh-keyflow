package textout

import "testing"

func TestPlan(t *testing.T) {
	got := Plan("Update this machine's node description node-1 (\"alpha\")",
		[]Section{{Title: "Node", Lines: Fields(
			Field{"Name", Change("alpha", "beta")},
			Field{"Roles", Change("client", "client")},
		)}},
		"Only state.json changes; no SSH file is written.",
	)
	want := lines(
		"Update this machine's node description node-1 (\"alpha\")",
		"",
		"Node",
		"  Name   alpha -> beta",
		"  Roles  client",
		"",
		"Only state.json changes; no SSH file is written.",
	)
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPlanWithoutSectionsOrClosing(t *testing.T) {
	if got, want := Plan("Nothing to do.", nil), "Nothing to do.\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got := Plan("Summary", nil, "", "first", "  ", "second")
	if want := lines("Summary", "", "first", "second"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = Plan("Summary", []Section{{Title: "Only", Lines: []string{"line"}}}, "")
	if want := lines("Summary", "", "Only", "  line"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestPlanEscapes(t *testing.T) {
	got := Plan("Leave fleet \x1b[2J", nil, "note "+string(rune(0x202e)))
	if want := lines(`Leave fleet \x1b[2J`, "", `note `+`\`+"u202e"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestChangedList(t *testing.T) {
	equal(t, "ChangedList", Fields(append([]Field{{"Name", "desk"}}, ChangedList("Client keys", []string{"a", "b"}, []string{"c", "d\x1b"})...)...), []string{
		"Name         desk",
		"Client keys  old  a",
		"                  b",
		"             new  c",
		`                  d\x1b`,
	})
	equal(t, "ChangedList from none", Fields(ChangedList("Keys", nil, []string{"a"})...), []string{"Keys  old  (none)", "      new  a"})
	equal(t, "ChangedList to none", Fields(ChangedList("Keys", []string{"a"}, nil)...), []string{"Keys  old  a", "      new  (none)"})
}
