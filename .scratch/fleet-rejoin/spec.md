# fleet join as an update: send a joined node's new entry over the network

Status: ready-for-human (PR pending on `feat/node-and-join-updates`)
Branch: `feat/fleet-rejoin` from `b234e66` (PR #74), integrated with
`feat/node-update` on `feat/node-and-join-updates`
Target release: next MINOR (compatible feature in 0.x)

## Background (2026-12-02)

A user joined two nodes with `fleet approve` / `fleet join`, both with
`--roles client`. To SSH between them, each needed the `remote` role,
addresses and, on one machine, a different `--login-account`. After
`node set` on the joined node, the only documented way to get the change
into the roster is to copy files by hand: `node export` on the node,
`fleet add` on the admin node, `fleet export`, then `fleet accept` on the
node.

`fleet join` refuses a node that already pins a fleet
(`internal/app/join.go:347`). The undocumented workaround is
`fleet apply --remove`, `fleet leave`, then `fleet join` again, which
discards the node's accepted roster and pins only to re-pin them.

Most of the update path exists already: `fleet approve` runs the
`fleet add` plan on the received description, which treats a known node
ID as a replacement and shows old and new values side by side
(`join.go:259`), and `fleet join` runs the `fleet accept` plan on the
roster it receives (`join.go:404`).

## Decisions from the user (2026-12-02)

- **`fleet join` updates.** On a node that pins the same fleet as the
  admin node it connects to, `fleet join <address>` sends its current
  node description as an update of its entry instead of refusing. No new
  command.
- **Authorization.** The one-time code plus the admin's review of the
  `fleet add` replacement plan (old and new side by side, `yes`,
  passphrase) is enough. The node does not have to prove it holds a
  client key already in the roster, so updates that rotate the client
  key work.

## Decisions made in this spec (defaults)

- **Request.** The join request gains an optional `fleet_id`, sent only
  by a node that pins a fleet. `fleet approve` refuses, before showing
  any plan, a request whose `fleet_id` is not its own fleet ("this node
  pins another fleet; run fleet leave there first"). A node that pins a
  different fleet is still refused on its own side when the received
  roster's fleet ID differs; the refusal names `fleet leave`.
- **Admin side.** Unchanged from today: the received description goes
  through the `fleet add` plan, including the fetch before signing in a
  fleet with a publish URL, and the plan wording says replacement. An
  unchanged entry is signed as `fleet add` does today (a new version with
  a refreshed `created_at`), so `fleet join` on an unchanged node also
  delivers a fresh roster. After signing in a fleet with a publish URL,
  the output reminds the admin to publish with `fleet export`.
- **Node side.** The received roster goes through the `fleet accept`
  checks against the pinned roots: no re-pin, no root confirmation, never
  `--supersede` or `--repin`. A roster that would need either is refused
  with the existing guidance. The node must be in the received roster
  with its own ID. The run ends with "Run fleet apply to write the roster
  to this node's SSH files."
- **Nodes that can sign.** A node whose state has `root_key` (an admin
  or co-admin node) is told to use `fleet sign` for its own entry; it
  does not join.
- **Version compatibility.** The join protocol rejects unknown fields,
  so an update needs the admin node on this release or later; an older
  admin refuses the request. A first join (no `fleet_id`) still works
  against older admin nodes. The guides say so.
- **Out of scope.** Changing which fleet a node pins (still `fleet
  leave` then `fleet join`), and delivering a roster without signing
  (see `.scratch/fleet-pull`).

## Acceptance criteria

1. On a node that has accepted fleet F, after `node set` or
   `node update`, `fleet join <admin>` with `fleet approve` running on an
   admin node of F updates its entry; the admin sees the replacement plan.
2. The node accepts the new version under the pinned roots without a
   root prompt and does not change its pins; it points to `fleet apply`.
3. A node pinning another fleet, or a node with `root_key`, is refused
   with guidance (`fleet leave` / `fleet sign`) and nothing changes on
   either side.
4. On the new node, and in the protocol, a first join behaves exactly
   as before. On the admin node, the `fleet approve` banner also names
   updates, and in a fleet with a publish URL the publish reminder
   follows a first join as well.
5. No file is copied by hand.
6. The application contract (Japanese authoritative, en and zh-CN
   overviews), fleet guides (ja, en, zh-CN, including the "already pins"
   bullet in "Instead of 3 and 4") and tests are updated; `go vet ./...`,
   `go test ./...` and the docs checks pass.

## Decisions made while implementing (2026-12-02)

- **Admin refusal wording.** The reason is shown on both sides, so it
  reads "the joining node pins another fleet (<id>, not <id>); to join
  fleet <id>, run fleet leave on the joining node first" instead of
  "this node pins another fleet; run fleet leave there first".
- **Publish reminder.** Printed after every signed approve in a fleet
  with a publish URL, for a first join and an update alike, whether or
  not the node reported accepting, since the version is signed either
  way. The `fleet approve` banner also names updates (both changes are
  in the contract's `fleet approve` rule).
- **Older admin nodes.** A v0.16.0 admin does not send a refusal: it
  cannot read the request and closes the session, so the node reports a
  connection error. Nothing is signed or changed. The docs say so.
- **Node-side fleet check.** Done on the received roster before the
  signature check, only to name `fleet leave`; the full `fleet accept`
  verification still runs. The root-key refusal happens before the code
  is read.
- **Version marking in guides.** Inline in the updated bullet; the page
  intro notes are unchanged to ease merging with other v0.17.0 branches.

## Related

- `.scratch/node-set-update`: `node update`, which this usually follows.
- `.scratch/fleet-pull`: getting later versions without the code.

## Dependencies

01 triage → 02 command → 03 docs. Ships together with
`.scratch/node-set-update` (each one's text names the other).

## Comments

- 2026-12-02: PR #74 review. The node still confirms the new version
  with `yes`; the older-admin message, the publish reminder and the
  other-fleet refusals are settled and tested in "Decisions made while
  implementing" on `feat/fleet-rejoin`. Criterion 1 depends on
  `.scratch/node-set-update` (see Dependencies).
