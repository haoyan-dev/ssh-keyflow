Status: ready-for-agent
Blocked by: none

# 02: Publish the prepared release notes

Spec criterion 2. `publish_release.py` reads
`.scratch/release-<tag>/release-notes.md`, appends the source section (full
SHA, tag annotation, run URL) and passes `--notes-file`; stable without the
file fails before any API call; prerelease falls back to generated notes.
`release.yml` passes the run URL and fetches the tag annotation (checkout
with tags). Extend `scripts/test_release.py`.

## Comments
