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
- 2026-12-02 (review fixes, commit 8dea397):
  - Fixed the flaky `TestFleetServeServesTheAcceptedExport`. It built the version 6 roster twice with second-precision `created_at`; it now builds it once.
  - On cancellation, `ServeRoster` calls `Shutdown` (5 s) before `Close` and waits for both, so running requests finish and log.
  - net/http messages go through `http.Server.ErrorLog` to the same stderr, in the request log's format.
  - Ignored errors are now explicit: `_, _ = writer.Write`, `_ = Shutdown/Close`.
  - Windows saves while serving: `internal/state` `atomicWrite` now renames through `replaceFile`. On Windows that retries access-denied and sharing-violation errors (10 attempts, 5 ms doubling to at most 250 ms). Files: `rename_windows.go` and `rename_other.go`.
  - New tests: `TestSaveWhileStateIsOpenForReading` (Windows only: a plain rename onto an open `state.json` fails, and a save succeeds once the reader closes 100 ms later), `TestFleetServeServesWhatTheAdminSigns` (`fleet init`, then `fleet sign` on an admin node; version 2 served without a restart; needs `ssh-keygen`, which ran here), and `TestFleetServeDefaultListenAddress` (CLI default `:7423`).
  - Stability: `go test ./internal/app -run TestFleetServe -count=10`, `-run TestFleetSyncOverHTTP -count=10` and `go test ./internal/state -run TestSaveWhileStateIsOpenForReading -count=10` all passed.
  - Full `go vet ./...` and `go test ./... -count=1` passed on ba6ff40 (Windows 11, go1.26.2 windows/amd64, loopback only).
  - Unchanged on purpose: the 404 after leaving the fleet while serving (pending a user decision).
  - Not tested: the rename retry on non-Windows (it is a plain rename there), and a reader holding the file longer than the ~1.5 s retry budget (the save still fails then).
- 2026-12-02 (verification follow-ups): Corrected the retry budget to about 1.07 s (nine waits: 5, 10, 20, 40, 80, 160, 250, 250, 250 ms) in `rename_windows.go` and the spec; the ~1.5 s above should read ~1.07 s. net/http messages in the request log are quoted with `strconv.Quote`, so each stays on one timestamped line with control characters escaped (`TestFleetServeLogEscapesNetHTTPMessages`, a message with `\x1b` and a newline). New `TestSaveGivesUpWhileStateStaysOpen` (Windows): with `renameAttempts` set to 3 and the file held open throughout, the save fails with access denied, leaves no `.state-*` temp file, and keeps `state.json` byte for byte (this now covers the give-up case listed as untested above). New `TestFleetServeFinishesRunningRequestsWhenStopped`: a request held in flight by a test hook (`beforeServe`) when the context is cancelled; `ServeRoster` does not return while it runs, then the request completes with 200 and its line is logged before return. `go vet ./...`, `go test ./internal/state ./internal/app -run 'Save|Serve|SyncOverHTTP' -count=3`, the full `go test ./... -count=1` and `python scripts/check_docs.py` passed on the commit that adds this line's code (see the commit message). Leave-while-serving 404 unchanged (pending the user's decision).
- 2026-12-02 (user decision on leaving while serving, code commit f16a33e):
  - `fleet serve` now stops with exit 1 when the node leaves its fleet. The request that finds no fleet or no accepted roster gets 404, then one stderr line is logged and the server shuts down gracefully, the same way as on cancellation. `ServeRoster` returns `ErrLeftFleet`.
  - Optional idle check, done: a check every 30 s (`serveCheckInterval`) stops an idle server the same way. It is a ticker goroutine on the serving context, and tests shorten the interval through `SetServeCheckInterval`.
  - An unreadable state still gets 500 and serving continues.
  - Tests: `TestFleetServeStopsWhenTheNodeLeavesItsFleet` (404 after leaving, a held in-flight request completes before return, `ErrLeftFleet` naming "left its fleet", the log line), `TestFleetServeStopsWhenIdleAfterLeaving`, `TestFleetServeKeepsServingWhenStateIsUnreadable` (500, then 200 once readable, server still running) and the CLI test `TestFleetServeExitsOneAfterLeavingTheFleet` (exit 1).
  - Docs: contract (ja/en/zh-CN), ADR 0011 待ち受け bullet, guide step 6 subsection (ja/en/zh-CN, including a note to remove the keep-running setup after leaving, since systemd `Restart=on-failure` and launchd `KeepAlive` would restart it).
  - Checks (`go vet ./...`, `go test ./... -count=1`, `go test ./internal/app -run 'Serve|SyncOverHTTP' -count=3`, `check_docs.py`, `test_docs.py`) passed on the docs commit that follows f16a33e; see the report for its SHA.
