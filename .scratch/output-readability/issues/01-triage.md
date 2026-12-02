Status: ready-for-human
Blocked by: none

# 01: decide the scope and style of the output polish

Answer the open questions in `../spec.md` with the user, including
whether text output is a stable contract, record the decisions, then
split the implementation into tickets. Implementation should start after
the `node update`, `fleet join` update and `fleet serve` branches merge.

## Comments

- 2026-12-02: Triaged with the user. All four areas are in scope;
  sections and tables, no colour; text output is for people and may
  change in a MINOR release. Style rules are in the spec; work is split
  into 02-07.
