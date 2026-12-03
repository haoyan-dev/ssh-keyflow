# Releases and publishing

[简体中文](../../zh-CN/maintaining/releases.md) · English · [日本語](../../maintaining/releases.md)

[Documentation index](../README.md) · [Contributing](../../../CONTRIBUTING.en.md)

This page is an overview of distribution and an entry point to the checks. [AGENTS.md](../../../AGENTS.md#tags-and-releases) is authoritative for approval scope and the completion criteria of each stage; before publishing, also check the [application contract](../reference/application-contract.md) (overview) and its [authoritative version](../../application-contract.md) (Japanese), and [release.yml](../../../.github/workflows/release.yml). You do not need to create an application release tag to merge documentation-only changes.

## Development and release contract

Go follows the version in `go.mod`, and the packaging tests use the Python 3.12 standard library. The CLI uses Cobra, sharing local key handling and state management.

```sh
go test ./...
go vet ./...
python scripts/test_portable.py -v
python scripts/test_release.py -v
python scripts/test_audit_release.py -v
python scripts/test_installers.py -v
python scripts/test_installer_profiles.py -v
python scripts/package_release.py --version v0.0.0-check --output .tmp/dist-check
```

Packaging builds six targets with `CGO_ENABLED=0`, `-buildvcs=false`, `-trimpath` and `-ldflags "-s -w -X main.version=<tag>"`. Development builds are `dev`. The `v0.0.0-check` above is an example of version injection for local verification and does not publish anything. Overwriting an output directory that already contains files is refused. To package existing binaries, specify `--binaries DIRECTORY`; the six targets are read from `DIRECTORY/linux_amd64/ssh-keyflow` and so on.

| OS | CPU | Asset name |
| --- | --- | --- |
| Linux | x64 / ARM64 | `ssh-keyflow_<tag>_linux_<amd64\|arm64>.tar.gz` |
| macOS | x64 / ARM64 | `ssh-keyflow_<tag>_darwin_<amd64\|arm64>.tar.gz` |
| Windows | x64 / ARM64 | `ssh-keyflow_<tag>_windows_<amd64\|arm64>.zip` |

Each archive contains `ssh-keyflow` (`ssh-keyflow.exe` on Windows) and `THIRD_PARTY_NOTICES.txt`. The Unix executable mode is 0755. The top-level distribution consists of exactly seven assets: six archives and `SHA256SUMS`. The manifest records, for each of the six archives, the 64-digit SHA256, two ASCII spaces, the base name and LF.

CI runs on pull requests (`pull_request`) and on pushes to `main`, once per push to a PR; a newer push to the same PR cancels the older run. On three OSes it runs `go vet`, the Go tests, the Portable artifact tests, the release and audit script tests and the installer tests, and it checks actual cross-builds of the six targets and version injection for the Linux amd64 build. A PR into `main` that changes only `.scratch/` and `docs/verification.md` runs just the docs check; the required `test` and `crossbuild` checks pass without running their steps. Pushes to `main`, tags and PRs into other branches always run everything. Pushing a `v*` tag publishes the seven assets to `GITHUB_REPOSITORY` after CI succeeds. The installers are served separately from the source on `main` and do not change the seven release assets. A prerelease tag is never made the latest stable release.

A release proceeds in this order: merge the preparation, verify the final candidate, create and publish the tag, then verify the published distribution. The preparation goes into the last implementation PR when possible, and the audit record goes into the next release's preparation. The preparation record uses the verified source commit, and the final tag's commit is kept in the tag, the release information and the post-release record. It is normal for `main` to move ahead of the tag with the post-release record, and a record-only change does not require a new release. For the completion criteria and approval scope of each stage, see [Tags and releases in AGENTS.md](../../../AGENTS.md#tags-and-releases).

The publish job is serialized across tags; within it, it fetches the current latest release and compares versions in numeric order. A fix release for an older series can be published, but it does not replace a newer latest. If latest returns 404, it is treated as a first publication only when listing all releases succeeds and confirms that no stable release has been published. Publication stops on authentication, network or API response errors, or when latest cannot be fetched although a stable release exists. `scripts/test_release.py` verifies these decisions and the publish commands without publishing externally.

## Automated publication and audit

- **Release notes:** for a stable tag, the workflow publishes `.scratch/release-<tag>/release-notes.md` from the tagged commit. It drops the leading H1 heading and appends a "Source and verification" section with the tagged commit's full SHA, the tag annotation and the workflow run URL. A stable tag without this file fails before any GitHub API call. The tag must be annotated and must point to the commit the workflow built. A prerelease without notes gets notes generated by GitHub.
- **Post-publication audit:** after publication, the `audit` job runs `scripts/audit_release.py verify`. It downloads the seven published assets into an empty directory and checks:
  - the asset set, `SHA256SUMS`, and the GitHub digests and sizes;
  - archive members and modes, and that the notices match the tagged source;
  - build metadata and the embedded version;
  - that the tag, the release notes and the workflow run name the same commit, and the stable/prerelease and latest status.
- **Native smoke tests:** the `smoke` job extracts each archive on a native runner for its target (x64 and ARM64 on Linux, macOS and Windows) and runs `--version`, `keys list --json`, `node show --json` and `fleet show --json` with an empty temporary home. It also checks that nothing was written to the home.
- **Results:** the `audit-report` job merges the results into `audit-<tag>.json` and saves it as a workflow artifact. A failure fails the workflow but never changes the published release.
- **Re-audit:** run the "Release" workflow with `workflow_dispatch` in Actions and set `tag` to an existing tag. It runs only the audit, without building or publishing.
- **Record:** download the `audit-<tag>.json` artifact and run `python scripts/audit_release.py record --audit audit-<tag>.json`. This writes `.scratch/release-<tag>/published-assets.json` and `verification-section.md`. A tag-push run is still in progress when it audits itself, so after it completes add `--refresh` to re-read its final status. Fill in the `TODO(maintainer)` lines of `verification-section.md` (preparation PR, installer verification, reviews, limits), and add it to `docs/verification.md`. Fill in the review line after the PR that contains the record is reviewed. Generate the record as soon as the release workflow finishes, and keep the result on an unpushed local branch for the next release's preparation. Artifacts are deleted after 90 days, so if the record is neither merged nor in an open PR 60 days after publication, open a record PR. If the audit fails, report it at once and prepare a record PR without waiting. `record` refuses a failed audit, so write that record by hand from `audit-<tag>.json`. Installer verification is manual and is needed only when the installers, asset names, archive layout or `SHA256SUMS` format changed since the last run. When it is skipped, record which release was last checked.

Tests use a temporary home, install location and distribution, and do not change the real user's SSH data, persistent PATH, profiles or destinations. Cross-builds are kept distinct from evidence of running on real hardware for each OS / CPU. For the verified scope, see [docs/verification.md](../../verification.md) (Japanese); for the public interface, see [docs/application-contract.md](../../application-contract.md) (Japanese, authoritative) or its [English overview](../reference/application-contract.md).
