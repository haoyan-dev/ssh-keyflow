Status: ready-for-human
Blocked by: none

# 06: Detect lost changes when an admin holds two or more unpublished versions

Found during the ticket 05 docs review; accepted as a known limit for the
first co-admin release (user, 2026-12-01).

1. Admin A signs versions N+1 and N+2 without publishing.
2. Admin B, on N, signs and publishes its own N+1.
3. A's fetch before signing sees the published N+1 as older than its own
   N+2: a notice only, and A keeps signing.
4. A publishes. Members on B's N+1 accept A's N+2 (or later) without a chain
   check, because it is two or more ahead. B's changes are lost silently, and
   `--supersede` cannot undo it (rollback rule).

Git publishing prevents it: A's push is rejected until it pulls. Plain
HTTPS hosting does not.

Options:

- Cheap, partial: on the fetch before signing, when the published version P
  is older than the accepted version, compare P with this node's own version
  P if it still knows it (only the direct predecessor's digest is kept, so
  this covers P = accepted - 1 only) and refuse as a fork when they differ.
- Complete: keep the digests of this node's unpublished versions (or of all
  accepted versions) in state, so a published older version can be checked
  against the chain. A state schema change; needs a decision.

Documented as a known limit in the contract (ja, en, zh-CN, "分岐と置き換え")
and the fleet guide ("署名の前の取得").

## Comments

- 2026-12-02: triaged as ready-for-agent, scoped to the cheap check. Ticket 04
  merged in PR #60 and shipped in v0.15.0, so nothing blocks it.
  - The check needs no new state. The accepted roster is stored in full, and
    its `previous_sha256` is the digest of this node's version N-1.
  - That covers the case where the loss starts: with exactly two unpublished
    versions, A's fetch sees B's published version P = accepted - 1. If
    `sha256(P)` differs from the accepted roster's `previous_sha256`, refuse
    the signing as a fork, as `checkVersion` does for N+1, and say that
    B's published changes would be dropped. Publishing A's N+2 directly is
    still safe: members on B's N+1 see the chain break and get the fork
    error.
  - When P is two or more behind, it cannot be checked. Replace the plain
    "older" notice with a warning that the published version could not be
    checked against this node's chain.
  - Acceptance: a test with two admin nodes on temporary homes and the local
    TLS test server reproduces steps 1-3 and is refused; P = accepted - 1
    from this node's own chain still gets the notice; `--offline` skips the
    fetch as now. Update the known-limit text in the contract and the fleet
    guide (ja, en, zh-CN) to the narrower limit.
  - The complete check (needs a state schema change) is split into ticket 07
    and waits for a maintainer decision.
- 2026-12-02: implemented on `fix/co-admin-unpublished-loss`.
  - `checkOlderPublished` in `internal/app/coadmin.go`: a published version
    one behind whose SHA-256 is not the accepted roster's `previous_sha256`
    is refused with `the fleet forked; rejected`. The error says to publish
    this node's version first. Two or more behind gives a plan warning
    (`warning: ...`); this node's own version one behind keeps the notice.
  - `TestCoAdminRefusesToDropAnOlderPublishedFork` reproduces steps 1-3 and
    checks:
    - the refusal and unchanged state;
    - `--offline` skipping the fetch;
    - B's fork error after A publishes;
    - the notice and the warning.
    It fails without the fix.
  - Contract and fleet guide (ja, en, zh-CN) narrowed the limit to three or
    more unpublished versions, marked unreleased on `main`.
  - Separate standards and spec reviews of `9aeb1da`. Fixed:
    - the unreleased-marker wording;
    - lowercase `warning:`;
    - "lose" instead of "drop";
    - no ticket references in code;
    - the function's name and narrower parameters;
    - fork wording in the refusal;
    - an `--offline` test;
    - the guide marker's placement.
    No open findings.
- 2026-12-02: PR #67 merged as `06e5788` after CI run 46777133459 passed on
  `5b366f4`; the user merged it. Unreleased on `main`. Done.
