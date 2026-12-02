# SSH KeyFlow v0.17.1

This patch release fixes a crash in `fleet add <dir>` and `fleet accept <dir>`.
Nothing else changes from v0.17.0.

## Changes since v0.17.0

- **`fleet add <dir>` and `fleet accept <dir>` no longer crash.** From
  v0.12.0, which introduced them, through v0.17.0, both commands panicked
  with a nil pointer dereference, with or without `--dry-run`, whenever the
  directory passed the first checks. Input refused by those checks, and
  `fleet add` without `--dry-run` and without a terminal, still exited 1 (2
  for a missing directory, a usage error). The panic exited with status 2,
  the same code as a usage error, and changed nothing.
  The commands built their plan from options that had not yet been given
  their defaults, so the plan had no way to run `ssh-keygen`. They now set
  their defaults first, like every other fleet command. A regression test
  runs both commands with no Runner, as the CLI does.

  With the fix, they behave as the contract describes:
  - `--dry-run` shows the plan without a terminal and exits 0;
  - a change asks for `yes` on a real terminal, and exits 1 without one;
  - accepting a roster that is already accepted succeeds without a terminal;
  - a roster or node directory that fails a check is refused with exit 1.

## Compatibility and migration

No breaking change. Commands, flags, JSON output, exit codes for working
commands, configuration, the state schema (v4), the roster format, the
installers and the distribution formats are unchanged from v0.17.0. No
migration is needed. A script that read exit 2 from these two commands as a
usage error now sees the documented 0 or 1.

Until you update:
- to add a node, use `fleet join` with `fleet approve` (from v0.13.0)
  instead of `fleet add`;
- to update a joined node's entry, use the same pair with both nodes on
  v0.17.0 or later. On v0.14.0 to v0.16.0 the only path is
  `fleet apply --remove`, `fleet leave` and a new `fleet join` on the node.
  That removes its fleet-managed SSH entries until it applies the new
  version, including the `authorized_keys` block, so run it from a local
  session, not over a fleet-managed key. On v0.13.0 there is none. Updating
  first is simpler;
- to receive new roster versions on a node that has already accepted one,
  use `fleet sync` (from v0.13.0; on admin nodes from v0.15.0) instead of
  `fleet accept`. It needs an HTTPS location, or `fleet serve` on the local
  network from v0.17.0.

Downgrading to v0.17.0 needs no state restore, but brings the crash back.

## Installation and update

Exit SSH KeyFlow before updating. Use the source-hosted installers from
`main`, or download the archive for your OS/CPU and `SHA256SUMS` from this
release. Verify the checksum before extraction and keep
`THIRD_PARTY_NOTICES.txt`. OpenSSH (`ssh` and `ssh-keygen`) is required,
version 8.4 or later for the fleet commands that sign or verify; end users do
not need Go. The installers are unchanged since v0.16.0, and installer
checksum signing remains deferred.

Archives support Windows, Linux and macOS on amd64 and arm64. The release
consists of six archives and one checksum manifest. The installers remain
source-hosted.

## Verification and limits

Prepared against `0065f002e7925a4f3f0258748c28d7f0242a31e0`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

The fixed commands were run through the built binary on temporary homes on
Windows amd64: dry runs, refusals, and the terminal check without a terminal.
A real signing `fleet add`, which asks for the passphrase on a terminal, was
not run through the binary; the app tests sign with it. The publish-URL
catch-up path of `fleet add` was not run. CI runs the tests on Linux, macOS
and Windows, and the release workflow's smoke test runs each published
archive on its own OS and CPU.
