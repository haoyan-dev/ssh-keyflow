Status: ready-for-human
Blocked by: 01

# 02: Document fleet leave

Spec criterion 8. ja contract (authoritative) plus en / zh-CN summaries:
command, flags, refusals, exit codes, root key move location. Fleet guide
and CLI overview in all three languages, and a troubleshooting entry for a
mistaken `fleet init`. Mark it unreleased; the v0.14.0 preparation marks it
released. `scripts/check_docs.py` and `scripts/test_docs.py` pass.

## Comments

- 2026-12-01 (agent): Documented `fleet leave` as unreleased.
  `docs/application-contract.md` has a new section "フリートを離れる（未リリース）",
  a scope line, and cross-references from the `fleet init` and `fleet join`
  refusals. The en / zh-CN contract summaries have a scope bullet and a
  section. `docs/{,en/,zh-CN/}guides/fleet.md` have step 8, `guides/cli.md`
  has the overview line, and `guides/troubleshooting.md` has the entry for
  running `fleet init` by mistake, each in all three languages. No glossary
  term was added. `python scripts/check_docs.py`: passed (54 pages, 13 sets,
  26 complete, 0 stale, 0 fallbacks). `python scripts/test_docs.py`: 26 tests
  OK. The docs describe the code at 69f9aa9: the `fleet remove` reminder for
  any listed leaver in a multi-node fleet (not with `--abandon-fleet`), a
  linked `fleet/` or parent refused, and missing root key files skipped
  wherever they were.
