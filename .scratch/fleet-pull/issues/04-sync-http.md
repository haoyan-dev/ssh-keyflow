Status: ready-for-human
Blocked by: 02

# 04: fleet sync accepts http://

Spec criteria 3 and 6. In `internal/app/sync.go`, accept `http://` as
well as `https://`; keep the redirect limit and refuse an `https://` →
`http://` redirect. Tests: sync from a plain HTTP server (newer version,
tampered file), refused downgrade redirect, existing HTTPS tests
unchanged. `fleet publish-url set` stays `https://`-only.

## Comments
- 2026-12-02: `syncURL` now accepts `http://` and `https://` through a new `exportURL(raw, allowHTTP)`. `publishURL` calls it with `allowHTTP=false`, so `fleet publish-url set` stays `https://`-only with the same error text. The fetch before signing still reads the signed, `https://`-validated `publish_url`. The redirect policy keeps the limit of 5, allows `https://` or `http://` targets, and refuses a redirect to `http://` once any hop was `https://`. The error says "... is refused: it is not https://", so the existing "redirect to http" HTTPS test passes unchanged. Tests: `TestFleetSyncOverHTTP` (tampered file over plain HTTP rejected with state unchanged; http→http redirect followed; https→reachable http redirect refused with no request reaching the http server) and the `fleet serve` end-to-end sync in `TestFleetServeServesTheAcceptedExport`. All existing HTTPS sync tests pass unchanged. Two existing assertions had to change because they listed `http://` as invalid: `TestCheckSyncURL` (http moved to the valid list; `ftp://`, `http:///fleet` and `http://u@...` added as invalid) and the `fleet sync http://...` usage-error case in `internal/cli/fleet_test.go` (now `ftp://`). The `publish-url set http://` usage-error cases are unchanged and pass. Commit fb769a8; `go vet ./...` and `go test ./...` passed there and on 82194ed (Windows 11, go1.26.2, loopback only). Not tested: a real proxy over `http://`.
- 2026-12-02 (review fixes, commit 8dea397):
  - `TestFleetSyncOverHTTP` now covers http→https→http (refused, the http target is never reached) and http→https (followed, version 7 accepted), besides https→http. `reached` is an `atomic.Bool`, and the version 6 roster is built once.
  - `exportURL` uses a `schemeOK` variable, and the `SyncFleet` doc comment is rewrapped.
  - `go test ./internal/app -run TestFleetSyncOverHTTP -count=10` passed; full `go vet ./...` and `go test ./... -count=1` passed on ba6ff40.
