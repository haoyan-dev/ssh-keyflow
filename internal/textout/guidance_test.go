package textout

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
)

func TestRefusalRendersGuidanceThenDetail(t *testing.T) {
	err := Refuse("no fleet", "on the admin node: ssh-keyflow fleet init")
	if want := "no fleet\nNext:\n  1. on the admin node: ssh-keyflow fleet init"; err.Error() != want {
		t.Fatalf("Refuse = %q, want %q", err.Error(), want)
	}
	if err := Refuse("Reason."); err.Error() != "Reason." {
		t.Fatalf("a refusal without steps is one line: %q", err.Error())
	}
	detailed := &Refusal{Reason: "forked", Steps: []string{"publish"}, Detail: "Nodes that differ:\n  desk\x1b", Err: io.EOF}
	if want := "forked\nNext:\n  1. publish\nNodes that differ:\n  desk\\x1b"; detailed.Error() != want {
		t.Fatalf("detail = %q, want %q", detailed.Error(), want)
	}
	if !errors.Is(detailed, io.EOF) {
		t.Fatal("a refusal does not unwrap to Err")
	}
}

func TestWrapfKeepsTheReasonOnTheFirstLine(t *testing.T) {
	inner := fmt.Errorf("plan: %w", Refuse("requires review: x belongs to fleet f", "ssh-keyflow fleet apply --remove"))
	err := Wrapf("cannot plan: %w; nothing was saved", inner)
	if want := "cannot plan: plan: requires review: x belongs to fleet f; nothing was saved\nNext:\n  1. ssh-keyflow fleet apply --remove"; err.Error() != want {
		t.Fatalf("Wrapf = %q, want %q", err.Error(), want)
	}
	var refusal *Refusal
	if !errors.As(err, &refusal) || !errors.Is(err, inner) {
		t.Fatal("Wrapf loses the refusal or the wrapped error")
	}
	plain := Wrapf("a: %w; b", io.EOF)
	if plain.Error() != "a: EOF; b" || !errors.Is(plain, io.EOF) || errors.As(plain, &refusal) {
		t.Fatalf("Wrapf without a refusal is not fmt.Errorf: %v", plain)
	}
}

func TestStepsAndParseGuidanceRoundTrip(t *testing.T) {
	err := fmt.Errorf("prefix: %w", Refuse("reason", "one", "two"))
	reason, steps := Steps(err)
	if reason != "prefix: reason" || !reflect.DeepEqual(steps, []string{"one", "two"}) {
		t.Fatalf("Steps = %q %q", reason, steps)
	}
	if reason, steps := Steps(errors.New("first\nsecond")); reason != "first" || steps != nil {
		t.Fatalf("Steps of a plain error = %q %q", reason, steps)
	}
	many := make([]string, 11)
	for i := range many {
		many[i] = fmt.Sprintf("step %d", i)
	}
	for _, text := range []string{GuidanceError("reason", many...).Error(), Guidance("reason", many...)} {
		if reason, steps := ParseGuidance(text); reason != "reason" || !reflect.DeepEqual(steps, many) {
			t.Fatalf("ParseGuidance(%q) = %q %q", text, reason, steps)
		}
	}
	for text, want := range map[string]string{"one line": "one line", "first\nsecond\nthird": "first", "": ""} {
		if reason, steps := ParseGuidance(text); reason != want || steps != nil {
			t.Fatalf("ParseGuidance(%q) = %q %q", text, reason, steps)
		}
	}
	// Lines after the steps that are not numbered are not steps.
	if _, steps := ParseGuidance("r\nNext:\n  1. a\ndetail. x"); !reflect.DeepEqual(steps, []string{"a"}) {
		t.Fatalf("ParseGuidance kept a detail line: %q", steps)
	}
}
