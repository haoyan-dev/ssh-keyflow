Status: ready-for-human
Blocked by: none

# 03: Automated publication audit

Spec criteria 3 and 4. `scripts/audit_release.py` (download, asset set,
SHA256SUMS, members, notices, modes, embedded version and commit, native
smoke with a temporary home, JSON output, `--record` rendering). An
`audit` job and a native matrix in `release.yml`, plus `workflow_dispatch`
with a tag input. Confirm hosted runner labels for arm64 and Intel macOS at
implementation time. Tests with local fixture archives; no network.

## Comments

- 2026-12-01 (agent): implemented `scripts/audit_release.py` with
  `verify`, `smoke`, `report` and `record` subcommands, tests in
  `scripts/test_audit_release.py` (20, local fixtures, no network; tampered
  hash, extra asset, wrong embedded version, missing member, modes,
  notices, build settings, release flags, smoke and record), and jobs
  `audit`, `smoke` (six native targets) and `audit-report` in
  `release.yml`, plus `workflow_dispatch` with a `tag` input that runs
  only the audit.
  - Runner labels (GitHub docs, 2026-12-01): `ubuntu-latest`,
    `ubuntu-24.04-arm`, `macos-15-intel`, `macos-latest`,
    `windows-latest`, `windows-11-arm`, so all six targets run natively.
    `smoke` fails if the host is not the archive's target.
  - The binaries are built with `-buildvcs=false`, so no commit is
    embedded. The audit ties the commit through the tag (read from the
    API), the release notes' source section and the workflow run's
    `head_sha`, as the manual audits did.
  - Scripts come from the workflow's ref and the notices from the tag, so
    a dispatch can audit tags that predate the script.
  - `record` writes `.scratch/release-<tag>/published-assets.json` and
    `verification-section.md`, with TODO lines for the human-only parts
    (preparation PR, installers, reviews, limits). It refuses an audit with
    failures. In a tag-push run the workflow is still in progress, so its
    recorded `conclusion` is empty.
  - Real-data check: `verify` against v0.13.0 had no failures and matched
    the manual record (binary hashes, run 46406427448, tag object
    876eafb); `smoke` of windows_amd64 passed on Windows x64.
  - Limit: actionlint was not run locally; workflow syntax is checked by
    GitHub on push, and the jobs first run on the v0.14.0 tag.
