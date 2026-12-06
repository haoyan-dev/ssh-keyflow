# Coding standards

The standards review checks a diff against this page, `docs/maintaining/documentation.md` for documentation, and the contract in `docs/application-contract.md`. Each rule describes how the code is already written; an exception needs a reason in the PR. `go vet`, the Go tests, the Python suites and the docs checks run in CI and are not reviewed by hand.

## Layout

- Imports go one way: `cmd` → `internal/cli` → `internal/app` → the lower packages (`state`, `roster`, `sshfiles`, `sshd`, `pake`, `textout`). Nothing below imports `cli` or `app`.
- `cmd/ssh-keyflow` only calls `cli.Run`. Cobra wiring stays in `cli`; operation logic lives in `app`.
- Platform code is a `*_windows.go` / `*_other.go` pair; the `_other.go` file carries `//go:build !windows`.

## Errors and exit codes

- Wrap with `fmt.Errorf("...: %w", err)`. Sentinels are `var ErrX = errors.New(...)` (unexported `errX` inside a package).
- Exit codes follow `cli.Run`: an error wrapped as an execution error exits 1; usage errors and `app.ErrInvalidInput` exit 2 and print usage. A change to this mapping is a contract change.
- A refusal that tells the user what to do next is `textout.Refuse(reason, steps...)`, and says what was or was not written.

## Output

- Commands write only to the injected `Options.Output` and `Options.Error`; `os.Stdout` and `os.Stderr` are only the fallback when an option is unset. Diagnostics go to the error writer.
- `--json` encodes straight to the output writer, and empty lists are `[]`. Automation relies only on `--json`; a change to its shape is a contract change.
- Text output is built with `internal/textout` (`Sections`, `Fields`, `Table`, `Plan`, `Guidance`), not ad-hoc formatting.

## Files and state

- Write files atomically: temp file in the same directory, fsync, chmod where the mode must differ from the temp file's 0600, rename.
- Back up before overwriting (`<file>.ssh-keyflow.bak` beside a replaced SSH file, `state.json.bak` when replacing an existing state file).
- Private files are 0600 and directories 0700; only exported public files are 0644.
- Changes to state happen inside `state.WithLock`.
- The home directory comes from `Options.Home`, falling back to `os.UserHomeDir()`. Code never reads `HOME` itself.

## Tests

- `app` and `cli` tests are black-box (`package app_test`, `package cli_test`) unless they must reach unexported code; lower packages test internally.
- Each test uses `t.TempDir()` passed as the home. Tests never set `HOME` or touch the real home.
- External tools are faked through `app.Runner`. A test that needs the real `ssh-keygen` skips when it is not on `PATH`.
- Pin user-visible output with exact inline `want` strings. There are no golden files.
- Name tests as sentences about behaviour (`TestFleetApplyRefusesAndChangesNothing`); mark helpers with `t.Helper()`.
- Python scripts use only the Python 3.12 standard library; their tests are `unittest` classes in `scripts/test_*.py`.

## Style

- Names are full words (`arguments`, `options`, `temporary`), not abbreviations.
- Doc comments start with the identifier's name and say why, not what the code restates. New exported identifiers get one.
- Releases build with `CGO_ENABLED=0`; code must not need cgo.
