Status: ready-for-agent
Blocked by: none

# 03: Automated publication audit

Spec criteria 3 and 4. `scripts/audit_release.py` (download, asset set,
SHA256SUMS, members, notices, modes, embedded version and commit, native
smoke with a temporary home, JSON output, `--record` rendering). An
`audit` job and a native matrix in `release.yml`, plus `workflow_dispatch`
with a tag input. Confirm hosted runner labels for arm64 and Intel macOS at
implementation time. Tests with local fixture archives; no network.

## Comments
