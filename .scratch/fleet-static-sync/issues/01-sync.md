Status: ready-for-agent
Blocked by: none

# 01: fleet sync over HTTPS

Spec criteria 1–6. `internal/app/sync.go`: URL check (usage error), HTTPS fetch of the three files with redirect, status, size and timeout limits into a temporary directory, the `fleet accept` plan run without a prompt, refusal of unpinned and admin nodes, `--dry-run`. `internal/cli/fleet.go`: `fleet sync <https-url>` with `--max-age` and `--dry-run`, no terminal needed. Tests against `httptest.NewTLSServer`.

## Comments
