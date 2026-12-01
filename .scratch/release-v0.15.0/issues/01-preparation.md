Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.15.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it.

Also set the merged `fleet-co-admin` spec to `ready-for-human`.

## Comments

- 2026-12-01: preparation written on `docs/release-v0.15.0-prep` against
  the tested source `0a613b7db04046fd729c4ac7d3e973508bec0b3c`.
  - Added the notes and the record in `docs/verification.md`.
  - Changed the co-admin "unreleased" notices to v0.15.0 in all three locales.
  - Set the `fleet-co-admin` spec to `ready-for-human`.
  - Local Go, script and packaging checks passed on a clean worktree of
    `0a613b7`. Docs checks passed on the preparation tree.
  - PR #64.
- 2026-12-01: separate standards and spec reviews of `9636615`.
  - Standards: no hard violations.
  - Spec: the claims match `0a613b7`.
  - Fixed: "no incompatible change" wording, with admin `fleet sync` named as
    the one behaviour change; the co-admin spec now says "targeted for
    v0.15.0"; the record now names the new roster JSON fields and describes
    the known loss correctly.
  - Details are in the preparation record. Remaining: merge PR #64 after CI
    passes.
- 2026-12-01: PR #64 merged as `9a346f8` after CI run 46638939611 passed on
  `0ec16f2`; the user merged it. Done.
