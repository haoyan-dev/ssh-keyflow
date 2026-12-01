# Release v0.15.0

Status: ready-for-human
Published: 2026-12-01T12:08:12Z, release workflow run 46641708086, tag
`v0.15.0` → `9a346f8f6e5010282f44d89082d985ada400a764`; audit PR pending
Previous release: v0.14.0 (tag `v0.14.0`,
`79f06c2b4bc80b3c870851eb85b7f7880f300aec`)
Tested source: `0a613b7db04046fd729c4ac7d3e973508bec0b3c`

## Objective and scope

Publish the next supported stable SSH KeyFlow release from integrated `main`,
following all preparation, candidate verification, publication and audit
gates. On 2026-12-01, after co-admin nodes (PR #60) and the release
automation ticket 04 record (PR #63) merged, the user asked "cut the
release". This authorizes the annotated tag, pushing it and the automatic
release. Merging the preparation and audit PRs follows the push/merge
authorization rules; the agent's merge calls have been blocked by the
permission classifier, so the user may merge them.

Select v0.15.0. Since v0.14.0 the release adds co-admin nodes (ADR 0010):
`fleet publish-url set`, roster schema 3 (`publish_url`, `previous_sha256`),
the fetch before signing with `--offline` on the signing commands,
`fleet sync` on admin nodes, fork detection and `fleet accept --supersede`.
No existing command, flag, exit code, JSON field, configuration or state
schema changes incompatibly; the one change to existing behaviour is that
an admin node's `fleet sync`, which used to be refused, now syncs. Schema 3 is written only after `fleet publish-url set`, and
v0.14.0 and earlier reject it, so the notes give the upgrade order and the
downgrade limit. In 0.x development a compatible feature increments MINOR
and resets PATCH. No 1.0.0 graduation is requested. Local and remote tags
and releases were refreshed on 2026-12-01, and v0.15.0 was unused. Recheck
immediately before tagging.

## Acceptance criteria

1. Merge a preparation PR containing these tracked notes, the documentation
   changes that mark co-admin nodes as released in v0.15.0, and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment,
   results, evidence reuse and limits.
2. Select refreshed `origin/main` after preparation merges, and account for
   every difference from the tested source. Verify a clean state, the
   required CI and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.15.0 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow
   must pass on that exact source.
4. The workflow publishes `.scratch/release-v0.15.0/release-notes.md` from
   the tagged commit with the source section. Confirm the published notes,
   stable status and latest.
5. Review the workflow's `audit`, `smoke` and `audit-report` results
   (`audit-v0.15.0.json`): asset set, checksums, archive contents, build
   metadata and version, and the native smoke test on all six targets.
   Render the record with `scripts/audit_release.py record --refresh`.
6. Merge the publication-audit PR, preserve immutable release assets and
   tags, clean up task-owned branches and files, and report publication and
   audit status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 audit.
Co-admin behaviour was tested on temporary homes against a local TLS test
server; a real published site, a live interactive confirmation and real user
state remain unverified and must be stated as limits.
