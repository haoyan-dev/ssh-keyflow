Status: ready-for-human
Blocked by: 02

# 03: Audit v0.14.0 and integrate the evidence

Complete spec criteria 5–6. Review the workflow's audit result and record:
- published asset identities;
- the archive, hash and build checks;
- the native smoke tests;
- the installer source commit;
- the workflow run and release URL;
- limits.

## Comments

- 2026-12-01: `audit-v0.14.0.json` from release run 46613315014 has no
  failures; all nine checks and six native smoke tests passed. The record was
  rendered with `audit_release.py record --refresh`, its TODO lines filled,
  and the section added to `docs/verification.md`. The source-hosted
  installers on `main` (`79f06c2`) are byte-identical to v0.13.0's; the
  exact-version PowerShell install and the uninstall passed. The first
  latest-version install stopped at the unauthenticated GitHub API rate
  limit and passed after it reset. The merged prep branch was deleted
  locally and on `origin`. Audit PR pending.
