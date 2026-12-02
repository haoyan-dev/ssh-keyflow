Status: ready-for-human
Blocked by: 02

# 03: Audit v0.17.0 and integrate the evidence

Complete spec criteria 5–6. Review the workflow's audit result and record:
- published asset identities;
- the archive, hash and build checks;
- the native smoke tests;
- the installer source commit;
- the workflow run and release URL;
- limits.

## Comments

- 2026-12-02: the workflow's `audit`, six `smoke` and `audit-report` jobs
  passed; `audit-v0.17.0.json` has no failures, and all nine checks and six
  native smoke tests passed. The record was rendered with `record --refresh`
  and completed in `docs/verification.md` ("v0.17.0 publication audit"),
  including the PowerShell installer run on Windows amd64. The merged
  preparation branch and the check worktree of `f9638e7` were removed.
- 2026-12-02: separate standards and spec reviews of `4058981`. No
  blockers. Fixed: tracker statuses, the audit's check and failure counts,
  the tracker comments, and criterion 6 naming the audit branch deletion.
- 2026-12-02: PR #79 merged as `7ceb6ed` after CI run 46842651053 passed on
  `b5047f8`; the user merged it. The local audit branch was deleted; the
  remote one was deleted on merge. Done.
