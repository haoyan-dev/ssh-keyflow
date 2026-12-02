# Output readability: polish the human-readable output

Status: needs-triage
Branch: not started
Target release: undecided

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

## Open questions

- Scope: which commands first? Candidates: `fleet show`, `node show`,
  the plans of state-changing commands (`node set`, `fleet add`,
  `fleet accept`, `fleet apply`), refusals and guidance messages, and
  `keys list`.
- Style: aligned `Label: value` sections, tables for node lists, a
  "This node" marker, and an "SSH aliases" or "Can connect to" summary?
- Errors: split refusals into a one-line reason plus numbered next steps?
- Colour or symbols: none (current), or colour only on a terminal with
  `NO_COLOR` respected?
- Is the text output of `show`/`list` commands a stable contract that
  scripts may parse, or only the JSON? This decides whether the change
  is compatible.
- Do the guides' sample outputs (ja, en, zh-CN) need updating in the
  same change?

## Acceptance criteria (draft)

1. The chosen commands follow one documented output style.
2. `fleet show` makes this node, each node's roles, and the resulting
   `ssh <name>` aliases visible at a glance.
3. Refusals state the reason first and list the next commands on
   separate lines.
4. JSON output is byte-for-byte unchanged; contract-specified text lines
   are kept or changed with a recorded compatibility decision.
5. Tests pin the new output; guides and the contract are updated.

## Related

- `.scratch/node-set-update`, `.scratch/fleet-rejoin`,
  `.scratch/fleet-pull`: in progress on parallel branches and add new
  output; this ticket should follow them to avoid conflicts.

## Comments
