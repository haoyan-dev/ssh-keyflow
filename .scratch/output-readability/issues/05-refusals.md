Status: ready-for-agent
Blocked by: 02

# 05: refusals and guidance messages

Spec criteria 3 and 5. Rewrite refusals that carry next steps (for
example `internal/app/join.go` "already pins", fleet sign/accept forks,
apply refusals) as a reason line plus a `Next:` list. Exit codes stay.
Update the tests that match error text.

Start after the node update, fleet join update and fleet serve work
merges into `main`.

## Comments
