Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.13.0

Complete spec criteria 2–4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation and published
notes. Create the tag with `git tag -a --cleanup=verbatim` so no annotation
line starting with `#` is stripped. The user's "release 0.13.0" on 2026-11-30
authorizes the tag and release.

## Comments

- 2026-11-30: Tag `v0.13.0` (object `876eafb`) points to `3f942e7`; release
  workflow 46406427448 passed. The prepared notes are published, and the
  release is stable and latest.
