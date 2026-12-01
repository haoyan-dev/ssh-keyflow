Status: ready-for-human
Blocked by: none

# 02: Publish the prepared release notes

Spec criterion 2. `publish_release.py` reads
`.scratch/release-<tag>/release-notes.md`, appends the source section (full
SHA, tag annotation, run URL) and passes `--notes-file`; stable without the
file fails before any API call; prerelease falls back to generated notes.
`release.yml` passes the run URL and fetches the tag annotation (checkout
with tags). Extend `scripts/test_release.py`.

## Comments

- 2026-12-01 (agent): implemented. Deviation: the tag annotation is read
  through the GitHub API (`git/ref/tags/<tag>`, then `git/tags/<sha>`)
  instead of a checkout with tags, because `actions/checkout` can replace
  an annotated tag with a lightweight one in the runner's clone. The tag's
  commit must equal `GITHUB_SHA` (`--commit`). A stable release also
  requires an annotated tag. The H1 of `release-notes.md` is dropped (the
  release title shows it); the section is titled "Source and
  verification". `python scripts/test_release.py` passes 31 tests; a
  read-only render against the real `v0.13.0` tag resolved
  `3f942e7a25b2e85894c764e76ae370543c4ac0f7`.
- 2026-12-01 (agent): review follow-up. A prerelease also reads the tag
  through the API now (`tag_source` runs before `publish`), so a prerelease
  tag that names another commit fails too. The annotation fence grows past
  any backtick run in the annotation, and `--repository` is checked before
  any API call. `python scripts/test_release.py` passes 33 tests.
