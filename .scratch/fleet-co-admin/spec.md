# Co-admin nodes: approve joins from several machines

Status: ready-for-human (merged in PR #60; released in v0.15.0)
Branch: `feat/fleet-co-admin` from `origin/main` `efbabc1`, updated with
`origin/main` `79f06c2` (v0.14.0)
Target release: after v0.14.0; MINOR in 0.x
ADR: [0010](../../docs/adr/0010-co-admin-nodes.md)

## Motivation (user, 2026-12-01)

Approve joins from specific, several machines, not only from one admin
node. Surviving the loss of the admin node is already covered by a backup
root (phase 5); several people managing one fleet is not a goal.

## What exists in v0.14.0

- A roster lists 1 to 8 roots (schema 2), and every node pins them.
- `fleet root use <private-key>` on any node that pins a root's private key
  makes it an admin node. So several signers are already possible.
- Missing is coordination. Each admin signs "accepted version + 1" from its
  own state:
  - two admins sign the same version: nodes keep the first they see and
    reject the other (same version, different content), and the fleet is
    stuck until someone signs a higher version;
  - an admin signs from a stale version: the higher version is accepted
    silently and the other admin's changes are lost;
  - `fleet sync` refuses admin nodes (`internal/app/sync.go:138`), so admins do not
    receive each other's versions.

## Design (ADR 0010)

A co-admin is an admin node whose signing key is one of the fleet's roots,
set up with the existing `fleet root add` on an admin node and
`fleet root use` on the co-admin. No new role or trust model. ADR 0008
describes one admin node holding the root; this design changes that, so it
needs ADR 0010.

1. **Roster schema 3** adds two signed fields:
   - `previous_sha256`: the SHA-256 of the accepted roster this version was
     signed on top of (absent only in version 1);
   - `publish_url`: the `https://` directory where the fleet's export is
     published (the `fleet sync` URL).

   As with schemas 1 and 2, an admin writes the lowest schema that holds
   the content: schema 3 only once `publish_url` is set
   (`fleet publish-url set <url>`, a signing command). Nodes running
   v0.14.0 or older refuse schema 3 with "upgrade SSH KeyFlow"; upgrade every
   node first.
2. **Fetch before sign.** When the accepted roster has `publish_url`, every
   signing command on an admin node (`fleet sign`, `add`, `remove`,
   `approve`, `root add|retire`, `publish-url set`) first fetches the
   published export with the `fleet sync` checks:
   - published newer and chains to this node's accepted version, or this
     node is behind by more than one: accept it (pins follow), then plan on
     top of it and show that it did so;
   - published equals accepted: continue;
   - published is the same version with another digest, or a newer version
     whose `previous_sha256` is not this node's accepted digest when it is
     exactly one ahead: refuse as a fork (see 4);
   - fetch fails: refuse; `--offline` skips the fetch and says the risk.
3. **Admins can sync.** `fleet sync` stops refusing admin nodes; it accepts
   a newer version signed by any pinned root under the same rules.
4. **Fork detection and recovery.** Any node rejects version N+1 whose
   `previous_sha256` is not its accepted version N's digest, naming
   `fleet accept --supersede <dir>`. On an admin, `--supersede` replaces its
   unpublished version with the published one after `yes` and lists the
   nodes the two versions disagree on, so the user can redo this node's
   changes. On a member, it accepts the published version after `yes`.
   `--supersede` applies only to chained fleets; schema 1 and 2 fleets
   reject a fork as in v0.14.0.
5. **Publishing stays the user's step.** After signing, the plan says to
   publish before the next approval anywhere. Publishing through Git (with
   `* -text`) gives a natural lock: a second admin's push is rejected until
   it pulls. A `fleet publish` command is out of scope.

## Alternatives considered

- One admin with a handover procedure: no new code, but approving still
  needs the admin machine.
- Approve on any node and forward to the admin to sign: the admin must be
  online; it moves the problem.
- Delegated approver keys allowed only to add client nodes (TUF-style
  delegation): scoped and fork-free per approver, but a new trust layer, a
  larger contract change, and still needs merging of approvers' additions.
- k-of-n signatures: not needed for one user's machines.

## Decisions (user, 2026-12-01)

All four open questions were answered with the recommended option:


1. Accept the design above as ADR 0010? **Accepted.**
2. `publish_url` in the signed roster (all nodes learn the sync URL and a
   joining node can be told it) versus an admin-only setting (a state field,
   which is a state schema question). **Signed roster.**
3. Should `fleet approve` on a co-admin refuse when the fetch shows a newer
   version that it would otherwise auto-accept, so the operator sees the
   other admin's change first? **No: accept it and show the other admin's
   changes in the plan.**
4. Should `fleet show` name which node holds each root? It needs a
   root-to-node mapping in the roster. **Not in this phase.**

## Implementation notes (2026-12-01)

Settled during implementation and the separate standards and spec reviews:

- The supersede listing shows both sides of each difference: nodes only in
  this node's version, nodes only in the published one, and changed nodes.
  No common ancestor is stored, so it cannot tell which admin made a change.
- A published version older than this node's accepted version means this
  node has unpublished versions. Signing continues with a notice to publish;
  there is nothing to fork-check.
- `--supersede` keeps the rollback rule, so an admin with two unpublished
  versions cannot supersede them with an older published version.
- The fetch before signing skips the roster age warning: the fetched version
  was just signed by another admin. `fleet sync` still applies it.
- Between signing and publishing, a scheduled `fleet sync` on that admin
  fails because the published version is older; it succeeds once published.
- Known limit (user accepted, 2026-12-01): an admin with two or more
  unpublished versions only sees a newer co-admin publication as older, and
  members later accept its version without a chain check, so the co-admin's
  changes can be lost silently. Documented in the contract and guide;
  follow-up in ticket 06. Git publishing prevents it. Ticket 06 (unreleased
  on `main`) narrows it to three or more unpublished versions; ticket 07
  (unreleased on `main`) checks any distance through the chain record
  (`fleet-chain.json`, newest 32), so only a chain it cannot follow (more
  than 32 unpublished, a removed record, versions accepted before it) still
  gets the warning.
- `fleet show` prints the publish URL. `fleet show --json` carries it in the
  embedded roster and adds no top-level field.

## Scope

In scope: roster schema 3, fetch before sign, `fleet sync` on admins,
fork detection, `fleet accept --supersede`, the publish URL command, tests,
ADR 0010, contract (ja authoritative; en, zh-CN), fleet guide (setting up a
co-admin, publishing through Git), glossary.

Out of scope: a publish command or hosting integration, a relay, delegated
or scoped admins, k-of-n signatures, a state schema change, and naming
root holders in `fleet show`.

## Acceptance criteria

1. Schema 3 round-trips canonically; `previous_sha256` and `publish_url`
   are validated; an admin writes schema 3 only with `publish_url`.
2. Two co-admins sharing a publish directory: B signs after A published;
   B's plan shows it accepted A's version first and lists A's changes, and
   B's version chains to it. `fleet approve` does not refuse in this case.
3. B signs without seeing A's published version (offline or race): every
   node that accepted A's version rejects B's with the `--supersede` hint;
   `--supersede` on B lists the lost changes.
4. A fetch failure refuses signing; `--offline` signs with a warning.
5. `fleet sync` on an admin accepts a co-admin's newer version.
6. Schema 1 and 2 fleets behave exactly as in v0.14.0; a v0.14.0 reader
   refuses schema 3 with the upgrade message.
7. Tests on Linux, macOS and Windows CI; docs describe the feature as
   unreleased.

## Dependencies

01 ADR → 02 roster schema 3 → 03 fetch before sign and admin sync →
04 fork detection and supersede → 05 docs.
