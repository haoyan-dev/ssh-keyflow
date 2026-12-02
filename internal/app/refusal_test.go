package app_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/textout"
)

// assertRefusal checks that err is a refusal (output-readability ticket 05)
// whose text is exactly the reason line and the numbered next steps, and that
// it is not a usage error, so the CLI keeps exit 1 for it.
func assertRefusal(t *testing.T, err error, reason string, steps ...string) {
	t.Helper()
	var refusal *textout.Refusal
	if !errors.As(err, &refusal) || errors.Is(err, app.ErrInvalidInput) {
		t.Fatalf("not a refusal with exit 1: %#v", err)
	}
	if want := textout.GuidanceError(reason, steps...).Error(); err.Error() != want {
		t.Fatalf("refusal:\n%s\nwant\n%s", err, want)
	}
}

// assertRefusalSteps is assertRefusal for a reason that is not known in full:
// it checks the steps and that the reason is one line.
func assertRefusalSteps(t *testing.T, err error, steps ...string) {
	t.Helper()
	var refusal *textout.Refusal
	if !errors.As(err, &refusal) || errors.Is(err, app.ErrInvalidInput) {
		t.Fatalf("not a refusal with exit 1: %#v", err)
	}
	reason, got := textout.ParseGuidance(err.Error())
	if !slices.Equal(got, steps) || !strings.HasPrefix(err.Error(), reason+"\nNext:\n  1. ") {
		t.Fatalf("refusal steps %q, want %q:\n%s", got, steps, err)
	}
}
