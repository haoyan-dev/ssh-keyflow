Status: ready-for-human
Blocked by: 02

# 03: Audit v0.18.0 and integrate the record

Complete spec criteria 5-6.

## Comments

- 2026-12-03: the workflow's audit (nine checks, no failures) and six native
  smoke tests passed. The record was rendered with `record --refresh` and
  completed in `docs/verification.md`, including the PowerShell installer
  run.
- 2026-12-03: separate standards and spec reviews of `f1f5d86`. No must-fix
  findings; `docs/verification.md` lists the fixes. Audit PR pending.
- 2026-12-03: rechecks of `e41f11d`. Standards: no must-fix or should-fix
  items. Spec: one must-fix item, a wrong statement of what the spec review
  had read; corrected in `docs/verification.md`.
- 2026-12-03: final standards and spec checks of `aa164df`. No must-fix or
  should-fix items. One long line was then wrapped and this entry added;
  those edits were not reviewed again.
- 2026-12-03: PR #88 merged as `6c6b784` after CI run 47049191172 passed on
  `97bca54`; the user merged it. The local release branches, the worktree and
  the audit's `audit-v0180` and `audit-v0180-scripts` folders were deleted;
  the remote branch was deleted on merge. Session scratchpads, including
  review scratch files, were left in place. Done.
- 2026-12-03: separate standards and spec reviews of `9c15722`, this closing
  note. No must-fix findings. Fixed: the cleanup wording, which did not say
  that session scratchpads remain.
