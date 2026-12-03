# 应用契约（概要）

简体中文 · [English](../../en/reference/application-contract.md) · [日本語](../../application-contract.md)

> 本页是中文概要，只摘要说明契约的要点，不复制全部标志和模式字段。具有约束力的正本是[应用契约](../../application-contract.md)（主要以日语撰写，标题和前两节为英语），两者如有出入，以该页为准。

[文档索引](../README.md) · [术语表](glossary.md)

## 从源代码分发的一行命令安装程序

- `install.sh`（Linux/macOS 上的 POSIX sh）和 `install.ps1`（Windows PowerShell 5.1 或 PowerShell 7）从 `main` 单独分发，安装现有的 Portable 发布归档，不更改发布资产。默认获取稳定、非草稿、非预发布的最新版本；显式 `--version` / `-Version` 可以选择预发布版本。默认仓库为 `haoyan-dev/ssh-keyflow`，可用 `--repository` / `-Repository` 或 `SSH_KEYFLOW_REPOSITORY` 覆盖。
- 安装前要求归档恰好有一条匹配的 SHA256SUMS 校验和，并拒绝意外的归档条目；安装可执行文件和 `THIRD_PARTY_NOTICES.txt`。默认位置为 `$HOME/.local/bin` 和 `$env:LOCALAPPDATA/Programs/ssh-keyflow`。沿用 v0.1.0 的所有权记录；未拥有、已更改或缺失的已拥有文件会停止安装或删除，替换失败时恢复之前的状态。
- 更改 PATH 需要在终端中同意，或显式指定 `--add-to-path` / `-AddToPath`；通过管道传入的内容绝不被当作回答。卸载只删除安装程序所拥有的内容。SSH 密钥、状态、SSH 设置和远程注册绝不会被修改。更新或删除前必须退出应用。

正本（该节原文为英语，以原文为准）：[Source-hosted one-line installers](../../application-contract.md#source-hosted-one-line-installers)

## Portable 发布

- 发布恰好包含 6 个归档（Windows/Linux/macOS 的 amd64/arm64；Windows 为 zip，其余为 tar.gz）和 `SHA256SUMS`，共 7 个资产，不包含安装程序。每个归档只包含对应平台的可执行文件和 `THIRD_PARTY_NOTICES.txt`。由 `scripts/package_release.py --version <tag>` 构建。
- Portable 指可执行文件可自由放置。存储位置始终为 `<Home>/.ssh/ssh-keyflow`；移动、替换或删除可执行文件不会迁移数据，也不会更改 SSH 密钥、状态、config、远程注册、PATH、配置文件或安装程序记录。最终用户需要操作系统的 OpenSSH，不需要 Go。
- 旧的 v0.1.0 安装程序会拒绝新归档；完好的 v0.1.0 安装请使用新的源代码分发安装程序。手动替换二进制文件后，更新或删除可能被拒绝。[安装指南](../guides/installation.md)中说明了手动维护以及可选地手动清理 PATH 段落，不提供自动修复。
- CI 运行测试并进行 6 个目标的交叉构建，发布工作流在 CI 之后上传 7 个资产。基于测试夹具（fixture）的制品测试和交叉构建不能证明每个目标上的原生运行行为。

正本（该节原文为英语，以原文为准）：[Portable release](../../application-contract.md#portable-release)

## 当前功能范围（v0.11.0 及以后）

- SSH KeyFlow 是专注于管理本机 SSH 密钥对的 CLI。提供 Ed25519 密钥的创建、现有密钥对的导入、中断创建的恢复、从管理中移除、列表，以及可供复制的公钥显示。根据 ADR 0007，连接目标（`hosts`）与关联、手动设置指南、片段和 ssh-agent 步骤、主机密钥固定、终端 UI 以及仅导入公钥的功能已在 v0.11.0 中废弃。这是有意的不兼容变更，不追溯适用于 v0.10.0 及以前的二进制文件。分发、安装程序和发布流程保持不变。
- 应用不运行 SSH 进程、远程认证或探测、远程注册，也不生成脚本。不读取、编辑、重新生成或删除 `~/.ssh/config`、`~/.ssh/known_hosts`、Include 和过去的专用 config。v0.10.0 及以前创建的 `<Home>/.ssh/ssh-keyflow/known_hosts`（主机密钥固定文件）以及用户从指南追加的 SSH config 行也原样保留。将公钥部署到连接目标是用户的手动操作，复制 `keys public` 的输出来使用。
- v0.12.0 加入了 ADR 0008 的机群同步第 1 阶段（`node` / `fleet` 命令、状态模式 v4）。其范围和规则见[机群同步第 1 阶段](#机群同步第-1-阶段v0120-起)，不适用于 v0.11.0 及更早版本。第 1 阶段同样不进行 SSH 连接或远程注册，也不写入 SSH 文件。
- v0.13.0 起的[机群同步第 2 阶段](#机群同步第-2-阶段v0130-起)加入 `fleet apply`，在确认后只写入 `authorized_keys` 中的受管块、`~/.ssh/ssh-keyflow/` 中的 `fleet_known_hosts` 和 `fleet_config`，以及 `~/.ssh/config` 中带标记的 `Include`。上述不编辑 SSH 文件的规则对其他所有行和文件仍然适用。
- v0.13.0 起的[机群同步第 3 阶段](#机群同步第-3-阶段v0130-起)加入 `fleet approve`（只在运行期间打开 TCP 端口）和 `fleet join`（连接到该端口，并通过加入口令认证的通道接收名册）。v0.13.0 起的[机群同步第 4 阶段](#机群同步第-4-阶段v0130-起)加入 `fleet sync`，从指定的 `https://` URL 获取名册。应用不进行其他网络连接（v0.15.0 起的[共同管理节点](#共同管理节点v0150-起)加入签名前的获取）。
- v0.13.0 起的[机群同步第 5 阶段](#机群同步第-5-阶段v0130-起)加入 `fleet remove`（签署不含某节点的版本）、`fleet root add` / `fleet root retire`（签署增加或移除一个根的版本）、`fleet root use`（切换节点用于签名的根密钥）以及 `fleet accept --repin`（接受由未固定的根签名的名册）。不增加网络连接或 SSH 文件写入。
- v0.14.0 起的[离开机群](#离开机群v0140-起)加入 `fleet leave`，从本节点的状态中删除机群，并把根密钥文件移到 `fleet/left-<机群 ID>-<UTC 时间>/`。不增加网络连接或 SSH 文件写入。
- v0.15.0 起的[共同管理节点](#共同管理节点v0150-起)加入名册模式 3（带有发布 URL `publish_url` 和上一版本的 SHA-256 `previous_sha256`）以及设置发布 URL 的 `fleet publish-url set`。在有发布 URL 的机群中，管理节点的签名命令会在签名前以 `fleet sync` 的方式获取已发布的版本，`--offline` 可跳过这一步。`fleet sync` 也可在管理节点上使用，`fleet accept --supersede` 替换分叉的版本。不增加 SSH 文件写入。
- v0.17.0 起的[局域网内分发](#局域网内分发v0170-起)加入 `fleet serve`（只在运行期间打开 TCP 端口，默认 7423，通过明文 HTTP 提供已接受的名册），`fleet sync` 也从 `http://` URL 获取。不增加 SSH 文件写入。

正本：[現行機能の範囲（v0.11.0以降）](../../application-contract.md#現行機能の範囲v0110以降)（日语）

## CLI

- 入口为 `cli.Run(ctx, args, cli.Options{Home, Version, Input, Output, Error, Runner}) int`，`cmd/ssh-keyflow` 返回退出码。Home 的解析推迟到需要的操作时进行。
- 命令为 `keys list` / `public` / `create` / `import` / `remove` 和 `resume`。`keys list` 可选 `--json`，显示受管密钥和未完成的本地创建；`keys public` 以一行显示公钥的算法和 blob，不含文件中的注释；`keys create` 创建 Ed25519 密钥对；`keys import` 必须指定 `--name`、`--public`、`--private`，验证现有密钥对后纳入管理，不移动文件；`keys remove` 从管理中去掉并保留密钥文件；`resume` 仅恢复未完成的本地创建。各命令的必需和可选输入见正本中的命令表。v0.12.0 起的 `node` / `fleet` 命令见[机群同步第 1 阶段](#机群同步第-1-阶段v0120-起)。`keys remove` 会以执行失败（1）拒绝用作节点描述中连接源密钥的密钥，并提示先用 `node set` 更改。
- 密钥按固定 ID 或唯一且完全一致的管理名称解析。含糊或不存在的对象会被拒绝。不提供 `hosts`、`tui`、`register`、`unregister`、`registrations list`、`keys delete`、`--public-only`、`--new-key`、`--auth`、`--identity`、`--configure`，指定时为用法错误。
- 变更操作（create / import / remove / resume）在初始化存储或运行进程之前要求真实终端输入，并向共享的 `app.Run` 传入显式 Request 和确认函数。只有去除首尾空白后完全一致的 `yes` 才会被接受。`ReadConfirmation` 逐字节读取一行，不预读后续的原生口令输入。不提供秘密值或无条件同意的标志。
- 退出码：成功 0，执行失败或取消 1，参数或用法错误 2。含糊或不存在的对象也是参数错误，stderr 输出对应命令的 usage；运行时诊断不附带 usage。`--help` 和 `--version` 不解析 Home、不检查依赖命令、不保存。版本显示为 `SSH KeyFlow <version>`。不带参数启动时，无论终端类型如何，都输出帮助并以 0 退出。
- list 和公钥可以重定向，不探测可写性或 SSH 命令。list 的普通输出以便于人阅读的列表显示受管密钥和未完成的本地创建。JSON 是以换行结尾的单个对象，只有 `keys` 和 `creations` 两个字段。数组为空数组而非 null，元素的字段名与保存模式一致。需要确认的信息和迁移预告只输出到 stderr，已验证的状态记录仍可读取。无效状态返回 1，不输出 JSON，并保留原文件。`keys public` 将末尾带换行的复制用文本输出到 stdout。输出失败视为执行失败。
- v0.17.0 起，文本输出供人阅读：脚本只应依赖 `--json` 输出、退出码、`--version` 输出和 `keys public` 的输出。其他文本的措辞和布局可能在 MINOR 版本中改变，并在发布说明中注明。

正本：[CLI](../../application-contract.md#cli)（日语）

## 共享后端

- `app.Request{Operation, Name, PublicPath, PrivatePath, Key, Resume}` 的 Operation 为 `create` / `import` / `remove` / `resume`。未知的 Operation 是参数错误。`app.Run` 要求显式 Request，变更对象在锁下也会重新解析和验证。`remove` 不检查 `ssh-keygen`，也能整理密钥文件缺失的密钥的管理信息。
- `app.Snapshot(Options)` 返回 `View{State, Review}`，不初始化存储、不探测依赖命令、不进行迁移。Review 包含密钥文件的缺失或替换，以及旧模式的状态将在下一次变更时迁移的预告。`app.PublicKey(home, keyRef)` 重新检查目标密钥的指纹，返回 `<type> <base64>`。
- 从管理中移除在真实终端中以完全一致的 `yes` 确认后，只从状态中去除该密钥的记录。不更改密钥文件、SSH 设置或连接目标上的公钥注册，也不意味着吊销访问。不保留已移除的记录。同一密钥对可以通过重新导入以新的 ID 纳入管理。

正本：[共通バックエンド](../../application-contract.md#共通バックエンド)（日语）

## 保存模式与兼容性

- 存储区域为 `<Home>/.ssh/ssh-keyflow`，使用 `state.json`、生成密钥用的 `keys/`、滚动更新式的 `state.json.bak`、临时的 `state.lock`、从旧模式迁移时的 `state.v<N>-<UTC时间>.json`，以及带发布 URL 的机群的链记录 `fleet-chain.json`（见签名前的获取；v0.16.0 起）。没有状态时只返回空状态，读取时不创建文件。
- v0.11.0 唯一写入的模式是 v3，只包含 `version`、必需数组 `keys` 和可选数组 `creations`。v0.12.0 起（第 1 阶段）只写入 v4。v4 在 v3 的字段之外增加可选的 `node` 和 `fleet`，`version` 为 4（见[状态模式 v4](#状态模式-v4)）。状态记录分为 Key 和 Creation，各自的保存字段见正本中的字段表。
- 密钥 ID 为固定的随机 `key-<128-bit hex>`，指纹为 OpenSSH 公钥 blob 的 SHA256 格式，路径为绝对路径。导入保存 `origin: imported` 和非零的 UTC RFC3339Nano `imported_at`，创建保存 `origin: created` 和 `created_at`。私钥摘要用于在不要求口令的情况下检测替换，不保存私钥内容。完成的创建在添加密钥的同一次保存中从 `creations` 去除。
- v3 的读取是严格的：无效 JSON 或带有尾随内容的 JSON、重复或仅大小写不同的字段、未知字段、不支持的版本、缺少 `keys`、无效元数据、重复的 ID / 指纹 / 路径，都会被拒绝，不自动恢复或覆盖。v4 的读取也遵循同样的规则。

正本：[保存スキーマと互換性](../../application-contract.md#保存スキーマと互換性)（日语）

### 从 v1 / v2 迁移

- v1 和 v2（v0.10.0 及以前）在读取时于内存中转换为 v3，仅读取不会更改文件。旧模式的读取同样严格，会拒绝未知字段、类型错误的数组、带后续内容的 JSON 以及缺少必需数组（`keys` / `hosts` / `registrations`）的文件。转换只沿用带有私钥路径的密钥和未完成的本地创建，不沿用以下内容：连接目标、关联和已归档的移除记录（`hosts` / `associations` / `removed_keys` / `removed_hosts`）；旧的注册、连接确认、设置、SSH config 编辑、引导和删除的记录与历史（`registrations` / `history` / `configs` / `config_edits` / `onboardings` / `deleted_keys` / `deletions`）；仅有公钥的密钥和存在未完成旧密钥删除的密钥；密钥的 `connection_check`、连接目标的 `config_key_id` 等旧字段。
- 预告按记录类型列出每种非空记录的数量。每个未完成的 SSH config 编辑都会单独列出路径，并提示手动检查该文件。`keys list` 在迁移前通过 stderr 输出此预告。变更命令（create / import / remove / resume）在获取锁之后、确认提示之前显示同样的预告，因此确认也包含对迁移的批准。首次成功保存状态时，先以独占方式将原 `state.json` 的字节写出到同一目录下新的 `state.v<N>-<UTC时间>.json`（冲突时加数字后缀），然后更新 `.bak` 并保存 v3。归档创建失败时不更改状态。如果之前的尝试已留下字节相同的归档，重试时会复用它，不会再增加相同的归档。归档不会被覆盖或自动删除，因此未沿用的记录也保留在磁盘上。
- 旧二进制文件无法读取 v3。降级时请退出应用，手动将归档恢复为 `state.json`。迁移后创建或导入的密钥不包含在恢复的状态中。

正本：[v1 / v2からの移行](../../application-contract.md#v1--v2からの移行)（日语）

## 机群同步第 1 阶段（v0.12.0 起）

本节适用于 v0.12.0 及更高版本，不属于 v0.11.0 及更早版本。设计决策见 [ADR 0008](../../adr/0008-signed-fleet-roster.md)（日语）。第 1 阶段只涉及：将由机群根密钥签名的名册以文件形式交给其他节点，接收的节点用已固定的根公钥验证。不包括写入 `authorized_keys`、known_hosts 或 SSH config，通过网络加入或同步，吊销以及密钥轮换。

正本（整节）：[フリート同期フェーズ1（v0.12.0以降）](../../application-contract.md#フリート同期フェーズ1v0120以降)（日语）

### 命令

- `node set` 创建或替换本机的节点描述，首次生成节点 ID 并在之后保留。必须指定 `--name` 和 `--roles`（`client` / `remote` 中的一个或多个，以一个逗号分隔的值指定）。连接源必须指定 `--key`（受管密钥，创建或导入均可）；连接目标必须指定 `--addresses`，可选 `--port`、`--login-account`、`--sshd-config`。`node update`（v0.17.0 及更高版本；标志与 `node set` 相同，均为可选，除 `--dry-run` 外至少指定一个）只更改现有节点描述中指定的字段，保留其他字段和节点 ID，不创建节点描述。`node show` 显示节点描述以及本机是否为管理节点；`node export --out <dir>` 写出节点描述文件 `node.json`。
- `fleet init --login-account` 在管理节点上创建并固定机群根密钥，为只包含本节点的名册版本 1 签名。`fleet sign` 用本机当前的节点描述为下一个版本签名（即使没有变化也更新 `created_at`）。`fleet add <dir>` 添加或替换 `<dir>/node.json` 中的节点并为下一个版本签名。
- `fleet show`（可选 `--json`、`--max-age <天数>`，1 至 36500，默认 30）显示已接受的名册、已固定根的指纹、版本和经过天数。`fleet export --out <dir>` 写出已接受的名册、签名和根公钥 3 个文件，非管理节点也可使用，不要求口令。`fleet accept <dir>` 验证名册，确认后接受，首次接受时固定根公钥。
- 列表值的标志（`--roles`、`--addresses`）重复指定是用法错误。节点名称、账户名称和地址的格式，各标志可用的角色，以及从 `sshd_config` 的 `HostKey` 行和 Include 读取主机公钥的规则见正本。没有 `HostKey` 行时读取默认目录（`/etc/ssh` 或 `%ProgramData%\ssh`，与 `--sshd-config` 的指定无关）中的 `ssh_host_{rsa,ecdsa,ed25519}_key.pub`，相对路径的 Include 也以默认目录为基准。不打开私有主机密钥。
- `node update`（v0.17.0 及更高版本）只把命令行中出现的标志视为已指定，因此能区分空值和省略。它把已保存的节点描述还原为请求（所有连接源密钥按固定 ID，默认 `sshd_config` 路径视为默认），用指定的标志覆盖后，按 `node set` 的规则检查并生成计划。指定的列表（`--roles`、`--addresses`）整体替换已保存的值，省略则保留；没有添加或删除用的标志。即使保存了多个连接源密钥，`--key` 也会把它们全部替换为指定的一个。省略 `--key` 且保留 `client` 时，按原顺序保留所有已保存的密钥（v0.17.0 和 v0.17.1 只保留 ID 最小的一个）；其中任何一个不可用时，不保存任何内容并以执行失败（1）结束。被去掉的密钥不检查。`--login-account ""` 恢复为机群的共同账户，`--sshd-config ""` 恢复为平台默认值，`--port 22` 恢复为默认端口。去掉角色时同时去掉该角色的字段（`client`：所有连接源密钥；`remote`：地址、端口、登录账户、`sshd_config` 路径和主机密钥）。结果中没有对应角色时指定该角色专用的标志（包括空值）是用法错误。添加 `client` 时若没有已保存的密钥需要 `--key`，添加 `remote` 需要 `--addresses`，否则是指明该标志的用法错误。`--name`、`--roles`、`--key`、`--addresses` 为空值、`--port` 超出范围，以及除 `--dry-run` 外没有任何标志，也是用法错误。没有节点描述时，提示 `node set` 并以执行失败（1）结束，不初始化存储。结果带有连接目标角色期间，与 `node set` 相同，每次都重新从 `sshd_config` 读取主机密钥。计划显示每个变化字段的旧值和新值（密钥显示指纹）；没有任何变化时，显示节点描述未变，不确认、不需要终端，以 0 结束。保存的描述保留节点 ID 并更新 `updated_at`，状态仍为模式 v4。名册不变，因此保存后按节点类型提示一种做法。管理节点：运行 `fleet sign`，分发新版本（`fleet export` 和 `fleet accept`，或 `fleet sync`），并在各节点上运行 `fleet apply`。`fleet init` 未完成时：只提示完成 `fleet init`。已固定机群但没有根密钥的节点：在管理节点上运行 `fleet approve`，在本节点上运行 `fleet join <管理节点>`（两个节点都需为 v0.17.0 或更高版本）；或者运行 `node export`，把目录复制到管理节点，在那里运行 `fleet add` 并分发新版本。其他节点在接受新版本并运行 `fleet apply` 后才会看到变化。没有机群的节点不提示。`node set` 的行为、JSON 和名册格式不变。

正本：[コマンド](../../application-contract.md#コマンド)（日语）

### 终端、确认与退出码

- 退出码与 v0.11.0 相同：成功 0，执行失败或取消 1，用法错误 2。不存在或无法读取的 `<dir>`、错误的标志值，以及 `node set` 或 `node update`（v0.17.0 及更高版本）中不存在或含糊的 `--key` 是用法错误。
- 更改状态的命令（`node set`、`node update`（v0.17.0 及更高版本）、`fleet init`、`fleet sign`、`fleet add`、`fleet accept`）先显示计划，再在真实终端中要求完全一致的 `yes`，批准前不产生副作用。`--dry-run` 执行确认以外的全部计划（包括 `ssh-keygen` 的版本检查，以及 `fleet accept` 的签名验证和拒绝检查）并显示结果，不确认、不写入、不初始化存储；计划成功时以 0 结束，检查拒绝时以 1 结束，不需要真实终端。`fleet init`、`fleet sign`、`fleet add` 因需要为 `ssh-keygen` 输入口令，`node set` 因需要确认，在显示计划前要求真实终端；`fleet accept` 只在显示计划后需要确认时才要求真实终端，因此重新接受与已接受内容相同的名册时，无终端也会成功。`node update` 同样只在显示计划后有变化时才要求真实终端，因此没有变化的运行无终端也会成功。
- 写出（`node export`、`fleet export`）不更改状态，因此不确认。`--out` 必须是不存在或为空的普通目录，非空或为链接时不写入任何内容而失败。文件以独占方式创建（模式 0644），中途失败时删除已写入的文件。读取操作不初始化存储，也不迁移状态，迁移预告和警告只输出到 stderr。

正本：[端末・確認・終了コード](../../application-contract.md#端末確認終了コード)（日语）

### 名册与文件

- 名册是包含 `format`（`ssh-keyflow-roster`）、`schema`（1；v0.13.0 起的第 5 阶段也使用 2）、`fleet_id`、`version`（每次签名加 1）、`created_at`（秒精度、带 `Z` 的 UTC）、共同的 `login_account` 以及按 `id` 排序的 `nodes`（1 至 1000 个）的 JSON 文档。公钥为不含注释的 `<type> <base64>`。
- 签名针对名册的字节本身，只接受规范形式：UTF-8（无 BOM）、LF 换行、末尾一个换行、无制表符、2 空格缩进、每行一个成员（`"name": value`）、上述字段顺序，且不超过 1 MiB。省略的可选字段不输出，而不是写为 `null`。字符串数组按字节顺序排列（`roles` 按 `client`、`remote` 的顺序）。应用不做规范化，因此 CRLF 或重新格式化会被拒绝。未知、重复或仅大小写不同的字段也会被拒绝。v0.12.0 会拒绝 `schema` 为 2 或更高的名册，v0.13.0 和 v0.14.0（第 5 阶段）会拒绝 3 或更高的名册，并提示更新应用（模式 2 的 `roots` 见[第 5 阶段](#机群同步第-5-阶段v0130-起)）。v0.15.0 起的版本读取到模式 3，拒绝 4 或更高的模式（见[共同管理节点](#共同管理节点v0150-起)）。
- `fleet export` 写出 `roster.json`、`roster.json.sig`（命名空间为 `ssh-keyflow-roster` 的 `ssh-keygen -Y sign` 签名）和 `fleet-root.pub`（不含注释的一行 `ssh-ed25519 <base64>`）。`node export` 写出未签名的 `node.json`（`format` 为 `ssh-keyflow-node`，`schema` 1，`node` 1 个）。

正本：[名簿とファイル](../../application-contract.md#名簿とファイル)（日语）

### 管理节点的操作

- `fleet init` 要求先运行 `node set`，用原生 `ssh-keygen` 在 `~/.ssh/ssh-keyflow/fleet/root_ed25519`（及 `.pub`）创建带口令的 Ed25519 机群根密钥。拒绝空口令并丢弃所创建的密钥，不复用或替换现有文件。状态中只保存根密钥的路径和指纹，状态和输出都不包含私钥内容。固定密钥后版本 1 的签名失败时，重新运行 `fleet init` 会用同一密钥为版本 1 签名；未完成期间拒绝 `fleet sign` 和 `fleet accept`，`fleet show` 会警告。`fleet init` 只能运行一次，在已接受名册的节点上会被拒绝。
- `fleet sign` 和 `fleet add` 从已接受的名册创建下一个版本，由 `ssh-keygen` 直接在终端中要求口令，应用不设置 `SSH_ASKPASS`。签名后用已固定的根验证，再在一次保存中将签名、名册和 SHA-256 作为已接受内容保存；失败时不保存任何内容。
- `fleet add` 显示名称、角色和各密钥的指纹，要求与目标机器上的 `node show` 核对。已知 ID 作为替换处理，显示每个变化字段的新旧值。拒绝管理节点自身的 ID、已被其他 ID 使用的名称以及与其他节点相同的密钥。第 1 阶段没有删除节点的功能。

正本：[管理ノードの操作](../../application-contract.md#管理ノードの操作)（日语）

### 接受规则

- `fleet accept` 在确认之前完成所有检查，任何失败都不更改状态。`<dir>` 只能包含上述 3 个普通文件。已有固定根时，`fleet-root.pub` 必须与其中之一一致；没有时作为首次固定的候选。签名用 `ssh-keygen -Y verify` 验证，临时文件只写入公开数据，放在系统临时目录下的新目录中，结束时删除。名册经严格解析并要求规范形式，已固定的机群要求 `fleet_id` 一致。
- 拒绝低于已接受版本的名册，以及版本相同但内容（SHA-256）不同的名册。版本和字节都相同时无需确认即成功，不写入任何内容。`created_at` 比 `--max-age` 更旧或超前 5 分钟以上时向 stderr 警告，不改变退出码。
- 显示版本、创建时间、节点数以及与已接受名册相比的变更（共同账户，添加、替换或删除的节点）。首次接受时还显示根公钥指纹和机群 ID，要求与管理节点上的 `fleet show` 核对，确认文字中也包含指纹。输入 `yes` 后，在一次保存中写入首次固定的根与机群 ID，以及已接受的版本、SHA-256、名册和签名。`fleet init` 未完成的管理节点不接受名册，而是提示重新运行 `fleet init`。

正本：[受け入れの規則](../../application-contract.md#受け入れの規則)（日语）

### 面向自动化的 JSON

- 向 stdout 输出以换行结尾的单个对象，警告不包含在 JSON 中。
- `node show --json` 为 `{"node": <节点>, "is_admin": <bool>}`。节点的字段名与名册中的节点相同，`client_keys` 输出连接源密钥的公钥。`node set` 之前为 `{"node":null,"is_admin":false}`。
- `fleet show --json` 为 `{"fleet": {"roots": [{"fingerprint": "SHA256:…"}], "sha256": "<名册字节的 SHA-256，十六进制>", "roster": <名册对象>}}`。`fleet_id`、`version` 和 `created_at` 从 `roster` 读取。第 1 阶段的 `roots` 始终只有 1 个元素；v0.13.0 起（第 5 阶段）列出所有已固定的根（1 至 8 个）。接受之前为 `{"fleet":null}`。

正本：[自動処理向けJSON](../../application-contract.md#自動処理向けjson)（日语）

### OpenSSH 要求

- 签名和验证需要 OpenSSH 8.4 或更高版本，用 PATH 上第一个 `ssh-keygen` 所在目录中的 `ssh -V` 确认版本，不满足时失败。一个命令中始终使用同一个 `ssh-keygen`，并在 `--dry-run` 输出以及签名或验证错误中显示其路径和版本。此要求适用于 `fleet init`、`fleet sign`、`fleet add`、`fleet accept`（包括 `--repin`）、`fleet approve`、`fleet join`、`fleet sync`、`fleet remove`、`fleet root add`、`fleet root retire`、`fleet publish-url set`（v0.15.0 起）和 `fleet root use`（用于确认密码短语；所指定的密钥已是签名密钥时除外）。`fleet apply`、`fleet show`、`fleet export` 和 `node` 命令不需要它。密钥管理命令的要求不变。

正本：[OpenSSHの要件](../../application-contract.md#opensshの要件)（日语）

### 状态模式 v4

- v4 在 v3 的 `version`、`keys`、`creations` 之外增加可选的 `node` 和 `fleet`。Node 和 Fleet 的保存字段见正本中的字段表。`client_key_ids` 是受管密钥的 ID，公钥本身从密钥文件读取。`accepted.roster` 原样保存已接受名册的字节，`fleet export` 写出它和签名。作为节点连接源密钥的密钥无法用 `keys remove` 移除。
- v3 的状态仅读取时不会被更改。`keys list`、`node show`、`fleet show`、写出以及变更命令的 `--dry-run` 会在 stderr 中预告下一次变更时将迁移到 v4，变更命令在确认前显示同样的预告。首次成功保存时，按与 v1 / v2 相同的规则先以独占方式将原 `state.json` 写出到 `state.v3-<UTC时间>.json`，再保存 v4，沿用 v3 的所有记录。v0.12.0 起也将 v1 / v2 的状态直接迁移到 v4，沿用范围与[从 v1 / v2 迁移](#从-v1--v2-迁移)相同。
- v0.11.0 及以前的版本无法读取 v4。回退时请退出应用，将当前的 `~/.ssh/ssh-keyflow/` 保存到其他位置，再将归档恢复为 `state.json`。迁移后的节点描述、机群、已接受的名册以及创建或导入的密钥不包含在恢复的状态中，`fleet/` 中的根密钥文件不再被状态引用；保留该文件时在 v4 中重新运行 `fleet init`，会因文件已存在而被拒绝。`state.json.bak` 是上一状态的滚动更新式备份，刚迁移后是 v3，但下一次变更会将其替换为 v4，因此回退时请使用归档。
- 机群根密钥的私钥无法重新创建，一旦丢失，就无法为同一机群的下一个版本签名。请在管理节点上将 `~/.ssh/ssh-keyflow/fleet/` 与状态一起保存到受访问限制的位置。第 1 阶段没有备用根密钥和根轮换。

正本：[状態スキーマv4](../../application-contract.md#状態スキーマv4)（日语）

## 机群同步第 2 阶段（v0.13.0 起）

- 本节适用于 v0.13.0 及更高版本，不属于 v0.12.0 及更早版本。设计决策见 [ADR 0008](../../adr/0008-signed-fleet-roster.md) 的“適用”（日语）。第 2 阶段把已接受的名册应用到本节点的 SSH 文件。仅就机群数据而言，它改变了 ADR 0001 和 ADR 0007 中“不编辑 SSH 文件”的规则；机群之外的密钥仍由用户手动放置 `keys public` 的输出。不包括加入、同步、吊销、密钥轮换、`AuthorizedKeysCommand` 和 `sshd_config` 的更改，状态模式仍为 v4。
- `fleet apply`（可选 `--remove`、`--dry-run`、`--overwrite-edited`、`--no-break-glass`、`--max-age <天数>`）按已接受名册中本节点的角色执行，而不是本地节点描述：有 `remote` 时写入 `authorized_keys` 中的受管块，有 `client` 时写入专用文件和 `Include`，并清理本节点不再持有的角色的文件。名册中没有本节点时失败，并提示在管理节点上 `fleet add`。不写入本节点自身的条目。`--remove` 不需要名册，删除 `fleet apply` 写入的全部内容。`fleet accept` 从不写入 SSH 文件。
- 按文件显示差异，并在真实终端中要求一次完全一致的 `yes`。没有变化时不确认，也不需要终端；`--dry-run` 显示同样的差异，不写入任何内容。退出码为 0、1（失败、取消或拒绝；拒绝在确认前判断且不做任何更改；写入途中失败时列出已写入的文件）和 2（用法错误）。没有 JSON 输出。
- 受管块：`# BEGIN ssh-keyflow fleet <机群ID> roster <版本> sha256:<hex> (managed; do not edit)`，其他每个 `client` 节点的每个连接源密钥一行 `<type> <base64> ssh-keyflow:<节点名>`，然后是 `# END ssh-keyflow fleet <机群ID>`。`<hex>` 是每行后加 LF 的正文的 SHA-256。文件使用 CRLF 时块也用 CRLF。新块追加到末尾，已有的块原位替换。块外的行逐字节保留，唯一例外是在没有换行的最后一行后追加块时补上换行，并在差异中显示。被编辑的正文需要 `--overwrite-edited`；损坏的标记和重复的块被拒绝；存在其他机群的块时不写入，`--remove` 删除任何机群的块。
- `~/.ssh/ssh-keyflow/` 中的连接源文件：`fleet_known_hosts`（`<节点ID> <type> <base64>`）和 `fleet_config`（每个其他连接目标：`Host <节点名>`、取第一个地址的 `HostName`、`Port`、`User`、`HostKeyAlias <节点ID>`、`UserKnownHostsFile ~/.ssh/ssh-keyflow/fleet_known_hosts`、`StrictHostKeyChecking yes`、每个连接源密钥的 `IdentityFile`、`IdentitiesOnly yes`）；名册中本节点的连接源密钥没有一个是本机受管密钥时失败。两者都以 `# ssh-keyflow fleet <机群ID> roster <版本> sha256:<hex> (managed; do not edit)` 开头。没有此标题的同名文件被拒绝（`--remove` 时注明并保留），被编辑的文件需要 `--overwrite-edited`，属于其他机群的文件不写入（清理时注明并保留），`--remove` 会删除它。不读取也不沿用 v0.10.0 的 `known_hosts` 和 `config`。
- `Include`：有 `client` 角色时，在 `~/.ssh/config`（不存在则创建）开头插入 `# ssh-keyflow: fleet aliases (fleet apply --remove deletes these two lines)` 和 `Include ~/.ssh/ssh-keyflow/fleet_config` 两行，不重复插入。已有未标记的同一文件 `Include` 时沿用并注明。`--remove` 或失去该角色时只删除带标记的两行。
- 写入：每个文件经同一目录中的临时文件原子替换，保留其模式（Windows 上为 DACL 及其保护标志）；新文件的模式为 0600。替换前的内容保存在 `<文件>.ssh-keyflow.bak`，每次应用时替换。拒绝链接和非普通文件；显示计划后文件发生变化时停止写入。连接源文件先于 `Include` 写入，删除时 `Include` 先于它们删除，`authorized_keys` 最后处理。
- 连接目标的对象：登录账户的 `~/.ssh/authorized_keys`；当前用户不是该账户时，作为连接目标的应用失败（Windows 上去掉域部分，不区分大小写）。在 Windows 上，Administrators 组成员的对象是 `%ProgramData%\ssh\administrators_authorized_keys`，只从提升权限的进程写入，所有者为 Administrators，受保护的 DACL 只授予 Administrators 和 SYSTEM 完全控制。未提升权限时停止且不做任何更改；不作为连接目标写入时（`--remove`，或名册中没有 `remote` 角色）注明并跳过该文件，残留的块需在提升权限的终端中重新运行来删除。不进行自我提升。
- 应急密钥（break-glass）：连接目标文件在受管块之外没有任何密钥行时，除非指定 `--no-break-glass`，否则拒绝应用。`--remove` 后不再剩下密钥时会注明。

正本：[フリート同期フェーズ2（v0.13.0以降）](../../application-contract.md#フリート同期フェーズ2v0130以降)（日语）

## 机群同步第 3 阶段（v0.13.0 起）

- 本节适用于 v0.13.0 及更高版本，不属于 v0.12.0 及更早版本。设计决策见 [ADR 0008](../../adr/0008-signed-fleet-roster.md) 的“参加”（日语）。第 3 阶段让新节点无需手动搬运文件即可加入机群：管理节点在 TCP 上监听并显示加入口令，新节点输入该口令（由监听的一方显示口令）。不包括中继服务器、同步、吊销和密钥轮换，状态模式仍为 v4。
- `fleet approve`（仅限完成 `fleet init` 的管理节点；可选 `--listen <host:port>`，默认 `:7422`，以及 `--timeout <时长>`，1m 到 1h，默认 10m）显示端口、本机除回环和链路本地以外的地址和形如 `4821-9067-3315` 的 12 位加入口令，在超时前只接受第一个连接，之后无论结果如何都会退出。它以 `fleet add` 的计划显示收到的节点，在 `yes` 和密码短语之后为下一版本签名，并发送名册、签名和根公钥。v0.17.0 起，在有发布 URL 的机群中，无论是首次加入还是条目更新，它都会在签名后提醒管理员用 `fleet export` 发布该版本。
- `fleet join <host[:port]>`（端口默认 7422；需已 `node set`；在 v0.16.0 及更早版本中还须尚未固定机群）从终端读取口令，从不接受参数传入，忽略空格和 `-`。它发送本节点的 `node.json`，以 `fleet accept` 的计划显示收到的名册，在 `yes` 之后固定根并接受，最后提示运行 `fleet apply`，把名册写入本节点的 SSH 文件。它不写 SSH 文件。在 v0.16.0 及更早版本中，已固定机群的节点会被引导使用 `node export`、`fleet add`、`fleet export` 和 `fleet accept`。v0.17.0 起只拒绝持有机群根密钥的节点（引导使用 `fleet sign`），其他已固定机群的节点改为更新自己的条目（见下一项）。
- `fleet add` 的所有拒绝和 `fleet accept` 的所有检查都照常适用；加入还要求收到的名册包含本节点。管理节点上的拒绝或谢绝会连同原因发送给新节点。
- 通过加入更新条目（v0.17.0 起；不属于 v0.16.0 及更早版本）：在已固定机群的节点上，`fleet join` 把当前的节点描述发送给同一机群管理节点上的 `fleet approve`，作为其条目的更新，不新增命令，使 `node set` 或 `node update` 的更改无需手动搬运文件即可进入名册。加入请求新增可选的 `fleet_id`，只有已固定机群的节点才发送。`fleet approve` 在显示任何计划之前拒绝与自己机群不同的 `fleet_id`，并告知该节点先运行 `fleet leave`；否则描述照常经过 `fleet add` 的计划（包括有发布 URL 的机群中的签名前获取），以替换的形式显示变化字段的新旧值，未更改的条目也会以刷新的 `created_at` 重新签名。授权依靠口令和管理员的审阅（`yes` 和密码短语）；节点无需证明持有名册中的客户端密钥，因此轮换客户端密钥的更新也可行。节点在已固定的根之下以 `fleet accept` 的计划处理收到的名册：从不重新固定或取代，需要 `--repin` 或 `--supersede` 的名册会被拒绝，错误中给出管理节点签署的版本号和 `fleet accept` 的原因，并引导用户用管理节点上的 `fleet export`（有发布 URL 时也可用已发布的 3 个文件）获取文件后运行 `fleet accept --repin <dir>` 或 `--supersede <dir>`，不要求确认根但仍要求 `yes`，属于其他机群的名册会被拒绝并提示 `fleet leave`，要求名册以本节点的 ID 包含它，最后显示 `fleet apply` 那一行。持有机群根密钥的节点（管理节点或共同管理节点）在连接之前被拒绝，并被告知使用 `fleet sign`。由于加入协议拒绝未知字段，更新需要 v0.17.0 或更高版本的管理节点；旧版管理节点无法读取请求，会不签名地结束会话；此时更新的节点会说明管理节点未作出决定就关闭了连接，若其版本早于 v0.17.0 则无法读取更新，应升级管理节点，或使用 `node export`、`fleet add`、`fleet export` 和 `fleet accept`（v0.17.0 的管理节点在用户于计划或密码短语提示处中止时也会显示同样的信息）。不发送 `fleet_id` 的首次加入仍可与旧版管理节点配合使用。更改节点固定的机群（仍是先 `fleet leave` 再 `fleet join`）和不签名地分发名册不在范围内。
- 两者都需要真实终端，没有 `--dry-run` 和 JSON 输出。任何一方在自己的 `yes` 之前都不更改状态。退出码为 0、1（失败、拒绝、谢绝、超时或口令错误）和 2（用法）。
- 端口只在 `fleet approve` 运行期间打开，并在一个连接后关闭。不知道口令的人会在密钥确认时失败，会话随之结束：每个口令只能猜一次（约 2^-40），错误的口令不会显示或保存任何内容。要重试，请重新运行 `fleet approve` 获取新口令。
- 认证使用 RFC 9382 `SPAKE2-P256-SHA256-HKDF-HMAC`（身份 `ssh-keyflow join` 和 `ssh-keyflow approve`，AAD `ssh-keyflow join v1`），`w` = scrypt(口令数字, N=32768, r=8, p=1, 盐 `ssh-keyflow fleet join v1`, 40 字节) 对群阶取模。密钥确认后，每个方向使用由 HKDF-SHA256 导出密钥的 AES-256-GCM。协议版本 1：双方先发送 `ssh-keyflow-join 1` 行，再交换由 4 字节大端长度和最多 1 MiB 内容组成的帧。读取在 2 分钟后超时，等待对方用户的两次读取为 15 分钟。超时、连接关闭、过大的帧或认证失败都会结束会话，尚未签名的更改不会保存。
- 新节点会报告是否已接受，仅用于显示；管理节点不会撤回已签名的版本。管理节点在 `yes` 之后签名的版本，即使之后发送失败、新节点谢绝或接受失败，也会保持已保存状态；只有发送失败时管理节点的退出码为 1。新节点之后可以通过 `fleet export` 和 `fleet accept` 接受。

正本：[フリート同期フェーズ3（v0.13.0以降）](../../application-contract.md#フリート同期フェーズ3v0130以降)（日语）

## 机群同步第 4 阶段（v0.13.0 起）

- 本节适用于 v0.13.0 及更高版本，不属于 v0.12.0 及更早版本。设计决策见 [ADR 0009](../../adr/0009-static-roster-distribution.md)（日语），它更新了 ADR 0008 中的分发方式。管理节点把 `fleet export` 的 3 个文件放到任何通过 HTTPS 提供的位置，各节点用 `fleet sync` 获取并接受新版本。不包括中继服务器、自动应用、计划任务注册、吊销和密钥轮换，状态模式仍为 v4。
- `fleet sync <https-url>`（可选 `--max-age <天数>`，默认 30，以及 `--dry-run`）从该目录 URL 获取 `roster.json`、`roster.json.sig` 和 `fleet-root.pub`。只接受绝对的 `https://` URL，缺少末尾的 `/` 时自动补上。其他协议、用户信息、查询或片段都是用法错误。URL 不保存到状态中。v0.17.0 起也接受 `http://`（见[局域网内分发](#局域网内分发v0170-起)）。
- 仅限已固定机群并接受过名册的节点。同步从不固定根：获取的根必须是已固定的根。未固定的节点（请先使用 `fleet join` 或 `fleet accept`）和持有根密钥的管理节点会在任何请求之前被拒绝。v0.15.0 起的版本不拒绝管理节点（见[共同管理节点](#共同管理节点v0150-起)）。
- `fleet accept` 的所有检查都照常适用（已固定根的签名、规范形式、同一机群、拒绝回滚、同一版本同一字节、过旧警告）。新版本不经确认、不需终端即保存，并提示运行 `fleet apply`，把名册写入本节点的 SSH 文件。再次获取已接受的版本时不写入并成功。`--dry-run` 只获取和验证。不写入任何 SSH 文件。
- 退出码：0（已接受、无变化或 dry run）、1（获取失败、拒绝或其他失败；不保存任何内容）、2（用法）。过旧警告输出到 stderr，不改变退出码。
- 每个文件用 GET 获取，必须返回状态 200。最多 5 次重定向，且都必须指向 `https://`（v0.17.0 起的规则见[局域网内分发](#局域网内分发v0170-起)）。每个文件限时 30 秒，大小上限与 `fleet accept` 相同（名册 1 MiB）。代理遵循标准环境变量。获取的文件写入系统临时目录下的新目录，结束时删除。
- 提供文件的一方无法伪造名册，但可以阻止更新（由 `--max-age` 警告检测），并能读取其内容（节点名、地址、公钥）。请逐字节提供 `fleet export` 的输出；经过转换或重新格式化的名册会被拒绝。

正本：[フリート同期フェーズ4（v0.13.0以降）](../../application-contract.md#フリート同期フェーズ4v0130以降)（日语）

## 机群同步第 5 阶段（v0.13.0 起）

- 本节适用于 v0.13.0 及更高版本，不属于 v0.12.0 及更早版本。设计决策见 [ADR 0008](../../adr/0008-signed-fleet-roster.md) 的第 5 阶段（日语）。名册携带机群的根公钥列表，各节点的固定随所接受的名册而变。由此支持移除节点、登记备用根密钥、根密钥轮换以及失去管理节点后的恢复。不包括吊销列表、OpenSSH 证书与 KRL、自动应用和节点密钥轮换（已可用 `node set` 加 `fleet add` 完成），不增加网络连接或 SSH 文件写入，状态模式仍为 v4。ADR 0008 第 5 阶段中带签名的安装程序校验和已暂缓（2026-11-30）。
- 管理节点上的命令，均在 `yes` 和原生 `ssh-keygen` 的密码短语输入之后为下一个版本签名（除 `--dry-run` 外都需要真实终端；`--dry-run` 只做计划）：
  - `fleet remove <节点名或 ID>` 签署不含该节点的版本。拒绝本管理节点和名册中不存在的节点。其他节点接受该版本并运行 `fleet apply` 后，会删除该节点的密钥和主机条目；被移除的节点本身不做更改。重新加入使用普通的 `fleet add`。没有吊销列表。
  - `fleet root add <公钥文件>` 添加一个根，例如在另一台机器上用 `ssh-keygen -t ed25519` 创建的离线备用密钥。只读取一行 `ssh-ed25519` 公钥（去掉注释）；私钥文件会在不显示内容的情况下被拒绝。拒绝已是根的密钥、非 Ed25519 密钥和第 9 个根。
  - `fleet root retire <指纹>` 移除一个根。不符合 `SHA256:` 加 43 个 base64 字符形式的指纹是用法错误（2）。拒绝未知的根以及本节点用于签名的根（这也涵盖最后一个根）。只剩签名根时，名册回到模式 1。
- `fleet root use <私钥文件>` 可在任何已固定机群并接受过名册的节点上使用，在 `yes` 之后把该密钥设为本节点的签名密钥。`<文件>.pub` 必须是已固定的根，私钥必须受密码短语保护（与 `fleet init` 相同的空密码短语探测）。密钥就地使用：只保存其路径和指纹，从不复制或读取。只更改 `state.json`，此时不签名；下一个签名命令会要求该密钥的密码短语。没有签名密钥的节点会成为管理节点，在 v0.14.0 及更早版本中此后 `fleet sync` 会拒绝它（v0.15.0 起的版本不拒绝）。被替换密钥的根在 `fleet root retire` 之前仍保持固定。若该密钥已是签名密钥，则不经确认、什么也不做。
- 名册模式 2 在 `login_account` 与 `nodes` 之间增加可选的 `roots`：1 至 8 行不含注释的 `ssh-ed25519 <base64>`，不重复，按字节顺序排列。模式 1 不得包含 `roots`，模式 2 必须包含。名册的根集合为 `roots`，省略时只有签名根（`fleet-root.pub`）；根集合不含签名根的名册在接受时被拒绝。v0.13.0 和 v0.14.0 读取模式 1 和 2，遇到更新的模式时提示升级；v0.15.0 起的版本也读取模式 3（见[共同管理节点](#共同管理节点v0150-起)）。
- 管理节点在根集合恰好只有签名根时写入模式 1，因此没有备用根的机群仍可与 v0.12.0 节点配合使用。否则写入模式 2，v0.12.0 节点会以 `upgrade SSH KeyFlow` 拒绝。
- 固定随名册而变：接受由已固定根签名的名册（`fleet accept`、`fleet join`、`fleet sync`）时，把固定设为该名册的根集合。已有的固定保留 `pinned_at`，计划中显示要固定和解除固定的根。签名密钥的根被移除的节点停止签名（从状态中删除 `root_key`）。管理节点的固定随其签署的每个名册而变。`fleet export` 和 `fleet approve` 把签署已接受名册的根（从签名中读取）作为 `fleet-root.pub` 发送。`fleet show --json` 列出所有已固定的根。
- 由本节点未固定的根签名的名册（错过了列出新根的版本的节点）会被拒绝，消息中会提示 `fleet accept --repin <dir>`。使用 `--repin` 时，会像首次接受一样显示签名根以及要固定或解除固定的其他根，在 `yes` 之后把固定设为名册的根集合。机群 ID、回滚规则和终端要求与 `fleet accept` 相同。`fleet sync` 从不重新固定。
- 操作流程（没有专用命令）：备用根是把离线密钥交给 `fleet root add`，私钥离线保存。轮换依次为 `fleet root add <新.pub>`，在所有节点接受该版本后于持有新密钥的节点上运行 `fleet root use <新密钥>`，所有节点接受由新根签名的版本，最后 `fleet root retire <旧指纹>`。失去管理节点后的恢复：在另一台持有已固定备用根私钥、并已有节点描述（`node set`）的节点上运行 `fleet root use <备用密钥>`，然后在那里运行 `fleet sign` 或 `fleet add`。移除节点：`fleet remove` 之后，各节点接受或同步并运行 `fleet apply`。
- 退出码：0（成功或无需操作）、1（失败、拒绝或谢绝；不保存任何内容）、2（用法：错误的标志、格式错误的指纹、缺少参数）。
- 回退限制：节点接受模式 2 的名册后，v0.12.0 无法读取其 `state.json`（会拒绝已接受的名册）。升级管理节点前请备份 `state.json`；降级需要该备份。只要机群只有一个根，各节点的状态仍可被 v0.12.0 读取。

正本：[フリート同期フェーズ5（v0.13.0以降）](../../application-contract.md#フリート同期フェーズ5v0130以降)（日语）

## 离开机群（v0.14.0 起）

- 本节适用于 v0.14.0 及更高版本，不属于 v0.13.0 及更早版本。`fleet leave` 从本节点的状态中删除它所固定的机群，使该节点可以为另一个机群运行 `fleet init` 或 `fleet join`。主要用于恢复本应加入现有机群、却误运行了 `fleet init` 的机器。不通知其他节点，不删除密钥文件，不写入 SSH 文件，也不更改状态模式。
- `fleet leave` 接受可选的 `--dry-run` 和 `--abandon-fleet`。只删除状态中的 `fleet` 对象（已固定的根、已接受的名册、`root_key`）；保留 `version`、`keys`、`creations` 和 `node`，状态模式仍为 v4，保存时与其他变更一样把之前的状态留在 `state.json.bak` 中。
- 设置了 `root_key` 时，把位于 `~/.ssh/ssh-keyflow/fleet/` 下的私钥和公钥文件（在同一卷内重命名）移到新目录 `fleet/left-<机群 ID>-<YYYYMMDDTHHMMSSZ>/`（与状态归档相同的 UTC 时间格式），并显示该路径。文件从不删除。该目录以排他方式创建，已存在同名目录时移动失败。`fleet/` 以外的根密钥文件（例如通过 `fleet root use` 就地使用的可移动介质上的密钥）不移动，计划和结果中会列出其路径，请自行妥善保管或删除。已不存在的根密钥文件（无论位于何处）会被列出并跳过，因此丢失了密钥文件的节点也能离开。有文件要移动时，若 `fleet/` 或其上级目录是链接或不是目录，则作为需要确认的情况拒绝，以免密钥被移到链接指向的位置。
- 移动在保存状态之前进行。移动失败时，已移动的文件会被移回，新目录被删除，不保存任何内容；保存失败时文件也会被移回。无法移回时报告需要确认，并显示两个路径。
- 以下情况在确认之前以退出码 1 拒绝，不做任何更改：
  - 仍有 `fleet apply` 写入的内容（`authorized_keys` 中的受管块、`fleet_known_hosts`、`fleet_config` 或带标记的 `Include`）。离开会运行 `fleet apply --remove` 的计划器，列出这些文件并提示 `fleet apply --remove`；计划器出错（例如受管块被手动编辑）同样会拒绝并提示 `fleet apply --remove`。
  - 本节点是唯一的签名者：持有 `root_key`，已接受的名册中有其他节点，且除签名根之外没有其他已固定的根。没有 `--abandon-fleet` 时拒绝，并提示先用 `fleet root add` 和在另一节点上运行 `fleet root use`；使用该标志时，计划会说明机群将无法再被签名，其他节点保留最后的名册。只有自己一个节点的机群（误运行 `fleet init` 的情况）和 `fleet init` 尚未完成的管理节点无需该标志即可离开。
  - 无法解析已接受的名册。
- `fleet apply --remove` 计划器的注记不会导致拒绝，会显示在计划中：未带标记的 `Include`，以及 Windows 上未提升权限的 Administrators 组账户（此时不检查 `administrators_authorized_keys`）。如果 `fleet apply` 写入过该文件，请先在提升权限的终端中运行 `fleet apply --remove`。
- 已接受的名册列出本节点和其他节点时（使用 `--abandon-fleet` 离开的情况除外），计划和结果会提醒运行 `fleet remove <本节点在名册中的名称>`：没有 `root_key` 的节点在管理节点上运行，有 `root_key` 的节点在仍能为机群签名的节点上运行。离开不会更改名册。
- 离开之后，`fleet show` 显示没有机群，`node show --json` 显示 `is_admin: false`，`fleet init` 和 `fleet join` 的“已固定机群”和“根密钥已存在”拒绝不再适用（v0.17.0 起，`fleet join` 只拒绝持有机群根密钥的已固定节点）。
- 终端：先显示计划，然后在真实终端中要求输入 `yes`；与 `fleet accept` 和 `fleet root use` 相同，只在需要确认时才检查终端。状态中没有机群时，显示没有可离开的机群，不经确认以 0 结束。`--dry-run` 只做计划，不需要终端。
- 退出码：0（已离开、没有可离开的机群、或计划成功的 dry run）、1（失败、拒绝、谢绝或不是真实终端；不保存任何内容）、2（用法：未知标志、多余参数）。不进行网络连接，不更改其他节点，没有 JSON 输出。

正本：[フリートを離れる（v0.14.0以降）](../../application-contract.md#フリートを離れるv0140以降)（日语）

## 共同管理节点（v0.15.0 起）

- 本节适用于 v0.15.0 及更高版本，不属于 v0.14.0 及更早版本。设计决策见 [ADR 0010](../../adr/0010-co-admin-nodes.md)（日语）。共同管理节点是签名密钥为机群的某个根的管理节点，用现有的 `fleet root add`（在管理节点上）和 `fleet root use`（在共同管理节点上）设置。不设新的角色或信任模型。为了让多个管理节点依次签名，名册带有发布 URL 和上一版本的摘要，签名前先获取已发布的版本。不包括发布命令、中继服务器、范围受限的管理节点、k-of-n 签名以及显示根由谁持有，状态模式仍为 v4，不增加 SSH 文件写入。
- 命令：
  - `fleet publish-url set <https-url>`（可选 `--dry-run` 和 `--offline`；管理节点）签署发布 URL 设为 `<https-url>` 的下一个版本。
  - `fleet accept --supersede <dir>`（选项与 `fleet accept` 相同）在有发布 URL 的机群中，经确认后接受从已接受版本分叉的名册，并替换该版本。
  - `fleet sign`、`fleet add <dir>`、`fleet remove`、`fleet approve`、`fleet root add`、`fleet root retire` 和 `fleet publish-url set` 接受可选的 `--offline`，它跳过[签名前的获取](#共同管理节点v0150-起)，并在 stderr 警告未检查已发布的版本、机群分叉时两个版本之一必须被替换。在没有发布 URL 的机群中不起作用。`fleet init` 没有 `--offline`。
- `<https-url>` 与 `fleet sync` 相同，是存放 3 个文件的目录的绝对 URL：只接受 `https://`（与 v0.17.0 起的 `fleet sync` 不同，不接受 `http://`），缺少末尾的 `/` 时补上。其他协议、用户信息、查询、片段、非规范形式的 URL 以及超过 2048 字节的 URL 是用法错误。指定已设置的发布 URL 时作为执行失败拒绝。首次设置的版本的计划说明名册将成为模式 3、更早的 SSH KeyFlow 会以 `upgrade SSH KeyFlow` 拒绝它，因此须先升级所有节点；更改的计划显示新旧 URL。没有删除发布 URL 的命令。
- `fleet show` 显示发布 URL。`fleet show --json` 把它作为名册对象中的 `publish_url`，不增加顶层字段。`fleet root use` 的计划说明 `fleet sync` 会接受其他管理节点的新版本。
- 名册模式 3 在 `version` 与 `created_at` 之间增加 `previous_sha256`，在 `login_account` 与 `roots` 之间增加 `publish_url`。字段顺序为 `format`、`schema`、`fleet_id`、`version`、`previous_sha256`、`created_at`、`login_account`、`publish_url`、`roots`、`nodes`。`previous_sha256` 是该版本所基于的已接受名册的 SHA-256（64 位小写十六进制）：版本 1 没有，之后的版本必须有。`publish_url` 在模式 3 中必须有，须是符合上述 `<https-url>` 规则的规范形式（带末尾 `/`，不超过 2048 字节）。模式 3 中 `roots` 可选，规则与模式 2 相同。模式 1 和 2 没有这两个字段。其他格式和规范形式规则见[名册与文件](#名册与文件)。
- 管理节点写入能表示内容的最低模式：有发布 URL 时为 3，否则有两个或更多根时为 2，其他情况为 1。本程序读取模式 1 至 3，遇到 4 或更高时提示升级。
- 签名前的获取：在已接受名册带有发布 URL 的管理节点上，签名命令（`fleet sign`、`fleet add <dir>`、`fleet remove`、`fleet approve`、`fleet root add`、`fleet root retire`、`fleet publish-url set`）在没有 `--offline` 时，先用 `fleet sync` 的方式和检查（由已固定的根签名、规范形式、同一机群）从发布 URL 获取 3 个文件。`--dry-run` 也会获取。更改 URL 的 `fleet publish-url set` 从已接受名册中的旧 URL 获取。
  - 已发布版本比已接受版本旧：本节点有未发布的版本。从已接受名册的 `previous_sha256` 沿链记录回溯，将已发布版本的 SHA-256 与已接受版本所衔接的同一编号版本的 SHA-256 比较（v0.16.0 起；v0.15.0 不比较，落后一个版本时显示通知，落后两个或更多时显示警告，并继续）。
    - 一致（本节点自己的版本）：计划提示用 `fleet export` 发布本节点的版本，并继续签名。
    - 不一致：它是另一个管理节点从其他版本发布的，在本节点版本上签名会丢失其变更，因此拒绝签名，不做任何更改。
      - 落后一个版本：错误提示先用 `fleet export` 发布本节点的版本；发布后，接受了已发布版本的节点会把它作为分叉拒绝，另一个管理节点可以用 `fleet accept --supersede` 确认丢失的变更并重做。
      - 落后两个或更多版本：接受了已发布版本的节点会把本节点的版本作为领先两个或更多的版本接受，不报分叉错误。错误提示用 `fleet export` 发布本节点的版本后，用 `fleet add` 或 `fleet remove` 重做另一个管理节点的变更，并按与 `fleet accept --supersede` 计划相同的分组列出两个版本中不同的节点。
    - 无法回溯到该版本（没有记录、记录无效，或早于记录的版本）：计划显示无法比较的警告并提示发布，然后继续签名。
  - 链记录（`fleet-chain.json`，与状态在同一位置）：每次保存已接受名册带发布 URL 的状态时，加入已接受版本及在同一次保存中被替换的版本的编号、SHA-256 和 `previous_sha256`，只保留从已接受版本经 `previous_sha256` 衔接的最新 32 个版本（不保留其他机群或被替换的分叉的版本）。它在 `state.json` 之前写入，记录写入失败的保存不改变状态。没有可保留版本的保存（例如不再有已接受名册的 `fleet leave`）会删除它。记录缺失或无效只会缩小可比较的范围；不使用无法从已接受名册按摘要衔接的条目。状态模式仍为 v4，v0.15.0 不读取此文件，因此回退后仍可使用。
  - 已发布版本与已接受版本相同：计划说明这一点，并继续签名。
  - 已发布版本更新且衔接已接受版本（恰好领先一个且 `previous_sha256` 等于已接受的 SHA-256，或领先两个或更多）：先接受它（固定随其根变化），计划显示其变更，并在其上签署新版本。`fleet approve` 也这样做而不拒绝。
  - 已发布版本分叉（见下文）：拒绝，并提示先从那里把 `roster.json`、`roster.json.sig` 和 `fleet-root.pub` 下载到 `<dir>`。
  - 已发布版本不含本节点的签名根：拒绝，并提示用 `fleet sync <发布 URL>` 接受它。
  - 获取或验证失败：拒绝，并提示用 `fleet export` 发布本节点的版本，或用 `--offline` 不经检查签名。
  - 获取的版本不发出过期警告。任何拒绝都不保存内容。
- 带发布 URL 的版本的计划提示在任何管理节点再次签名之前，用 `fleet export` 把它发布到该处。发布仍是用户的步骤，没有写入发布位置的命令。
- 管理节点的同步：`fleet sync` 不再拒绝管理节点。在任何已固定机群并接受过名册的节点上，它按[第 4 阶段](#机群同步第-4-阶段v0130-起)的规则接受由任一已固定的根签名的新版本；接受不含其签名根的版本时，与第 5 阶段一样删除 `root_key`。在签名之后、发布之前，该管理节点上的 `fleet sync` 因已发布版本较旧而作为回滚失败（退出码 1），发布之后成功。`fleet sync` 从不重新固定或替换。
- 分叉：已接受的名册或收到的名册带有发布 URL 时，所有节点的接受（`fleet accept`、`fleet sync`、签名前的获取）会把以下名册作为分叉拒绝：与已接受版本相同版本但 SHA-256 不同；对于已接受版本 N 的版本 N+1，其 `previous_sha256` 不是版本 N 的 SHA-256。错误显示 `the fleet forked; rejected` 并提示 `fleet accept --supersede <dir>`。领先两个或更多的版本不检查与前一版本的衔接。比已接受版本旧的版本作为回滚，即使有 `--supersede` 也拒绝。在没有发布 URL 的机群中，内容不同的同一版本与 v0.14.0 一样被拒绝且没有提示，`--supersede` 不起作用。
- 已知限制：管理节点 A 持有未发布的版本时，如果另一个管理节点 B 发布，而 A 无法沿链记录回溯到该版本（未发布的版本超过 32 个、删除了记录，或要经过 v0.15.0 及以前接受的版本），A 无法比较，只显示警告并继续签名（在 v0.15.0 中，两个未发布的版本只显示通知，三个或更多只显示警告）。只有已发布版本比 A 的版本落后两个或更多时才会无法回溯，因此 A 发布后，接受了 B 的版本的节点会把 A 的版本作为领先两个或更多的版本接受而不检查衔接，B 的变更会丢失。A 的版本比 B 的新，因此 `--supersede` 无法撤销。通过 Git 发布可以发现这种情况，因为 A 的 push 在 pull 之前会被拒绝。直接通过 HTTPS 发布时，每次签名后都要发布。
- `fleet accept --supersede <dir>` 接受分叉的名册以替换已接受版本；其他检查与 `fleet accept` 相同。在管理节点上，计划列出会丢失的节点变更，分为只在本节点版本中的节点、只在收到的版本中的节点、两者不同的节点以及共同账户的变更（没有时说明不丢失任何变更），便于用户重做本节点的变更。在成员节点上显示通常的变更。确认文字包含被替换的版本和收到的版本。对于不分叉的名册，`--supersede` 与普通的 `fleet accept` 相同。
- 终端：`fleet publish-url set` 与 `fleet sign` 相同，除 `--dry-run` 外在计划之前要求真实终端，`yes` 之后由原生 `ssh-keygen` 询问密码短语并签名。`fleet accept --supersede` 在计划之后、仅在需要确认时要求真实终端。签名前获取时接受的版本与签署的版本在 `yes` 之后一并保存。
- 退出码：0（成功或无需操作）、1（失败、拒绝或谢绝，包括获取失败、分叉、已发布版本不含签名根、发布 URL 已设置以及回滚）、2（用法，包括 `fleet publish-url set` 的 URL 格式错误）。
- 升级与回退的限制：v0.14.0 及更早版本以 `upgrade SSH KeyFlow` 拒绝模式 3 的名册。在 `fleet publish-url set` 之前，把所有节点升级到包含此功能的版本。节点接受模式 3 的名册后，v0.14.0 及更早版本无法读取其 `state.json`（会拒绝已接受的名册）。升级前把 `state.json` 备份到别处；降级需要该备份，备份之后的接受和签名不在恢复的状态中。没有发布 URL 的机群的名册和状态与 v0.14.0 相同。行为也相同，但管理节点上的 `fleet sync` 不再被拒绝，而是进行同步（见上面的管理节点的同步）。

正本：[共同管理ノード（v0.15.0以降）](../../application-contract.md#共同管理ノードv0150以降)（日语）

## 局域网内分发（v0.17.0 起）

- 本节适用于 v0.17.0 及更高版本，不属于 v0.16.0 及更早版本。设计决策见 [ADR 0011](../../adr/0011-lan-roster-serving.md)（日语），它更新了 ADR 0009 中只用 HTTPS 分发的规定。已接受名册的节点用 `fleet serve` 通过明文 HTTP 提供 3 个文件，同一网络中的其他节点用 `fleet sync http://...` 获取。无需准备 HTTPS 位置即可免去手动复制。不包括服务注册、写入、认证和 TLS，状态模式仍为 v4，不增加 SSH 文件写入。
- `fleet serve`（可选 `--listen <host:port>`，默认 `:7423`）可在任何已接受名册的节点（不限于管理节点）上运行，在前台提供已接受版本的 `roster.json`、`roster.json.sig` 和 `fleet-root.pub`，直到被中断。文件是 `fleet export` 写出的字节，每次请求都从状态读取，因此在 `fleet sign`、`fleet accept`、`fleet sync` 等之后，下一个请求无需重启即返回新版本。运行期间本节点离开机群（`fleet leave`）而不再有已接受的名册时，发现这一点的请求返回 404；正在处理的请求最多有 5 秒完成，然后向 stderr 输出一行说明该情况的错误，并以退出码 1 结束。`state.json` 不存在时同样视为没有机群。没有请求时也约每 30 秒检查一次状态，同样结束。
- 启动时向 stdout 输出所提供的版本、用于 `fleet sync` 的 URL（监听所有接口时，为本机除环回和链路本地以外的每个地址输出 `http://<地址>:<端口>/`）、在防火墙中允许该端口的提示，以及能访问该端口的人都能读取名册的说明。
- 它不改变状态，因此不需要确认或终端，没有 `--dry-run` 和 JSON 输出。状态迁移的预告输出到 stderr。应用不注册服务；保持运行的方法见指南。
- `fleet sync <url>` 除 `https://` 外也接受 `http://`，URL 规则相同（绝对 URL，不含用户信息、查询或片段，补上末尾的 `/`）。获取后的检查、不经确认接受、从不重新固定、不写 SSH 文件均不变。
- `fleet publish-url set` 和[签名前的获取](#共同管理节点v0150-起)仍只接受 `https://`。`fleet serve` 是把名册送到节点的额外途径，不是发布位置。
- 只有对 `/roster.json`、`/roster.json.sig` 和 `/fleet-root.pub` 的 `GET` 和 `HEAD` 返回状态 200。其他方法返回 405（`Allow: GET, HEAD`），其他路径返回 404。无法读取状态（如 `state.json` 损坏），或无法导出已接受的名册（如签名根未被固定，应用从不写入这样的状态）时，请求返回 500 并记录到 stderr，继续提供服务。不提供列表、写入或其他状态。响应带有 `Cache-Control: no-store`。每个请求以一行记录到 stderr：UTC 时间、客户端地址、方法、路径和状态。
- `fleet sync` 最多跟随 5 次重定向，每次都必须指向 `https://` 或 `http://`。只要之前的任何一步（包括起始 URL）是 `https://`，就拒绝重定向到 `http://`。
- 由于是明文 HTTP，能访问该端口的人都能读取名册内容（节点名、地址、公钥），网络路径上也可以篡改或阻断。篡改会被签名检查拒绝；阻断和过旧的版本（包括非管理节点提供的落后版本）由 `--max-age` 警告检测。只在可信网络中使用。
- 退出码：没有已接受的名册或无法监听（如端口被占用）时，`fleet serve` 在监听前以 1 退出；运行期间本节点离开机群时也以 1 退出（状态暂时无法读取不会使其结束）；用法错误（多余参数、未知标志）为 2。用 Ctrl+C 等中断时按操作系统的默认方式结束，其退出码不属于契约。`fleet sync` 的退出码与第 4 阶段相同；v0.16.0 及更早版本把 `http://` URL 视为用法错误（2）。
- 升级与回退：名册和状态格式不变。v0.16.0 及更早版本的节点仍可用 `fleet accept` 接受所提供的版本，但不能使用 `fleet sync http://`。回退后状态仍可使用。

正本：[LAN内の配信（v0.17.0以降）](../../application-contract.md#lan内の配信v0170以降)（日语）

## 本地密钥的安全条件与保存

- 创建使用原生 `ssh-keygen -t ed25519`，也允许空口令。生成位置为 `keys/id_ed25519_<安全化した管理名>_<UTC時刻>`（即安全化处理后的管理名称和 UTC 时间），冲突时加数字后缀。检查两个路径和已保存的预留，确认后再次检查。不覆盖或自动采用现有文件。
- 在产生副作用之前将创建意图、固定 ID 和路径保存为 `planned`，并以 `pending` 记录生成。恢复使用相同路径：没有文件则生成；只有私钥则用原生 `ssh-keygen -y` 导出，并以独占方式新建缺失的公钥；已有密钥对则不重新生成，而是核对。只有公钥、空文件或非普通文件、已记录的指纹或摘要发生变化、已观察到的文件消失时，作为需要确认的问题停止。不自动删除部分生成的文件；存在未完成的创建时，不新建其他密钥对。
- 导入用 `ssh-keygen -l -E sha256` 验证明确指定的公钥，并要求与从私钥通过 `ssh-keygen -y` 得到的公钥指纹一致。不移动或改写原文件。保存前重新检查指纹和私钥摘要，不把缺失或替换视为成功。不提供删除本地密钥文件或自动清理的 API。
- 整个变更由 `state.WithLock` 的排他 `state.lock` 保护，在确认、创建和保存期间持续持有。LockedStore 不在锁外使用，不嵌套加锁。不自动删除现有锁，只在变更时检查可写性。状态经验证后写入并同步到同一目录的临时文件，将上一个有效状态原子地保存到 `.bak` 后再替换 `state.json`。备份失败时不替换当前状态。用户在操作期间不要并行编辑目标密钥路径。

正本：[ローカル鍵の安全条件と保存](../../application-contract.md#ローカル鍵の安全条件と保存)（日语）

## 验证与发布

- 适用 CONTRIBUTING 中的 Go 测试和 vet、Portable / 安装程序测试以及 6 个目标的构建。测试使用临时主目录和替代进程，不更改真实用户的 SSH 数据、PATH、配置文件或连接目标。验证项包括：旧模式读取不更改及其预告、归档与缩减后的迁移、精确的上一状态备份、读取不产生更改、密钥创建恢复与同一性验证，以及已废弃命令的用法错误。
- 结果、目标提交、环境和未验证范围记录在 `docs/verification.md` 中。过去关于自动注册、指南、TUI 和主机密钥固定的验证记录只是历史，不是当前功能的契约。交叉构建要与在各操作系统实机上运行原生密钥创建的证据区分开。
- 发布使用指向已合并到 main 并经过验证的提交的附注 `vMAJOR.MINOR.PATCH` 标签。从合并准备 PR、验证最终候选版本、创建标签并发布，到发布后的审计及其记录的合并，其步骤、完成条件和批准范围以 [AGENTS.md 的 Tags and releases](../../../AGENTS.md#tags-and-releases)（英语）为准。准备记录引用已验证的源代码提交，最终标签的提交记录在标签、发布信息和发布后的记录中。即使因添加审计文档使 main 领先于标签，已发布的标签仍指向构建来源。推送 `v*` 标签会在 CI 之后启动自动发布。预发布不成为 latest，稳定版 latest 前进到更新的稳定版。已发布的标签和二进制资产不可变，修复以新版本发布。发布后确认分发物、校验和、内部版本、标签和源代码提交一致。开发构建仍显示 `dev`。

正本：[検証と公開](../../application-contract.md#検証と公開)（日语）
