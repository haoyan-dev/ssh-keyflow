Status: ready-for-human
Blocked by: none

# 01: fleet sync over HTTPS

Spec criteria 1–6. `internal/app/sync.go`: URL check (usage error), HTTPS fetch of the three files with redirect, status, size and timeout limits into a temporary directory, the `fleet accept` plan run without a prompt, refusal of unpinned and admin nodes, `--dry-run`. `internal/cli/fleet.go`: `fleet sync <https-url>` with `--max-age` and `--dry-run`, no terminal needed. Tests against `httptest.NewTLSServer`.

## Comments

- 2026-11-30: Done. `internal/app/sync.go` and `fleet sync` in `internal/cli/fleet.go`; tests in `internal/app/sync_test.go` against `httptest.NewTLSServer`. Spec review: fixed the redirect off-by-one (now exactly 5), added the missing accept rejections and a per-file timeout test. Standards review: shared file/limit table, `requireMaxAge`, `noTerminal` wires no confirmation. See the spec's amendments.
