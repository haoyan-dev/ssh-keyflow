Status: ready-for-human
Blocked by: 02

# 03: document fleet join as an update

Spec criterion 6. Update the phase 3 join rules in
`docs/application-contract.md` (authoritative, Japanese) and the en and
zh-CN overviews. In the fleet guides (ja, en, zh-CN), replace the
"already pins a fleet" bullet with the update flow, add the admin
version requirement, and show it as the way to send a `node update`
change. Note the version it ships in. Run the docs checks.

## Comments
- 2026-12-02: Done in 9a99e9ad601499a2fb840f453c7ac81e1a6ea15d. `docs/application-contract.md`: phase 3 `fleet join` bullet points to a new subsection 「参加による項目の更新（v0.17.0以降）」 covering `fleet_id`, admin-side refusal, replacement plan, authorization, publish reminder, node-side checks, root-key nodes and the admin version requirement. en/zh-CN overviews: one matching bullet each. Fleet guides (ja/en/zh-CN): the "already pins a fleet" bullet in "Instead of 3 and 4" now describes the update flow (mentions `node update` as an alternative to `node set`), the admin v0.17.0 requirement, other-fleet refusal, `fleet sign` for admin nodes and publishing. The version is marked inline ("v0.17.0以降" / "v0.17.0 and later" / "v0.17.0 起"); the page intro notes were left unchanged to avoid conflicts with parallel v0.17.0 branches. Tested at 9a99e9ad601499a2fb840f453c7ac81e1a6ea15d: `python scripts/check_docs.py` (55 pages, 26 complete translations, 0 stale) and `python scripts/test_docs.py` (26 tests OK). Not changed: `docs/guides/cli.md` overview paragraphs and troubleshooting (still accurate).
- 2026-12-02: Review fixes in 5aba248a660067736202634d8cdbe5b8986aa0ae. Contract (ja/en/zh-CN): the `fleet join` lead rules and "with no pinned fleet" are now scoped to v0.16.0 and earlier, and from v0.17.0 only root-key nodes are refused. The `fleet approve` bullet documents the publish reminder for first joins and updates. The update section describes the new repin/supersede guidance and the older-admin hint. The leave section notes that from v0.17.0 `fleet join` refuses only root-key nodes. Fleet guides: clearer "in v0.16.0 and earlier it cannot join; update it with steps 3 and 4" (and the same in ja/zh-CN). CLI guides (ja/en/zh-CN) mention updates in the phase 3 sentence. Tested at 5aba248a660067736202634d8cdbe5b8986aa0ae: `python scripts/check_docs.py` ok (0 stale), `python scripts/test_docs.py` ok (26 tests). Merge order: the guides mention `node update`, which is implemented on `feat/node-update`; this branch must merge after or together with `feat/node-update` (both ship in v0.17.0).
- 2026-12-02: Integrated with `feat/node-update` on `feat/node-and-join-updates`: merged tips 8cea687 (`feat/node-update`) and 32bbe29 (`feat/fleet-rejoin`) in merge 0d0fa13, follow-up a334910. CLI guide conflicts (ja/en/zh-CN) kept both sides. The follow-up names `node update` in the contract's entry-update section, says both nodes need v0.17.0 or later in the fleet guides' join bullet, and makes guide step 1 point to "Instead of 3 and 4" for sending a `node update` change. This resolves the merge-order note above. Tested at a334910540cc6d5231a9ec297787330154f60702 (clean tree, Windows 11, go1.26.2, Python 3.12.10): `go vet ./...` ok, `go test ./... -count=1` ok (8 packages), `python scripts/check_docs.py` ok (0 stale), `python scripts/test_docs.py` ok (26 tests), control/bidi scan of added lines since 6ca5451: 0.
- 2026-12-02 (agent): final integrated state on `feat/node-and-join-updates`
  after the final standards and spec reviews. Tested commit
  `2fc5683969f1a3b307c7ea21470751d33954c00f` (Windows 11, go1.26.2):
  `go vet ./...`, `go test ./... -count=1` (8 packages),
  `python scripts/check_docs.py` and `python scripts/test_docs.py` pass.
