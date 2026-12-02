Status: ready-for-human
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
- 2026-12-02: implemented on `feat/co-admin-chain-record`.
  - `internal/state/chain.go`: `fleet-chain.json` (schema 1). `Save` writes
    it before `state.json` and keeps only the entries that link from the
    accepted roster through `previous_sha256`, newest 32, so another fleet's
    or a superseded fork's entries never crowd out usable ones.
    `Fleet.Accept` records rosters replaced within one save.
    `AncestorDigest` walks the record.
  - `checkOlderPublished`: same digest gives the notice; another digest is
    refused. One behind keeps the 06 advice. Two or more behind, nodes on
    the published version would accept this node's version without a fork
    error, so the refusal says to publish and then redo the other admin
    node's changes, and lists the differing nodes (`describeLost`). A walk
    that breaks gives the warning.
  - Tests: two and three unpublished versions (refusal, listing), this
    node's own version two behind (notice), missing or invalid record
    (warning), state schema stays v4; `internal/state` unit tests for the
    walk, replaced versions, the 32 limit, stale entries, the size cap,
    unchained fleets and removal on leave.
  - Contract, fleet guide, glossary (ja, en, zh-CN), ADR 0010 and the spec's
    limit note updated, marked unreleased on `main`.
  - Separate standards and spec reviews of `ea364e0`. Fixed:
    - stale entries using up the 32 slots (pruned to linked entries);
    - a byte cap on reading the record;
    - the ADR now records the chain record decision;
    - `describeLost`'s parameter name;
    - unexported the entry type.
    Kept, with reasons in the PR:
    - the node listing after "; nothing was changed";
    - the three `roster.Parse` calls, which handle errors differently;
    - `Save` owning the record.
    No open findings.
- 2026-12-02: PR #69 merged as `9c22a3f` after CI run 46790483070 passed on
  `cc3655a`; the user merged it. Unreleased on `main`. Done.
