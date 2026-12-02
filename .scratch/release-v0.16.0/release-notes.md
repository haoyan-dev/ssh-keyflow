# SSH KeyFlow v0.16.0

This release closes the gap where one admin node could silently lose another
admin node's published changes. Before an admin node signs, it now checks an
older published version against its own chain of versions, however many of
its versions are unpublished. If that version came from another admin node,
signing is refused. A new side file, the chain record `fleet-chain.json`,
makes this possible. State stays at schema v4, and fleets without a publish
URL are unchanged.

## Changes since v0.15.0

- **Older published versions are checked.** In a fleet with a publish URL,
  the fetch before signing (`fleet sign`, `fleet add`, `fleet remove`,
  `fleet approve`, `fleet root add`, `fleet root retire`,
  `fleet publish-url set`, also with `--dry-run`) may find a published
  version older than this node's accepted version. That means this node has
  unpublished versions. v0.15.0 showed a notice one version behind and a
  warning two or more behind, and signed. Now the published version's
  SHA-256 is compared with that of the version this node's chain descends
  from:
  - **This node's own version:** the notice to publish with `fleet export`,
    and signing continues.
  - **Another admin node's version, one behind:** refused with exit code 1,
    and nothing is saved. Publish this node's version first. Nodes on the
    published version then reject it as a fork, and `fleet accept
    --supersede` on the other admin node lists the changes to redo.
  - **Another admin node's version, two or more behind:** refused with exit
    code 1, and nothing is saved. Nodes on the published version would
    accept this node's version without a fork error, so the error lists the
    nodes the two versions disagree on. Publish this node's version, then
    redo the other admin node's changes with `fleet add` or `fleet remove`.
  - **The chain cannot be followed that far:** a warning, and signing
    continues, as in v0.15.0.
- **Chain record `fleet-chain.json`.** Next to `state.json`, in a fleet with
  a publish URL, the app records the version, SHA-256 and `previous_sha256`
  of the newest 32 accepted versions that link back from the accepted
  roster. It is written under the state lock before `state.json`. If it
  cannot be written, the save fails and the state is unchanged. Entries that
  no longer link (another fleet's, a superseded fork's) are dropped.
  `fleet leave` removes the file. A missing, invalid or oversized record only
  narrows what can be compared, and it is never used to restore the state.
- The documentation updates the contract, the fleet guide and the glossary
  ("Chain record") in Japanese, English and Simplified Chinese, and ADR 0010
  (Japanese only).

## Breaking changes and migration

- **Breaking change (exit code):** signing on an admin node that v0.15.0
  allowed with a notice or a warning (exit code 0) is now refused with exit
  code 1 when the older published version is another admin node's. Scripts
  that sign on admin nodes must publish this node's version and redo the
  other admin node's changes as the error says. No command, flag, JSON
  field, configuration or state schema changes. Fleets without a publish URL
  are unaffected. Member nodes' commands behave as before; in a fleet with a
  publish URL they also keep the chain record.
- **Upgrading:** no migration step. The record starts with the first save
  after the upgrade. Until it holds the versions in question, for example
  versions accepted with v0.15.0, an older published version gets the
  warning as before. Admin nodes should still publish after every signature
  when publishing directly over HTTPS.
- **Downgrading:** v0.15.0 ignores `fleet-chain.json` and reads the same
  v4 `state.json`, so downgrading needs no restore. After returning to
  v0.16.0, versions accepted under v0.15.0 are missing from the record, so
  checks across them fall back to the warning.
- **Known limit:** when the chain record cannot reach the published version
  (more than 32 unpublished versions, a removed record, or a chain through
  versions accepted with v0.15.0 or earlier), only the warning is shown, and
  the other admin node's changes can still be lost. Publishing through Git
  catches this, because the push is rejected until the admin node pulls.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from
`main`, or download the archive for your OS/CPU and `SHA256SUMS` from this
release. Verify the checksum before extraction and keep
`THIRD_PARTY_NOTICES.txt`. OpenSSH (`ssh` and `ssh-keygen`) is required,
version 8.4 or later for the fleet commands that sign or verify; end users do
not need Go. The installers and dependencies are unchanged since v0.15.0, and
installer checksum signing remains deferred.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `56faf026ec1652c2cb81e6571fbd53c73905f360`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

The older-version checks and the chain record were tested with two admin
nodes on temporary homes and a local HTTPS test server. They were not run
against a real published site or real user state. Local runs were on Windows
amd64. CI ran the tests on Linux, macOS and Windows. Cross-builds are not
native runs; the release workflow's smoke test runs each published archive
on its own OS and CPU.
