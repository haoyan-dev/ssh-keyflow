Status: ready-for-agent
Blocked by: none

# 01: One CI run per PR push, cancel superseded runs, go vet

Spec criterion 1. `ci.yml`: `push` on `main`, `pull_request`,
`workflow_call`, `workflow_dispatch`; per-ref concurrency that cancels only
PR runs; `go vet ./...` in the test job. Keep job names stable.

## Comments
