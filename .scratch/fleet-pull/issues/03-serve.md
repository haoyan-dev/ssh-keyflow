Status: ready-for-agent
Blocked by: 02

# 03: fleet serve command

Spec criteria 1, 2, 4 and 5. Add `ServeRoster` in `internal/app` that
serves the accepted version's three files, re-read from the state per
request, with the spec's HTTP surface; wire `fleet serve [--listen]` in
`internal/cli/fleet.go`, printing the sync URLs from the local addresses
(reuse `localAddresses` from `join.go`). Tests with `httptest` or a
loopback listener: the three files byte for byte, a new version after a
state change, 404/405, no roster, port in use.

## Comments
