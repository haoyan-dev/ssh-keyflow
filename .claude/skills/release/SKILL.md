---
name: release
description: Prepare, tag, publish, retry or audit an SSH KeyFlow release, and choose its version. Use for any request to release, tag a version, cut a prerelease, re-run a release audit or record a published release. Authorization for each phase is in AGENTS.md "Tags and releases".
---

# Release

Put each phase's steps on the todo list before starting it. A step that does not apply stays listed with a one-line reason. Stop at the last phase the user authorized (AGENTS.md "Tags and releases") and report the rest as pending.

Before preparing, read the distribution contract in `docs/application-contract.md`, the checks in `docs/maintaining/releases.md`, and `.github/workflows/release.yml`. Fetch remote branches and tags before choosing a version or a target.

## Choosing the version

- SSH KeyFlow is one component: `0.MINOR.PATCH` during 0.x development, SemVer from `1.0.0`. Tags are `vMAJOR.MINOR.PATCH`.
- The 0.x bump rules are in AGENTS.md "Versioning"; a MINOR bump resets PATCH. From 1.0.0, PATCH is a compatible fix, MINOR a compatible feature or deprecation, MAJOR a breaking change. Use the highest bump any included change needs.
- Graduating to `1.0.0` needs an explicit readiness decision: the contract is documented, compatibility checks cover it, migration rules exist, and maintainers commit to keeping it within a major version. A release request alone does not authorize it.
- With no version given, start from the highest published non-prerelease version in the current supported series and apply the rules above to every change since. Maintain an older series only on explicit request.
- Check local and remote tags; never reuse a published or reserved version. Honor a requested `-alpha.N`, `-beta.N` or `-rc.N` suffix. Prereleases never become `latest`.
- Channel and maturity are separate: a normal 0.x release may be supported and `latest`. Document supported series apart from version numbers.
- Saved-state and protocol schema identifiers are not release versions. Changing the versioning scheme needs an explicit migration decision covering tag ordering, installers and release automation; published versions stay.

## 1. Prepare and integrate

- The preparation PR adds the release notes at `.scratch/release-<tag>/release-notes.md` and a preparation record in `docs/verification.md`. The record names the proposed version, previous release, version rationale, full tested source SHA, environment, results and limits. The notes cover changes since the previous release, breaking changes, and migration or installation steps.
- Put the preparation in the release's last implementation PR when possible; otherwise use a separate documentation PR. Include the previous release's audit record if it is not merged yet.
- Group compatible changes into one release. Release urgent fixes (crashes, security problems, data loss) at once.
- Complete the checks and reviews (AGENTS.md "Workflow"), then merge the preparation into `main` before tagging. A record left in a local file or an unmerged PR does not count.

## 2. Select and verify the candidate

- Fetch `origin/main` after the preparation merges. The candidate is its latest commit unless the user names an integrated commit the merged record covers. Account for every change between the tested source and the candidate; if one changes the scope, version rationale or required evidence, update and merge the preparation, then select again.
- Verify the candidate from a clean tree with the checks in `docs/maintaining/releases.md`, and confirm required CI passed. Reuse passing evidence for an identical tree or unchanged check inputs, recording the tested SHA and the comparison; rerun what changed source, dependencies, build inputs or conditions affect. Leave the six-target build matrix to the release workflow unless there is a concrete need.
- The final candidate SHA and the evidence comparison go into the tag annotation, the published notes and the audit record, so the preparation never needs its own SHA. Unreleased builds stay `dev`.
- Candidate selection is complete when the exact target, the passing evidence and any evidence reuse are accounted for.

## 3. Tag and publish

- Recheck that the version is unused locally and remotely. Create an annotated tag on the candidate with `--cleanup=verbatim`, recording the version, full target SHA, rationale and evidence comparison.
- Report the version and target SHA before pushing. For an authorized release, do not ask again only because you chose them; ask only when the requested version or target breaks these rules or the scope or risk changes. Push only that tag.
- The release workflow builds the tagged commit with the tag injected as the version, publishes `.scratch/release-<tag>/release-notes.md` with the full SHA, the tag annotation and the run URL appended, and fails a stable tag without that file. It compares stable versions numerically and never lets an older series replace a newer `latest`. Confirm the workflow still enforces this before pushing a tag that could violate it.
- Confirm the tag, the release, the embedded version and the artifacts identify the same source commit and meet the distribution contract, and that a prerelease is marked as a prerelease.
- Publication is complete when the workflow succeeds and the published notes and source metadata match the candidate. If notes were generated instead, replace them with the prepared content and confirm asset IDs and digests are unchanged.

## 4. Audit and record

- The workflow's `audit`, `smoke` and `audit-report` jobs check the asset set, checksums, archive contents and native version smoke tests on all six targets, and save `audit-<tag>.json`. Review that result, the stable/prerelease and `latest` status, and the published notes. Rerun the audit through `workflow_dispatch` with the tag when needed.
- After the run, download `audit-<tag>.json` and run `python scripts/audit_release.py record --audit audit-<tag>.json --refresh`. Commit the record to a local records branch, unpushed until the next preparation. Workflow artifacts expire after 90 days: if the record is neither merged nor in an open PR 60 days after publication, open a records PR. State that date in the release report, and look for overdue records when starting work in this repository.
- The record gives the release URL, tag and commit, workflow run, results and untested targets. Run the published installers by hand only when installers, asset names, archive layout or the `SHA256SUMS` format changed since the last recorded run, tracked against its own `main` commit; otherwise record the skip and the last release checked.
- Report a failed audit at once and prepare a records PR for it without waiting for the next release; `record` refuses a failed audit, so write it by hand from `audit-<tag>.json`. Start no other release, urgent fixes included, until the user decides.
- The audit is complete when its checks pass and the results are reported. Its record is integrated when the next preparation PR, or a records PR above, merges. Report publication, audit and record status separately; a pending record does not keep the release open.

## Immutability and recovery

- Published tags and binary assets never change. Code or packaging fixes ship as a new version; release notes may be corrected in place.
- `main` may move past a tag with audit records; that needs no new version and no tag move.
- Retry a failed publication only after confirming the tag still points at the verified commit and existing assets will be kept.
- Roll back by directing users to a known-good version and documenting the affected release.
