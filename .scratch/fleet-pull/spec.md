# fleet pull: get the roster from the admin node without an HTTPS host

Status: needs-triage
Branch: not started
Target release: undecided (compatible feature in 0.x: MINOR)

## Background (2026-12-02)

Today a signed roster reaches the other nodes in one of two ways:

- `fleet export` on the admin node, copy the three files by hand, then
  `fleet accept` on each node.
- Upload the `fleet export` output to an HTTPS location (S3, GitHub
  Pages, a web server) after each signing, and run `fleet sync <url>` on
  each node, usually on a schedule.

A user with a few machines on the same network found both heavy: the
first needs copying after every change, the second needs hosting set up.
`fleet join` already moves a roster over the network, but only once, when
the node first joins.

## Goal

A node that has accepted a roster can fetch newer versions directly from
an admin node on the network, with no hand copying and no HTTPS host.

## Open questions

- Transport: reuse the `fleet approve` listener (one-time code, one
  connection), or a long-running serve mode on the admin node that any
  pinned node can query? A one-time code keeps the attack surface small
  but needs someone at the admin node each time.
- Authentication: the roster is signed, so serving it needs no secret,
  but a listening port exposes node names, addresses and public keys to
  the network. Restrict to nodes in the roster (for example by
  challenge with a client key)?
- Push or pull: should the admin node push a new version to nodes after
  signing, or should nodes pull (manually or on a schedule like
  `fleet sync`)?
- Relationship to `fleet sync`: a new command, or `fleet sync` accepting
  an admin node address as well as an HTTPS URL?
- Co-admin fleets (schema 3, publish URL): which admin node is the
  source, and how does this interact with the fetch before signing?
- ADR 0009 dropped the relay and chose static distribution. Does this
  need a new ADR?

## Acceptance criteria (draft)

1. After signing on the admin node, each other node gets the new version
   with one command (or on a schedule), with no file copied by hand and no
   HTTPS host.
2. The node applies the same checks as `fleet accept` / `fleet sync` and
   never supersedes or re-pins.
3. The exposed network surface and its limits are documented.
4. The application contract, guides (ja, en, zh-CN) and tests are updated.

## Comments
