Status: done
Blocked by: 02

# 03: document node update

Spec criterion 7. Add `node update` to the command table and the
confirmation rules in `docs/application-contract.md` (authoritative,
Japanese) and its en and zh-CN overviews. In the CLI and fleet guides
(ja, en, zh-CN), show `node update` for changing an existing node (for
example adding the remote role or a login account) next to `node set`.
Note the version it ships in. Run the docs checks.

## Comments

### 2026-12-02: documented (commit e64b7d5, branch feat/node-update)

Done:
- `docs/application-contract.md`: `node update`（v0.17.0以降）row in the
  phase 1 command table, a paragraph with the merge, clearing, role and
  error rules, and the command added to the confirmation rules (terminal
  only after the plan and only when something changes).
- `docs/en/reference/application-contract.md`,
  `docs/zh-CN/reference/application-contract.md`: the same in the
  overviews.
- `docs/guides/cli.md`, `docs/guides/fleet.md` and their en and zh-CN
  pages: `node update` examples next to `node set` (adding the remote
  role, setting and clearing a login account), marked v0.17.0 and later.
  The fleet guide also explains how to get the change into the roster.

Verified on e64b7d5, clean tree, Windows 11, Python 3.12.10:
`python scripts/check_docs.py` passed (55 pages, 26 complete
translations, 0 stale); `python scripts/test_docs.py` ran 26 tests, OK.

Not done: `GLOSSARY.md` still defines ノード記述 as saved by `node set`
(out of this ticket's list); no release notes, since v0.17.0 is not
being prepared yet.
