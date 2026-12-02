Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.17.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it.

Also mark the merged `node-set-update`, `fleet-rejoin` and `fleet-pull`
specs, and ticket 02 of `output-readability`, as targeted for v0.17.0.

## Comments

- 2026-12-02: preparation written on `docs/release-v0.17.0-prep` against
  the tested source `f9638e715b8ddf1547b3e812806726b9a78ff282`. Added the
  notes and the record in `docs/verification.md`; marked the merged feature
  specs and output-readability ticket 02 as targeted for v0.17.0. Local Go,
  script and packaging checks passed on a clean worktree of `f9638e7`; docs
  checks passed on the preparation tree.
- 2026-12-02: separate standards and spec reviews of `e16a82b`. No
  blockers. Fixed:
  - the full list of text formats the contract stopped promising;
  - the downgrade steps for `fleet serve` services and `fleet sync http://`
    jobs;
  - `fleet sync http://` labelled compatible;
  - exact `fleet approve` banner and `fleet serve` exit-1 wording;
  - formatting.

  The record in `docs/verification.md` lists them.
- 2026-12-02: preparation PR #78 merged as `6803348`, the final candidate,
  after its CI run 46836385441 passed on `82d1d8c`. Done.
