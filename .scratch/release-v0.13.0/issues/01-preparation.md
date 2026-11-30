Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.13.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it. The user
merges the preparation PR.

Also set the leftover `ready-for-agent` statuses of merged work to
`ready-for-human`: `.scratch/fleet-sync/issues/06-phase1-docs.md` (shipped in
v0.12.0) and the specs of `.scratch/fleet-sync`, `.scratch/fleet-apply`,
`.scratch/fleet-join` and `.scratch/fleet-static-sync`.

## Comments

- 2026-11-30: Local README checks passed on the tested source `b19ac3e`. The
  preparation also edits user documentation, so the documentation checks were
  rerun on the preparation tree (see the record in `docs/verification.md`).
- 2026-11-30: The separate standards and spec reviews of the preparation
  found no hard violations, no scope creep and no factual errors. Their
  findings (the join code glossary term in two READMEs, the missing
  real-user-state limit, the `fleet root use` OpenSSH exception) are fixed and
  recorded. The preparation PR is pending.
- 2026-11-30: Preparation integrated by PR #56 as `3f942e7`; required CI
  passed.
