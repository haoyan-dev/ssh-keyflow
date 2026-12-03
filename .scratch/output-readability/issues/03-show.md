Status: ready-for-human
Blocked by: 02

# 03: fleet show and node show

Spec criteria 1, 2 and 5 for `fleet show` and `node show`, using the
formatter, with the sections, node table, this-node marker, SSH alias
section and the no-remote note from the spec. Tests pin both outputs
for an admin, a member, client-only and client+remote nodes, with and
without a publish URL.

Start after the node update, fleet join update and fleet serve work
merges into `main`.

## Comments

- 2026-12-02: Implemented on `feat/output-show` (base `7ceb6ed`).
  `fleet show` (`internal/app/fleet_show.go`) prints sections Fleet (ID,
  version, created with age, SHA-256, login account, publish URL only
  for a chained roster, admin node), Roots, `Nodes (<n>; * this node)`
  as a marked table (NAME, ROLES, ADDRESSES or `-`, ID), "SSH aliases on
  this node (after fleet apply)", then `Node <name>` per node with
  addresses, port and effective login account for remotes and each
  client/host key (`<type> <fingerprint>`; `Keys  (none)` when it has
  none). Aliases follow `clientBodies` in `apply.go`: this node's roles
  are taken from the roster entry with its node ID; for each other
  remote, `ssh <name>  -> <account>@<first address>:<port>`, the
  account from `loginAccount` (override or common), port 22 when unset,
  an IPv6 host in brackets (`net.JoinHostPort`). Without aliases one
  line says why: no node description, this node not in the roster
  version, no client role, or no other remote. `FleetRecord.Self`
  (`json:"-"`) carries this node's ID; `--json` is unchanged. `node
  show` (`internal/app/node_show.go`) prints Node (name, ID, roles,
  admin node), "Client role" and "Remote role" sections; a missing role
  says what that means, and without the remote role it names `node
  update --roles <roles>,remote --addresses <host>`. The empty cases
  (no roster, no node description) use `textout.Guidance`. Plans
  (`describeRosterNode`) are untouched. Tests: `internal/app/show_test.go`
  pins full `fleet show` for an admin client+remote node with a publish
  URL and a member client-only node without one, the four no-alias
  reasons, unreadable and missing keys, and full `node show` for admin
  client+remote, member client-only, remote-only and no description;
  `internal/cli` tests pin the CLI text, the no-roster guidance, the
  age warning staying on stderr and the exact `fleet show --json` and
  `node show --json` bytes. Tested commit
  `e2894041eda45bbcd5f0aa6dfd1ad88249749519` on Windows 11 (amd64),
  go1.26.2, cgo off: `go vet ./...`, `go test ./... -count=1`, gofmt
  (CR-stripped), `python scripts/check_docs.py` and
  `python scripts/test_docs.py` pass. Not tested: Linux and macOS
  runs, a real terminal; guide samples are not updated (ticket 07).
- 2026-12-03: Changed again on `implement/output-readability` after review,
  in `9062e09` and the commit that adds this note. Results: ticket 07.
