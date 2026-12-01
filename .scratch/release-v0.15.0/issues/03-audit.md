Status: ready-for-human
Blocked by: 02

# 03: Audit v0.15.0 and integrate the evidence

Complete spec criteria 5–6. Review the workflow's audit result and record:
- published asset identities;
- the archive, hash and build checks;
- the native smoke tests;
- the installer source commit;
- the workflow run and release URL;
- limits.

## Comments

- 2026-12-01: `audit-v0.15.0.json` from release run 46641708086 has no
  failures; all nine checks and six native smoke tests passed. The record was
  rendered with `audit_release.py record --refresh`, its TODO lines filled,
  and the section added to `docs/verification.md`. The source-hosted
  installers on `main` (`9a346f8`) are byte-identical to v0.14.0's; the
  latest (`-AddToPath`) and exact-version PowerShell installs and the
  uninstalls passed. The merged prep branch was deleted locally and on
  `origin`, and the check worktree removed. Audit PR pending.
