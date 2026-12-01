Status: ready-for-human
Blocked by: 01

# 04: Ruleset on main, auto-merge, delete merged branches

Spec criterion 5. Needs the user's authorization (AGENTS.md: branch
protection). Ruleset requiring a PR and the five checks, blocking
force-push and deletion, owner bypass; enable `allow_auto_merge` and
`delete_branch_on_merge`. Apply with `gh api` after approval and record the
settings in the ticket.

## Comments

- 2026-12-01: Authorized by the user and applied by the user with `gh api`
  (the agent's call was blocked by the permission classifier). Ruleset
  `main` (id 28470149), active on `~DEFAULT_BRANCH`: rules `deletion`,
  `non_fast_forward`, `pull_request` (0 approvals, merge commits only;
  GitHub adds `require_extra_approval_for_unattributed_changes: true`),
  `required_status_checks` (non-strict; `docs`, `test (ubuntu-latest)`,
  `test (macos-latest)`, `test (windows-latest)`, `crossbuild`, all from
  GitHub Actions, integration 15368). Bypass: repository admin role
  (actor 5), always. Repository: `allow_auto_merge` and
  `delete_branch_on_merge` true; squash and rebase merges stay enabled in
  the repository settings but the ruleset allows only merge commits on
  `main`. Verified with `gh api .../rules/branches/main`.
