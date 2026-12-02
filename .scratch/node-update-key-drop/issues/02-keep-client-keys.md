Status: ready-for-agent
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
