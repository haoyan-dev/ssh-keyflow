# SSH KeyFlow v0.13.0

This release completes fleet sync phases 2 to 5 (ADR 0008 and ADR 0009). A
node can now write the accepted roster into its own SSH files, join a fleet
with a one-time code, pull newer rosters from any HTTPS host, and the admin
can remove nodes and manage backup root keys. State stays at schema v4. A
fleet that never adds a second root keeps working with v0.12.0 nodes.

## Changes since v0.12.0

- **Apply the roster (phase 2).** `fleet apply` writes the accepted roster
  into this node's SSH files, following its roles in the roster:
  - `remote`: a managed block of the other client nodes' keys in
    `authorized_keys`. On Windows, an Administrators member gets
    `%ProgramData%\ssh\administrators_authorized_keys`, written only from an
    elevated process.
  - `client`: `~/.ssh/ssh-keyflow/fleet_known_hosts` and `fleet_config` with
    a `Host` alias per remote node, and an `Include` line at the top of
    `~/.ssh/config`.

  It shows a diff per file and asks for `yes`; `--dry-run` only shows it.
  Lines outside the managed block are kept byte for byte, each file is
  replaced atomically, and the previous content is kept in
  `<file>.ssh-keyflow.bak`. An edited block or file needs
  `--overwrite-edited`. A remote file with no key outside the block is
  refused unless `--no-break-glass`. `fleet apply --remove` deletes everything
  `fleet apply` wrote. This is the first command that edits SSH files, and
  only for fleet data; `fleet accept` still never writes them.
- **Join with a code (phase 3).** `fleet approve` on the admin node listens
  on TCP port 7422 (`--listen`, `--timeout`, 1m to 1h) and shows a 12-digit
  code. `fleet join <host[:port]>` on the new node reads the code from the
  terminal, sends its node description and accepts the signed roster after
  `yes`. The session is authenticated with SPAKE2 (RFC 9382) and encrypted
  with AES-256-GCM. The port serves one connection, a wrong code gets no
  second guess, and neither side saves anything before its own `yes`.
- **Sync over HTTPS (phase 4).** Upload the three `fleet export` files to any
  static HTTPS location (object storage, GitHub Pages, a web server). Then
  `fleet sync <https-url>` on each node fetches them and accepts a newer
  version without a prompt, so it can run from cron, launchd or Task
  Scheduler. Every `fleet accept` check applies, sync never pins a root,
  and it never writes SSH files: run `fleet apply` after it. The host can
  withhold updates (the `--max-age` warning detects stale rosters) but
  cannot forge them.
- **Removal and root keys (phase 5).** On the admin node:
  - `fleet remove <node-name-or-id>` signs a version without the node. Other
    nodes drop its keys and host entries on their next accept and
    `fleet apply`.
  - `fleet root add <public-key-file>` adds a root, such as an offline backup
    key. `fleet root retire <fingerprint>` removes one; the signing root
    cannot be retired.

  On any node that pins the fleet, `fleet root use <private-key-file>` makes
  a pinned root's passphrase-protected key this node's signing key. This
  covers switching to a backup key and recovering after losing the admin
  node. Pins follow each accepted roster's root list. A node that missed the
  version listing a new root is told to run `fleet accept --repin <dir>`,
  which repins after `yes`. Rotation is add, then use, then (once every node
  has synced) retire.
- **Roster schema 2.** The roster gains an optional `roots` list of 1 to 8
  Ed25519 root keys. The admin writes schema 1, unchanged from v0.12.0, while
  its signing root is the only root, and schema 2 once a second root is
  added.
- Commands that change state still show a plan and require `yes` on a real
  terminal. `fleet sync` is the exception: it accepts without a prompt.
  Exit codes are unchanged: 0 success or nothing to do, 1 failure, refusal or
  cancel, 2 usage error. No JSON output was added or changed; `fleet show
  --json` lists every pinned root, as before.
- The commands that sign, verify or probe a key with `ssh-keygen` require
  OpenSSH 8.4 or later. These are `fleet approve`, `fleet join`,
  `fleet sync`, `fleet remove` and `fleet root` (`fleet root use` only when
  the key is not already the signing key), in addition to the phase 1
  commands. `fleet apply` does not need it.
- New dependencies for the join protocol: `filippo.io/nistec` v0.0.4 and
  `golang.org/x/crypto` v0.59.0. `golang.org/x/sys` is updated to v0.50.0.
  `THIRD_PARTY_NOTICES.txt` includes their licenses.
- The documentation adds the phase 2 to 5 contract and fleet guide steps
  (apply, join, sync, backup root, rotation, recovery and removal) in
  Japanese, English and Simplified Chinese, and ADR 0009 for static roster
  distribution.

## Breaking changes and migration

- No existing command, flag, exit code, JSON field or state schema changes.
  Updating from v0.12.0 needs no migration.
- **Roster schema 2 is one-way per node.** Once a fleet adds a second root
  (`fleet root add`), it signs schema 2 rosters:
  - v0.12.0 nodes refuse them with "upgrade SSH KeyFlow", so update every
    node before adding a backup root.
  - After a node accepts a schema 2 roster, v0.12.0 cannot read that node's
    `state.json`.
  - To downgrade such a node, restore a `state.json` backed up before it
    accepted that roster.
- **Before updating:** exit SSH KeyFlow and back up `~/.ssh/ssh-keyflow/`
  (including `fleet/` on the admin node) to a separate, access-restricted
  location.
- **Downgrading** a node that never accepted a schema 2 roster: v0.12.0 reads
  its state unchanged. Files written by `fleet apply` stay in place. Run
  `fleet apply --remove` before downgrading if you want them gone.
- **Fleet root key backup:** with phase 5, register an offline backup root
  with `fleet root add`. It is the only way to keep signing after the admin
  node's root key is lost.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from
`main`, or download the archive for your OS/CPU and `SHA256SUMS` from this
release. Verify the checksum before extraction and keep
`THIRD_PARTY_NOTICES.txt`. OpenSSH (`ssh` and `ssh-keygen`) is required,
version 8.4 or later for the fleet commands that sign or verify; end users do
not need Go. The installers are unchanged since v0.12.0, and installer
checksum signing remains deferred.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `b19ac3ec5f805b86dcc076dc0ca3de11afdc03ee`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

Confirmation prompts were covered by tests with scripted input, not a live
terminal session. `fleet approve` / `fleet join` were tested over loopback
within one test process, not between two machines. `fleet sync` was tested
against a local HTTPS test server, not a public host. `fleet apply` was tested
on temporary files, not against a running sshd. Nothing ran against real
user state. Local runs were on Windows
amd64 with OpenSSH 10.2p1, including real `ssh-keygen -Y` signing and
verifying. CI ran the tests on Linux, macOS and Windows. Cross-builds are not
native runs on each target. Published-asset verification is recorded after
publication.
