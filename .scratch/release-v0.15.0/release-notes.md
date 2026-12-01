# SSH KeyFlow v0.15.0

This release adds co-admin nodes: several chosen machines can approve joins
and sign the fleet roster, not only one admin node. Each admin node fetches
the published roster before it signs, so it builds on the other admin nodes'
versions, and forks are detected and can be recovered. State stays at schema
v4. Fleets that do not set a publish URL keep their roster format.

**Upgrade every node before running `fleet publish-url set`.** That command
switches the roster to schema 3, which v0.14.0 and earlier reject.

## Changes since v0.14.0

- **Co-admin nodes.** A co-admin node is an admin node whose signing key is
  one of the fleet's roots, set up as before with `fleet root add` on an
  admin node and `fleet root use` on the co-admin node. No new role or trust
  model. The design is ADR 0010.
- **Publish URL and roster schema 3.** `fleet publish-url set <https-url>`
  (admin node; `--dry-run`, `--offline`) signs the next roster version with
  the `https://` directory where the fleet export is published, the same URL
  as `fleet sync`. From that version the roster is schema 3. It adds
  `publish_url` and `previous_sha256` (the SHA-256 of the version it was
  signed on top of). An admin node still writes the lowest schema that holds
  the content, so a fleet without a publish URL stays on schema 1 or 2.
  `fleet show` prints a `Publish URL:` line. `fleet show --json` carries
  `publish_url` inside the roster object and adds no top-level field. No
  command removes a publish URL.
- **Fetch before signing.** In a fleet with a publish URL, `fleet sign`,
  `fleet add`, `fleet remove`, `fleet approve`, `fleet root add`,
  `fleet root retire` and `fleet publish-url set` on an admin node first
  fetch the published export with the checks of `fleet sync`. `--dry-run`
  fetches too.
  - A newer version from another admin node is accepted first. The plan
    shows its changes, and the new version is signed on top of it.
    `fleet approve` does the same instead of refusing.
  - If the published version is this node's version, signing continues. If
    it is older, this node has unpublished versions: the plan says to publish
    them, and signing continues.
  - A fork, a published version that drops this node's signing root, or a
    failed fetch is refused, and nothing is saved.
  - `--offline` skips the fetch on these commands and warns that a fork is
    possible. In a fleet without a publish URL it does nothing.
  - After signing, the plan says to publish the version with `fleet export`
    before any admin node signs again. Publishing stays the user's step. The
    fleet guide shows publishing through Git, where a second admin node's
    push is rejected until it pulls.
- **`fleet sync` on admin nodes.** `fleet sync` no longer refuses an admin
  node, in any fleet. It accepts a newer version signed by any pinned root
  under the usual sync rules. Between signing and publishing, `fleet sync`
  on that admin node fails as a rollback (exit 1); it succeeds once the
  version is published. The `fleet root use` plan now says this.
- **Forks and `fleet accept --supersede <dir>`.** In a fleet with a publish
  URL, every node rejects with `the fleet forked; rejected`:
  - the same version with other content;
  - a version N+1 that was not signed on top of its accepted version N.

  The error names `fleet accept --supersede <dir>`, which replaces this
  node's version with the received one after `yes`. On an admin node the
  plan first lists the nodes the two versions disagree on, so the user can
  redo this node's changes. `fleet sync` never supersedes, and a rollback is
  refused even with `--supersede`. In a fleet without a publish URL, forks
  are rejected as in v0.14.0 and `--supersede` has no effect.
- The documentation adds the co-admin contract, a fleet guide step for
  setting up a co-admin node and publishing through Git, and glossary
  entries, in Japanese, English and Simplified Chinese.

## Breaking changes and migration

- No existing command, flag, exit code, JSON field, configuration or state
  schema changes incompatibly. The new commands and flags are additions. The
  one change to existing behaviour is that an admin node's `fleet sync`, which
  used to be refused with exit code 1, now syncs. A fleet that never sets a
  publish URL needs no migration.
- **Adopting co-admin nodes:**
  1. Upgrade every node in the fleet to v0.15.0.
  2. Back up `~/.ssh/ssh-keyflow/state.json` on each node.
  3. On the admin node, run `fleet publish-url set <https-url>`, then
     publish the version there with `fleet export`.
  4. Add a co-admin node with `fleet root add` (admin node) and
     `fleet root use` (co-admin node), as described in step 9 of the fleet
     guide.
- **Downgrading:** a node that has accepted a schema 3 roster cannot go back
  to v0.14.0 or earlier. Those versions reject the accepted roster in
  `state.json` with "upgrade SSH KeyFlow". Restore the `state.json` backup
  taken before the upgrade, which loses acceptances and signatures made after
  it. A node that never accepted schema 3 downgrades unchanged.
- **Known limit:** when an admin node holds two or more unpublished versions
  and another admin node publishes in the meantime, the other admin node's
  changes can be lost without a warning. `--supersede` cannot undo this.
  Publishing through Git catches it, because the push is rejected until the
  admin node pulls. When publishing directly over HTTPS, publish after every
  signature.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from
`main`, or download the archive for your OS/CPU and `SHA256SUMS` from this
release. Verify the checksum before extraction and keep
`THIRD_PARTY_NOTICES.txt`. OpenSSH (`ssh` and `ssh-keygen`) is required,
version 8.4 or later for the fleet commands that sign or verify; end users do
not need Go. The installers and dependencies are unchanged since v0.14.0, and
installer checksum signing remains deferred.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `0a613b7db04046fd729c4ac7d3e973508bec0b3c`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

Co-admin signing, fetching, sync and supersede were tested with two admin
nodes on temporary homes and a local HTTPS test server. They were not run
against a real published site or real user state. Confirmation prompts were
covered by tests with scripted input, not a live terminal session. Local runs
were on Windows amd64 with OpenSSH 10.2p1. CI ran the tests on Linux, macOS
and Windows. Cross-builds are not native runs; the release workflow's smoke
test runs each published archive on its own OS and CPU.
