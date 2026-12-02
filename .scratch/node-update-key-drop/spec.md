# node update drops client keys after the first

Status: needs-triage
Found: 2026-12-02, in the spec review of output-readability; code confirmed
on `main` at `6974bff`. Present since `node update` was released in v0.17.0.

## Problem

If the saved node description has two or more client keys, any
`node update`, even `node update --port 2200`, keeps only the first one.
Typing `yes` saves the shorter list.

The plan shows the loss (`main, backup -> main`), but it is easy to miss when
the user asked only for a port change. Keys are stored in ID order, so the
key that stays is the one with the lowest ID, not one the user chose.

Key files are not deleted. Only their place in the node description is lost.
If that description then reaches the roster and other nodes apply it, they
stop accepting the dropped keys.

The contract says `node update` keeps every field not given
(`docs/application-contract.md:152`), so this is a contract violation.

## Cause

- `internal/app/node_update.go:61-62` copies only `ClientKeyIDs[0]` into the
  request, which has one `Key`.
- `internal/app/node.go:158` writes back a list holding only that key.

## Reach

The state format allows up to 16 client keys (`internal/state/state.go:441`),
but `node set` and `node update` each write one. The bug needs a state file
edited by hand or written by another tool.

## Acceptance criteria

1. Without `--key`, `node update` keeps all saved client keys in order, and
   the plan shows no key change. An update that changes nothing exits 0
   without asking.
2. Removing the `client` role still removes all client keys.
3. `--key` with several saved keys follows the decision below.
4. Tests cover two saved keys: a `--port` change, a change of nothing,
   removing `client`, and `--key`.
5. `node set`, JSON output, exit codes and the state format do not change.
   `go vet ./...` and `go test ./...` pass.

## Open question

What should `--key <name>` do when several keys are saved? Replacing the
whole list matches `--roles` and `--addresses`, and is the suggested answer.

## Release

Criteria 1 and 2 are a compatible fix (PATCH in 0.x). No release is planned.
