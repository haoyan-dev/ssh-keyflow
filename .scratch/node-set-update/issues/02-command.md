Status: ready-for-agent
Blocked by: none

# 02: node update command

Spec criteria 1-6. In `internal/app`, add `UpdateNode` that loads the
stored node, builds a `NodeRequest` from it (client key by fixed ID),
lays the given fields over it, drops the fields of a dropped role, then
reuses `NodeRequest.Validate`, `plan` and the lock/confirm/save flow of
`SetNode`. Refuse with no description (exit 1, names `node set`); exit 0
without a prompt when nothing changes. Write the old → new plan and the
roster reminder. In `internal/cli/node.go`, wire `node update` with the
`node set` flags, all optional, using `Changed` to detect given flags;
an empty `--name`/`--roles`/`--key`/`--addresses` or no flag is a usage
error. Tests: add remote role, change one address, clear login account /
sshd config / port, drop each role, invalid merges, no description, no
change, `--dry-run`, no terminal, and `node set` unchanged.

## Comments
