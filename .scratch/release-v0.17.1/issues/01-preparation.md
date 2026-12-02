Status: ready-for-agent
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
