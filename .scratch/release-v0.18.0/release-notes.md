# SSH KeyFlow v0.18.0

This release makes the text output easier to read: titled sections, aligned
tables, and numbered `Next:` steps when a command is refused. It also fixes
`node update`, which could drop client keys.

## Changes since v0.17.1

- **Text output has a new layout.** `fleet show`, `node show`,
  `keys list`, every plan shown before `yes` or with `--dry-run`
  (including `fleet apply` and `fleet leave`), and refusals with next
  steps now use:
  - titled sections with aligned `Label  value` lines, and full
    fingerprints and IDs;
  - tables with a header row, and `(none)` for an empty table or value;
  - in `fleet show`, `*` marking this node and an "SSH aliases on this
    node (after fleet apply)" section listing each `ssh <name>` and its
    target, or why there are none;
  - in `fleet show` and `node show`, an `Admin node` line
    (`yes (this node holds the fleet root key)` or `no`); in `node show`,
    the fleet's common login account by name, and a note when other nodes
    cannot connect to this node;
  - `node export` and `fleet join` show the node description in the
    same sections as the plans, and on a node in a fleet `node update`
    ends with `Next:` steps for sending a saved change to the roster;
  - when there is no fleet or no node description, `fleet show` and
    `node show` say so and name the command to run next;
  - `old -> new` for each changed field in a plan, except that changed
    client or host keys are an `old` and a `new` list, one key per line;
  - for a node without the remote role, plans and the node details in
    views leave out addresses, port, login account and sshd config, and
    host keys unless it has some; client keys are left out for a node
    without the client role unless it has some. A plan that adds or drops
    a role still lists that role's fields. The Nodes table of `fleet show`
    keeps its ADDRESSES column, with `(none)` for a client-only node;
  - in `fleet show`, the fleet's account is labelled
    `Common login account`; `fleet show` and `node show` show a node's own
    account as the common one when the two are equal;
  - `keys list` prints a "Key pairs" table and, only when there are any,
    an "Unfinished creations" table whose title names
    `ssh-keyflow resume --id <id>`;
  - more refusals end with `Next:` steps, such as those for a missing
    terminal (`fleet join`, `fleet approve`, `resume` and the `keys`
    commands that change something), no sshd host key found, an ambiguous key
    name, and a private key given as a public key; steps for a machine
    without a fleet depend on the command, so a command that cannot start
    a fleet lists only the steps that fit it;
  - refusals give the reason on the first line, then numbered steps under
    `Next:`, one command each.

  This is not a breaking change: since v0.17.0 the contract promises only
  `--json` output, exit codes, `--version` output and `keys public` to
  scripts, and these, the stdout/stderr split and the confirmation word
  `yes` are unchanged. Scripts that still parse other text should switch
  to `--json` output and exit codes.
- **`fleet join` refusals from the admin node** now arrive with their
  `Next:` steps. A joining node on v0.17.0 or v0.17.1 prints the reason and the
  `Next:` steps over several lines, with "; nothing was changed" after the
  last step.
- **`node update` hints.** On a node that does not sign, they now continue
  through `fleet export`, `fleet accept` (or `fleet sync`) and `fleet apply`.
  After an unfinished `fleet init`, they name only the command that finishes
  it.
- **`node update` keeps every saved client key.** In v0.17.0 and v0.17.1, an
  update that kept the `client` role and had no `--key` kept only the saved
  key with the lowest ID. The plan showed the loss, and no key file was
  deleted. The CLI only ever saves one client key, so this needs a state file
  edited by hand or written by another tool. Now:
  - without `--key`, all saved keys are kept in order;
  - if a key that would be kept is unusable, the update exits 1 and saves
    nothing. Before, an unusable key other than the lowest-ID one was dropped
    without an error. Restore the key's files, or name another usable managed
    key with `--key`;
  - `--key` still replaces all saved keys, and removing the `client` role
    still removes them all. Keys being dropped are not checked.

## Compatibility and migration

- No breaking change. Commands, flags, `--json` output, `--version`,
  `keys public`, the word `yes`, configuration, the state schema (v4), the
  roster format, the installers and the distribution formats are unchanged
  from v0.17.1. Exit codes are unchanged except for the `node update` fix.
- **Scripts:** text other than `--version` and `keys public` has changed.
  Use `--json` output and exit codes instead of parsing it.
- **Upgrading:** no migration step. If an earlier `node update` dropped
  client keys, this release does not bring them back, and `--key` saves only
  one key. Check with `ssh-keyflow node show`.
- **Downgrading:** v0.17.1 reads the same state. It brings back the old
  layout and the key loss.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from
`main`, or download the archive for your OS/CPU and `SHA256SUMS` from this
release. Verify the checksum before extraction and keep
`THIRD_PARTY_NOTICES.txt`. OpenSSH (`ssh` and `ssh-keygen`) is required,
version 8.4 or later for the fleet commands that sign or verify; end users do
not need Go. The installers are unchanged since v0.16.0, and installer
checksum signing remains deferred.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `b79b8bc8a0b6993b325d3848bc086c083353285d`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

Reviewers compared builds of the new output with `main` before it on
temporary homes on Windows amd64. A real terminal, two separate machines, a
real `fleet sync` download and `fleet apply` writing files through the new
binary were not part of that. The fix was tested through the app code with
two saved keys. CI runs the tests on Linux, macOS and Windows, and the
release workflow's smoke test runs each published archive on its own OS and
CPU.
