# SSH KeyFlow

简体中文 · [English](README.en.md) · [日本語](README.md)

一款用 Go 编写的 CLI 工具，用于创建、导入和管理本机的 SSH 密钥对，并以可复制的形式显示公钥。

[首次使用](docs/zh-CN/tutorials/first-connection.md) · [文档](docs/zh-CN/README.md) · [参与贡献](CONTRIBUTING.zh-CN.md) · [发布](https://github.com/haoyan-dev/ssh-keyflow/releases)

## 功能

- 创建 Ed25519 密钥，导入现有密钥对，恢复中断的密钥创建。
- 列出密钥（表格或 JSON），并显示可供复制的单行公钥。
- 保留密钥文件，仅从管理中移除密钥。
- v0.12.0 起：以文件形式传递已签名名册的机群同步（`node` / `fleet`，需要 OpenSSH 8.4 或更高版本。[步骤](docs/zh-CN/guides/fleet.md)）。
- v0.13.0 起：将名册应用到 SSH 文件（`fleet apply`）、用加入口令加入（`fleet approve` / `fleet join`）、通过 HTTPS 同步（`fleet sync`）、移除节点以及备用和轮换根密钥（`fleet remove` / `fleet root`）。
- v0.14.0 起：离开机群（`fleet leave`），例如恢复误运行了 `fleet init` 的节点。
- v0.15.0 起：从多个管理节点（共同管理节点）批准和签名（`fleet publish-url set`、签名前的获取、`fleet accept --supersede`）。
- v0.17.0 起：从局域网内的节点提供和获取名册（`fleet serve`、`fleet sync http://`）。

应用本身不执行 SSH 连接、远程注册，也不编辑 SSH config 或 `authorized_keys`（v0.13.0 起 `fleet apply` 写入的受管块和带标记的 `Include` 除外）。公钥由用户自行部署。从管理中移除与删除密钥文件、吊销 SSH 访问是不同的操作。v0.11.0 已废弃连接目标、手动设置指南、主机密钥固定、TUI 和仅公钥导入（[迁移](docs/zh-CN/guides/data-and-recovery.md#从-v0100-及更早版本迁移)）。

## 一行命令安装

支持 Windows / Linux / macOS 的 amd64（x64）/ arm64。不需要 Go 和管理员权限，但需要操作系统自带的 `ssh` 和 `ssh-keygen`。

macOS / Linux：

```sh
curl -fsSL https://raw.githubusercontent.com/haoyan-dev/ssh-keyflow/main/install.sh | sh
```

Windows（PowerShell）：

```powershell
irm https://raw.githubusercontent.com/haoyan-dev/ssh-keyflow/main/install.ps1 | iex
```

脚本从 `main` 获取，验证最新正式版本及其校验和后进行安装。如需先检查内容，请先保存脚本并阅读后再运行。仅当你在确认提示中同意时才会添加到 PATH。详情请参阅[安装、更新与卸载](docs/zh-CN/guides/installation.md)。

## 启动与操作

在新的终端中运行以下命令。如果没有添加到 PATH，请使用安装程序显示的完整路径。

```sh
ssh-keyflow --version
ssh-keyflow keys list
```

变更操作的确认需要交互式终端。准备第一个密钥并完成连接的步骤见[首次连接设置](docs/zh-CN/tutorials/first-connection.md)，命令示例见 [CLI 用法](docs/zh-CN/guides/cli.md)。

## 文档

| 目的 | 阅读页面 |
| --- | --- |
| 准备第一个密钥并完成连接 | [教程](docs/zh-CN/tutorials/first-connection.md) |
| 查找操作步骤和问题处理方法 | [文档索引](docs/zh-CN/README.md) |
| 查阅 CLI、JSON 和保存状态的约定 | [应用契约（中文概要）](docs/zh-CN/reference/application-contract.md) |
| 参与修复或改进文档 | [参与贡献](CONTRIBUTING.zh-CN.md) |

## 安全条件与数据

管理信息保存在 `~/.ssh/ssh-keyflow/state.json`，生成的密钥保存在同一目录的 `keys/` 中。旧模式的状态（包括 v0.11.0 的 v3）会在首次变更时先写出到 `state.v<N>-<UTC时间>.json`，然后再迁移；v0.12.0 以模式 v4 保存。v0.11.0 及更早版本无法读取 v4。在 v0.13.0 及更高版本中，节点一旦接受含有两个或更多根的名册（模式 2），v0.12.0 及更早版本就无法读取其状态。从旧版本迁移或降级前，请先阅读[数据、迁移与恢复](docs/zh-CN/guides/data-and-recovery.md)。`state.json.bak` 是保存上一状态的滚动更新式备份，并不是用于回退到旧版本的永久备份。

## 获取并运行 Portable 发行包

可以使用[发布](https://github.com/haoyan-dev/ssh-keyflow/releases)页面上按操作系统 / CPU 区分的归档文件和 `SHA256SUMS`。请参阅[验证与解压步骤](docs/zh-CN/guides/installation.md#获取并运行-portable-发行包)。

## 手动更新 Portable、PATH 与删除程序

请参阅[手动更新、PATH 设置与删除](docs/zh-CN/guides/installation.md#手动更新-portablepath-与删除程序)。即使移动了可执行文件，数据仍保存在主目录下。

## v0.1.0 安装程序的用户

请参阅[从旧安装程序迁移](docs/zh-CN/guides/installation.md#v010-安装程序的用户)。其中说明了所有权记录、PATH 和手动替换的处理方式。

## 开发与发布契约

开发环境和检查请参阅[参与贡献](CONTRIBUTING.zh-CN.md)，分发与发布请参阅[发布指南](docs/zh-CN/maintaining/releases.md)。发布的批准范围和完成条件以 [AGENTS.md](AGENTS.md#tags-and-releases)（英语）为准。

依赖库的许可证和版权声明见 [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)。
