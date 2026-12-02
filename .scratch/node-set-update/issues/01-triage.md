Status: ready-for-human
Blocked by: none

# 01: decide how node set updates an existing description

Answer the open questions in `../spec.md` with the user, including
whether merging into `node set` is a breaking change, record the
decisions, then split the implementation into tickets.

## Comments

- 2026-12-02: Triaged with the user. A new `node update` command changes
  only the given flags; `node set` stays a full replacement, so the
  change is compatible (MINOR). Lists are replaced whole; empty values
  (and `--port 22`) clear optional remote fields. Decisions and defaults
  are in the spec; implementation is split into 02 and 03.
