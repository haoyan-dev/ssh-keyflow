Status: ready-for-human
Blocked by: 02

# 05: refusals and guidance messages

Spec criteria 3 and 5. Rewrite refusals that carry next steps (for
example `internal/app/join.go` "already pins", fleet sign/accept forks,
apply refusals) as a reason line plus a `Next:` list. Exit codes stay.
Update the tests that match error text.

Start after the node update, fleet join update and fleet serve work
merges into `main`.

## Comments

- 2026-12-02: Implemented on `feat/output-refusals` (base `origin/main`
  7ceb6ed) in 67027ee. 54 refusals and guidance messages in
  `internal/app`, `internal/cli` and `internal/sshfiles` (the
  `fleet apply` refusals of the managed block and of a file that changed
  after the plan) now print the reason on the first line, then `Next:`
  and one numbered step per line. Messages without next steps stay single
  lines.
  - New: `internal/textout/guidance.go` (existing textout code unchanged).
    `Refusal` is the error form of `GuidanceError`, with optional detail
    lines after the steps (the "Nodes that differ" list of the two-behind
    fork refusal) and a wrapped `Err`. `Wrapf` keeps a wrapped refusal's
    suffix (for example "; nothing was saved" from `fleet leave`) on the
    reason line, `Steps` gives the reason line and steps of an error, and
    `ParseGuidance` reads rendered guidance back.
  - `fleet approve` now sends the joining node the reason and the `Next:`
    steps of a refusal (before: the first line, which then held the steps
    too). `fleet join` prints them under "the admin node refused this
    node: ...". A v0.17.0 joining node prints the multi-line text inside
    its own message.
  - Steps start with `ssh-keyflow`, and say where they run (`on the admin
    node: ...`); alternatives start with `or`. Placeholders were added
    only where the command needs an argument: `<dir>`, `--out <dir>`,
    `<host[:port]>`, `<url>`, `<public-key-file>`, `<private-key-file>`,
    `<fingerprint>`, `<node-name-or-id>`, and `--id <id>` for `resume`.
  - The text shown for `node update` after saving (how to get the change
    into the roster) uses `textout.Guidance` on stdout.
  - Exit codes, the stdout/stderr split and JSON output are unchanged:
    refusals still go through each command's failure type (exit 1), and a
    `Refusal` wraps nothing from `ErrInvalidInput`.
  - Tests: assertions on error text were updated to the new form. New
    tests: `internal/textout/guidance_test.go`;
    `internal/cli/refusal_test.go` (exact stderr, exit 1 and no usage
    text for both terminal-required errors, `fleet apply`, `fleet serve`
    and `fleet sync` without a roster); `internal/cli/
    refusal_internal_test.go` (refusals map to exit 1 in
    `asExecutionError`); and `assertRefusal` checks in the `fleet join`
    another-fleet test (both nodes), the one-behind fork test and the
    wrong-account apply test.
  - Verified on 67027ee: Windows 11 Pro 10.0.26300, go1.26.2
    windows/amd64 (cgo off, so no `-race`), OpenSSH_10.2p1 ssh-keygen
    from Git for Windows. `go vet ./...`, `go test ./... -count=1`, gofmt
    (CR stripped), `python scripts/check_docs.py` and
    `python scripts/test_docs.py` pass, and the added lines contain no raw
    control or bidi characters.
  - Not tested: the CLI exit code of `fleet join`/`fleet approve` and of
    signing refusals end to end, because those commands need a real
    terminal; they are covered by the `asExecutionError` test and the app
    tests. Not tested on Linux or macOS.
  - Left for later tickets: the guides quote only parts of messages that
    did not change (`the fleet forked; rejected`, `fleet accept
    --supersede <dir>`), so ticket 07 has no sample output of a refusal
    to replace. Not converted: plan notes and notices (ticket 04, for
    example "publish this node's version there with fleet export" and
    the `--remove` notes of `fleet apply`), the unfinished-init warning
    and the "No accepted roster yet" / "No node description yet" lines of
    `fleet show` and `node show` (ticket 03), the `fleet serve` banner,
    and messages whose next step is not an ssh-keyflow command
    ("put a newer ssh-keygen first on PATH", "resume the recorded path"
    for an interrupted creation).
- 2026-12-03: Changed again on `implement/output-readability` after review,
  in `9062e09` and the commit that adds this note. Results: ticket 07.
