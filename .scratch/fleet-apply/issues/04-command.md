Status: ready-for-human
Blocked by: 02, 03

# 04: Removal, break-glass and the fleet apply command

Spec criteria 2, 3, 6. --remove, --no-break-glass, --overwrite-edited, --dry-run, confirmation and exit codes.

## Comments

- 2026-11-30: Done. The age warning now comes from the plan, as in `fleet accept` (standards review). Damaged or foreign blocks stop the whole apply before any write; spec wording amended to match.
