Status: ready-for-human
Blocked by: 02

# 04: plans of state-changing commands

Spec criteria 1, 4 and 5 for every plan (`node set`, `node update`,
`fleet init/sign/add/remove/accept/apply/leave/approve/join`, `fleet
root …`, `fleet publish-url set`, key commands). Replacements show
`old -> new`; the closing line and prompt come last. Update the tests
that pin plan text.

Start after the node update, fleet join update and fleet serve work
merges into `main`.

## Comments

- 2026-12-02: Implemented on `feat/output-plans` (from `origin/main`
  `7ceb6ed`), code commit `3f2e9ef23838356c3d7dedaddc1486911b72f713`.
  - **Changed.** Every plan printed before a confirmation or by
    `--dry-run` is a one-line summary, titled sections (aligned
    `Label  value` fields and tables), then the closing lines; the
    `Type yes …` prompt or `Dry run: no changes made.` follows them.
    Covered: `node set` (new and replacement), `node update`, `fleet
    init` (new and resume), `fleet sign`, `fleet add` (also the plan
    `fleet approve` shows), `fleet remove`, `fleet root add/retire/use`,
    `fleet publish-url set`, `fleet accept` (first acceptance,
    `--repin`, `--supersede` on a member and on an admin node), the
    accept plans of `fleet join` and `fleet sync`, the catch-up before
    a signing command in a chained fleet, `fleet apply` (incl.
    `--remove`), `fleet leave`, and the key `create`, `import`,
    `remove` and `resume` plans. Prompt labels, the confirmation word,
    settled one-line messages ("…; nothing to do.") and post-action
    messages are unchanged.
  - **Replacements.** A replaced node (`node set`/`node update`, `fleet
    add`/`fleet sign` replacing an entry, accept/catch-up "Replaces
    node …") lists every field: changed ones as `old -> new` (a list
    joined by `, `), unchanged ones once. Accept and catch-up show the
    version as `N (accepted) -> M` and the common login account as
    `old -> new`; `fleet root use` shows the signing root and key path
    as `old -> new` (`(none)` when there was none); `fleet publish-url
    set` shows `(none) -> <url>` or `old -> new`.
  - **Design.** New `textout.Plan(summary, sections, closing...)` in
    `internal/textout/plan.go` (textout.go untouched). App-side
    helpers in new `internal/app/plan.go`: node fields, replacement
    fields, per-node change sections, the lost-changes sections of an
    admin supersede. Roster nodes in plans show Name, ID, Roles,
    Addresses, Port, Login account, Client keys, Host keys, with
    `(none)` for empty fields (the remote fields of a client-only
    node too), so a role change shows `(none) -> …`. `fleet apply`
    shows a Files table (ACTION Create/Update/Delete, FILE), then one
    section per file titled `<Action> <path>` holding the hunk lines
    of `sshfiles.Diff` without its `---`/`+++` header; the `@@ line N
    @@`, `-`/`+`/context markers and `  (no line ending)` are kept.
    Apply/leave notes moved from `Note: …` lines to a `Notes` section.
  - **Left as is.** `describeRosterNode` (used by `fleet show`,
    `node export` and the "Sent this node's description" message of
    `fleet join`, which is not a plan) and `describeLost` (used inside
    the refusal of `checkOlderPublished`, ticket 05) are unchanged, to
    stay out of tickets 03 and 05.
  - **Tests.** Updated every test that pinned plan text (app:
    coadmin, essential, exchange, fleet, join, leave, node,
    node_update, sync, trust; cli: node, node_update). New tests pin
    whole plans: `TestNodeSetReplacementPlan` (old -> new),
    `TestFleetAcceptFirstAcceptancePlan`, `TestFleetAcceptChangesPlan`
    (replaced and added node), `TestFleetApplyPlanShowsFilesAndDiffs`
    (Files table, per-file diff, no-line-ending marker); the fleet add
    plan in `TestFleetExportAddAndAcceptEndToEnd` and the fleet remove
    plan in `TestFleetRootsAddUseRetireAndRemove` are pinned as whole
    blocks; `internal/textout/plan_test.go` covers `Plan`.
  - **Verified** on `3f2e9ef` from a clean tree: `go vet ./...`, `go
    test ./... -count=1` (all 9 packages ok), gofmt on CR-stripped
    files clean, `python scripts/check_docs.py` and `python
    scripts/test_docs.py` pass, and no raw control or bidi characters
    in added lines (count 0). Environment: Windows 11 Pro 10.0.26300,
    go1.26.2 windows/amd64, cgo off (no `-race`), OpenSSH 10.2p1
    `ssh-keygen` from Git for Windows, Python 3.12.
  - **Not tested.** Linux and macOS (path and file-mode differences
    in apply/leave plans), a real interactive terminal (tests use
    injected Confirm), and the TUI or guides (sample outputs are
    ticket 07). Guides show no plan sample blocks; prose that ticket
    07 should recheck: `docs/guides/fleet.md:75` and its en/zh-CN
    counterparts ("old and new values side by side", now `old -> new`
    per field), and line 135 ("Check the diff").
- 2026-12-03: Changed again on `implement/output-readability` after review,
  in `9062e09` and the commit that adds this note. Results: ticket 07.
