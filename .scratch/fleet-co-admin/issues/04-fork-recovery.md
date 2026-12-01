Status: ready-for-human
Blocked by: 03

# 04: Fork detection and fleet accept --supersede

Spec criterion 3. Reject N+1 whose `previous_sha256` is not the accepted
digest, with the `--supersede` hint; `--supersede` on admins lists the lost
node additions and removals; `fleet sync` never supersedes.

## Comments

- 2026-12-01: Implemented. `checkVersion` (all accept paths: `fleet
  accept`, `fleet join`, `fleet sync`, fetch before sign) treats as a fork
  the same version with another digest (as before) and, in a chained fleet
  (accepted or received roster has a `publish_url`), version N+1 whose
  `previous_sha256` is not the accepted digest. In a chained fleet the
  error says "the fleet forked; rejected. To replace this node's version
  with it, run fleet accept --supersede <dir>" (fetch before sign adds
  where to download the files). Schema 1 and 2 fleets keep the v0.14.0
  messages. New `fleet accept --supersede`: a fork is accepted after a yes
  ("Type yes to replace this node's roster version N with version M:"); a
  member's plan shows the usual changes. An admin's plan lists the nodes
  only in its own version, the nodes only in the published version, and
  the changed nodes. Without the common version it cannot tell which admin
  made each change, so both sides are listed. `fleet sync` has no
  `--supersede` and never supersedes. Deviation: `--supersede` does not
  lift the rollback rule, so an admin with two unpublished versions cannot
  supersede with an older published version (the spec does not cover this
  case; kept conservative). Tests: member rejects a forked N+1 with the
  hint, sync refuses, declined and accepted member supersede, admin
  supersede dry run listing lost nodes, then admin signs chained to the
  superseding version; CLI usage cases. No JSON or exit-code change.
- 2026-12-01: Spec review found `--supersede` also replaced a same-version
  fork on schema 1 and 2 fleets, against criterion 6. Fixed in `8870c78`:
  it applies only to chained fleets; the rejection table in
  `TestFleetAcceptRejectsAndChangesNothing` now runs with and without the
  flag (fails without the fix). ADR 0010 now describes the two-sided list.
