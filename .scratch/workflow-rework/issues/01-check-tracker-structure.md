Status: ready-for-agent
Blocked by: none

# 01: Check tracker structure in CI

## What to build

`scripts/check_docs.py` (or a sibling check run by the CI `docs` job) fails when a spec or ticket under `.scratch/` has no `Status:` line or a value outside the triage roles plus `done`, and when a relative link in `.scratch/**/*.md` or `docs/verification.md` points to a missing file. The review of `.scratch/workflow-rework` found both by hand.

## Acceptance criteria

- [ ] A missing or unknown `Status:` fails the check with the file name.
- [ ] A broken relative link in `.scratch/` or `docs/verification.md` fails the check.
- [ ] `scripts/test_docs.py` covers both failures.
- [ ] The current tree passes.

## Comments
