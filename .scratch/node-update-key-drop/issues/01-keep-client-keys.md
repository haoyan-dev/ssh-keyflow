Status: needs-triage
Blocked by: none

# 01: keep every saved client key in node update

Answer the open question in `../spec.md`, then implement its acceptance
criteria on a `fix/` branch from `origin/main`.

Touches `node_update.go` and `node.go`, which the output-readability branch
also changes. Start after that branch merges to avoid conflicts.

## Comments

- 2026-12-02: filed at the user's request. The code path was read on `main`
  at `6974bff`. A reviewer saw the plan `main, backup -> main` from
  `node update --port 2200` on a state with two client keys; saving it was
  not run.
