Status: ready-for-human
Blocked by: 02

# 03: Audit v0.16.0 and integrate the evidence

Complete spec criteria 5–6. Review the workflow's audit result and record:
- published asset identities;
- the archive, hash and build checks;
- the native smoke tests;
- the installer source commit;
- the workflow run and release URL;
- limits.

## Comments

- 2026-12-02: `audit-v0.16.0.json` from release run 46806143137 has no
  failures; all nine checks and six native smoke tests passed. The record was
  rendered with `audit_release.py record --refresh`, its TODO lines filled,
  and the section added to `docs/verification.md`. The source-hosted
  installers on `main` (`b4d00a5`) are byte-identical to v0.15.0's; the
  latest (`-AddToPath`) and exact-version PowerShell installs and the
  uninstalls passed. The merged prep branch was deleted locally and on
  `origin`, and the check worktree removed.
- 2026-12-02: Separate standards and spec reviews of `62a7d8e` found no hard
  violations or wrong claims. Applied: four long bullets wrapped, the JSON
  limits aligned with the record, and untested installer targets
  (windows_arm64 PowerShell install, POSIX installer) stated explicitly.
- 2026-12-02: PR #72 merged as `0e81e45` after CI run 46808153690 passed on
  `3189b32`; the user merged it. The local audit branch was deleted; the
  remote one was deleted on merge. Done.
