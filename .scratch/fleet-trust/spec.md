# Fleet sync phase 5: removal and root keys

Status: done

ADR 0008 phase 5: "失効の操作、鍵の更新、予備ルート鍵、署名付きのインストーラー用
チェックサム". Branch `feat/fleet-trust`, stacked on `feat/fleet-sync` (#53).
Installer signing (ticket 04) is deferred.

## Decisions from the user (2026-11-30)

- Revocation: `fleet remove <node>` signs the next version without the node.
  Re-adding is an ordinary `fleet add`. No revoked list.
- Root keys: the signed roster carries the fleet's root list. A roster signed
  by a pinned root sets the node's pins to that list, so `fleet sync` delivers
  a backup root or a rotation to every node.
- Installer checksums: first chosen as `ssh-keygen -Y sign` with a release
  key in a GitHub secret, then **deferred** by the user (2026-11-30; see
  ticket 04): the installers come from the same repository, so a signature
  only guards against swapped release assets.

## Decisions made in this spec (defaults; the user approved all phases)

- **Roster schema 2.** A new optional field `roots`, between `login_account`
  and `nodes`: 1 to 8 `ssh-ed25519 <base64>` lines without a comment, unique,
  in byte order. Schema 1 has no `roots`; schema 2 requires it. A roster's
  root set is `roots`, or the signing root alone when `roots` is omitted. The
  signing root (`fleet-root.pub`) must be in the set.
- **The admin writes schema 1 while its root set is exactly its signing
  root**, so a fleet that never adds a root keeps working with v0.12.0
  nodes. Once it has a backup, rosters are schema 2 and v0.12.0 nodes refuse
  them with "upgrade SSH KeyFlow".
- **Pins follow the roster.** Accepting (accept, join, sync) a roster signed
  by a pinned root sets the pins to its root set; existing pins keep their
  `pinned_at`. The admin's pins follow each roster it signs. State stays v4
  (`roots` was already a list).
- **Commands on the admin node** (each signs the next version after `yes`
  and the passphrase; `--dry-run` plans only):
  - `fleet root add <public-key-file>`: add a root, such as an offline
    backup key made with `ssh-keygen -t ed25519` on another machine. Only
    the public key is read.
  - `fleet root retire <fingerprint>`: remove a root. The signing root and
    the last root cannot be retired.
  - `fleet remove <node-name-or-id>`: remove a node. This node cannot be
    removed (fleet sign would add it back).
- **`fleet root use <private-key-file>`** (any node that pins a fleet and
  has accepted a roster): make `<file>` this node's signing key. `<file>.pub`
  must be a pinned root and the private key passphrase-protected (the
  `fleet init` probe). The key is used in place, never copied. It changes
  state only; the next `fleet sign` or `fleet add` signs with it. This
  switches signing to a backup key, or makes another node the admin after
  losing the admin node.
- **`fleet accept --repin <dir>`** for a node that missed the version
  listing a new root: when the signing root is not pinned, it shows the new
  root fingerprints as on first acceptance and, after `yes`, sets the pins
  to the roster's root set. Same fleet id, rollback rules and real terminal
  as `fleet accept`. Without `--repin` the rejection names the flag. `fleet
  sync` never repins.
- **Rotation** is documented as add → use → (all nodes sync) → retire, not
  a separate command.
- **Rollback limit:** after a node accepts a schema 2 roster, v0.12.0 cannot
  read its state. Back up `state.json` before upgrading the admin; document
  this.

## Objective and scope

In scope: roster schema 2 and its contract; `fleet remove`, `fleet root
add|retire|use`, `fleet accept --repin`; pins following accepted and signed
rosters; tests; ja contract and en/zh-CN summaries, guides, CLI overview,
glossary.

Out of scope: installer signing (deferred, ticket 04), a revoked-key list, OpenSSH certificates and KRLs, automatic
apply, rotating node keys (node set + fleet add already does it), a state
schema change.

## Exit codes

0 success or settled; 1 failure, refusal, decline; 2 usage (bad flags,
malformed fingerprint, missing argument).

## Acceptance criteria

1. Roster schema 2 round-trips canonically; schema 1 with `roots`, schema 2
   without it, more than 8, unsorted, duplicate, non-Ed25519 or commented
   roots are rejected. A schema 2 roster whose signing root is not in
   `roots` is rejected on accept.
2. `fleet root add` signs a schema 2 roster listing both roots; a node that
   accepts or syncs it pins both. Adding a pinned root, a non-Ed25519 key or
   a ninth root is refused.
3. `fleet root use <backup>` on a node lets it sign; nodes accept that
   roster without a prompt change of trust. An unpinned or unprotected key
   is refused, and nothing is saved.
4. `fleet root retire` signs a roster without the root; schema returns to 1
   when only the signing root is left; nodes drop the pin. The signing root
   and the last root are refused.
5. `fleet remove` signs a roster without the node; `fleet apply` on another
   node then removes its keys. Removing this node or an unknown node is
   refused.
6. A node that missed the version listing a new root is rejected with a
   hint to `--repin`; `fleet accept --repin` repins after `yes`; `fleet sync`
   never repins.
7. Every failure saves nothing; tests run on Linux, macOS and Windows CI.
8. Contract (ja authoritative; en, zh-CN), guide (backup, rotation, recovery,
   removal), CLI overview and glossary describe phase 5 as unreleased, with
   the rollback limit.
9. (Ticket 04, deferred; not part of this phase) Releases publish `SHA256SUMS.sig`; install.sh and install.ps1
   verify it with `ssh-keygen -Y verify` before the SHA-256 check for
   versions from the first signed release on, and fail closed.

## Dependencies

01 roster schema 2 → 02 commands → 03 docs. 04 installer signing is
deferred.

## Decisions made while implementing (2026-11-30)

- **Which root export and join send.** `fleet-root.pub` is the root that
  signed the accepted roster, read from the public key the SSH signature
  names (`roster.SignatureKey`). No state field is added, so state stays v4.
- **A node whose signing key is retired stops signing.** When an accepted
  roster drops the root of this node's `root_key`, the pins follow and
  `root_key` is removed; the plan says so before `yes`. Refusing instead
  would leave a former admin unable to follow the fleet.
- **Retiring the last root** is covered by the signing-root refusal, because
  the signing root is always in the set.
- **`fleet root use`** asks for `yes` on a real terminal (like `fleet
  accept`) and has `--dry-run`; reusing the current key is settled and
  needs no prompt.
- **`fleet root add`** accepts a `.pub` file with a comment and drops it;
  a file holding a private key is refused without showing it.

## Review amendments (2026-11-30)

- Standards review: `signingRoot` and `pinnedRoot` are renamed
  `acceptedSigner` and `ownSigningRoot`. The pin lookup, the fingerprint
  list and the "Unpins root" text are shared, and a `pinMode` (kept, first,
  repin) replaces the two booleans. The errors from following the root set
  end with "; nothing was saved".
- Kept as is: `FleetOptions.Target` carries the one argument of
  `fleet remove` and `fleet root add|retire|use`, as `Dir` does for
  `fleet add` and `fleet accept`. Root sets stay `[]string`, because the
  roster stores them as lines; a dedicated type would need converting at
  every boundary.
- Spec review: tests now cover the ninth-root refusal, a node that syncs
  the version listing a new root, recovery on another node (`fleet root use`
  and then `fleet sign`, accepted by a node without repinning), and
  `fleet apply` on another node removing a removed node's key.
- Not changed: `fleet root use` checks the `.pub` file, not that the private
  key matches it. A mismatched key fails when the next signature is verified,
  and nothing is saved. `fleet init` behaves the same.
