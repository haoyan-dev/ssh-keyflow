Status: done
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
