Status: ready-for-agent
Blocked by: 01; start after feat/node-update, feat/fleet-rejoin and feat/fleet-serve merge

# 02: shared formatter and the contract statement

Add a small internal package (for example `internal/textout`) for the
spec's style rules: sections, aligned label/value lines, tables with a
marker column and `(none)`, and the `Next:` list for guidance. Unit
tests pin its output. In `docs/application-contract.md` (authoritative)
and the en and zh-CN overviews, state that text output is for people and
only `--json`, exit codes and `keys public` are for scripts, and relax
the `Publish URL:` and `keys list` table wording to describe content.

## Comments
