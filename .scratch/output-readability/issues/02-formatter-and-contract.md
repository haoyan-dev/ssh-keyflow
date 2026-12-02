Status: done
Blocked by: 01

# 02: shared formatter and the contract statement

Add a small internal package (for example `internal/textout`) for the
spec's style rules: sections, aligned label/value lines, tables with a
marker column and `(none)`, and the `Next:` list for guidance. Unit
tests pin its output. In `docs/application-contract.md` (authoritative)
and the en and zh-CN overviews, state that text output is for people and
only `--json`, exit codes and `keys public` are for scripts, and relax
the `Publish URL:` and `keys list` table wording to describe content.

## Comments
- 2026-12-02: The user started this ticket early, before
  feat/node-update, feat/fleet-rejoin and feat/fleet-serve merged, so
  no command is converted to the formatter yet (tickets 03-06) and no
  command's behaviour changes. Added `internal/textout` (`Sections`,
  `Fields`, `Table`, `MarkedTable`, `Guidance`) with unit tests that pin
  exact output, including empty inputs and non-ASCII values aligned by
  rune count. The contract (ja, en, zh-CN) now says that in v0.17.0 and
  later text output is for people and scripts rely only on `--json`,
  exit codes and `keys public`; the `fleet show` publish URL and the
  `keys list` output are described by content. Tested commit
  `03af5a462d81b18d26c708fb671c99ca14d37645` on Windows 11, Go 1.26.2:
  `go vet ./...`, `go test -count=1 ./...`, `python scripts/check_docs.py`
  (0 stale) and `python scripts/test_docs.py` (26 tests) all pass. Not
  tested: other OSes, and the formatter against real command output
  (comes with 03-06).
