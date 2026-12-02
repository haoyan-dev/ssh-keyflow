# Release v0.17.0

Status: ready-for-human
Published: 2026-12-02T08:22:36Z, release workflow run 46839174206, tag
`v0.17.0` → `6803348a9f12d0c89f7ca16f868e6858fa2b1d26`; audit PR #79 merged as `7ceb6ed`
Previous release: v0.16.0 (tag `v0.16.0`,
`b4d00a5cb6b785a5e60e67eabb8eb3041edf7489`)
Tested source: `f9638e715b8ddf1547b3e812806726b9a78ff282`

## Objective and scope

Publish the next supported stable SSH KeyFlow release from integrated `main`,
following all preparation, candidate verification, publication and audit
gates. On 2026-12-02, after the node update and `fleet join` update
(PR #76), the output formatter and text-output contract (PR #75) and
`fleet serve` (PR #77) merged, the user asked "cut the release". This
authorizes the annotated tag, pushing it and the automatic release. Merging
the preparation and audit PRs follows the push/merge authorization rules;
the user merges them.

Select v0.17.0. Since v0.16.0:
- `node update`, `fleet serve` and `fleet sync http://` are new;
- `fleet join` on a node that pins a fleet updates its entry instead of
  failing with exit 1 (a breaking change);
- the contract stops promising text output: only `--json` output, exit
  codes, `--version` and `keys public` are for scripts (a breaking change).
No state schema, roster format or chain record changes. In 0.x development a
compatible feature or a breaking change increments MINOR and resets PATCH. No
1.0.0 graduation is requested. Local and remote tags and releases were
refreshed on 2026-12-02, and v0.17.0 was unused. Recheck immediately before
tagging.

## Acceptance criteria

1. Merge a preparation PR containing these tracked notes, the documentation
   changes that mark the merged feature specs as targeted for v0.17.0, and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment,
   results, evidence reuse and limits.
2. Select refreshed `origin/main` after preparation merges, and account for
   every difference from the tested source. Verify a clean state, the
   required CI and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.17.0 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow
   must pass on that exact source.
4. The workflow publishes `.scratch/release-v0.17.0/release-notes.md` from
   the tagged commit with the source section. Confirm the published notes,
   stable status and latest.
5. Review the workflow's `audit`, `smoke` and `audit-report` results
   (`audit-v0.17.0.json`): asset set, checksums, archive contents, build
   metadata and version, and the native smoke test on all six targets.
   Render the record with `scripts/audit_release.py record --refresh`.
6. Merge the publication-audit PR, preserve immutable release assets and
   tags, clean up task-owned branches and files, and report publication and
   audit status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 audit.
The new commands ran on temporary homes over loopback; real machines, a real
v0.16.0 admin binary and real user state remain unverified and must be
stated as limits.
