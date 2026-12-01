Status: ready-for-human
Blocked by: 04

# 05: Document co-admin nodes

Spec criterion 7. Contract (ja authoritative; en, zh-CN), fleet guide
(set up a co-admin with `fleet root add` and `fleet root use`, publish
through Git with `* -text`, recover from a fork), CLI overview, glossary.
Mark unreleased.

## Comments

### 2026-12-01

Documented co-admin nodes as unreleased on `main`:

- Contract (ja authoritative, en, zh-CN): new section on co-admin nodes
  (roster schema 3 with `publish_url` and `previous_sha256`, `fleet
  publish-url set`, fetch before signing and its outcomes, `--offline`,
  `fleet sync` on admin nodes, fork detection, `fleet accept
  --supersede`, exit codes, state downgrade limit), plus unreleased
  notes on the schema, network, OpenSSH, root use and roots lines.
- Fleet guide (ja, en, zh-CN): step 9 covering co-admin setup with
  `fleet root add` / `fleet root use`, `fleet publish-url set`, Git
  publishing with `* -text`, the fetch before signing, `--offline`, and
  fork recovery with `--supersede`; fixed the step 7 note that
  `fleet sync` stops on admin nodes.
- CLI overview (ja, en, zh-CN): one unreleased sentence.
- Glossary (ja, en, zh-CN): co-admin node, publish URL, fork, supersede.
- Troubleshooting guides and READMEs: checked, no stale statements; the
  READMEs list features by release, so the entry waits for release prep.
