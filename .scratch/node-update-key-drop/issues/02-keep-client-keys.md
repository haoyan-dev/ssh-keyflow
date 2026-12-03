Status: ready-for-human
Blocked by: 01 (done; also the merge of `implement/output-readability`)

# 02: keep every saved client key in node update

Implement the acceptance criteria in `../spec.md` on a `fix/` branch from
`origin/main`. `implement/output-readability` also changes `node_update.go`,
`node.go` and the plan label (`Client keys`), so start after it merges.

## Comments

- 2026-12-02: filed at the user's request. A reviewer first saw the plan
  `main, backup -> main`.
- 2026-12-02: separate standards and spec reviews of `bbc46f4`. No blockers.
  The spec review reproduced the saved loss (see `../spec.md`). Fixed: the
  decision split from the fix, the dependency, the scope of the bug, the
  effect on this node, unusable keys, and the test and documentation
  criteria.
- 2026-12-02: rechecks of `24bc1de` found all findings resolved and no
  blockers. Fixed their nits: the limit of the `--key` reproduction, the
  `--key` and unusable key tests, and a file path.
- 2026-12-02: rechecks of `a76014b` found no blockers. Fixed: the missing
  tests, the meaning of unusable, the only-saved-key wording and small
  wording.
- 2026-12-03: implemented on `fix/node-update-keep-client-keys` from
  `274cb31`. Before the fix, the new tests failed with the saved loss, the
  needless prompt and the ignored unusable second key. Tested commit
  `eaad782cbbfd184c5df17fcb897f36dbab66d471` on Windows 11 (amd64), go1.26.2,
  cgo off: `go vet ./...` (also with GOOS linux and darwin),
  `go test ./... -count=1`, gofmt on the committed files,
  `python -I scripts/check_docs.py` and `python -s -E scripts/test_docs.py`
  pass. Not tested: Linux and macOS test runs (left to CI).
- 2026-12-03: separate standards and spec reviews of `c963b4c`. No
  must-fix findings. Fixed in `bfc11eb`: the refusal and the guides named
  only `--key`, which needs another usable managed key; they now also say
  to restore the key's files. Tested commit
  `bfc11eb5b203e5a6569b93b56041129a2632404a`, same machine, Go version and
  checks: all pass. Not tested: Linux and macOS test runs (left to CI).
- 2026-12-03: rechecks of `b79b8bc` (`bfc11eb` plus the entry above). The
  standards recheck found nothing to fix (read only). The spec recheck found
  nothing to fix; it ran both ways out with a missing `.pub` and a missing
  private key, one and two saved keys, with and without a spare key, and a
  saved RSA key. PR #86; CI run 47038350488 passed on `b79b8bc`.
