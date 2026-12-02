# Release v0.16.0

Status: ready-for-human
Published: 2026-12-02T04:03:05Z, release workflow run 46806143137, tag
`v0.16.0` → `b4d00a5cb6b785a5e60e67eabb8eb3041edf7489`; audit PR #72 merged as `0e81e45`
Previous release: v0.15.0 (tag `v0.15.0`,
`9a346f8f6e5010282f44d89082d985ada400a764`)
Tested source: `56faf026ec1652c2cb81e6571fbd53c73905f360`

## Objective and scope

Publish the next supported stable SSH KeyFlow release from integrated `main`,
following all preparation, candidate verification, publication and audit
gates. On 2026-12-02, after co-admin tickets 06 (PR #67) and 07 (PR #69)
merged and were closed (PRs #68 and #70), the user asked "cut the release".
This authorizes the annotated tag, pushing it and the automatic release.
Merging the preparation and audit PRs follows the push/merge authorization
rules; the user merges them.

Select v0.16.0. Since v0.15.0 an admin node checks an older published
version against its own chain of versions through the new chain record
`fleet-chain.json`, and refuses signing (exit 1) when that version is
another admin node's. Signing that v0.15.0 continued with a notice or a
warning (exit 0) is refused in that case: a breaking change to the exit
code, identified in the notes. No command, flag, JSON field, configuration
or state schema changes; `state.json` stays v4 and v0.15.0 ignores the new
file. In 0.x development a breaking change increments MINOR and resets
PATCH. No 1.0.0 graduation is requested. Local
and remote tags and releases were refreshed on 2026-12-02, and v0.16.0 was
unused. Recheck immediately before tagging.

## Acceptance criteria

1. Merge a preparation PR containing these tracked notes, the documentation
   changes that mark tickets 06 and 07 as released in v0.16.0, and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment,
   results, evidence reuse and limits.
2. Select refreshed `origin/main` after preparation merges, and account for
   every difference from the tested source. Verify a clean state, the
   required CI and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.16.0 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow
   must pass on that exact source.
4. The workflow publishes `.scratch/release-v0.16.0/release-notes.md` from
   the tagged commit with the source section. Confirm the published notes,
   stable status and latest.
5. Review the workflow's `audit`, `smoke` and `audit-report` results
   (`audit-v0.16.0.json`): asset set, checksums, archive contents, build
   metadata and version, and the native smoke test on all six targets.
   Render the record with `scripts/audit_release.py record --refresh`.
6. Merge the publication-audit PR, preserve immutable release assets and
   tags, clean up task-owned branches and files, and report publication and
   audit status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 audit.
The older-version checks ran on temporary homes against a local TLS test
server; a real published site and real user state remain unverified and must
be stated as limits.
