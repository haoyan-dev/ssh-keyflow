Status: ready-for-human
Blocked by: 01, 02, 03

# 05: Maintainer docs and AGENTS.md

Spec criterion 6. `docs/maintaining/releases.md` (ja, en, zh-CN),
CONTRIBUTING (CI triggers, required checks), and AGENTS.md wording where
the notes replacement and audit checks are now automated. Release gates
stay as they are.

## Comments

- 2026-12-01 (agent): updated `docs/maintaining/releases.md` (ja, source)
  and its en and zh-CN versions with the CI triggers, the new test command
  and a section on automated notes, audit, smoke tests, re-audit and
  record; CONTRIBUTING (ja/en/zh-CN) with the CI jobs, run-once-per-push
  behavior and the PR template; AGENTS.md steps 3 and 4 with the automated
  notes and audit jobs. Release gates are unchanged. Required checks are
  described as CI jobs only; the ruleset that makes them required is
  ticket 04. `python scripts/check_docs.py` passes (0 stale).
