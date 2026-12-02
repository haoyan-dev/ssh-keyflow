Status: ready-for-human
Blocked by: 02

# 06: keys list

Spec criteria 1 and 5 for `keys list` (and the creations list): the
formatter's table with `(none)`. JSON unchanged.

Start after the node update, fleet join update and fleet serve work
merges into `main`.

## Comments

- 2026-12-02: Implemented on `feat/output-show` (base `7ceb6ed`).
  `keys list` (`internal/app/keys_list.go`) prints a "Key pairs"
  section with the formatter table (ID, NAME, FINGERPRINT, PUBLIC PATH),
  `(none)` when empty, then, only when there are any, "Unfinished
  creations (finish one with resume --id <id>)" with ID, NAME, STAGE and
  CREATED. The tabwriter and the `creation <id> ... stage=<stage>` rows
  are gone. `--json`, the migration notice on stderr and exit codes are
  unchanged. Tests: `internal/app/show_test.go` (empty, keys with a
  creation, creations only) and `internal/cli/cli_test.go` (CLI text,
  empty text, exact `keys list --json` bytes). Tested commit
  `e2894041eda45bbcd5f0aa6dfd1ad88249749519` on Windows 11 (amd64),
  go1.26.2, cgo off: `go vet ./...`, `go test ./... -count=1`, gofmt
  (CR-stripped), `python scripts/check_docs.py` and
  `python scripts/test_docs.py` pass. Not tested: Linux and macOS runs;
  guide samples are not updated (ticket 07).
- 2026-12-03: The title is now "Unfinished creations (finish one with
  ssh-keyflow resume --id <id>)" (`9062e09`).
