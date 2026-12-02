Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.17.1

Complete spec criteria 2–4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation. Create the tag
with `git tag -a --cleanup=verbatim` so no annotation line starting with `#`
is stripped. The user's "Fix + release v0.17.1" on 2026-12-02 authorizes the
tag and release.

## Comments

- 2026-12-02: candidate `6974bff59bb438751ba6ea53965ad8bd1ff23839`; its tree
  equals `dc82373`. `main` CI run 46899501849 passed. Tag object `466480e`
  pushed alone. Release workflow run 46901177393 passed; v0.17.1 is stable
  and Latest, and the published notes match the prepared ones. Done.
