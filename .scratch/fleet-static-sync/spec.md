# Fleet sync, phase 4: static HTTPS distribution and `fleet sync`

Status: ready-for-human
Decision: ADR 0008 phase 4 (中継サーバー、静的配置、定期的な `sync`), narrowed
by ADR 0009 (`docs/adr/0009-static-roster-distribution.md`).
Base: `feat/fleet-join` (phase 3, PR #52), stacked so the contract sections
do not conflict; the code does not depend on phases 2 and 3.

## Decisions from the user (2026-11-30)

- Distribution: a static HTTPS URL only. The admin publishes the three files
  of `fleet export` anywhere served over HTTPS (S3, GitHub Pages, nginx); no
  relay server is built. ADR 0009 records the change from ADR 0008's
  relay default.
- `fleet sync` verifies and accepts a newer version unattended. SSH files
  change only through a manual `fleet apply` with its diff and `yes`.
- Scheduling is documented only (cron, launchd, Task Scheduler lines); the
  app installs nothing.

## Decisions made in this spec (defaults; the user approved all phases)

- No new publish command: `fleet export --out <dir>` already writes
  `roster.json`, `roster.json.sig` and `fleet-root.pub`, the files served.
- The URL is an argument on every run, `fleet sync <https-url>`, so the
  schedule line holds it and the state schema stays v4.
- Sync never pins: the node must already pin the fleet (through
  `fleet accept` or `fleet join`), and the served root must be a pinned
  root. Sync on the admin node (holding the root key) is refused: it signs
  the roster and has nothing newer to fetch.
- Integrity comes from the signature, as for files. HTTPS is required anyway
  so a network observer cannot read the roster (names, addresses) or
  substitute a stale copy without the server's certificate.

## Objective and scope

Nodes catch up with new roster versions on a schedule without files carried
by hand, and without any trust in the host serving them.

In scope: `fleet sync`, the HTTPS fetch with limits, docs including the
schedule lines and how to publish the export, ADR 0009.

Out of scope: a relay server or mailbox; join over a relay; push or
notification; automatic `fleet apply`; installing a scheduler entry;
storing the URL; revocation, key rotation, backup root (phase 5).

## Command

`ssh-keyflow fleet sync <https-url> [--max-age <days>] [--dry-run]`

- `<https-url>`: an absolute `https://` URL of the directory holding the
  three files; a missing trailing `/` is added. A URL with another scheme,
  user info, a query or a fragment is a usage error (exit 2).
- Fetches `<url>roster.json`, `<url>roster.json.sig` and
  `<url>fleet-root.pub` with GET into a new temporary directory and runs the
  `fleet accept` plan on it, with every check of roster-format 2 (signature
  by a pinned root, canonical form, same fleet, no rollback, same version
  same bytes, age warning).
- Requires a pinned fleet with an accepted roster and no fleet root key on
  this node.
- A newer valid version is saved without a prompt and without a terminal,
  printing `Accepted roster version N ...` and
  `Run fleet apply to write the roster to this node's SSH files.`. The same
  version prints `already accepted; nothing to do` and exits 0. `--dry-run`
  fetches and verifies but saves nothing.
- HTTP: status 200 only; at most 5 redirects, each to `https://`; a
  30-second timeout per file; each body within the file's limit
  (roster 1 MiB, signature and root as in `fleet accept`). Proxies come from
  the standard environment variables.

Exit codes: 0 accepted, up to date or dry run; 1 fetch failure, rejection or
any other failure (nothing saved); 2 usage.

## Acceptance criteria

1. Sync accepts a newer version served over HTTPS without a prompt or a
   terminal, and the same version again changes nothing.
2. Every `fleet accept` rejection applies (unpinned root, bad signature,
   modified roster, rollback, same version with other bytes, other fleet),
   and nothing is saved.
3. A node with no pinned fleet, or the admin node, is refused before any
   request.
4. Non-HTTPS URLs, user info, queries and fragments are usage errors; a
   redirect to `http://`, a non-200 status, an oversized body and a timeout
   fail with exit 1 and save nothing.
5. `--dry-run` saves nothing.
6. Tests run against a local TLS test server on Linux, macOS and Windows CI.
7. The contract and ja/en/zh-CN docs describe `fleet sync` as unreleased on
   `main`, with how to publish `fleet export` output byte for byte and the
   schedule lines for cron, launchd and Task Scheduler.

## Dependencies

01 sync (fetch + command) → 02 docs and ADR. Branch `feat/fleet-sync`.

## Amendments after review (2026-11-30)

- Redirect limit: the first version followed only 4 redirects (`len(via) >=
  5`). It now follows exactly 5 and refuses the 6th; a test serves a chain
  of 5 and 6 hops.
- Output: a successful sync also prints `fleet sync accepts verified roster
  version N without a prompt.` before saving, so a scheduler's log records
  why no prompt appeared. Kept; the contract's "ends with `Run fleet apply
  …`" is unchanged.
- Guides: added the `.gitattributes` `* -text` advice to back "publish byte
  for byte". The Windows example uses `Register-ScheduledTask` with the
  absolute path from `Get-Command`, and the cron line uses an absolute path,
  matching the PATH note.
- Tests: criterion 2 now covers bad signature, same version with other
  bytes and other fleet; criterion 4's timeout test shortens the per-file
  limit (`SetFetchTimeout`) and stalls the body, not the client timeout.
- Standards: one table of the three files and limits (`rosterFileLimits`)
  shared by `fleet accept` and sync; one `requireMaxAge` check; the CLI's
  `noTerminal` need wires no confirmation; size errors use "exceeds N
  bytes"; GLOSSARY (3 locales) records that ADR 0009 drops the relay.
