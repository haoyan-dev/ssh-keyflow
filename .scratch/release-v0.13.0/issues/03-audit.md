Status: ready-for-human
Blocked by: 02

# 03: Audit v0.13.0 and integrate the evidence

Complete spec criteria 5–6. Record:
- published asset identities;
- the archive, hash and build checks;
- the native smoke test;
- the installer source commit;
- the workflow run and release URL;
- limits.

The user merges the audit PR.

## Comments

- 2026-11-30: Publication and audit integration are distinct completion gates.
- 2026-11-30: Audit checks passed; recorded in `docs/verification.md` and
  `published-assets.json`. Audit PR pending.
- 2026-11-30: The separate reviews found no hard violations and no wrong
  claims. Their findings (the JSON limits, the spec header, the release body
  comparison, the workflow test jobs, the preparation branch cleanup) are
  fixed and recorded.
