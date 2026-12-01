# Release v0.14.0

Status: ready-for-human
Published: 2026-12-01T09:15:53Z, release workflow run 46613315014, tag
`v0.14.0` → `79f06c2b4bc80b3c870851eb85b7f7880f300aec`; audit PR pending
Previous release: v0.13.0 (tag `v0.13.0`,
`3f942e7a25b2e85894c764e76ae370543c4ac0f7`)
Tested source: `e9d3b8b65d4553e2b9ffd397d54b0db229690e08`

## Objective and scope

Publish the next supported stable SSH KeyFlow release from integrated `main`,
following all preparation, candidate verification, publication and audit
gates. On 2026-12-01, after release automation (PR #58) and `fleet leave`
(PR #59) merged, the user asked "release v0.14.0 and delete the remote
branches". This authorizes the annotated tag, pushing it and the automatic
release. The same session's user also authorized merging #58 and #59 once CI
passed; the agent merges the preparation and audit PRs once their CI and
reviews pass, as gates of the requested release.

Select v0.14.0. Since v0.13.0 the release adds one compatible feature,
`fleet leave [--dry-run] [--abandon-fleet]`, and rewords three refusals and
the `fleet init` plan to name it. No existing command, flag, exit code, JSON
field, configuration or state schema changes. The release workflow now
publishes prepared notes and audits the published assets (PR #58); the build
itself is unchanged. In 0.x development a compatible feature increments MINOR
and resets PATCH. No 1.0.0 graduation is requested. Local and remote tags and
releases were refreshed on 2026-12-01, and v0.14.0 was unused. Recheck
immediately before tagging.

## Acceptance criteria

1. Merge a preparation PR containing these tracked notes, the documentation
   changes that mark `fleet leave` as released in v0.14.0, and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment, results,
   evidence reuse and limits.
2. Select refreshed `origin/main` after preparation merges, and account for
   every difference from the tested source. Verify a clean state, the required
   CI and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.14.0 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow must
   pass on that exact source.
4. The workflow publishes `.scratch/release-v0.14.0/release-notes.md` from
   the tagged commit with the source section. Confirm the published notes,
   stable status and latest.
5. Review the workflow's `audit`, `smoke` and `audit-report` results
   (`audit-v0.14.0.json`): asset set, checksums, archive contents, build
   metadata and version, and the native smoke test on all six targets.
   Render the record with `scripts/audit_release.py record --refresh`.
6. Merge the publication-audit PR, preserve immutable release assets and
   tags, clean up task-owned branches and files, and report publication and
   audit status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 audit.
This is the first release published by the PR #58 automation; a failure in
notes publication or the audit must be handled under AGENTS.md (tags and
assets stay immutable). A live interactive confirmation, a linked `fleet/`
directory and real user state remain unverified, and must be stated as
limits.
