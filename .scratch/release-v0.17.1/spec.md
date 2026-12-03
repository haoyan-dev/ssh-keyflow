# Release v0.17.1

Status: ready-for-human
Published: 2026-12-02T14:29:30Z, release workflow run 46901177393, tag
`v0.17.1` → `6974bff59bb438751ba6ea53965ad8bd1ff23839`;
audit PR #83 merged as `ead570a`
Previous release: v0.17.0 (tag `v0.17.0`,
`6803348a9f12d0c89f7ca16f868e6858fa2b1d26`)
Tested source: `0065f002e7925a4f3f0258748c28d7f0242a31e0`

## Objective and scope

Publish a PATCH release that fixes the crash of `fleet add <dir>` and
`fleet accept <dir>`, following all preparation, candidate verification,
publication and audit gates. On 2026-12-02 the spec review of the
output-readability work found that both commands panic from the CLI in
v0.17.0. The user chose "Fix + release v0.17.1". This authorizes the
annotated tag, pushing it and the automatic release. Merging the
preparation and audit PRs follows the push/merge authorization rules; the
user merges them.

The fix and this preparation share one PR (`fix/fleet-add-accept-defaults`).
The output-readability work waits until this release is published.

## Version

Select v0.17.1. Since v0.17.0 the release contains only the fix
(`0065f00`) and documentation: the v0.17.0 audit and closing records
(PRs #79 and #80) and this preparation. No command, flag, JSON output, exit
code of a working command, state schema, roster format, installer or
workflow changes. In 0.x development a compatible fix increments PATCH. No
1.0.0 graduation is requested. Local and remote tags and releases were
refreshed on 2026-12-02, and v0.17.1 was unused. Recheck immediately before
tagging.

## Acceptance criteria

1. Merge the PR containing the fix, these tracked notes and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment,
   results, evidence reuse and limits.
2. Select refreshed `origin/main` after the PR merges, and account for every
   difference from the tested source. Verify a clean state, the required CI
   and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.17.1 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow
   must pass on that exact source.
4. The workflow publishes `.scratch/release-v0.17.1/release-notes.md` from
   the tagged commit with the source section. Confirm the published notes,
   stable status and that v0.17.1 becomes latest.
5. Review the workflow's `audit`, `smoke` and `audit-report` results
   (`audit-v0.17.1.json`). Render the record with
   `scripts/audit_release.py record --refresh`.
6. Merge the publication-audit PR, preserve immutable release assets and
   tags, clean up task-owned branches and files, and report publication and
   audit status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 audit.
A real signing `fleet add` through the binary needs a passphrase on a
terminal and was not run; the app tests cover signing.
