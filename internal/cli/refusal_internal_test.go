package cli

import (
	"errors"
	"fmt"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/textout"
)

// A refusal that the CLI cannot run here (fleet join, a fork found by fleet
// sign) reaches Run through asExecutionError like any refusal: it is an
// execution failure, exit 1, unless it wraps a usage error.
func TestRefusalsAreExecutionErrors(t *testing.T) {
	var failure executionError
	for _, err := range []error{
		textout.Refuse("the joining node pins another fleet (a, not b)", "on the joining node, to join fleet b: ssh-keyflow fleet leave"),
		fmt.Errorf("the roster published at u: %w", textout.Refuse("forked", "download", "ssh-keyflow fleet accept --supersede <dir>")),
		textout.Wrapf("cannot plan: %w; nothing was saved", textout.Refuse("requires review", "ssh-keyflow fleet apply --remove")),
	} {
		if !errors.As(asExecutionError(err), &failure) {
			t.Fatalf("%q is not an execution error", err)
		}
	}
	usage := &textout.Refusal{Reason: "bad", Err: app.ErrInvalidInput}
	if errors.As(asExecutionError(usage), &failure) {
		t.Fatal("a refusal wrapping a usage error became an execution error")
	}
}
