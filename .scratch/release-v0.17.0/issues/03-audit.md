Status: ready-for-agent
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
  passed. The record was rendered from `audit-v0.17.0.json` with
  `record --refresh` and completed in `docs/verification.md` ("v0.17.0
  publication audit"), including the PowerShell installer run on Windows
  amd64. Audit PR pending.
