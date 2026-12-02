Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.17.1

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it.

## Comments

- 2026-12-02: fix `0065f00` on `fix/fleet-add-accept-defaults` from
  `3163d36`. Separate standards and spec reviews of the fix found no
  blockers and no should-fix items. Local Go, script and packaging checks
  passed on a clean worktree of `0065f00`. Added the notes and the record
  in `docs/verification.md` on the same branch.
- 2026-12-02: PR #81. Separate standards and spec reviews of `2467a9d`
  found no blockers. Fixed: the panic's scope and the workaround in the
  notes; the CI run, docs check counts, preparation reviews and run
  versions in the record; overlong lines. The record lists them.
- 2026-12-02: follow-up checks of `4461aff`. Fixed the update workaround
  (from v0.14.0, `fleet leave` and a new `fleet join` work), the run
  details, the exit code of a missing directory and a short line.
- 2026-12-02: second follow-up check of `c563dd0` resolved them; the
  workaround now says only fleet-managed entries are removed and warns
  against running it over a fleet-managed key.
- 2026-12-02: PR #81 merged as `6974bff`, the final candidate, after CI run
  46897811657 passed on `dc82373`. Done.
