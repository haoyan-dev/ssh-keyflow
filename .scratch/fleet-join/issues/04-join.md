Status: ready-for-human
Blocked by: 02, 03

# 04: fleet join

Spec criteria 4, 6. Preconditions (node set, no pinned fleet), code prompt, sending node.json, the fleet accept plan on received files, the apply hint. End-to-end loopback test with approve.

## Comments

- 2026-11-30: Done. Review fixes: a port outside 1 to 65535, an empty host or unmatched brackets is a usage error; the unused `RequireTerminal` call is removed (the CLI checks the terminal first). Join runs the accept plan with the default 30-day max age.
