Status: ready-for-human
Blocked by: none

# 01: fleet leave command

Spec criteria 1-7. Add `LeaveFleet` in `internal/app` using the existing
`runFleetChange` plan/confirm flow; reuse `planApply` with `Remove: true`
to detect applied files; move root key files before saving state. Wire
`fleet leave [--dry-run] [--abandon-fleet]` in `internal/cli/fleet.go`.
Update the `fleet init` plan text and the `fleet join` refusal. Tests for
admin, member, one-node, multi-node with and without a second root,
applied files, dry run, non-terminal and a failed move.

## Comments

- 2026-12-01: Implemented on `feat/fleet-leave`. `LeaveFleet` and its plan
  are in `internal/app/leave.go` and run through `runFleetChange`; the plan
  runs `planApply` with `Remove: true` and refuses on any file change, then
  applies the orphaning guard. `fleet leave [--dry-run] [--abandon-fleet]` is
  wired in `internal/cli/fleet.go` with the confirmation-terminal rule. The
  `fleet init` plan now says it creates a new fleet and names `fleet join`;
  the `fleet join` refusal names `fleet leave`. Tests:
  `internal/app/leave_test.go` covers a one-node admin (dry run, decline,
  leave, `.bak`, `fleet show`/`node show`, init and join afterwards, a second
  leave with nothing to do), a multi-node admin with and without
  `--abandon-fleet` and with a second root, a member, applied files before
  and after `fleet apply --remove`, a missing terminal, a failed move, a root
  key outside `fleet/`, and init → leave → init with native ssh-keygen.
  `internal/cli/fleet_test.go` covers usage errors (exit 2), no fleet (exit
  0, no storage), no terminal (exit 1) and `--dry-run`. `go vet ./...` and
  `go test ./...` pass on Windows. Decisions made while implementing are in
  the spec under "Decisions made while implementing (2026-12-01)".
- 2026-12-01 (agent): follow-up after the user's answers. Both `fleet init`
  refusals name `fleet leave`; `cli.Options.System` lets CLI tests run the
  apply check on a double, and the leave CLI test uses it; a test pins the
  non-elevated Windows administrator note. `go vet ./...` and
  `go test ./...` pass on Windows at `384a158`.
- 2026-12-01 (agent): review fixes in `69f9aa9`. The `fleet remove`
  reminder also reaches an admin leaving a multi-node fleet (not with
  `--abandon-fleet`) and uses the roster name; a missing key file is
  reported as missing wherever it was; a linked `fleet/` refuses before
  moving; the plan says "No SSH file is written"; a failed save moves the
  keys back (tested through `FailLeaveSave`). The spec's reminder rule is
  updated. `go vet ./...` and `go test ./...` pass on Windows at `69f9aa9`.
  Not tested: a linked `fleet/` (Windows symlinks need privileges).
