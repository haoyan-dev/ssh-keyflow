# node update: change some fields of the node description

Status: ready-for-human (PR pending on `feat/node-and-join-updates`)
Branch: `feat/node-update` from `32bc8b5` (PR #74), integrated with
`feat/fleet-rejoin` on `feat/node-and-join-updates`
Target release: next MINOR (compatible feature in 0.x)

## Background (2026-12-02)

`node set` always requires `--name` and `--roles`
(`internal/cli/node.go:49-50`) and replaces the whole node description;
only the node ID is kept. To change one thing on an existing node, such
as adding the `remote` role, adding an address or setting
`--login-account`, the user must retype every other value (name, roles,
`--key`, `--addresses`, `--port`, `--sshd-config`), and any value left
out is silently dropped.

A user changing two joined nodes from `client` to `client,remote` found
this tedious. They expected to edit the existing record.

## Decisions from the user (2026-12-02)

- **New command `node update`.** `node set` is unchanged: it still
  requires `--name` and `--roles` and replaces the whole description.
  `node update` changes only the flags given and keeps every other field.
  Because `node set` keeps its behaviour, this is a compatible feature
  (MINOR in 0.x), not a breaking change.
- **Lists are replaced whole.** `--roles` and `--addresses` keep the
  one-comma-separated-value rule; a given list replaces the stored one,
  an omitted list is kept. There are no add/remove flags.
- **Clearing optional remote fields.** `--login-account ""` returns to
  the fleet's common account, `--sshd-config ""` returns to the
  platform's default, and `--port 22` returns to the default port (as in
  `node set`). No reset flag.

## Decisions made in this spec (defaults)

- **Flags.** `node update` accepts the same flags as `node set`
  (`--name`, `--roles`, `--key`, `--addresses`, `--port`,
  `--login-account`, `--sshd-config`, `--dry-run`), all optional. A flag
  counts as given when it appears on the command line (cobra `Changed`),
  so an empty value can be told apart from an omitted flag. An empty
  value for `--name`, `--roles`, `--key` or `--addresses` is a usage
  error (exit 2), as is giving no flag other than `--dry-run`.
- **No description yet.** `node update` refuses with exit 1 and points
  to `node set`; it never creates a description or a node ID.
- **Merge, then validate.** The stored description is turned into a
  request (the client key by its fixed ID), the given flags are laid over
  it, and the result goes through the same `NodeRequest.Validate` and
  plan as `node set`. Errors from the merged result name the flag that
  is missing.
- **Role changes.** Dropping a role also drops its fields: dropping
  `client` drops the client key; dropping `remote` drops addresses, port,
  login account, sshd config path and host keys. Giving a role-specific
  flag while the resulting roles lack that role is a usage error, as in
  `node set`. Adding `client` without a stored key needs `--key`; adding
  `remote` needs `--addresses` (the merged result is refused otherwise).
- **Host keys.** While the resulting description has the remote role,
  host keys are read from `sshd_config` again on every run, as `node set`
  does, so `node update` with no remote-field change also picks up new
  host keys.
- **Plan.** It shows each changed field as old → new (host keys by
  fingerprint), then "Only state.json changes; no SSH file is written."
  When nothing would change, it prints that the node description is
  unchanged and exits 0 without a prompt or a terminal.
- **Confirmation.** As `node set`: plan, then an exact `yes` on a real
  terminal; `--dry-run` plans only and never initializes storage. The
  saved description keeps its ID and gets a new `updated_at`. State stays
  schema v4.
- **Roster reminder.** After saving, the output says the roster is not
  changed: on the admin node, run `fleet sign`; on another node, run
  `node export` and `fleet add` on the admin node (until
  `.scratch/fleet-rejoin` provides a network path).
- **Out of scope.** `node set` behaviour, `node show` / `node export`
  output, JSON, state schema, and roster format are unchanged.

## Acceptance criteria

1. On a node with a description, `node update --roles client,remote
   --addresses desk.lan` keeps the name and client key, adds the remote
   role and reads host keys; every other field is kept.
2. `node update --login-account ""`, `--sshd-config ""` and `--port 22`
   clear those fields; an omitted flag keeps the stored value.
3. Dropping a role drops its fields; a merged result that is invalid
   (remote without addresses, client without a key, a remote-only flag
   without the remote role) is refused before the prompt and names the
   missing or wrong flag.
4. The plan shows old → new per changed field; an unchanged result exits
   0 without a prompt; `--dry-run` writes nothing.
5. With no description, `node update` exits 1 and points to `node set`;
   with no flag, it is a usage error (exit 2).
6. `node set` behaves exactly as before.
7. The application contract (Japanese authoritative, en and zh-CN
   overviews), CLI and fleet guides (ja, en, zh-CN) and tests are
   updated; `go vet ./...`, `go test ./...` and the docs checks pass.

## Decisions made while implementing (2026-12-02)

- **Stored default sshd config.** `node set` always stores an absolute
  `sshd_config` path, so the default cannot be told apart from an
  explicit path. When merging, a stored path equal to the platform's
  default (`<sshd dir>/sshd_config`, compared case-insensitively on
  Windows) counts as the default (optional file); any other stored path
  stays explicit (the file must exist).
  Without this, a later `node update` would make the default path
  required, and `--sshd-config ""` would be a no-op.
- **Empty remote-only flags without the remote role.** `NodeRequest.Validate`
  cannot see an empty value, so `node update` checks itself: any given
  `--addresses`, `--port`, `--login-account` or `--sshd-config`, even
  `""`, while the result lacks the remote role is a usage error. A given
  `--roles` is normalized first, so a mistyped role is reported as a
  `--roles` error rather than as a missing remote role.
- **Terminal after the plan.** As with `fleet accept`, `node update`
  needs a real terminal only after planning and only when something
  would change (`node set` checks before the plan), through the same
  `RequireTerminal` hook and error message. This is what lets an
  unchanged result exit 0 without a terminal. Without a terminal the
  command prints nothing to stdout and fails with exit 1.
- **Unchanged dry run.** `--dry-run` with no change prints the unchanged
  message and then "Dry run: no changes made.", like every dry run.
- **Arrow in the plan.** The plan writes `old -> new` in ASCII, matching
  the rest of the CLI output, which uses no non-ASCII characters.
- **Roster reminder (changed after review, 2026-12-02).** This replaces
  the spec's "Roster reminder" default above. The first version named
  both paths. The output now names one path, chosen by node type. On an
  admin node (root key held): run `fleet sign`, distribute the new
  roster (`fleet export` / `fleet accept`, or `fleet sync`) and run
  `fleet apply` on the nodes. On a node that pins a fleet without a root
  key: run `fleet approve` on the admin node and `fleet join <admin>`
  here (admin on v0.17.0, from `.scratch/fleet-rejoin`), or run
  `node export`, copy the directory to the admin node, run `fleet add`
  and distribute; other nodes see the change after accepting and
  running `fleet apply`. With no fleet in state there is no reminder.
  Until `feat/fleet-rejoin` was merged, the contract's phase 3 section
  still said `fleet join` refuses a node that already pins a fleet.
  Resolved on `feat/node-and-join-updates` (2026-12-02): with both
  branches merged, the contract, guides and code agree that `fleet join`
  updates the entry of a node that pins the same fleet. The reminder
  now says both nodes need v0.17.0 or later.
- **Separate flow, shared parts.** `UpdateNode` reuses
  `NodeRequest.Validate`, `plan`, the prompt and the locked save, but
  has its own flow instead of calling `SetNode`, because the unchanged
  check and the late terminal check do not fit `SetNode`'s order.
- **Order of usage checks.** Flag-only usage errors (no flag, empty
  values, `--port` out of range) come before state is read, so
  `node update` with no flag is exit 2 even without a description.

## Related

- `.scratch/fleet-rejoin`: getting a changed description into the roster
  without copying files.

## Dependencies

01 triage → 02 command → 03 docs.

## Comments

- 2026-12-02: PR #74 review. The exit code of an invalid merged result
  (2), the terminal check after the plan (as `fleet accept`), the
  reminder wording per node type and the missing tests are settled in
  "Decisions made while implementing" on `feat/node-update`.
