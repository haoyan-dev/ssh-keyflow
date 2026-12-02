Status: ready-for-human
Blocked by: 01

# 02: Verify candidate and publish v0.17.0

Complete spec criteria 2–4. Preserve tag and asset immutability, and record
the final candidate and evidence comparison in the annotation. Create the tag
with `git tag -a --cleanup=verbatim` so no annotation line starting with `#`
is stripped. The user's "cut the release" on 2026-12-02 authorizes the tag
and release.

## Comments

- 2026-12-02: candidate `6803348a9f12d0c89f7ca16f868e6858fa2b1d26` (`main`
  after PR #78). Its tree equals the reviewed preparation head `82d1d8c`, and
  only `docs/verification.md` and `.scratch/` differ from the tested source
  `f9638e7`, so the Go, script and packaging results were reused. Docs checks
  passed on a clean checkout of the candidate; `main` CI run 46837845334
  passed on it. v0.17.0 was rechecked as unused, then the annotated tag
  `c821b77` (`--cleanup=verbatim`) was created and only `refs/tags/v0.17.0`
  was pushed. Release workflow run 46839174206 succeeded on all jobs; the
  release is stable and Latest, and its notes are the prepared file followed
  by the source section. Done.
