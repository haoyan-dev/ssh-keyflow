# Simpler pull request and release workflow

Status: ready-for-human
Branch: `chore/simpler-release-workflow` from `main` at `d0a04b4`
Release impact: none. No CLI, asset, installer or state change.

## Background (2026-12-03)

After v0.18.0 the user asked for a retro: too many complicated merges and
PRs. Of the 33 PRs #57-#89, 19 changed only records (`.scratch/` and
`docs/verification.md`), 3 more prepared releases, and 11 changed code or
tooling. Six releases shipped in three days. Records-only PRs ran the full
tests on three OSes.

## Decisions from the user (2026-12-03)

The user approved the whole table, in one PR:

1. Preparation goes into the last code PR when possible.
2. The audit record goes into the next release's preparation.
3. No closing PRs.
4. Records-only changes get one reviewer and one round; only serious fixes
   are rechecked.
5. Records-only PRs run only the docs check, under the same required check
   names.
6. The hands-on installer run happens only when the installers or package
   format change.
7. The user approves auto-merge once; GitHub waits for CI.
8. Changes are grouped into releases; urgent fixes ship at once.

Accepted costs: records arrive one release late, audit files must be saved
before GitHub deletes them (90 days), and some small record mistakes or
outside installer breakage may be noticed later.

Unchanged: tests and two reviews for code, immutable tags and assets, and the
automatic audit of every release. This replaces the audit PR gate that
`.scratch/release-automation` kept.

## Defaults chosen here

- Pushes to `main`, tags, manual runs and PRs into other branches always run
  everything, so `main` stays a safety net and a stacked PR cannot carry
  untested code into it. A failure to detect the change type runs everything.
- The `test` and `crossbuild` jobs always start and skip their steps. A
  skipped matrix job would not report its required names, and a skipped job
  counts as passing. A cancelled run can still skip them; it must be rerun
  before merging.
- A 60-day limit for opening a records PR, well inside the 90 days.

## Acceptance criteria

1. Decisions 1-4 and 6-8 are in `AGENTS.md`; the contract, CONTRIBUTING and
   release guides (ja, en, zh-CN) do not contradict it.
2. CI behaves as in decision 5 and the defaults; the five required names do
   not change.
3. `scripts/check_docs.py` and `scripts/test_docs.py` pass.
4. The new CI is seen on GitHub: this PR runs everything. The records-only
   path first runs on GitHub in the next records-only PR; check it there.

## Comments

- 2026-12-03: separate standards and spec reviews of `f99dc08`. One must-fix
  item (spec): a PR into another branch could skip tests, then be retargeted
  to `main` with its passing checks. Fixed: the shortcut applies only to PRs
  into `main`. Also fixed: failed audits, timing and authorization of the
  audit record, conflicting sentences, cancelled runs, the generated TODO
  lines and wording. Left: `docs/maintaining/documentation.md` still describes
  two reviews without the records-only exception; its pages are not records.
- 2026-12-03: rechecks of `8b89506` found no must-fix or should-fix items. Two
  wording fixes (AGENTS.md auto-merge rule, Japanese release guide) followed
  and were not reviewed again.
