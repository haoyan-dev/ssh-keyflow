# node set: change one field of an existing node description

Status: needs-triage
Branch: not started
Target release: undecided (compatible feature in 0.x: MINOR)

## Background (2026-12-02)

`node set` always requires `--name` and `--roles`
(`internal/cli/node.go:49-50`) and replaces the whole node description;
only the node ID is kept. To change one thing on an existing node, such
as adding the `remote` role, adding an address or setting
`--login-account`, the user must retype every other value (name, roles,
`--key`, `--addresses`, `--port`, `--sshd-config`), and any value left
out is silently dropped.

A user changing two joined nodes from `client` to `client,remote` found
this tedious. They expected `node set` to edit the existing record.

## Goal

On a node that already has a description, `node set` changes only the
fields given and keeps the rest. Creating a description for the first
time works as today.

## Open questions

- Behaviour: make `node set` merge when a description exists, or add a
  separate command (for example `node update`) and keep `node set` as a
  full replacement? Merging changes the meaning of an existing documented
  command, which may count as a breaking change under the contract.
- List fields: how to add or remove one role, address or key without
  retyping the list (for example `--add-roles remote`,
  `--remove-address`), or is replacing the whole list enough?
- Clearing an optional field (`--login-account`, `--port`): an explicit
  reset flag or an empty value?
- Validation after the merge: adding `remote` still needs `--addresses`
  and readable host keys; dropping `client` must drop `--key`. Should the
  plan show the old and new description side by side, as `fleet add` does
  for a replacement?
- Should host keys be re-read from `sshd_config` on every update, or only
  when the remote role or `--sshd-config` changes?
- Should the plan remind the user how to get the change into the roster
  (`fleet sign` on the admin node, otherwise the update path in
  `.scratch/fleet-rejoin`)?

## Acceptance criteria (draft)

1. On a node with a description, changing one field needs only that
   flag; every other field is kept.
2. The plan shows the old and new values before `yes`; `--dry-run`
   writes nothing.
3. A merge that leaves an invalid description (for example `remote`
   without addresses) is refused with the missing flag named.
4. First-time creation keeps the current required flags.
5. Compatibility under `docs/application-contract.md` is assessed; the
   contract, guides (ja, en, zh-CN) and tests are updated.

## Related

- `.scratch/fleet-rejoin`: getting a changed description into the roster
  without copying files.

## Comments
