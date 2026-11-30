# Fleet sync, phase 3: join and approve over SPAKE2

Status: ready-for-agent
Decision: ADR 0008 phase 3 (`docs/adr/0008-signed-fleet-roster.md`, 参加);
design in `.scratch/fleet-sync/design.md` §4.4.
Base: `feat/fleet-apply` (phase 2, PR #51), stacked so the contract sections
do not conflict; the code does not depend on phase 2.

## Decisions from the user (2026-11-30)

- Transport: the admin listens on TCP. `fleet approve` prints its addresses,
  port and a one-time code; the new node runs `fleet join <host[:port]>` and
  types the code. Phase 4 adds the relay mailbox as a second transport.
- PAKE: RFC 9382 `SPAKE2-P256-SHA256-HKDF-HMAC` on `filippo.io/nistec`,
  checked against the RFC's P-256 test vectors. The channel after it uses
  stdlib HKDF-SHA256 and AES-256-GCM.
- Code: 12 random digits shown as `4821-9067-3315` (about 40 bits).
- After a join the new node accepts the roster (pinning the root after a
  `yes`) and suggests `fleet apply`; it never applies by itself.

## Decisions made in this spec (defaults; the user approved all phases)

- Commands live under `fleet` like the phase 1 commands: `fleet approve`
  and `fleet join`. ADR 0008 writes them as `join` / `approve`.
- `w` = scrypt(code digits, salt `ssh-keyflow fleet join v1`, N=32768, r=8,
  p=1, 40 bytes) mod p (RFC 9382 §3.2: MHF output 64 bits longer than p).
  This adds `golang.org/x/crypto` (scrypt only).
- One code, one connection, one attempt: approve serves the first TCP
  connection only and then exits whatever happens. A wrong code fails key
  confirmation and burns the session, so an attacker gets one online guess
  per code (about 2^-40).
- The received files are written to a new private temporary directory, and
  the existing `fleet add` / `fleet accept` plans run on it, so every
  phase 1 check applies unchanged.
- No `--dry-run`: a session cannot be replayed. No JSON output. No state
  schema change (v4).

## Objective and scope

A new node joins the fleet without copying files by hand: the admin approves
it after comparing name, roles and fingerprints, and the node pins the root
over a channel authenticated by the one-time code.

In scope: `fleet approve`, `fleet join`, the SPAKE2 package with RFC vectors,
the framed AES-GCM channel, the message formats, timeouts, docs.

Out of scope: the relay and static backends, `sync` (phase 4); key rotation
by re-join, revocation, backup root key (phase 5); `join` of a node that
already pinned a fleet (refused with guidance to use `node export` /
`fleet add` / `fleet accept`); QR or offline join (phase 1 files remain).

## Commands

`ssh-keyflow fleet approve [--listen <host:port>] [--timeout <duration>]`

- Admin node only, after a finished `fleet init`; needs a real terminal (it
  asks for `yes` and ssh-keygen asks for the passphrase).
- Listens on `--listen` (default `:7422`), prints the listening port, this
  machine's non-loopback addresses and the code, then waits up to
  `--timeout` (default 10m, 1m to 1h) for one connection.
- After the handshake it reads the node description, shows the same plan as
  `fleet add` (name, roles, fingerprints, replacement of a known ID), asks
  `yes`, signs the next version, and sends the roster, signature and root
  public key. Declining sends a refusal and changes nothing.

`ssh-keyflow fleet join <host[:port]>` (port default 7422)

- Needs `node set` first, no pinned fleet, and a real terminal. Asks for the
  code (digits; spaces and `-` ignored; not taken from argv so it stays out
  of shell history and process lists).
- After the handshake it sends `node.json` (as `node export` writes it),
  waits for the admin's decision, then runs the `fleet accept` plan on the
  received files: it shows the root fingerprint and fleet ID, asks `yes`,
  pins the root and accepts the version. It ends with
  `Run fleet apply to write the roster to this node's SSH files.`

Exit codes: 0 success, 1 failure, refusal, timeout, wrong code or
cancellation, 2 usage. Neither side changes state before its own `yes`.

## Protocol (version 1)

TCP, the joining node is SPAKE2 party A (`ssh-keyflow join`), the admin is
party B (`ssh-keyflow approve`). Frames are a 4-byte big-endian length and
the payload, at most 1 MiB; every read has a 2 minute deadline, except the
two reads that wait on the other side's user (the joiner's wait for the
admin's decision in step 7, and the admin's wait for step 8), which have
15 minutes.

1. A → B: `ssh-keyflow-join 1\n` then pA (65-byte uncompressed point).
2. B → A: `ssh-keyflow-join 1\n` then pB. Either side stops on another
   version string or an invalid point (not on the curve, or the identity).
3. A → B: cA. B verifies it in constant time; on failure B closes and exits 1
   ("wrong code; start fleet approve again for a new code").
4. B → A: cB; A verifies it the same way.
5. Keys: HKDF-SHA256(Ke, salt none, info `ssh-keyflow join v1 A->B` or
   `B->A`, 32 bytes) for AES-256-GCM, 96-bit nonces counting from 0 per
   direction, the frame length as additional data. A failed open ends the
   session.
6. A → B (sealed): JSON `{"node": "<base64 of node.json>"}`, node.json as
   `node export` writes it (base64 keeps its canonical bytes).
7. B → A (sealed): JSON `{"roster": "<base64>", "signature": "<base64>",
   "root": "<fleet-root.pub line>"}`, or `{"refused": "<reason>"}`.
8. A → B (sealed): `{"accepted": true|false}`, informational only.

SPAKE2 AAD is `ssh-keyflow join v1`; identities are the party strings above.

## Acceptance criteria

1. The SPAKE2 package reproduces every RFC 9382 P-256 test vector (pA, pB,
   K, TT, Ke, Ka, KcA, KcB, both confirmations) and rejects invalid points.
2. A wrong code fails at key confirmation on both sides; nothing is shown or
   saved, and approve exits 1 after that one connection.
3. Approve shows the `fleet add` plan, signs only after `yes`, and every
   `fleet add` refusal (own ID, taken name, duplicate key) applies.
4. Join pins the root and accepts only after its own `yes`, through the
   `fleet accept` checks (signature by the received root, canonical roster,
   this node present in it).
5. Timeouts, a closed connection, an oversized frame or a failed AEAD open end
   the session with exit 1 and no state change on either side.
6. An end-to-end test runs approve and join over loopback with fake terminals
   and the existing signing test seams, on Linux, macOS and Windows CI.
7. The contract and ja/en/zh-CN docs describe both commands as unreleased on
   `main`, including the open port and the one-guess property.

## Dependencies

01 spake2 → 02 channel → 03 approve, 04 join (04 needs 03 for its end-to-end
test) → 05 docs. All on branch `feat/fleet-join`.

## Amendments during implementation (2026-11-30)

- Step 6 sends node.json as base64, not as an embedded JSON object: JSON
  re-encoding compacts it, and `fleet add` requires its canonical form.
- The two waits on a person (steps 7 and 8) have 15 minutes instead of
  2: the admin compares fingerprints, types `yes` and the passphrase while
  the joiner waits. A missing step 8 only prints a note on the admin side.
- After key confirmation the joiner reports a connection the admin closed as
  a wrong code, since that is how approve ends a failed confirmation.
- `fleet join` uses the default `--max-age` (30 days) for the age warning of
  the accept plan and has no flag for it.
- Review fixes (standards and spec reviews, 2026-11-30):
  - Approve prints the remote address only after key confirmation, so a
    wrong code shows nothing (criterion 2).
  - A `fleet join` address with a port that is not 1 to 65535, an empty
    host or unmatched brackets is a usage error (exit 2).
  - A reset connection counts as closed on Windows too (WSAECONNRESET and
    WSAECONNABORTED).
  - Only the first line of a refusal is sent to the new node.
  - Cancellation closes the connection and reports the cancellation.
  - Not in the original text but kept: dialing gives up after 30 seconds;
    the listed addresses also leave out link-local ones; the guidance for an
    already pinned node also names `fleet export`.
  - Criterion 5 is narrowed: a version the admin signed after `yes` stays
    saved when a later step fails, as on a step 8 decline. The contract says
    so in all three locales.
