Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.14.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it.

Also set the merged `fleet-leave` and `release-automation` specs and tickets
that still say `ready-for-agent` to `ready-for-human`.

## Comments

- 2026-12-01: Local checks on a clean worktree of `e9d3b8b` exited 0 (Go 313
  passed and 2 skipped on Windows, `go vet` on six GOOS/GOARCH pairs, script
  tests, packaging). Preparation PR #61 opened. Standards and spec reviews on
  `b47f1b5` found no hard violations or scope creep; the notes' refusal list,
  the restore wording, the record's evidence details and step 8 wording were
  fixed. Merge of #61 is pending.
- 2026-12-01: PR #61 merged as `79f06c2` after CI run 46610165842 passed on
  `d924b1e`; the user authorized merging the preparation and audit PRs.
  Done.
