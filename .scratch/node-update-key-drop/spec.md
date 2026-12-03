# node update drops client keys after the first

Status: ready-for-human
Base: `main` at `6974bff`. Present since v0.17.0, which added `node update`.

## Background (2026-12-02)

Found in the spec review of `.scratch/output-readability`. If the saved node
description has two or more client keys, any `node update` that keeps the
client role and omits `--key` keeps only the first one, even
`node update --port 2200`. Typing `yes` saves the shorter list. The contract
says fields not given are kept (`docs/application-contract.md:152`).

The plan shows the loss (`main, backup -> main`), but it is easy to miss when
the user asked only for a port change. Keys are stored in ID order, so the
key that stays is the one with the lowest ID, not one the user chose. Key
files are not deleted.

Effects of a dropped key:

- On this node, the next `fleet apply` leaves it out of the SSH config
  (`internal/app/apply.go:230-246`). If the roster lists the dropped key but
  not the remaining one, `fleet apply` fails. Read in the code, not run.
- If the shorter list reaches the roster and other nodes apply it, their
  fleet-managed entries stop accepting the key.

## Cause and reach

- `internal/app/node_update.go:61-62` copies only `ClientKeyIDs[0]` into the
  request, which has one `Key`. `internal/app/node.go:158` writes back a list
  holding only that key.
- The state format allows up to 16 client keys
  (`internal/state/state.go:441`), but the CLI only ever saves one. The bug
  needs a state file edited by hand or written by another tool.

## Reproduction (review of `bbc46f4`)

A throwaway test called `app.UpdateNode` on a client+remote node with two
saved keys, answered yes and reloaded the state:

- `--port 2200`, `--name <current name>` and `--roles client` each saved only
  the lowest-ID key. The unchanged name still showed a plan and asked.
- `--key <name>` saved only the named key. That key was also the
  lowest-ID key in the runs; `internal/app/node_update.go:87-88` shows that the named key
  is the one used.
- `--roles remote` saved none, as intended.
- `--port` with the lowest-ID key's `.pub` missing failed and saved nothing.
  With the other key's `.pub` missing, it succeeded and dropped that key.

## Decisions from the user (2026-12-02)

1. `--key <name>` replaces the whole list when several keys are saved, as
   today and as `--roles` and `--addresses` do.
2. If a saved key that would be kept is unusable, the update fails without
   saving, as `rosterNode` and `node show` do: every kept key is checked. An
   update that used to succeed by dropping a broken key will fail;
   `--key <good key>` is the way out.

## Acceptance criteria

1. Without `--key`, an update that keeps the client role keeps all saved
   client keys in order, and the plan shows no key change.
2. `--name <current name>`, with unchanged host keys on a remote node, is no
   change: exit 0 without asking.
3. Removing `client` still removes all client keys; removing `remote` keeps
   them all.
4. `--key <name>` saves only the named key, including when it is already
   saved; if it is the only saved key, the key list does not change. Without `--key`, an
   unusable saved key that would be kept makes the update fail and save
   nothing. With `--key <good key>`, unusable keys that are being replaced do
   not block it. Removing `client` keeps no keys, so unusable keys do not
   block it either. Unusable means failing the checks `node update` runs on
   its key today: `usableKey`, then reading and parsing the `.pub` file.
5. A test with one saved key covers `--key` naming it. Tests with two cover `--port`, no change, removing each role,
   `--key` naming a key that does not have the lowest ID, an unusable first
   and second key (in ID order), `--key <good key>` and removing `client`
   while another saved key is unusable, and `--dry-run`. They check the saved state
   after yes, not only the plan.
6. The contract (Japanese authoritative, then en and zh-CN) and affected
   guides say how `--key` and several saved keys work, and
   `scripts/check_docs.py` passes.
7. `node set`, JSON output, exit codes other than those decision 2 changes,
   and the state format do not change. `go vet ./...` and `go test ./...`
   pass.

## Release

PATCH in 0.x: a compatible fix. The notes name the change in decision 2. The
fix shipped in v0.18.0 (2026-12-03) together with PR #85, which makes that
release a MINOR.

## Dependencies

01 decide (done) → 02 fix. 02 also waits for `implement/output-readability`
(`.scratch/output-readability`) to merge.
