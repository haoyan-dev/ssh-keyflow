Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.12.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it.

## Comments

- 2026-11-29: Local README checks passed on a clean `f5c8897` checkout. The
  preparation also edits user documentation, so the documentation checks were
  rerun on the preparation tree (see the record in `docs/verification.md`).
  The preparation PR is pending.
- 2026-11-29: The separate standards and spec reviews of the preparation
  found no scope creep and confirmed v0.12.0. Their findings (a section
  break, the review placeholder, `fleet add` signing, `--max-age` on accept,
  the export migration notice, the host key fallback, the heading count) are
  fixed and recorded.
- 2026-11-29: Preparation integrated by PR #49 as `cd57baa`; required CI
  passed.
