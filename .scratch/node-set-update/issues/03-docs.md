Status: ready-for-human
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

### 2026-12-02: review fixes (commit efbb6ab, branch feat/node-update)

Fixes:
- Contract (ja, en, zh-CN) and fleet guides (ja, en, zh-CN): the roster
  reminder is described by node type (admin, fleet member, none outside
  a fleet), matching the code.
- Contract exit-code paragraph (ja, en, zh-CN): a missing or ambiguous
  `--key` is a usage error for `node update` as well as `node set`.
- `GLOSSARY.md`, `docs/en/reference/glossary.md`,
  `docs/zh-CN/reference/glossary.md`: the node description is saved by
  `node set` or `node update` (this resolves the "Not done" above).
- zh-CN contract: 共同账户 instead of 公共账户.

Verified on efbb6ab, clean tree, Windows 11, Python 3.12.10:
`python scripts/check_docs.py` passed (55 pages, 26 complete
translations, 0 stale, 0 fallbacks); `python scripts/test_docs.py` ran
26 tests, OK.

Open: the docs name `fleet join <admin>` for a node that already pins a
fleet (v0.17.0 admin, from `feat/fleet-rejoin`). Until that branch is
merged, the contract's phase 3 section still says `fleet join` refuses
such a node. (Resolved by the merge on `feat/node-and-join-updates`;
see the comment below.)

### 2026-12-02: integrated with fleet-rejoin (branch feat/node-and-join-updates)

`feat/node-update` (8cea687) and `feat/fleet-rejoin` (32bbe29) are
merged on `feat/node-and-join-updates` (merge 0d0fa13, follow-up
a334910). The only conflicts were in the CLI guides (ja, en, zh-CN):
both sides kept (`node update` paragraph and the fleet-rejoin phase 3
sentence). The "Open" item above is resolved: the contract, guides and
code agree that `fleet join` updates a node that pins the same fleet.
The member reminder and docs now say both nodes need v0.17.0 or later,
and the guides run node update -> fleet join (or fleet sign) ->
distribute -> fleet apply. The no-fleet test asserts the exact absence
of the reminder; a new end-to-end test covers node set, join,
node update and fleet join as an update.

Tested at a334910540cc6d5231a9ec297787330154f60702, clean tree,
Windows 11, go1.26.2 windows/amd64, Python 3.12.10: `go vet ./...` ok,
`go test ./... -count=1` ok (8 packages), `python scripts/check_docs.py`
passed (55 pages, 26 complete translations, 0 stale, 0 fallbacks),
`python scripts/test_docs.py` 26 tests OK, control/bidi scan of
`git diff 6ca5451..HEAD` added lines: 0.
- 2026-12-02 (agent): final integrated state on `feat/node-and-join-updates`
  after the final standards and spec reviews. Tested commit
  `2fc5683969f1a3b307c7ea21470751d33954c00f` (Windows 11, go1.26.2):
  `go vet ./...`, `go test ./... -count=1` (8 packages),
  `python scripts/check_docs.py` and `python scripts/test_docs.py` pass.
