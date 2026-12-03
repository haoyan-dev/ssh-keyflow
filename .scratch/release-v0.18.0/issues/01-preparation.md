Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.18.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
PR #86 must merge before the preparation PR.

## Comments

- 2026-12-03: prepared on `docs/release-v0.18.0` from `b79b8bc` (PR #86).
  Local Go, script, docs and packaging checks passed on that commit.
- 2026-12-03: separate standards and spec reviews of `17c006c`. No must-fix
  findings. The fixes are listed in `docs/verification.md`.
- 2026-12-03: rechecks of `738e57b` found no must-fix items; `c886c45`
  corrects two sentences of the notes. The final standards and spec
  reviews of `c886c45` found nothing to fix.
- 2026-12-03: PR #87 merged as `a9f9130`, the final candidate, after CI run
  47044348282 passed on `c886c45`. Done.
