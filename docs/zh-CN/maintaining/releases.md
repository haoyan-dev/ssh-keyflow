# 发布

简体中文 · [English](../../en/maintaining/releases.md) · [日本語](../../maintaining/releases.md)

[文档索引](../README.md) · [参与贡献](../../../CONTRIBUTING.zh-CN.md)

本页是分发的概要和检查的入口。批准范围和各阶段的完成条件以 [AGENTS.md](../../../AGENTS.md#tags-and-releases)（英语）为准；发布前还请确认[应用契约（中文概要）](../reference/application-contract.md)、作为正本的[应用契约](../../application-contract.md)（日语）和 [release.yml](../../../.github/workflows/release.yml)。为了合并仅修改文档的变更，不需要创建应用的发布标签。

## 开发与发布契约

Go 版本遵循 `go.mod` 的指定，打包测试使用 Python 3.12 的标准库。CLI 使用 Cobra，并共用本地密钥处理和状态管理。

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

打包使用 `CGO_ENABLED=0`、`-buildvcs=false`、`-trimpath` 和 `-ldflags "-s -w -X main.version=<tag>"` 构建 6 个目标。开发版为 `dev`。上面的 `v0.0.0-check` 是用于本地验证的版本注入示例，不会发布。拒绝覆盖已有文件的输出目录。打包现有二进制文件时指定 `--binaries DIRECTORY`，从 `DIRECTORY/linux_amd64/ssh-keyflow` 等 6 个目标读取。

| 操作系统 | CPU | 资产名称 |
| --- | --- | --- |
| Linux | x64 / ARM64 | `ssh-keyflow_<tag>_linux_<amd64\|arm64>.tar.gz` |
| macOS | x64 / ARM64 | `ssh-keyflow_<tag>_darwin_<amd64\|arm64>.tar.gz` |
| Windows | x64 / ARM64 | `ssh-keyflow_<tag>_windows_<amd64\|arm64>.zip` |

归档内部为 `ssh-keyflow`（Windows 上为 `ssh-keyflow.exe`）和 `THIRD_PARTY_NOTICES.txt`。Unix 执行权限为 0755。顶层分发物只有 6 个归档和 `SHA256SUMS`，共 7 个。manifest 针对 6 个归档，按 64 位十六进制 SHA256、两个半角空格、基本文件名、LF 的格式记录。

CI 在拉取请求（`pull_request`）和推送到 `main` 时运行，每次推送到 PR 只运行一次；同一 PR 的新推送会取消旧的运行。它在 3 种操作系统上运行 `go vet`、Go 测试、Portable 生成物测试、发布和审计脚本测试以及安装程序测试，并确认 6 个目标的实际交叉构建和 Linux amd64 版的版本注入。以 `main` 为目标、仅修改 `.scratch/` 和 `docs/verification.md` 的 PR 只运行文档检查，必需检查 `test` 和 `crossbuild` 不执行其步骤而直接成功。推送到 `main`、标签以及以其他分支为目标的 PR 始终运行全部检查。推送 `v*` 标签后，在 CI 成功后将 7 个文件发布到 `GITHUB_REPOSITORY`。安装程序从 `main` 的源代码另行分发，不会更改 7 个发布分发物。预发布标签不会成为 latest 正式版。

发布按以下顺序进行：合并准备内容，验证最终候选版本，创建标签并发布，验证发布后的分发物。准备内容尽可能放入最后一个实现 PR，审计记录纳入下一个版本的准备。准备记录使用已验证源代码的提交，最终标签的提交记录在标签、发布信息和发布后的记录中。发布后的记录使 main 领先于标签是正常的运作方式，仅修改记录不需要重新发布。各阶段的完成条件和批准范围请参阅 [AGENTS.md 的 Tags and releases](../../../AGENTS.md#tags-and-releases)（英语）。

发布作业跨标签串行执行，并在其中获取当前的 latest，按版本号的数值顺序比较。旧系列的修复版可以发布，但不会取代更新的 latest。latest 返回 404 时，只有在成功获取全部发布列表、并确认没有已发布的正式版时，才作为首次发布处理。如果认证、通信或 API 响应异常，或者存在正式版却无法获取 latest，则停止发布。`scripts/test_release.py` 在不进行外部发布的情况下验证这些判断和发布命令。

## 自动化的发布与审计

- **发布说明：** 对于正式版标签，工作流发布标签提交中的 `.scratch/release-<tag>/release-notes.md`。它去掉开头的 H1 标题，并追加“Source and verification”一节，包含标签提交的完整 SHA、标签注释和工作流运行的 URL。没有该文件的正式版标签会在调用任何 GitHub API 之前失败。标签必须是附注标签，并且必须指向工作流构建的提交。没有发布说明的预发布版由 GitHub 生成说明。
- **发布后审计：** 发布之后，`audit` 作业运行 `scripts/audit_release.py verify`。它把已发布的 7 个文件下载到空目录，并检查：
  - 资产集合、`SHA256SUMS`，以及 GitHub 的摘要和大小；
  - 归档的成员和权限，以及许可声明文件与标签源代码一致；
  - 构建信息和嵌入的版本；
  - 标签、发布说明和工作流运行指向同一提交，以及正式版/预发布和 latest 的状态。
- **实机冒烟测试：** `smoke` 作业在与每个目标对应的原生运行器（Linux、macOS、Windows 的 x64 和 ARM64）上解压归档，并使用空的临时主目录运行 `--version`、`keys list --json`、`node show --json` 和 `fleet show --json`。它还确认主目录中没有写入任何内容。
- **结果：** `audit-report` 作业把结果合并为 `audit-<tag>.json`，并保存为工作流制品。失败会使工作流失败，但不会更改已发布的版本。
- **重新审计：** 在 Actions 中用 `workflow_dispatch` 运行“Release”工作流，并把 `tag` 设为已有标签。它只运行审计，不构建也不发布。
- **记录：** 下载制品 `audit-<tag>.json`，运行 `python scripts/audit_release.py record --audit audit-<tag>.json`，生成 `.scratch/release-<tag>/published-assets.json` 和 `verification-section.md`。由标签推送触发的运行在审计时仍在进行中，因此请在其完成后加上 `--refresh`，重新读取运行的最终状态。补全 `verification-section.md` 中的 `TODO(maintainer)` 行（准备 PR、安装程序验证、评审、未验证范围）后，将其加入 `docs/verification.md`。评审一行在包含该记录的 PR 完成评审后填写。请在发布工作流完成后立即生成记录，并把结果保存在未推送的本地分支上，直到下一个版本的准备。制品会在 90 天后删除，因此如果发布 60 天后记录仍未合并，也不在任何打开的 PR 中，请创建记录 PR。如果审计失败，请立即报告，并直接准备记录 PR，不要等待。`record` 不接受失败的审计，因此请根据 `audit-<tag>.json` 手动编写该记录。安装程序的验证需手动进行，仅当自上次运行以来安装程序、资产名称、归档结构或 `SHA256SUMS` 格式发生变化时才需要。跳过时，请记录最后一次验证的版本。

测试使用临时主目录、安装位置和分发物，不会更改真实用户的 SSH 数据、永久 PATH、配置文件或连接目标。交叉构建与在各操作系统 / CPU 上实机运行的证据要区分开来。已确认的范围请参阅 [docs/verification.md](../../verification.md)（日语），公开接口请参阅[应用契约（中文概要）](../reference/application-contract.md)。
