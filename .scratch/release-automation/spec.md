# Release automation: smoother PRs, CI and releases

Status: ready-for-human (merged in PR #58; ticket 04 still needs the user's authorization)
Branch: `chore/release-automation` from `origin/main` `efbabc1`
Release impact: none by itself. Workflows, scripts and maintainer docs are
not part of the public contract; installers and assets do not change.

## Request (user, 2026-12-01)

"Optimize the release workflow with PR and CI, make it smoother."

## Findings (v0.11.0 to v0.13.0, 2026-11-28 to 2026-11-30)

1. **Every PR runs CI twice.** `ci.yml` triggers on `push` to every branch
   and on `pull_request`; each run is 5 to 7 minutes on four runners
   (e.g. `docs/release-v0.13.0-audit`: push and pull_request runs at the
   same minute). Superseded runs are not cancelled.
2. **CI misses a README check.** The development contract lists
   `go vet ./...`; no workflow runs it.
3. **Release notes are edited by hand after publication.**
   `publish_release.py` creates the release with `--generate-notes`, then
   the maintainer replaces the body with the prepared
   `.scratch/release-<tag>/release-notes.md` plus the source SHA and
   verification comparison, and checks that asset IDs and digests survived.
4. **The audit is manual.** After publication, the maintainer downloads
   seven assets, checks names, hashes, archive members, modes and
   embedded version, and runs a native smoke test on the one machine at
   hand (Windows amd64). Linux, macOS and arm64 stay "untested" in every
   record, though GitHub hosts native runners for them.
5. **Main is unprotected.** No branch protection or ruleset; required
   checks are a convention. Auto-merge is off.
6. **Merged branches pile up.** `delete_branch_on_merge` is false; three
   merged branches had to be deleted by hand on 2026-12-01.
7. **No PR template.** Each PR body restates the tested SHA, checks and
   limits by hand.

## Decisions made in this spec (defaults)

- **CI triggers:** `push` on `main` only, `pull_request`, `workflow_call`
  and `workflow_dispatch`. A `concurrency` group per ref cancels superseded
  runs on PRs, never on `main` or `workflow_call`. Add `go vet ./...` to
  the test job. Job names stay stable so they can be required checks.
- **Release notes from the tree:** the publish job reads
  `.scratch/release-<tag>/release-notes.md` from the tagged commit and
  appends a "Source and verification" section: the tag's full commit SHA,
  the tag annotation body (version rationale, tested source, comparison),
  and the workflow run URL. It creates the release with `--notes-file`,
  not `--generate-notes`. A stable tag without that file fails before
  publishing; a prerelease falls back to generated notes. The policy
  gates (prepared notes merged before the tag) are unchanged; only the
  manual body replacement goes away.
- **Automated audit:** a new `audit` job after `publish` and a
  `workflow_dispatch` entry (input: tag) run
  `scripts/audit_release.py`. It downloads the published assets with `gh`,
  checks the exact asset set and `SHA256SUMS`, archive members, notices,
  Unix modes, and that the tag, release and embedded version name the same
  commit. A native matrix runs the matching archive's `--version` and a
  read-only `keys list` with a temporary home on Linux x64 and arm64,
  macOS arm64 (and x64 if a hosted runner label exists when implemented),
  Windows x64 and arm64. Results are uploaded as `audit-<tag>.json`; a
  failure fails the workflow but never touches the published release.
- **Audit record from the result:** `scripts/audit_release.py --record`
  renders the `docs/verification.md` section and
  `published-assets.json` from the downloaded JSON, so the audit PR is a
  generated change plus review. The PR stays a human/agent step because a
  PR opened with `GITHUB_TOKEN` does not trigger CI.
- **Repository settings (needs authorization; AGENTS.md requires it for
  branch protection):** a ruleset on `main` requiring a PR and the checks
  `docs`, `test (ubuntu-latest)`, `test (macos-latest)`,
  `test (windows-latest)` and `crossbuild`, blocking force-push and
  deletion; enable auto-merge and delete-branch-on-merge. The owner keeps
  a bypass for emergencies. Merge method stays merge commits.
- **PR template:** `.github/pull_request_template.md` with objective,
  linked `.scratch` spec/ticket, tested SHA, checks run, reviews, limits.

## Scope

In scope: `ci.yml`, `release.yml`, `publish_release.py`, new
`audit_release.py`, their tests in `scripts/test_release.py` (and a new
test module if needed), the PR template, maintainer docs
(`docs/maintaining/releases.md` in ja/en/zh-CN, CONTRIBUTING), AGENTS.md
wording where a manual step became automatic, and repository settings
after authorization.

Out of scope: changing the release gates in AGENTS.md (preparation PR,
audit PR), the version policy, assets, installers, code signing, a
release bot that opens PRs, Go caching.

## Acceptance criteria

1. A PR push produces one CI run; a newer push cancels the older PR run;
   `main` pushes run every time. `go vet` runs on three OSes.
2. A stable tag publishes with the prepared notes plus the source section
   in one step; a missing notes file stops before `gh release create`;
   prerelease behavior and the latest-channel rules are unchanged
   (existing tests still pass).
3. The audit job verifies all seven assets and runs native smoke tests on
   every available target, uploads the JSON, and can be re-run for an
   existing tag by `workflow_dispatch`. Tests cover a tampered hash, an
   extra asset, a wrong embedded version and a missing member.
4. `--record` renders a verification section matching the existing record
   format.
5. After authorization: the ruleset blocks a direct push and requires the
   five checks; merged branches are deleted automatically.
6. Maintainer docs and AGENTS.md describe the automated steps; the next
   release (v0.14.0) is the first to use them and its audit records it.

## Dependencies

01 CI triggers, 02 release notes and 03 audit are independent; 05 docs
after 01 to 03; 04 settings after 01 (stable check names); 06 the PR
template is independent.
