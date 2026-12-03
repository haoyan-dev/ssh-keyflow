Status: ready-for-agent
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
