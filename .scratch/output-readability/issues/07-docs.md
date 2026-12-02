Status: ready-for-agent
Blocked by: 03, 04, 05, 06

# 07: guides and release-note entry

Spec criterion 6. Update every sample output in the guides (ja, en,
zh-CN) to the new format, and add a release-notes item stating that the
text output changed and scripts should use `--json`. Run the docs checks.

## Comments
- 2026-12-02: Found in the review of ticket 02. The guides (ja, en,
  zh-CN `fleet.md`, around line 292) still say `fleet show` prints the
  publish URL on a `Publish URL:` line. The contract no longer pins that
  form, so the guides must describe the content only (`fleet show`
  shows the publish URL), along with the other sample outputs.
