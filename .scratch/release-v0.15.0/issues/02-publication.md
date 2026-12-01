Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.15.0

Complete spec criteria 2–4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation. Create the tag
with `git tag -a --cleanup=verbatim` so no annotation line starting with `#`
is stripped. The user's "cut the release" on 2026-12-01 authorizes the tag
and release.

## Comments

- 2026-12-01: Candidate `9a346f8` (tree equal to reviewed `0ec16f2`; only
  docs and `.scratch` differ from tested `0a613b7`); docs checks passed on a
  clean checkout, `main` CI run 46640362902 passed. Annotated tag object
  `25a6fd9` created with `--cleanup=verbatim`; only `refs/tags/v0.15.0`
  pushed after the user's go-ahead. Release workflow 46641708086 succeeded;
  v0.15.0 is stable and Latest, and its notes are the prepared file plus the
  source section. Done.
