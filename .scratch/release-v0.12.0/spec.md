# Release v0.12.0

Status: ready-for-human
Published: v0.12.0 at `cd57baa11f7a573d9b3d1485c21c8bf3eeb03a02`; audit PR
pending
Previous release: v0.11.0 (tag `v0.11.0`,
`848c5f286a02dc05e7fddff0893cff35b3fae547`)
Tested source: `f5c88971031a482142365049391bc689427cd15d`

## Objective and scope

Publish the next supported stable SSH KeyFlow release from integrated `main`,
following all preparation, candidate verification, publication, and audit gates.
On 2026-11-29, offered the next steps after fleet sync phase 1 was merged, the
user chose "option 1": release phase 1 as a MINOR version. This authorizes:
- the preparation branch and PR, and merging it after CI and reviews pass;
- the annotated tag, pushing it, and the automatic release;
- the publication-audit PR and merging it after its checks and reviews pass.

Select v0.12.0. Since v0.11.0 the release adds features and one-way changes:
- new `node` and `fleet` commands and their JSON (ADR 0008 phase 1);
- state moves to schema v4 through an archived migration; v0.11.0 cannot read
  v4;
- `keys remove` refuses a key used as the node's client key.

In 0.x development a compatible feature or a breaking change increments MINOR
and resets PATCH. No 1.0.0 graduation is requested. Local and remote tags and
releases were refreshed on 2026-11-29, and v0.12.0 was unused. Recheck
immediately before tagging.

## Acceptance criteria

1. Merge a preparation PR containing these tracked notes, the documentation
   changes that mark phase 1 as released in v0.12.0, and a
   `docs/verification.md` record. The record states the version rationale,
   the previous release, the full tested source SHA, the environment, results,
   evidence reuse and limits.
2. Select refreshed `origin/main` after preparation merges, and account for
   every difference from the tested source. Verify a clean state, the required
   CI and reviews, and the latest-channel safeguards.
3. Report the version and final source SHA. Create an annotated v0.12.0 tag and
   push only that tag. The release workflow must pass on that exact source.
4. Replace the generated notes with the prepared notes plus the final source
   and comparison, preserving asset IDs and digests. Confirm stable and latest
   status.
5. Download all seven assets and verify:
   - exact filenames and hashes;
   - archive members and notices;
   - Unix permissions;
   - binary build metadata and version;
   - a native Windows amd64 version check and read-only smoke test.

   Record native targets that weren't available.
6. Merge the publication-audit PR, preserve immutable release assets and tags,
   clean up task-owned branches and files, and report publication and audit
   status.

## Dependencies and limits

01 preparation → 02 candidate/tag/publication → 03 downloaded-asset audit.
No open scope questions.
A live interactive confirmation, native runs on macOS, Linux and arm64, and
migration of real user state remain unverified, and must be stated as limits.
