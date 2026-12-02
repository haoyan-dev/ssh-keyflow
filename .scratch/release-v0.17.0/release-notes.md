# SSH KeyFlow v0.17.0

This release lets a fleet change without copying files between machines.
`node update` changes only the fields you give in this machine's node
description. On a node that has already joined, `fleet join` sends the
changed description to `fleet approve` as an update of its own entry in the
roster. On a trusted local network, any node that has accepted a roster can
serve it with `fleet serve`, and the other nodes fetch it with
`fleet sync http://...`, with no HTTPS host. The contract now says that text
output is for people; scripts should rely on `--json` output and exit codes.

## Changes since v0.16.0

- **`node update` (new).** It takes the same flags as `node set`, all
  optional, and changes only the fields given, keeping the rest and the node
  ID. A given list replaces the stored one. `--login-account ""` and
  `--sshd-config ""` return to the defaults, as does `--port 22`. Dropping a
  role drops its fields. The plan shows each change as `old -> new`. An
  unchanged result exits 0 without asking for a terminal; a change asks for
  `yes` on a real terminal, as `node set` does (`--dry-run` needs none).
  Afterwards it says how to get the change into the roster for this kind of
  node: `fleet sign` on an admin node, or `fleet approve` plus `fleet join`
  on another node. `node set` is unchanged.
- **`fleet join` updates a joined node's entry.** In v0.16.0, `fleet join`
  on a node that already pinned a fleet failed and pointed to `node export`,
  `fleet add`, `fleet export` and `fleet accept`. Now the node sends its
  current description to `fleet approve` on an admin node of the same fleet.
  The admin sees the `fleet add` replacement plan, and the node accepts the
  new version under its pinned roots, still after `yes`. `fleet join` refuses,
  with guidance, in these cases:
  - the admin node is in another fleet (run `fleet leave` first);
  - this node holds a fleet root key (use `fleet sign`);
  - accepting the version would need `fleet accept --repin` or
    `--supersede` (the error says how to get the files);
  - the admin node closes the connection without a decision. An admin node
    before v0.17.0 cannot read an update, so the error says both nodes need
    v0.17.0 or later.
- **`fleet approve`:** its banner says that a node of this fleet can also
  use it to update its entry, and the received update shows as the
  `fleet add` replacement plan. In a fleet with a publish URL, after any
  signed join (a first join or an update), it reminds the admin to publish
  the version with `fleet export`.
- **`fleet serve` (new).** Any node that has accepted a roster serves the
  accepted version's `roster.json`, `roster.json.sig` and `fleet-root.pub`
  over plain HTTP. These are the same bytes `fleet export` writes, read from
  the state on each request, so a new version is served without a restart.
  - It listens on TCP port 7423 on all interfaces by default;
    `--listen <host:port>` changes that.
  - At startup it prints one `fleet sync` URL per address of this machine, a
    firewall note, and a note that anyone who can reach the port can read the
    roster.
  - It answers `GET` and `HEAD` for those three paths only: other paths get
    404, other methods 405, and a state that cannot be read while it runs
    gets 500. Each request is logged to stderr in one line.
  - It exits 1 when the state cannot be read or no roster is accepted at
    startup, when it cannot listen, and when this node leaves its fleet while
    it runs. It runs in the foreground until
    interrupted. The app installs no service; the fleet guide shows systemd,
    launchd and Task Scheduler setups and how to remove them.
- **`fleet sync` accepts `http://`** as well as `https://`. The redirect
  limit is unchanged, and a redirect to `http://` is refused once any earlier
  hop was `https://`. The checks after the fetch are unchanged.
  `fleet publish-url set` and the fetch before signing stay `https://` only.
- **Windows:** saving `state.json` retries the rename for about one second
  when another process (such as a `fleet serve` request) has the file open,
  instead of failing at once.
- **Text output.** The contract now says that text output is for people.
  Scripts can rely only on `--json` output, exit codes, the `--version`
  output and the `keys public` output. Other text wording and layout may
  change in a MINOR release, and the release notes will say so. A shared
  formatter was added for later readability work; no command uses it yet.
- New dependency: `golang.org/x/text` v0.44.0, for display-width alignment
  in the formatter. Its license is in `THIRD_PARTY_NOTICES.txt`.
- The documentation updates the contract, the fleet and CLI guides, the
  glossary ("LAN serving") and the README command lists in Japanese, English
  and Simplified Chinese. The new ADR 0011, which amends ADR 0009, is in
  Japanese only, as ADRs are not translated.

## Breaking changes and migration

- **Breaking change (`fleet join` on a pinned node):** v0.16.0 refused it
  with exit code 1. v0.17.0 connects to the admin node and, after `yes` on
  both sides, replaces this node's entry in the roster. Scripts that relied
  on the refusal must check `fleet show --json` themselves before running
  `fleet join`. An update needs v0.17.0 or later on both the joining node and
  the admin node; with an older admin node, nothing is signed or changed.
- **Breaking change (text output contract):** the text formats the
  contract used to promise are no longer promised:
  - the `Run fleet apply to write the roster to this node's SSH files.` line
    after `fleet join` and `fleet sync`;
  - the `Publish URL:` line of `fleet show`;
  - the table layout of `keys list`;
  - the `(no line ending)` marker in `fleet apply` diffs;
  - the `already missing` and `requires review` wording in the `fleet leave`
    plan and result.

  This release does not reformat them, but later MINOR releases will.
  Scripts that parse text output should use `--json` output and exit codes
  instead.
- **`fleet sync http://` (compatible):** v0.16.0 treated an `http://` URL
  as a usage error (exit code 2); v0.17.0 fetches it. A node that runs
  v0.16.0 or earlier can still accept what `fleet serve` serves with
  `fleet accept`, but cannot sync from it.
- **Upgrading:** no migration step. The state schema (v4), the roster
  format and the chain record are unchanged.
- **Downgrading:** v0.16.0 reads the same state. On v0.16.0, `node update`,
  `fleet serve` and `fleet sync http://` are not available, and `fleet join`
  on a pinned node fails again. Before downgrading, remove any `fleet serve`
  service (see the fleet guide), and switch scheduled `fleet sync` jobs back
  to an `https://` URL or to `fleet accept`; otherwise they fail on v0.16.0
  (an `http://` URL is a usage error there).
- **Exposure:** `fleet serve` uses plain HTTP. Anyone who can reach its port
  can read node names, addresses and public keys, and anyone on the path can
  block or delay versions. Tampering is rejected by the signature check, and
  a stalled or stale server shows up as the `--max-age` warning on the nodes
  that sync. Use it only on trusted networks.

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

Prepared against `f9638e715b8ddf1547b3e812806726b9a78ff282`. The final
tagged source and the evidence comparison are added when publishing. Passing
evidence and execution conditions are in `docs/verification.md`.

The new commands were tested on temporary homes over loopback: `fleet join`
updates against a real `fleet approve` and against a simulated pre-v0.17.0
admin node, and `fleet serve` with `fleet sync http://` between two homes.
They were not run between real machines, against a real v0.16.0 binary, or
against real user state. The systemd, launchd, Task Scheduler and firewall
examples in the guide were not run. Local runs were on Windows amd64. CI ran
the tests on Linux, macOS and Windows. Cross-builds are not native runs; the
release workflow's smoke test runs each published archive on its own OS and
CPU.
