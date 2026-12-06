# Workflow and rules rework

Status: done
Branch: `chore/workflow-rework` from `main` at `e035d9f`
Release impact: none. No CLI, asset, installer or state change.

## Background (2026-12-06)

The user asked for a full audit and rework of the repository's agent workflow and rules, measured against Matt Pocock's `mattpocock/skills` (setup, `to-tickets`, `implement`/`tdd`, two-axis `code-review`, `writing-for-agents`) and pstack (`poteto-mode` routing, independent review gate, project `verify` skill, playbooks, "Encode Lessons in Structure").

Audit findings on `origin/main` `e035d9f`:

1. About 55 of the 84 always-loaded `AGENTS.md` lines were release and versioning procedure needed only during a release.
2. The umbrella/CalVer rules described a unit type the repository does not have.
3. The records-only rule was stated in `AGENTS.md`, three CONTRIBUTING pages and the PR template; CI behaviour in CONTRIBUTING and the release guide.
4. 127 of 128 tickets read `Status: ready-for-human` whether finished or not; 20 had acceptance criteria.
5. No coding standards existed for the standards review.
6. No test-first build loop and no real-CLI verification step; no project skills.
7. Review independence (the author is not a reviewer) was not stated.
8. Agent documents mixed Japanese and English; a second tracker lived in the root `issues/`.

## Decisions from the user (2026-12-06)

1. Rules plus project skills; no third-party skill installs.
2. Add a `done` status, backfill finished tickets, and use the `to-tickets` template for new tickets.
3. Delete the umbrella/CalVer rules.
4. Agent-facing files in English. Historical records are not translated.

## Defaults chosen here

- Release procedure and detailed version rules move to `.claude/skills/release/SKILL.md`, named in `AGENTS.md` "Tags and releases" as part of the policy. Authorization stays in `AGENTS.md`, so every inbound `AGENTS.md#tags-and-releases` link stays true without editing translated pages.
- Coding standards live at `docs/agents/coding-standards.md` (untranslated agent document), derived only from conventions the code already follows.
- Backfill rule: a ticket or spec is `done` when its work is merged into `main`, matching the tracker definition. Every backfilled entry was checked with `git tag --contains` (all shipped in v0.2.1 to v0.18.0) or a recorded merge (`release-v0.18.0` PR #88, `simpler-release-workflow` PR #90). `wontfix` stays.
- Rules added beyond the audit findings, taken from the two frameworks: the pre-commit diff cleanup, out-of-scope defects become tickets, GitHub Issues hold outside reports. The authorization bullet merges the old push/merge/branch-protection and remote-branch-deletion rules; tagging was already gated by "Tags and releases".
- The root `issues/` tickets move to `.scratch/<feature>/issues/`; nothing outside them linked to the old paths.

## Acceptance criteria

- [x] `AGENTS.md` holds only always-needed rules, with pointers for releases, verification, tracker and domain docs.
- [x] No rule is stated in two maintained documents.
- [x] Every ticket and spec has a meaningful status; one tracker location.
- [x] `scripts/check_docs.py` and `scripts/test_docs.py` pass.
- [x] Standards and spec reviews by independent reviewers, findings resolved.

## Comments

- 2026-12-06: independent standards and spec reviews of `213c52e`. Must-fix: broken ticket links in `docs/verification.md` after the move; a lost rule on forward-migration and downgrade promises. Should-fix: three dropped workflow obligations, findings below must-fix left without a rule, release completion criteria dropped, rules stated twice, wrong backup expectations in the verify skill, 8 specs without a status, the records-only rule repeated in the PR template. Nits: precision of five coding-standards rules. All fixed in the next commit. Follow-up: issues/01.
- 2026-12-06: the standards reviewer rechecked `ea1cff0`: all must-fix and should-fix findings resolved, no new problems. One nit fixed afterwards (a spec is done when its tickets are `done` or `wontfix`). `check_docs.py` (57 pages, 0 stale) and `test_docs.py` (26 tests) pass. Issues/01 stays open.
- 2026-12-06: the user kept all four rules listed under "Rules added beyond the audit findings" (pre-commit cleanup, out-of-ticket defects become tickets, GitHub Issues for outside reports, the combined authorization sentence).
