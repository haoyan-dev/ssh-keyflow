Status: ready-for-agent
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
- 2026-12-02: decision (user): a side chain file, not state v5.
  - `<Home>/.ssh/ssh-keyflow/fleet-chain.json` (own `schema` 1) lists recent
    accepted chained rosters: version, SHA-256 and `previous_sha256`, the
    newest 32. `state.json` stays v4, so v0.15.0 still reads the state and
    ignores the file; downgrade needs no restore.
  - Written by every state save under `state.lock`, before `state.json`;
    rosters replaced in memory during one command (the caught-up version)
    are recorded too. Removed when the state has no accepted roster.
  - The fetch before signing walks from the accepted roster through
    `previous_sha256` links found in the file. Published version reached
    with the same digest: notice; another digest: fork, refused; the walk
    breaks first (file missing, stale, invalid or older than its entries):
    the warning, as after 06. A stale or partial file can only end the walk
    early.
  - Contract (storage, co-admin), fleet guide, glossary (ja, en, zh-CN).
