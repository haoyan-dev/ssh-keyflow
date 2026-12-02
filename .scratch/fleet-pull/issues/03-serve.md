Status: done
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
- 2026-12-02: Added `ServeRoster` / `ServeOptions` / `ServePort` (7423) in `internal/app/serve.go` and `fleet serve [--listen]` in `internal/cli/fleet.go`. The three files come from a new `fleetExportFiles` helper that `ExportFleet` now uses as well, so they are the exact `fleet export` bytes. State is re-read on each request with `state.Load`, which only reads. The banner prints the version, one `http://<addr>:<port>/` per `localAddresses()` entry (or the bound IP when `--listen` names one), a firewall note and the exposure note. Each request is logged to stderr in one line. Any method other than GET/HEAD gets 405 (`Allow: GET, HEAD`), any other path 404. It exits 1 (before listening) with no accepted roster or when it cannot listen. Tests: `internal/app/serve_test.go` (`TestFleetServeServesTheAcceptedExport`: byte-for-byte against `fleet export`, HEAD, 404 paths, 405 methods, state unchanged, a new version after `fleet accept` without a restart, another node syncing over it, the request log; `TestFleetServeRefusesToStart`: no roster, port in use) and `internal/cli/fleet_test.go` (`TestFleetServeFailsWithoutRosterOrPort` exit 1; usage errors exit 2). Code commit fb769a8; `go vet ./...` and `go test ./...` passed there and again on 82194ed (Windows 11, go1.26.2 windows/amd64, loopback only). Not tested: the all-interfaces banner branch with real LAN addresses, a sync between two machines, and behaviour on Ctrl+C (there is no signal handling; the OS ends the process).
