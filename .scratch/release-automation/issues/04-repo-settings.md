Status: ready-for-human
Blocked by: 01

# 04: Ruleset on main, auto-merge, delete merged branches

Spec criterion 5. Needs the user's authorization (AGENTS.md: branch
protection). Ruleset requiring a PR and the five checks, blocking
force-push and deletion, owner bypass; enable `allow_auto_merge` and
`delete_branch_on_merge`. Apply with `gh api` after approval and record the
settings in the ticket.

## Comments
