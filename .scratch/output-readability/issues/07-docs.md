Status: ready-for-human
Blocked by: 03, 04, 05, 06

# 07: guides and release-note entry

Spec criterion 6. Update every sample output in the guides (ja, en,
zh-CN) to the new format, and add a release-notes item stating that the
text output changed and scripts should use `--json`. Run the docs checks.

## Comments
- 2026-12-02: Found in the review of ticket 02. The guides (ja, en,
  zh-CN `fleet.md`, around line 292) still say `fleet show` prints the
  publish URL on a `Publish URL:` line. The contract no longer pins that
  form, so the guides must describe the content only (`fleet show`
  shows the publish URL), along with the other sample outputs.
- 2026-12-03: Done on `implement/output-readability`. The guides (ja, en,
  zh-CN), the contract and the release-note entry in `../spec.md` describe
  the output as of `9062e09`. Tested commit
  `93f619c7f72d67e750e9740b74b07866d6a6bd18` (with `main` at `73cae24`
  merged in) on Windows 11 (amd64), go1.26.2, cgo off: `go vet ./...` (also
  with GOOS linux, darwin and windows), `go test ./... -count=1`, gofmt on
  the committed files, `python -I scripts/check_docs.py` and
  `python -s -E scripts/test_docs.py` pass. Not tested: Linux and macOS
  test runs (left to CI).
- 2026-12-03: Review fixes added in `09f5de2` and `c4326b2`. Tested commit
  `c4326b2482a11bc1fa70ef2eb7191c1a21076629`, same machine and Go version,
  with the same checks: all pass. Not tested: Linux and macOS test runs
  (left to CI).
