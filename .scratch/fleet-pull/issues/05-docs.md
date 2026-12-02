Status: ready-for-human
Blocked by: 03, 04

# 05: document fleet serve and http sync

Spec criterion 7 (docs part). Add `fleet serve` and the `http://` rule
for `fleet sync` to `docs/application-contract.md` (authoritative,
Japanese) and its en and zh-CN overviews. In the fleet guides (ja, en,
zh-CN), add a LAN alternative to step 6 with `fleet serve`, the firewall
note, what the network can read, and how to keep it running per OS.
Note the version it ships in. Run the docs checks.

## Comments
- 2026-12-02: `docs/application-contract.md` has a new section 「LAN内の配信（v0.17.0以降）」 (commands, the HTTP surface, logging, redirect rule, exposure, exit codes, upgrade/rollback), placed before 「ローカル鍵の安全条件と保存」. Also added: a v0.17.0 paragraph in 現行機能の範囲, a one-sentence `http://` pointer in phase 4 (URL rule and redirect rule), and a note that `fleet publish-url set` stays `https://`-only. The en and zh-CN overviews (`docs/{en,zh-CN}/reference/application-contract.md`) mirror those edits with a "LAN serving (v0.17.0 and later)" / 「局域网内分发（v0.17.0 起）」 section. The fleet guides (`docs/guides/fleet.md`, `docs/en/guides/fleet.md`, `docs/zh-CN/guides/fleet.md`) have a step 6 subsection on fetching from a LAN node: `fleet serve`, `fleet sync http://…`, firewall commands (ufw, `New-NetFirewallRule`, macOS prompt), what the network can read, stale versions, what stays HTTPS, and keeping it running (systemd user unit, launchd KeepAlive plist, Windows logon task with no time limit). Edits stay inside the sync/serve passages; the guides change no existing line (the subsection is appended after step 6's last paragraph). Commit 82194ed; `python scripts/check_docs.py` (0 stale, 0 fallbacks) and `python scripts/test_docs.py` (26 tests OK) passed there. Not done: `docs/guides/cli.md` (and its en/zh-CN copies) still lists `fleet sync <https-url>` in its one-line command summary and does not mention `fleet serve`. It was left out to avoid conflicts on the line the parallel v0.17.0 branches also edit, and should be updated when they are integrated. Not tested: the systemd, launchd, Task Scheduler and firewall snippets were not run.
- 2026-12-02 (review fixes, commit ba6ff40):
  - Contract (ja section, en/zh-CN bullets): a redirect to `http://` is refused once any earlier hop, including the starting URL, was `https://`; a request when the state cannot be read gets 500 and serving continues.
  - Glossaries (`GLOSSARY.md`, `docs/en/reference/glossary.md`, `docs/zh-CN/reference/glossary.md`): the Relay entry notes ADR 0011 (`http://` from `fleet serve` is LAN serving, not a relay). A new LAN serving / LAN内の配信 / 局域网内分发 entry lists Relay as the term to avoid.
  - `docs/guides/cli.md` and its en/zh-CN copies now have a v0.17.0 sentence on `fleet serve` and `fleet sync <url>`, appended to the command-summary paragraph (the coordinator resolves the conflict at integration). This replaces the "Not done" note above.
  - `README.md`, `README.en.md`, `README.zh-CN.md`: one v0.17.0 line after the v0.15.0 line.
  - `python scripts/check_docs.py` (0 stale, 0 fallbacks) and `python scripts/test_docs.py` (26 OK) passed on ba6ff40.
