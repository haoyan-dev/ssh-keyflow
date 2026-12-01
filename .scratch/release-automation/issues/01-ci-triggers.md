Status: ready-for-human
Blocked by: none

# 01: One CI run per PR push, cancel superseded runs, go vet

Spec criterion 1. `ci.yml`: `push` on `main`, `pull_request`,
`workflow_call`, `workflow_dispatch`; per-ref concurrency that cancels only
PR runs; `go vet ./...` in the test job. Keep job names stable.

## Comments

- 2026-12-01 (agent): done in e4342de. `push` is limited to `main`;
  concurrency group `verify-<ref>` for pull requests (cancel in progress),
  `verify-<run_id>` otherwise, so main, manual and release-called runs are
  never cancelled. `go vet ./...` runs before `go test ./...`; job names
  unchanged. Local `go vet ./...` passed.
