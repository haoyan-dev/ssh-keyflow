Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.14.0

Complete spec criteria 2–4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation. Create the tag
with `git tag -a --cleanup=verbatim` so no annotation line starting with `#`
is stripped. The user's "release v0.14.0" on 2026-12-01 authorizes the tag
and release.

## Comments

- 2026-12-01: Candidate `79f06c2` (tree equal to reviewed `d924b1e`; only
  docs and `.scratch` differ from tested `e9d3b8b`); docs checks passed on a
  clean checkout, `main` CI run 46612200566 passed. Annotated tag object
  `7122333` created with `--cleanup=verbatim`; only `refs/tags/v0.14.0`
  pushed. Release workflow 46613315014 succeeded; v0.14.0 is stable and
  Latest, and its notes are the prepared file plus the source section.
  Done.
