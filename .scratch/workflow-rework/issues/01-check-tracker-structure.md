Status: done
Blocked by: none

# 01: Check tracker structure in CI

## What to build

`scripts/check_docs.py` (or a sibling check run by the CI `docs` job) fails when a spec or ticket under `.scratch/` has no `Status:` line or a value outside the triage roles plus `done`, and when a relative link in `.scratch/**/*.md` or `docs/verification.md` points to a missing file. The review of `.scratch/workflow-rework` found both by hand.

## Acceptance criteria

- [x] A missing or unknown `Status:` fails the check with the file name.
- [x] A broken relative link in `.scratch/` or `docs/verification.md` fails the check.
- [x] `scripts/test_docs.py` covers both failures.
- [x] The current tree passes.

## Comments

- 2026-12-07: built on `chore/check-tracker-structure` from `main` at `c2b697e`. "Spec or ticket" means `*/spec.md` and `*/issues/*.md`; other files under `.scratch/` need no status. Recreating the moved-ticket link, a missing status and an unknown status all failed the check.
- 2026-12-07: 21 links in `.scratch/tui-ux/` pointed to TUI code deleted in `b3d7235` and `2227586`. The user chose to pin them to `55f92ae`, the commit the records were written at, and to check every relative link in records with no exception. `docs/maintaining/documentation.md` (ja, en, zh-CN) states the rule.
- 2026-12-07: independent standards and spec reviews of `533876f`. Standards: no must-fix; fixed the label term in the en/zh-CN guide, a test tying `STATUSES` to `triage-labels.md`, `path:line` errors, case-insensitive globs, one scan of tracker files, and a docstring. Also fixed the en/zh-CN index, which still called the English agent docs Japanese. Spec: the Markdown-only link check narrowed criterion 2; resolved by the user's decision above. Run the tests as `python scripts/test_docs.py`.
