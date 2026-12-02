Status: ready-for-human
Blocked by: none

# 02: node update command

Spec criteria 1-6. In `internal/app`, add `UpdateNode` that loads the
stored node, builds a `NodeRequest` from it (client key by fixed ID),
lays the given fields over it, drops the fields of a dropped role, then
reuses `NodeRequest.Validate`, `plan` and the lock/confirm/save flow of
`SetNode`. Refuse with no description (exit 1, names `node set`); exit 0
without a prompt when nothing changes. Write the old → new plan and the
roster reminder. In `internal/cli/node.go`, wire `node update` with the
`node set` flags, all optional, using `Changed` to detect given flags;
an empty `--name`/`--roles`/`--key`/`--addresses` or no flag is a usage
error. Tests: add remote role, change one address, clear login account /
sshd config / port, drop each role, invalid merges, no description, no
change, `--dry-run`, no terminal, and `node set` unchanged.

## Comments

### 2026-12-02: implemented (commit 2a81c25, branch feat/node-update)

Done:
- `internal/app/node_update.go`: `NodeUpdate` (nil = flag not given),
  `UpdateNode` and `NodeUpdateOptions`. It merges the stored node into a
  `NodeRequest` (client key by fixed ID), drops a dropped role's stored
  fields, lays the given flags over it, then runs `Validate` and `plan`.
  The plan prints changed fields as `old -> new` (host keys by
  fingerprint). An unchanged result prints "The node description is
  unchanged; nothing to save." and exits 0 with no prompt or terminal.
  The save keeps the ID, sets a new `updated_at` and prints the roster
  reminder. With no description it fails and points to `node set`.
- `internal/cli/node.go`: `node update` with the `node set` flags, all
  optional, given = cobra `Changed`. `node set` code is untouched.
- Decisions recorded in the spec under "Decisions made while
  implementing (2026-12-02)".

Tests (`internal/app/node_update_test.go`, `internal/cli/node_update_test.go`):
add the remote role keeping name and key (criterion 1); change addresses
keeping port/account/sshd config, then clear `--login-account ""`,
`--sshd-config ""`, `--port 22` (2); drop `remote` and drop `client` (3);
invalid merges and flag usage errors, state unchanged (3, 5); no
description in app and CLI, also with `--dry-run`, no storage created
(5); unchanged result without a terminal, `--dry-run` writes nothing,
no terminal fails with exit 1 and no output, cancel keeps state (4); CLI
exit codes 0/1/2 with the file tree unchanged; `node --help` lists
`update`. Criterion 6: the existing `node set` tests pass unchanged.

Verified on e64b7d5 (2a81c25 code + e64b7d5 docs), clean tree, Windows 11,
go1.26.2 windows/amd64, Python 3.12.10:
`go vet ./...` passed; `go test -count=1 ./...` all packages ok.

Not tested: a real terminal confirming "yes" through the CLI (the app
tests confirm through the `Confirm` callback); Unix runs (Windows only
here; CI covers other platforms); the platform default `sshd_config` on
a real machine (tests use a fixture directory via `SSHDir`).

### 2026-12-02: review fixes (commit 2fb6147, branch feat/node-update)

Fixes:
- Roster reminder by node type: admin (`fleet sign`, distribute,
  `fleet apply`), fleet member (`fleet approve` + `fleet join <admin>`,
  or `node export` / `fleet add` / distribute), none outside a fleet.
  Recorded as a changed decision in the spec.
- `Terminal bool` / `ErrNoTerminal` replaced by the `RequireTerminal`
  hook; the CLI shares one `errNoConfirmationTerminal` and
  `requireConfirmationTerminal` between `node set`, `node update` and
  the fleet commands.
- A given `--roles` is normalized with `roster.Roles` first, so
  `--roles client,Remote --port 2222` reports the role.
- An unchanged `--dry-run` also prints "Dry run: no changes made."
- Shared with `node.go`: package-level `invalid`, `defaultSSHDConfig`,
  `samePath` (case-insensitive on Windows), `remoteShown` (port and
  account display) and `saveNode`; `errors.New` for fixed messages;
  "... --login-account or --sshd-config".
- Tests: state compared in every refusal subtest; host keys re-read with
  `--name <same>`; `--roles client --addresses x` refused; missing
  `--key` (app and CLI exit 2); mistyped role; unchanged dry run;
  admin and member reminders (real `ssh-keygen`, skipped without it);
  helpers renamed `strPtr` / `listPtr` / `intPtr`.

Verified on efbb6ab (2fb6147 code + efbb6ab docs), clean tree, Windows 11,
go1.26.2 windows/amd64, Python 3.12.10: `go vet ./...` passed;
`go test ./... -count=1` all packages ok (the reminder test ran, not
skipped). Not tested: the same items as above.
- 2026-12-02 (agent): final integrated state on `feat/node-and-join-updates`
  after the final standards and spec reviews. Tested commit
  `2fc5683969f1a3b307c7ea21470751d33954c00f` (Windows 11, go1.26.2):
  `go vet ./...`, `go test ./... -count=1` (8 packages),
  `python scripts/check_docs.py` and `python scripts/test_docs.py` pass.
