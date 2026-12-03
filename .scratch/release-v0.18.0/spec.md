# Release v0.18.0

Status: ready-for-human
Published: 2026-12-03T06:08:12Z, release workflow run 47046625703, tag
`v0.18.0` → `a9f91309a726ddf2e9b2a34fc12a28c85699782b`;
audit PR #88 merged as `6c6b784`
Previous release: v0.17.1 (tag `v0.17.1`,
`6974bff59bb438751ba6ea53965ad8bd1ff23839`)
Tested source: `b79b8bc8a0b6993b325d3848bc086c083353285d`

## Objective and scope

Publish a MINOR release with the readable text output (PR #85) and the
`node update` key fix (PR #86), following all preparation, candidate
verification, publication and audit gates. On 2026-12-03 the user asked to
"prepare v0.18.0". That covers preparation only: pushing this branch, the
tag and the release still need the user's authorization, and the user merges
the PRs. PR #86 must merge before the preparation PR. Later that day the
user authorized the push, the tag and the release (ticket 02).

## Version

Select v0.18.0. PR #85 changes the layout of text output. Since v0.17.0 the
contract allows that in a MINOR release that says so, so it is a compatible
change. PR #86 is a compatible fix, which alone would be a PATCH. The highest
increment applies. No 1.0.0 graduation is requested. Local and remote tags
and releases were refreshed on 2026-12-03, and v0.18.0 was unused. Recheck
immediately before tagging.

## Acceptance criteria

1. Merge PR #86, then the preparation PR with these notes and a
   `docs/verification.md` record: version rationale, previous release, full
   tested source SHA, environment, results, evidence reuse and limits.
2. Select refreshed `origin/main` after both merge, and account for every
   difference from the tested source. Verify a clean state, the required CI
   and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.18.0 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow
   must pass on that exact source.
4. Confirm the published notes, stable status and that v0.18.0 becomes
   latest.
5. Review the workflow's `audit`, `smoke` and `audit-report` results
   (`audit-v0.18.0.json`). Render the record with
   `scripts/audit_release.py record --refresh`.
6. Merge the publication-audit PR, preserve immutable release assets and
   tags, clean up task-owned branches and files, and report publication and
   audit status.

## Dependencies and limits

PR #86 → 01 preparation → 02 candidate/tag/publication → 03 audit.
