# Workflow and rules rework

Status: ready-for-human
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
- Backfill rule: every ticket and spec whose work is contained in a published tag is `done` (checked with `git tag --contains`); `release-v0.18.0` records PR #88 merged. `wontfix` stays.
- The root `issues/` tickets move to `.scratch/<feature>/issues/`; nothing outside them linked to the old paths.

## Acceptance criteria

- [ ] `AGENTS.md` holds only always-needed rules, with pointers for releases, verification, tracker and domain docs.
- [ ] No rule is stated in two maintained documents.
- [ ] Every ticket and spec has a meaningful status; one tracker location.
- [ ] `scripts/check_docs.py` and `scripts/test_docs.py` pass.
- [ ] Standards and spec reviews by independent reviewers, findings resolved.

## Comments
