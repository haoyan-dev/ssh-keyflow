# SSH KeyFlow v0.14.0

This release adds `fleet leave`, so a node can drop the fleet it pins and
then create or join another one. Its main use is recovering a machine that
ran `fleet init` by mistake when it should have joined an existing fleet.
State stays at schema v4, and the roster format is unchanged.

## Changes since v0.13.0

- **Leave a fleet.** `fleet leave [--dry-run] [--abandon-fleet]` removes the
  fleet from this node's state: the pinned roots, the accepted roster and the
  root key record. Keys, the node description and key creations are kept, and
  the previous state is kept in `state.json.bak` as with every change.
  - Root key files under `~/.ssh/ssh-keyflow/fleet/` are moved, never
    deleted, into a new `fleet/left-<fleet-id>-<UTC time>/`. Files outside
    `fleet/` (such as a key on removable media used through
    `fleet root use`) are named in the plan and left where they are. A
    missing file is skipped. If a move or the save fails, nothing is saved
    and the moved files are put back; any file that cannot be put back is
    named in the error for review.
  - It refuses while `fleet apply` output is still present (run
    `fleet apply --remove` first), when the accepted roster cannot be read,
    and when `fleet/` is not a plain directory (for example a link). It
    never writes SSH files and contacts no other node.
  - It refuses on the only node that can sign a fleet with other nodes,
    because nobody could sign the fleet again. Add a backup root with
    `fleet root add` and `fleet root use` on another node first, or pass
    `--abandon-fleet`. A one-node fleet, such as one made by a mistaken
    `fleet init`, needs no flag.
  - Leaving does not change the roster. When the roster lists this node and
    others, the plan says to run `fleet remove <name>` on the admin node (or,
    for an admin, on a node that can still sign) so other nodes drop it.
  - Like other changes, it shows a plan and needs `yes` on a real terminal;
    `--dry-run` needs neither. On a node that pins no fleet it says there is
    nothing to leave and exits 0.
- **Clearer `fleet init` and `fleet join` messages.** The `fleet init` plan
  now says it creates a new fleet and points to `fleet join` for joining an
  existing one. Its two refusals on a node that already pins a fleet, and the
  `fleet join` refusal on such a node, now name `fleet leave`. Exit codes are
  unchanged.
- **Release automation.** The release workflow now publishes these prepared
  notes with a source section, then downloads the published assets, checks
  them, and runs a native smoke test on all six targets. The published
  binaries are built exactly as before.
- The documentation adds the `fleet leave` contract, a fleet guide step and a
  troubleshooting entry for a mistaken `fleet init`, in Japanese, English and
  Simplified Chinese.

## Breaking changes and migration

- None. No existing command, flag, exit code, JSON field, configuration or
  state schema changes; only the text of three refusals and of the
  `fleet init` plan changed. Updating from v0.13.0 needs no migration.
- **Downgrading** to v0.13.0 reads the state unchanged. A node that already
  left its fleet stays without one, and v0.13.0 has no `fleet leave`.
- **Recovering a mistaken `fleet init`:** on that machine, run
  `fleet apply --remove` if `fleet apply` ran there, then `fleet leave` and
  `fleet join <admin-host>`. Delete the moved `fleet/left-…/` root key once
  you are sure nothing was signed with it.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from
`main`, or download the archive for your OS/CPU and `SHA256SUMS` from this
release. Verify the checksum before extraction and keep
`THIRD_PARTY_NOTICES.txt`. OpenSSH (`ssh` and `ssh-keygen`) is required,
version 8.4 or later for the fleet commands that sign or verify; end users do
not need Go. `fleet leave` does not run `ssh-keygen`. The installers and
dependencies are unchanged since v0.13.0, and installer checksum signing
remains deferred.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `e9d3b8b65d4553e2b9ffd397d54b0db229690e08`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

Confirmation prompts were covered by tests with scripted input, not a live
terminal session. `fleet leave` was tested on temporary homes; nothing ran
against real user state. `fleet leave` refuses a `fleet/` that is a link, but
that refusal was not exercised with a real link, because creating links on
Windows needs extra privileges. Local runs were on Windows
amd64 with OpenSSH 10.2p1. CI ran the tests on Linux, macOS and Windows.
Cross-builds are not native runs; the release workflow's smoke test runs each
published archive on its own OS and CPU.
