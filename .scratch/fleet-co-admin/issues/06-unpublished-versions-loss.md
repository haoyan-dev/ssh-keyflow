Status: needs-triage
Blocked by: 04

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
