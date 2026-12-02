Status: needs-info
Blocked by: none

# 07: Check a published older version against this node's whole chain

Split from 06 at triage (2026-12-02). After 06, a published version two or
more behind this node's accepted version still cannot be checked, because
state keeps only the accepted roster, and through it the digest of version
N-1.

Complete fix: keep the digests of this node's unpublished versions, or of
every accepted version, in `state.json`, so the fetch before signing can
check any older published version against the chain.

Needs a maintainer decision before work starts:
- whether the remaining case (three or more unpublished versions over plain
  HTTPS hosting) is worth a state schema change (state v5);
- if so, which digests to keep and for how long, and the upgrade, backup
  and downgrade rules under `docs/application-contract.md`.

## Comments

- 2026-12-02: 06 merged in PR #67, so nothing blocks this. It still waits
  for the maintainer decision above.
