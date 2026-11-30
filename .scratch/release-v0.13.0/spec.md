# Release v0.13.0

Status: ready-for-human
Published: v0.13.0 at `3f942e7a25b2e85894c764e76ae370543c4ac0f7`; audit PR
pending
Previous release: v0.12.0 (tag `v0.12.0`,
`cd57baa11f7a573d9b3d1485c21c8bf3eeb03a02`)
Tested source: `b19ac3ec5f805b86dcc076dc0ca3de11afdc03ee`

## Objective and scope

Publish the next supported stable SSH KeyFlow release from integrated `main`,
following all preparation, candidate verification, publication and audit
gates. On 2026-11-30, after fleet sync phases 2 to 5 merged (PRs #51, #52, #55
and #54), the user asked "release 0.13.0". This authorizes the annotated tag,
pushing it and the automatic release. The user keeps merging into `main`, so
the preparation PR and the audit PR are merged by the user.

Select v0.13.0. Since v0.12.0 the release adds compatible features:
- `fleet apply` (phase 2), `fleet approve` / `fleet join` (phase 3),
  `fleet sync` (phase 4), `fleet remove`, `fleet root add|retire|use` and
  `fleet accept --repin` (phase 5);
- roster schema 2, which lists the fleet roots. The admin writes it only once
  a second root is added; v0.12.0 refuses it.

No existing command, flag, exit code, JSON field or state schema changes. In
0.x development a compatible feature increments MINOR and resets PATCH. No
1.0.0 graduation is requested. Local and remote tags and releases were
refreshed on 2026-11-30, and v0.13.0 was unused. Recheck immediately before
tagging.

## Acceptance criteria

1. Merge a preparation PR containing these tracked notes, the documentation
   changes that mark phases 2 to 5 as released in v0.13.0, and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment, results,
   evidence reuse and limits.
2. Select refreshed `origin/main` after preparation merges, and account for
   every difference from the tested source. Verify a clean state, the required
   CI and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.13.0 tag
   with `--cleanup=verbatim` and push only that tag. The release workflow must
   pass on that exact source.
4. Replace the generated notes with the prepared notes plus the final source
   and comparison, preserving asset IDs and digests. Confirm stable and latest
   status.
5. Download all seven assets and verify:
   - exact filenames and hashes;
   - archive members and notices (the notices gained two modules);
   - Unix permissions;
   - binary build metadata and version;
   - a native Windows amd64 version check and read-only smoke test.

   Record native targets that weren't available.
6. Open the publication-audit PR for the user to merge, preserve immutable
   release assets and tags, clean up task-owned branches and files, and report
   publication and audit status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 downloaded-asset audit.
No open scope questions.
A live interactive confirmation, a live `fleet approve` / `fleet join` session
across two machines, a live HTTPS host for `fleet sync`, `fleet apply` against
a running sshd, native runs on macOS, Linux and arm64, and real user state
remain unverified, and must be stated as limits.
