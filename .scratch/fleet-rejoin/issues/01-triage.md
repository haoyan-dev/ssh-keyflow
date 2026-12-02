Status: ready-for-human
Blocked by: none

# 01: decide the command shape and trust rules for updating a joined node

Answer the open questions in `../spec.md` with the user, record the
decisions in the spec, then split the implementation into tickets.

## Comments

- 2026-12-02: Triaged with the user. `fleet join` on a node pinning the
  same fleet becomes an update; the code plus the admin's review of the
  replacement plan authorizes it. Defaults are in the spec;
  implementation is split into 02 and 03.
