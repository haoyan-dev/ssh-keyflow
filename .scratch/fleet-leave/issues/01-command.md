Status: ready-for-agent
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
