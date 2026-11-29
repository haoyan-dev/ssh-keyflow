# SSH KeyFlow v0.12.0

This release adds fleet sync phase 1 (ADR 0008). An admin node signs a roster
of your nodes and their public keys with a fleet root key. Other nodes receive
the roster as files and accept it only after verifying it against the root
public key they pinned. Phase 1 stops there: it never writes
`authorized_keys`, known_hosts or SSH config, and never connects over the
network. The state file moves to schema v4 the first time you change
something, and v0.11.0 cannot read schema v4.

## Changes since v0.11.0

- New `node` commands describe this computer:
  - `node set` creates or replaces the node description: name, roles
    (`client` and/or `remote`), the client key, and for a remote its
    addresses, port, login account and `sshd_config`. Remote host public keys
    are read from the `HostKey` lines of `sshd_config`, or from sshd's default
    host key files when there are none; private host keys are never opened.
  - `node show [--json]` shows it, and `node export --out <dir>` writes it as
    `node.json` for the admin node.
- New `fleet` commands sign, distribute and accept the roster:
  - `fleet init --login-account <account>` creates the passphrase-protected
    Ed25519 fleet root key at `~/.ssh/ssh-keyflow/fleet/root_ed25519` and
    signs roster version 1.
  - `fleet add <dir>` adds or replaces a node from its `node.json` and signs
    the next version. `fleet sign` signs the next version with the admin
    node's current description.
  - `fleet export --out <dir>` writes `roster.json`, `roster.json.sig` and
    `fleet-root.pub`.
  - `fleet accept <dir>` verifies the signature, pins the root on first use
    after you compare its fingerprint, and rejects a different root, a lower
    version, different content under the same version, another fleet, or a
    non-canonical roster. Accepting the same roster again changes nothing.
  - `fleet show [--json] [--max-age <days>]` shows the accepted roster.
    `fleet show` and `fleet accept` warn when the roster is older than
    `--max-age` (default 30 days).
- Commands that change state show a plan and require typing `yes` on a real
  terminal; `--dry-run` shows the plan and changes nothing. Exit codes are
  unchanged: 0 success, 1 failure or cancel, 2 usage error.
- New automation JSON: `node show --json` returns `node` and `is_admin`;
  `fleet show --json` returns `fleet`. `keys list --json` is unchanged.
- `keys remove` now refuses a key that the node description uses as its client
  key (exit code 1). Change it first with `node set`.
- Signing and verifying use the native `ssh-keygen -Y` and require OpenSSH 8.4
  or later. Only `fleet init`, `fleet sign`, `fleet add` and `fleet accept`
  need it; key management requirements are unchanged.
- The documentation adds a fleet guide and the phase-1 contract in Japanese,
  English and Simplified Chinese.

## Breaking changes and migration

- **State schema v4:** the first change made with v0.12.0 (any changing
  command, including `keys create`) copies the original `state.json`
  unchanged to `~/.ssh/ssh-keyflow/state.v3-<UTC time>.json`, then saves
  schema v4. Every v3 record carries over. Reading alone changes nothing;
  `keys list`, `node show`, `fleet show`, `node export`, `fleet export` and
  `--dry-run` print a notice on stderr. A v1/v2 state from v0.10.0 or earlier migrates straight to v4 with
  the same rules as in v0.11.0.
- **Before updating:** exit SSH KeyFlow and back up `~/.ssh/ssh-keyflow/` to a
  separate, access-restricted location.
- **Downgrading:** v0.11.0 and older cannot read schema v4.
  1. Exit SSH KeyFlow.
  2. Back up the current `~/.ssh/ssh-keyflow/`.
  3. Restore `state.v3-<UTC time>.json` as `state.json`.

  The restored file has no node description, fleet or accepted roster, and no
  keys created or imported after the migration. `state.json.bak` becomes v4
  after the next change, so use the archive. The files in `fleet/` are no
  longer referenced; a later `fleet init` refuses to overwrite them.
- **Fleet root key backup:** the root key cannot be recreated. If it is lost,
  the fleet cannot sign a new roster version. Back up
  `~/.ssh/ssh-keyflow/fleet/` with the state on the admin node.
- **`keys remove`:** scripts that remove a key used as the node's client key
  now get exit code 1 instead of success.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from `main`,
or download the archive for your OS/CPU and `SHA256SUMS` from this release.
Verify the checksum before extraction and keep `THIRD_PARTY_NOTICES.txt`.
OpenSSH (`ssh` and `ssh-keygen`) is required, version 8.4 or later for the
fleet commands; end users do not need Go. The installers, dependencies and
third-party notices are unchanged since v0.11.0.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `f5c88971031a482142365049391bc689427cd15d`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

Confirmation prompts were covered by tests with scripted input, not a live
terminal session. Local runs were on Windows amd64 with
OpenSSH_for_Windows_9.5p2, including real `ssh-keygen -Y` signing and
verifying. CI ran the tests on Linux, macOS and Windows; its logs do not show
which OpenSSH version each runner used. Migration was tested with
fixtures, not real user state. Cross-builds are not native runs on each
target. Published-asset verification is recorded after publication.
