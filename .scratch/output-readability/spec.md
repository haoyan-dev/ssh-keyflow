# Output readability: polish the human-readable output

Status: ready-for-human
Branch: `feat/output-formatter` from `104762e` (PR #74) for ticket 02,
merged in PR #75 as `d50a599`; 03-07 on `implement/output-readability`
from `3163d36`, merged in PR #85 as `274cb31`
Target release: ticket 02 (the formatter and the contract statement) is
released in v0.17.0; 03-07 in v0.18.0 (2026-12-03). Since v0.17.0 the contract
promises no text output beyond `--version` and `keys public`, so the new
layout is a compatible change; the release notes call it out and point
scripts to `--json` output (see "Release-note entry" below).

## Background (2026-12-02)

While setting up a two-node fleet, the user found the text output hard
to read and asked to polish it for readability. Examples seen in this
session:

- `fleet show` prints the fleet header (fleet ID, root fingerprint,
  version, SHA-256, account) as a flat list, then each node as
  `<name> <node-id>, roles <roles>` with keys indented below. It does not
  mark which entry is this node, and does not show which nodes become
  `ssh <name>` aliases after `fleet apply` (the remotes), which was the
  user's first question.
- `node show` and `fleet show` show a client-only node without saying
  that it cannot be connected to; the missing `remote` role was only
  found by reading the roles.
- Refusals and guidance are long single lines joined by semicolons, for
  example the "already pins fleet" refusal of `fleet join`
  (`internal/app/join.go:347`), which lists four commands in one line.
- The `node set` plan says `Replace this machine's node description …
  (was "<name>", roles …)` and then prints only the new values, so the
  user cannot see what changes (`node update`, in
  `.scratch/node-set-update`, adds an old → new plan for its own use).

## Contract constraints

- JSON output (`keys list --json`, `node show --json`,
  `fleet show --json`) is part of the public contract and is out of
  scope; it must not change.
- Some text is also specified by the contract, for example the
  `Publish URL:` line of `fleet show` and the `keys list` table
  (`docs/application-contract.md`). Changing those lines is a contract
  change that must be assessed under the versioning policy.
- Warnings and notices go to stderr; that split stays.

## Decisions from the user (2026-12-02)

- **Scope: all four areas.** `fleet show` and `node show`; the plans of
  every state-changing command; refusals and guidance messages; and
  `keys list`.
- **Style: sections and tables.** Titled sections with aligned
  `Label  value` lines, node and key lists as aligned tables, `*`
  marking this node, and an "SSH aliases on this node" section in
  `fleet show`. Plain ASCII.
- **No colour.** Layout alone carries the structure.
- **Text output is for people.** The contract states that scripts rely
  only on `--json` output, exit codes and `keys public`; the text of
  other output may change in a MINOR release, called out in the release
  notes. The contract's wording about the `Publish URL:` line and the
  `keys list` table is relaxed to describe content, not exact form.

## Style rules (defaults made in this spec)

- **Full values.** Fingerprints, fleet IDs, node IDs and key IDs are
  never shortened: users compare them before typing `yes`.
- **Sections.** A title line at column 0, then content indented by two
  spaces, with one blank line between sections. `Label  value` lines in a
  section align their values on the longest label.
- **Tables.** A header row in capitals, columns separated by at least
  two spaces and aligned by character count; `*` in a leading marker
  column marks this node. An empty table prints `(none)`.
- **`fleet show`.** Sections: Fleet (ID, version, age, SHA-256, login
  account, publish URL), Roots, Nodes (NAME, ROLES, ADDRESSES, and the
  node ID on a second line or column), then "SSH aliases on this node
  (after fleet apply)" with `ssh <name>  -> <user>@<host>:<port>` per
  other remote, or a line saying there are none and why (no other
  remote, or this node lacks the client role). Keys follow per node.
- **`node show`.** Sections for the description and each role; a node
  without the remote role says other nodes cannot connect to it and
  names `node update --roles … --addresses …`.
- **Plans.** A one-line summary, then sections; a replacement shows
  each changed field as `old -> new` (changed keys as an `old` and a
  `new` list, one key per line) and unchanged fields once. The
  "Only … changes" line and the `Type yes …` prompt come last.
- **Refusals and guidance.** The first line is the reason. Next steps
  follow under `Next:` as numbered lines, one command each; a short
  alternative may follow it in parentheses. Exit codes do not change.
- **Unchanged.** JSON output byte for byte, exit codes, the stderr /
  stdout split, `--version` output, `keys public`, and the confirmation
  word `yes`.
- **Guides.** Sample outputs in the guides (ja, en, zh-CN) are updated
  in the same change.

## Acceptance criteria

1. Every command in scope follows the style rules above, through one
   shared formatter: sections, aligned label/value lines, tables, and
   full (never shortened) values.
2. `fleet show` marks this node with `*`, shows each node's roles and has
   the "SSH aliases on this node" section; `node show` notes when other
   nodes cannot connect to this node.
3. Refusals state the reason first and list the next commands under
   `Next:`, one per line; exit codes are unchanged.
4. Plans show `old -> new` for changed fields, and changed keys as an
   `old` and a `new` list with one key per line; the closing line and the
   `yes` prompt come last.
5. JSON output, exit codes, the stdout/stderr split, `--version` output,
   `keys public` and the confirmation word `yes` are unchanged; tests pin
   the new text output.
6. The contract states that text output is for people (scripts rely on
   `--json` output, exit codes, `--version` output and `keys public`);
   guides (ja, en, zh-CN) show the new output; `go vet ./...`,
   `go test ./...` and the docs checks pass.

## Dependencies

01 triage → 02 formatter and contract → 03 show, 04 plans, 05 refusals,
06 keys list → 07 docs. Tickets 03-07 start after the node update,
fleet join update and fleet serve work merges into `main`, because those
add output that these tickets convert.

## Related

- `.scratch/node-set-update`, `.scratch/fleet-rejoin`,
  `.scratch/fleet-pull`: in progress on parallel branches and add new
  output; this ticket should follow them to avoid conflicts.

## Decisions made while implementing (2026-12-02)

- **Package.** `internal/textout`. Callers build lines with `Fields`,
  `Table`, `MarkedTable` or `Rows` and place them in `Section`s rendered
  by `Sections`; `Change` renders `old -> new` for plans and
  `ChangedList` a changed key list, one key per line; `Guidance`
  renders a refusal or notice. Results are strings, written by the
  caller.
- **Refusals (ticket 05).** Errors returned to `internal/cli` are
  printed with `Fprintln`, so ticket 05 uses `GuidanceError`, which is
  `Guidance` without the final newline, wrapped in the command's failure
  type to keep the exit code. `Guidance` is for text written directly.
- **Width.** Alignment uses display width from `golang.org/x/text/width`
  (v0.44.0, already required by x/crypto): East Asian Wide and Fullwidth
  count 2, combining marks (Mn, Me) count 0, everything else 1.
  Ambiguous-width characters count 1.
- **Escaping.** Control (Cc), format (Cf, including bidi overrides and
  zero-width joiners), private-use, surrogate, line and paragraph
  separator code points and invalid UTF-8 are written as Go escapes
  (`\t`, `\x1b`, `\u202e`, `\xff`) before measuring, in every value,
  title, reason and step. Backslashes are not escaped, so Windows paths
  stay readable; escaping twice changes nothing.
- **Labels without colons.** `Fields` prints `Label  value`, as in the
  style rules; an empty value prints `(none)` (coordinator decision).
- **Headers.** `Table` upper-cases the header with `strings.ToUpper`,
  so callers pass `Name` or `NAME` alike. The marker column has a blank
  header and is separated by the usual two spaces (`*  alpha`).
- **Empty tables and rows.** An empty table is just `(none)`, without a
  header. `Rows` (aligned rows without a header, for the SSH alias
  lines) returns nothing for no rows, so the caller writes why there are
  none. Rows may have more cells than the header; extra cells get their
  own columns.
- **Trailing spaces.** The formatter never adds trailing spaces:
  padding is written only before a following non-empty cell, and a
  `Sections` line that is empty or only whitespace prints as an empty
  line. A value's own trailing spaces are kept, not trimmed.
- **Guidance numbers.** Steps are numbered from 1 and right-aligned when
  there are ten or more; with no steps, only the reason line is printed.
- **Contract wording.** The statement is a separate paragraph in the CLI
  section marked "v0.17.0以降": scripts rely only on `--json` output,
  exit codes, `--version` output and `keys public`; the wording and
  layout of other text may change in a MINOR release. Exact English
  strings the contract pinned (`Publish URL:`, the `fleet join` /
  `fleet sync` "Run fleet apply ..." line, `(no line ending)`,
  "requires review") now describe content.
- **Recheck the version.** v0.17.0 assumes this work ships in the next
  MINOR. If the parallel branches (node update, fleet rejoin, fleet
  serve) ship in a separate release first, update the "v0.17.0以降" /
  "v0.17.0 and later" / "v0.17.0 起" markers during release preparation.

## Release-note entry (for the next release preparation)

Copy into the next release's notes under "Changes":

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
  `Next:` steps. A joining node on v0.17.1 or earlier prints the reason and the
  `Next:` steps over several lines, with "; nothing was changed" after the
  last step.

## Comments

- 2026-12-02: PR #74 review. `--version` output joins the script-facing
  list: the contract pins `SSH KeyFlow <version>` and the release audit
  and CI parse it (decided while implementing ticket 02, PR #75). The
  acceptance criteria lost in the triage edit are restored. Scope of
  `--help`/usage text is decided in tickets 03-05.
- 2026-12-03: final rechecks of PR #85. The standards recheck of `c4326b2`
  found nothing to fix. The spec recheck of `c4326b2` found nothing to fix;
  it ran builds of `c4326b2` and `main` (`73cae24`) on copies of an
  unfinished-init home and a member home (Windows amd64). Exit codes matched
  for all 27 command and home pairs; stdout of `--json`, `--version` and
  `keys public` was byte-identical. An earlier comparison of `09f5de2` with
  `73cae24` covered 150 command and state pairs on six homes and found no
  difference in exit codes or in which streams had output. Follow-ups left:
  uneven `here:` prefixes, `1 days` in `roster.AgeWarning`, `rerun fleet
  init` without `ssh-keyflow` in `createRoot`, and no exact-text test for
  the step at `coadmin.go:91`.
