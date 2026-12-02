Status: ready-for-human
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
  exact output, including empty inputs and non-ASCII values (aligned by
  rune count here; corrected to display width below). The contract
  (ja, en, zh-CN) now says that in v0.17.0 and later text output is
  for people and scripts rely only on `--json`, exit codes and
  `keys public`; the `fleet show` publish URL and the
  `keys list` output are described by content. Tested commit
  `03af5a462d81b18d26c708fb671c99ca14d37645` on Windows 11, Go 1.26.2:
  `go vet ./...`, `go test -count=1 ./...`, `python scripts/check_docs.py`
  (0 stale) and `python scripts/test_docs.py` (26 tests) all pass. Not
  tested: other OSes, and the formatter against real command output
  (comes with 03-06).
- 2026-12-02: Fixed the findings of two reviews. The formatter now
  aligns by display width (`golang.org/x/text/width` v0.44.0, already
  required by x/crypto; notices, source hashes and the notices log
  updated): wide and fullwidth characters count 2, combining marks 0.
  Control, format and other unprintable code points and invalid UTF-8
  are escaped (`\t`, `\x1b`, `\u202e`, `\xff`) before measuring. Only the
  formatter's own padding is left off line ends; a value's trailing
  spaces are kept; whitespace-only section lines print empty; an empty
  field value prints `(none)`. Added `Rows`, `Change` and
  `GuidanceError` (ticket 05 uses `GuidanceError`). The contract adds
  `--version` output to what scripts rely on and describes by content
  the `fleet join` / `fleet sync` "Run fleet apply" line, the
  `(no line ending)` diff note and the "requires review" report. Tests
  cover wide, fullwidth and combining characters, escaping, trailing
  spaces, extra cells, `Rows`, `Change` and `GuidanceError`. Tested
  commit `10deaf658fcd0657394ee11d4e2ebc86274e0e01` on Windows 11, Go
  1.26.2: `go vet ./...`, `go test -count=1 ./...`,
  `python scripts/check_docs.py` (0 stale), `python scripts/test_docs.py`
  (26 tests) and `python scripts/test_portable.py` (5 tests) pass. Not
  tested: other OSes, real terminals, and the formatter against real
  command output (03-06). x/text is not yet in the executable because no
  command imports `internal/textout`; the six-target module set is
  unchanged until 03-06.
- 2026-12-02: Fix verification follow-up. Raw control and bidi
  characters written by mistake in the package doc, the spec and this
  ticket are now the literal escapes they stood for. The en and zh-CN
  overviews describe the `fleet leave` link refusal as needing review,
  and the ja contract describes a missing root key file by content
  instead of quoting "already missing". The notices list x/text before
  any command links it, so the first of tickets 03-06 that imports
  `internal/textout` must re-run the six-target
  `go list -buildvcs=false -deps` check and confirm x/text v0.44.0 is
  the only new module. Tested commit
  `47eb66e2f3db4239b5d71a1ba7c54e8eb8e46920` on Windows 11, Go 1.26.2:
  `go vet ./...`, `go test ./internal/textout -count=1`,
  `python scripts/check_docs.py` (0 stale) and
  `python scripts/test_docs.py` (26 tests) pass, and `git grep` finds no
  C0 control or bidi characters.
