Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.16.0

Complete spec criteria 2–4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation. Create the tag
with `git tag -a --cleanup=verbatim` so no annotation line starting with `#`
is stripped. The user's "cut the release" on 2026-12-02 authorizes the tag
and release.

## Comments

- 2026-12-02: Candidate `b4d00a5` (tree equal to reviewed `38ebc38`; only
  docs and `.scratch` differ from tested `56faf02`); docs checks passed on a
  clean checkout, `main` CI run 46805316828 passed. Annotated tag object
  `86e5604` created with `--cleanup=verbatim`; only `refs/tags/v0.16.0`
  pushed. Release workflow 46806143137 succeeded; v0.16.0 is stable and
  Latest, and its notes are the prepared file plus the source section.
  Done.
