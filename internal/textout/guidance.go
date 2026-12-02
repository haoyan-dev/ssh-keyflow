package textout

import (
	"errors"
	"fmt"
	"strings"
)

// Refusal is a refusal with next steps as an error. Its text is
// GuidanceError(Reason, Steps...), followed by Detail, if any, on further
// lines. Err, if set, is what it wraps for errors.Is and errors.As.
//
// Use it, wrapped in the command's failure type, where a refusal is returned
// rather than written, so wrappers can keep the reason on the first line
// (Wrapf) and the steps can be sent on (Guidance).
type Refusal struct {
	Reason string
	Steps  []string
	Detail string
	Err    error
}

// Refuse returns a Refusal with reason and steps.
func Refuse(reason string, steps ...string) error {
	return &Refusal{Reason: reason, Steps: steps}
}

func (r *Refusal) Error() string {
	text := GuidanceError(r.Reason, r.Steps...).Error()
	if r.Detail == "" {
		return text
	}
	for _, line := range strings.Split(r.Detail, "\n") {
		text += "\n" + escape(line)
	}
	return text
}

func (r *Refusal) Unwrap() error { return r.Err }

// Wrapf is fmt.Errorf for a format whose %w verbs keep a wrapped refusal's
// form. When an error argument holds a Refusal, the formatted text, with
// that argument's first line (its reason and any prefixes wrapped around
// it) in its place, is the new reason, and the refusal's steps and detail
// follow, so a suffix such as "; nothing was saved" stays on the first line.
// Without a Refusal it is fmt.Errorf.
func Wrapf(format string, arguments ...any) error {
	for i, argument := range arguments {
		err, ok := argument.(error)
		var refusal *Refusal
		if !ok || !errors.As(err, &refusal) {
			continue
		}
		reasons := append([]any(nil), arguments...)
		reasons[i], _, _ = strings.Cut(err.Error(), "\n")
		return &Refusal{
			Reason: fmt.Sprintf(strings.ReplaceAll(format, "%w", "%v"), reasons...),
			Steps:  refusal.Steps,
			Detail: refusal.Detail,
			Err:    err,
		}
	}
	return fmt.Errorf(format, arguments...)
}

// Steps returns the reason line and the steps of err when it holds a
// Refusal: the first line of err (with any prefixes wrapped around the
// refusal) and the refusal's steps. Otherwise it is err's first line and
// no steps.
func Steps(err error) (string, []string) {
	reason, _, _ := strings.Cut(err.Error(), "\n")
	var refusal *Refusal
	if errors.As(err, &refusal) {
		return reason, refusal.Steps
	}
	return reason, nil
}

// ParseGuidance splits text rendered by Guidance or GuidanceError into the
// reason and the steps. Text that is not in that form is one reason line:
// its first line, with no steps.
func ParseGuidance(text string) (string, []string) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) < 3 || lines[1] != "Next:" {
		return lines[0], nil
	}
	steps := make([]string, 0, len(lines)-2)
	for _, line := range lines[2:] {
		number, step, ok := strings.Cut(strings.TrimLeft(line, " "), ". ")
		if !ok || number == "" || strings.Trim(number, "0123456789") != "" {
			break
		}
		steps = append(steps, step)
	}
	return lines[0], steps
}
