Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.18.0

Complete spec criteria 2-4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation. The tag and
the release need the user's authorization first.

## Comments

- 2026-12-03: the user's "push the preparation and release v0.18.0"
  authorizes the tag and the release.
- 2026-12-03: candidate `a9f91309a726ddf2e9b2a34fc12a28c85699782b`; its tree
  equals `c886c45`. `main` CI run 47045581688 passed. Tag object `1c44faa`
  pushed alone. Release workflow run 47046625703 passed; v0.18.0 is stable
  and Latest, and the published notes match the prepared ones. Done.
