# Fleet sync, phase 2: apply the roster to SSH files

Status: ready-for-agent
Decision: ADR 0008 phase 2 (`docs/adr/0008-signed-fleet-roster.md`); design in
`.scratch/fleet-sync/design.md` §4.3, §6 and §7.
Base: `origin/main` c576b10 (v0.12.0 plus its publication audit).

## Relation to earlier ADRs

Phase 2 is the first phase that edits SSH files. It reverses, for fleet data
only, ADR 0001 (no ownership or editing of SSH config / Include) and ADR 0007
(`authorized_keys` placed by hand; known_hosts and SSH config never edited).
ADR 0008 already records this reversal under 適用; this spec does not change
it. Keys outside a fleet keep the ADR 0007 behaviour: `keys public` output is
placed by hand.

## Decisions from the user (2026-11-30)

- Windows admin accounts: when elevated, apply writes
  `administrators_authorized_keys` and sets its ACL; without elevation it
  stops with guidance and changes nothing. No self-elevation through UAC.
- Break-glass: apply refuses when the login account would have no key outside
  the managed block; `--no-break-glass` allows it.
- Trigger: `fleet apply` runs only when the user runs it, with its own diff and
  confirmation. `fleet accept` only verifies and stores. Phase 4 `sync` may
  chain them later.
- Include: after confirmation, apply inserts one marked `Include` line at the
  top of `~/.ssh/config`, creating the file if it is missing;
  `fleet apply --remove` removes it.
- The proposed defaults (markers with a digest, file names, one backup per
  file, `--remove`, skipping the node's own entries, no
  `AuthorizedKeysCommand`, no state schema v5) are accepted. The user
  approved implementing every phase; merging to `main` stays with the user.

## Decisions already fixed by ADR 0008 and phase 1

- Remote: rewrite only a tool-owned 管理ブロック in the login account's
  `authorized_keys`; never touch lines outside it.
- Client: app-owned known_hosts and SSH config, included once from
  `~/.ssh/config`, giving `ssh <node-name>` aliases with `HostKeyAlias` and
  `StrictHostKeyChecking yes`.
- v0.10.0's `~/.ssh/ssh-keyflow/known_hosts` and `~/.ssh/ssh-keyflow/config`
  are neither read nor adopted.
- Every apply shows a diff, writes atomically and supports `--dry-run`.
- Apply reads only the accepted, verified roster in state.

## Objective and scope

A node applies the accepted roster to its own SSH files: as a remote it accepts
the fleet's client keys, and as a client it can `ssh <node-name>` to every
remote with a pinned host key.

In scope: `fleet apply` and `fleet apply --remove`; the managed-block format
and edit detection; Windows user and admin `authorized_keys` with ACL handling;
the app-owned `fleet_known_hosts` and `fleet_config`; the marked `Include`;
diff, `--dry-run`, atomic writes and backups; the break-glass rule.

Out of scope: `join`/`approve` and SPAKE2 (phase 3); relay, static backend and
scheduled `sync` (phase 4); revocation UX, key rotation, backup root key
(phase 5); CA mode; `AuthorizedKeysCommand`; changing `sshd_config` or
installing sshd.

## Command

`ssh-keyflow fleet apply [--remove] [--dry-run] [--overwrite-edited]
[--no-break-glass] [--max-age <days>]`

- Desired state follows this node's entry in the accepted roster, not the
  local description: the remote block exists only with the `remote` role, the
  client files and `Include` only with the `client` role. Files of a role the
  node does not hold are cleaned up. `--remove` makes every file's desired
  state empty and needs no roster.
- A node missing from the accepted roster stops with guidance to ask the admin
  to `fleet add` it.
- Terminal and confirmation follow `fleet accept`: a settled apply (no file
  changes) needs no terminal; otherwise one `yes` covers every file. Exit 0,
  1 (failure, nothing or only the files reported as written changed), 2
  (usage).
- The roster age warning of `fleet show` is printed to stderr.

## File formats

Remote block (LF, or CRLF when the file already uses CRLF):

```text
# BEGIN ssh-keyflow fleet <fleet-id> roster <version> sha256:<hex> (managed; do not edit)
<type> <base64> ssh-keyflow:<node-name>
# END ssh-keyflow fleet <fleet-id>
```

`<hex>` is the SHA-256 of the body lines joined with LF, each ending in LF.
Body: one line per client key of every roster node with the `client` role
except this node, sorted by node id then key. A body that no longer matches
its digest, a begin without an end, nested or repeated blocks, or a block of
another fleet is reported and left alone, and apply stops before writing any
file (amended 2026-11-30 after the spec review: a partial apply would leave
the client and remote halves inconsistent); `--overwrite-edited` replaces an
edited body, and `--remove` deletes blocks of any fleet. A new block is
appended at the end; an existing block is replaced in place.

Client files in `~/.ssh/ssh-keyflow/`:

- `fleet_known_hosts`: `<node-id> <type> <base64>` per host key of every remote
  except this node.
- `fleet_config`: one `Host <node-name>` per remote except this node, with
  `HostName` (the first roster address), `Port`, `User` (override or common),
  `HostKeyAlias <node-id>`, `UserKnownHostsFile ~/.ssh/ssh-keyflow/fleet_known_hosts`,
  `StrictHostKeyChecking yes`, `IdentityFile` for each of this node's client
  keys and `IdentitiesOnly yes`.
- Both begin with `# ssh-keyflow fleet <fleet-id> roster <version> sha256:<hex>
  (managed; do not edit)`, the digest covering the lines after it. A file of
  that name without a valid header, or with a changed body, is left alone
  unless `--overwrite-edited`.

`Include` in `~/.ssh/config`, inserted as the first two lines:

```text
# ssh-keyflow: fleet aliases (fleet apply --remove deletes these two lines)
Include ~/.ssh/ssh-keyflow/fleet_config
```

## Acceptance criteria

1. The remote block, client files and `Include` match the formats above, built
   from the accepted roster, skipping this node's own entries.
2. Lines outside the block are preserved byte for byte. The only outside change
   is a line ending added to an unterminated last line before a new block, and
   the diff shows it.
3. Each written file is replaced atomically (temporary file in the same
   directory, then rename), keeps its mode or ACL, and its previous content is
   kept in `<file>.ssh-keyflow.bak` (replaced on each apply). Links are
   refused. A file that changes between the plan and the write stops apply.
   `--dry-run` prints the same diff and writes nothing.
4. The remote target is the login account's `~/.ssh/authorized_keys`. On
   Windows, for an account in the Administrators group it is
   `%ProgramData%\ssh\administrators_authorized_keys`, written only from an
   elevated process with an ACL of Administrators and SYSTEM only; without
   elevation apply stops with guidance and changes nothing (`--remove`, or a
   node without the `remote` role, skips it with a note). Apply as a remote stops when the current user is not the
   node's login account.
5. `Include` is added only with the `client` role, never duplicated (an
   existing unmarked `Include` of the same file counts), and removed with its
   marker by `--remove` or when the role is dropped.
6. Apply refuses, unless `--no-break-glass`, when the remote file would have no
   key line outside the managed block. `fleet accept` never writes SSH files.
7. Tests cover the block parser, preservation, edit detection, atomicity,
   break-glass, the client files and the Windows ACL (on Windows CI), on Linux,
   macOS and Windows CI. The contract and ja/en/zh-CN docs describe the command
   and files as unreleased on `main`; the release that ships it removes that
   note.

## Dependencies

01 SSH file writer and managed-block format → 02 remote apply and Windows ACL →
03 client apply and Include → 04 removal, break-glass and CLI → 05 contract and
docs. Implemented on one branch, `feat/fleet-apply`; merging is the user's.
