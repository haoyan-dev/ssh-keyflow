# fleet rejoin: update a joined node's entry over the network

Status: needs-triage
Branch: not started
Target release: undecided (compatible feature in 0.x: MINOR)

## Background (2026-12-02)

A user joined two nodes with `fleet approve` / `fleet join`, both with
`--roles client`. To SSH between them, each needed the `remote` role,
addresses and, on one machine, a different `--login-account`. After
`node set` on the joined node, the only documented way to get the change
into the roster is to copy files by hand: `node export` on the node,
`fleet add` on the admin node, `fleet export`, then `fleet accept` on the
node.

`fleet join` refuses a node that already pins a fleet
(`internal/app/join.go:348`). The undocumented workaround is
`fleet apply --remove`, `fleet leave`, then `fleet join` again, which
discards the node's accepted roster and pins only to re-pin them.

The user expected that changing a joined node's description would not
need copying files between machines.

## Goal

A node that already pins a fleet can send its updated node description
to the admin node over the same join-code connection, and receive the
newly signed roster back, without leaving the fleet.

## Open questions

- Command shape: let `fleet join` accept a node that pins the same fleet
  (an update), or add a separate command (for example `fleet rejoin` or
  `node publish`)?
- Must the joining node prove it holds the old entry (for example by
  signing with a client key already in the roster), or is the join code
  plus the `fleet add` replacement plan on the admin node enough?
- Should the node check that the roster it receives is signed by its
  pinned root and is a newer version, as `fleet accept` does, instead of
  pinning again?
- How does it interact with a publish URL (schema 3): does the admin node
  fetch before signing as `fleet approve` does today, and must it remind
  the user to publish?
- A node that pins a different fleet: keep the current refusal that
  points to `fleet leave`?

## Acceptance criteria (draft)

1. On a node that pins fleet F, after `node set`, one command against an
   admin node running `fleet approve` updates its entry; the admin node
   shows the `fleet add` replacement plan (old and new side by side).
2. The node accepts the signed version under the existing `fleet accept`
   checks, without re-pinning, and points to `fleet apply`.
3. No file is copied by hand. A node pinning another fleet is still
   refused.
4. The application contract, guides (ja, en, zh-CN) and tests are updated.

## Comments
