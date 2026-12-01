# fleet leave: drop this node's fleet

Status: ready-for-human (merged in PR #59; ships in v0.14.0)
Branch: `feat/fleet-leave` from `origin/main` `efbabc1`
Target release: v0.14.0 (compatible feature in 0.x: MINOR)

## Background (2026-12-01)

A user ran `fleet init` on a machine that was meant to join an existing
fleet. That machine now pins a separate one-node fleet and holds its root
key. Nothing in the CLI undoes this:

- `fleet join` refuses a node that already pins a fleet (`join.go:348`).
- `fleet init` refuses to run again (`fleet.go:496`), and with no fleet in
  state it refuses while `fleet/root_ed25519*` exists (`fleet.go:492`).
- `fleet accept --repin` keeps the fleet id, so it cannot switch fleets.

The only way out today is editing `state.json` by hand.

## Decisions from the user (2026-12-01)

- Command name: `fleet leave`.
- When `fleet apply` output is still present, refuse and point to
  `fleet apply --remove`; leave never writes SSH files.
- Ship it on its own as v0.14.0, before and independently of co-admins
  (`.scratch/fleet-co-admin`).

## Decisions made in this spec (defaults)

- **What it changes.** It removes the `fleet` object from the state (pins,
  accepted roster, `root_key`). `version`, `keys`, `creations` and `node`
  are kept. State stays schema v4. The rolling `state.json.bak` is written
  as for any change.
- **Root key files.** When `root_key` is set, its private and public files
  are moved (rename, same volume) into
  `~/.ssh/ssh-keyflow/fleet/left-<fleet-id>-<UTC time>/`, never deleted,
  and the path is printed. The move happens before the state is saved; if
  it fails, nothing is saved. A key used in place by `fleet root use`
  outside `fleet/` (for example on removable media) is not moved; the
  output names it so the user can secure it.
- **Applied files.** The plan runs the `fleet apply --remove` planner. If
  it would change anything (managed block, `fleet_known_hosts`,
  `fleet_config`, the `Include` lines), leave refuses (exit 1) and names
  `fleet apply --remove`.
- **Orphaning guard.** On an admin node whose accepted roster lists any
  node other than itself and whose root set has no root other than its
  signing root, nobody else could sign the fleet again. Leave refuses
  unless `--abandon-fleet` is given; the plan then says the fleet can no
  longer be signed. A one-node fleet (the mistaken-init case) passes
  without the flag.
- **Member node.** The plan reminds the user that the admin node should
  run `fleet remove <this node>`; leaving does not change the roster.
- **Interaction.** Plan, then `yes` on a real terminal; `--dry-run` plans
  only. With no fleet in state it prints that there is nothing to leave and
  exits 0 without a prompt.
- **Prevention.** The `fleet init` plan states that it creates a new fleet
  and that joining an existing one is `fleet join`. The `fleet join`
  refusal for a node that pins a fleet names `fleet leave`.

## Decisions made while implementing (2026-12-01)

- **Terminal.** `fleet leave` uses the confirmation-terminal rule of
  `fleet accept` and `fleet root use`: the terminal is checked only once a
  prompt is needed. With no fleet it reports and exits 0 without a terminal;
  a refusal (applied files, orphaning guard) is reported with exit 1 before
  the terminal check.
- **Which files move.** A root key file moves when its path is anywhere
  under the app's `fleet/` directory, decided per file. A root key file
  under `fleet/` that no longer exists is named in the plan as already
  missing and skipped, so a node whose key was deleted can still leave.
- **Directory name.** `fleet/left-<fleet-id>-<YYYYMMDDTHHMMSSZ>/`, the same
  UTC format as the state archive (no `:`, valid on Windows). It is created
  exclusively; an existing directory of that name fails the move and nothing
  is saved.
- **Failure handling.** If a move fails, files already moved are moved back
  and the new directory removed. If the state save fails after the moves,
  the files are also moved back; a failure to move back is reported as
  "requires review" with both paths.
- **Applied files.** An error from the `fleet apply --remove` planner (for
  example a hand-edited managed block) is also a refusal, naming
  `fleet apply --remove`. The planner's notes (an unmarked `Include`, or on
  Windows an administrator account without elevation, whose
  `administrators_authorized_keys` is not checked) are printed in the leave
  plan and do not refuse, as `fleet apply --remove` itself reports nothing
  to remove in that case.
- **Orphaning guard.** The root set is the pinned roots in state (pins
  follow the accepted roster). "Another node" is a roster node whose id is
  not this node's id. An admin whose init is unfinished (no accepted roster)
  counts as one-node. An unparsable accepted roster refuses.
- **Roster reminder.** Shown when the accepted roster lists this node and
  another node, with this node's roster name, except with `--abandon-fleet`
  (nobody can sign). A member is told to run `fleet remove` on the admin
  node; an admin on a node that can still sign the fleet. (Revised after
  review, 2026-12-01; originally members only.)
- **Linked directories.** Before moving root key files, leave refuses when
  `fleet/` or any parent is a link or not a directory, the check key
  creation already uses (`plainDirectory`). A home reached through a
  symlink therefore refuses on an admin node with key files to move.

## Answers from the user (2026-12-01)

- A Windows administrator without elevation cannot check
  `administrators_authorized_keys`; leave proceeds with a note. Accepted.
- Both `fleet init` refusals for a node that pins a fleet name
  `fleet leave`.
- CLI tests check applied files on a test double (`cli.Options.System`),
  never on the real machine.

## Objective and scope

In scope: `fleet leave` with `--dry-run` and `--abandon-fleet`, the init
and join wording, tests, ja contract (authoritative) and en / zh-CN
summaries, fleet guide, CLI overview, troubleshooting entry ("I ran fleet
init by mistake"), glossary if a term is added.

Out of scope: telling the admin node or other nodes that this node left,
deleting key files, writing SSH files, a state schema change, any co-admin
behavior.

## Exit codes

0 success, nothing to leave, or a dry run whose plan succeeds; 1 refusal
(including in a dry run), failure, decline or no real terminal; 2 usage.

## Acceptance criteria

1. On a node that pins a fleet with no applied files, `fleet leave` removes
   `fleet` from state after `yes`; `keys`, `node` and `creations` are
   unchanged; `fleet show` then reports no fleet and
   `node show --json` reports `is_admin: false`.
2. On an admin node, the root key files are moved into
   `fleet/left-<fleet-id>-<time>/` and the path is printed; afterwards
   `fleet init` and `fleet join` both get past their "already a fleet" and
   "root key exists" refusals.
3. With applied fleet files present, leave refuses, names
   `fleet apply --remove`, and changes nothing.
4. An admin of a multi-node fleet with a single root is refused without
   `--abandon-fleet` and allowed with it; with a second pinned root it is
   allowed without the flag.
5. `--dry-run` changes nothing; a non-terminal without `--dry-run` is
   refused; a failed move saves nothing and leaves files in place.
6. `fleet init` plan wording and the `fleet join` refusal mention
   `fleet join` and `fleet leave` respectively.
7. Tests pass on Linux, macOS and Windows CI.
8. Docs describe `fleet leave` as unreleased until the v0.14.0
   preparation marks it released.

## Dependencies

01 command → 02 docs.
