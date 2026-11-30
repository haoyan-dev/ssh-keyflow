# 创建和接受机群名册

简体中文 · [English](../../en/guides/fleet.md) · [日本語](../../guides/fleet.md)

[文档索引](../README.md)

> 本页说明 v0.12.0 加入的机群同步第 1 阶段。v0.11.0 及更早版本中没有此功能。步骤 5 是 `main` 上尚未发布的第 2 阶段，用口令加入是尚未发布的第 3 阶段，步骤 6 是尚未发布的第 4 阶段。

机群是以同一机群根密钥作为信任起点固定下来的你自己的机器（节点）的集合。管理节点为名册（节点及其公钥的列表）签名，其他节点用已固定的根公钥验证以文件形式收到的名册，然后再接受它。第 1 阶段只到创建和分发名册为止，不写入 `authorized_keys`、known_hosts 或 SSH config，应用到这些文件由步骤 5 的 `fleet apply` 完成。术语请参阅[术语表](../reference/glossary.md)。

## 前提

- 签名和验证需要 OpenSSH 8.4 或更高版本。使用 PATH 上的第一个 `ssh-keygen`，并用同一目录中的 `ssh -V` 确认版本。用 `fleet init --dry-run` 等 `--dry-run` 可以确认所用 `ssh-keygen` 的路径和版本。
- 更改状态的命令会先显示计划，然后在真实终端中要求输入 `yes`。加上 `--dry-run` 时只显示计划，不做任何更改。
- 在 v0.12.0 及更高版本中首次更改状态时（不限于机群命令，也包括创建密钥等操作），v0.11.0 的 `state.json`（模式 v3）会先保存为 `state.v3-<UTC时间>.json`，然后以 v4 保存。v0.11.0 及以前的版本无法读取 v4。请事先阅读[数据、迁移与恢复](data-and-recovery.md)。

## 1. 在每台机器上设置节点描述

连接源（`client`）是发起 SSH 连接的一方，连接目标（`remote`）是被连接的一方。连接源需要一个受管密钥（`keys create` 或 `keys import`）。

```sh
# 仅作为连接源的节点
ssh-keyflow node set --name laptop --roles client --key laptop

# 同时作为连接源和连接目标的节点
ssh-keyflow node set --name desk --roles client,remote --key desk --addresses desk.lan,192.0.2.10
ssh-keyflow node show
```

连接目标的主机公钥从 `sshd_config` 的 `HostKey` 行读取（默认在 Unix 上为 `/etc/ssh/sshd_config`，在 Windows 上为 `%ProgramData%\ssh\sshd_config`）。如果文件在其他位置，请指定 `--sshd-config`。端口不是 22 时指定 `--port`，与共同的登录账户不同时指定 `--login-account`。列表值以一个逗号分隔的值指定。

## 2. 在管理节点上创建机群

选择一台用来为名册签名的机器。

```sh
ssh-keyflow fleet init --login-account user --dry-run
ssh-keyflow fleet init --login-account user
```

`--login-account` 是所有连接目标共用的登录账户。机群根密钥创建在 `~/.ssh/ssh-keyflow/fleet/root_ed25519`，`ssh-keygen` 会直接要求输入口令。不能使用空口令。此密钥无法重新创建，请将整个 `~/.ssh/ssh-keyflow/` 保存到受访问限制的位置。

如果只有签名失败，重新运行同一命令会用已创建的密钥为版本 1 签名。更改管理节点自身的节点描述后，用 `fleet sign` 为下一个版本签名。

## 3. 将其他节点加入名册

在要加入的机器上写出节点描述文件，并复制到管理节点。

```sh
ssh-keyflow node export --out ./desk-node
```

在管理节点上添加，并为下一个版本签名。

```sh
ssh-keyflow fleet add ./desk-node
```

请将显示的名称、角色和指纹与要加入的机器上的 `node show` 核对后，再输入 `yes`。再次添加同一节点时，会并列显示新旧值，作为替换处理。

## 4. 分发并接受名册

在管理节点上写出名册，并复制到要接受的机器。

```sh
ssh-keyflow fleet export --out ./roster
```

会生成 `roster.json`、`roster.json.sig` 和 `fleet-root.pub` 这 3 个文件。`--out` 必须是不存在或为空的目录。在要接受的机器上运行：

```sh
ssh-keyflow fleet accept ./roster --dry-run
ssh-keyflow fleet accept ./roster
ssh-keyflow fleet show
```

首次接受时会显示根公钥的指纹和机群 ID。请确认它们与管理节点上 `fleet show` 的显示一致，再输入 `yes`。此操作会固定根公钥，此后只接受由已固定的根签名的名册。

`roster.json` 要按签名时的字节原样处理。如果经过 Git 的换行转换或用编辑器修改，会因不是规范形式的名册而被拒绝。

## 代替步骤 3 和 4：用口令加入（未发布）

此步骤是 `main` 上尚未发布的第 3 阶段，v0.12.0 中没有。它用同一网络上的一次连接代替步骤 3 和 4 中的文件复制。在新机器上完成步骤 1 的 `node set` 后，在管理节点上运行：

```sh
ssh-keyflow fleet approve
```

它会显示监听端口（默认 7422）、本机地址和形如 `4821-9067-3315` 的 12 位加入口令。请在防火墙中允许连接到该端口。在新机器上指定显示的某个地址运行以下命令，并输入口令：

```sh
ssh-keyflow fleet join 192.0.2.10
```

管理节点会显示与 `fleet add` 相同的计划。请先与新机器上 `node show` 的名称、角色和指纹核对，再输入 `yes` 和密码短语。随后新机器会显示根公钥指纹和机群 ID，请与管理节点的 `fleet show` 核对后再输入 `yes`。

- 一个口令只用于一次连接。输错或超时（默认 10 分钟，`--timeout`）后，请重新运行 `fleet approve` 获取新口令。不知道口令的人连接时，这一次尝试就会结束。
- 口令在终端中输入，从不作为参数传入，因此不会留在 shell 历史中。
- 已固定机群的机器不能加入；更改名称或密钥后，请用步骤 3 和 4 更新。

## 5. 将名册应用到 SSH 文件（未发布）

此步骤属于 `main` 上尚未发布的第 2 阶段，v0.12.0 中没有。请在每个已接受名册的节点上运行。

```sh
ssh-keyflow fleet apply --dry-run
ssh-keyflow fleet apply
```

按名册中本节点的角色写入。

- 连接目标（`remote`）：在登录账户的 `~/.ssh/authorized_keys` 中写入列出其他连接源密钥的受管块（从 `# BEGIN ssh-keyflow fleet …` 到 `# END …`）。不更改块外的行。请以登录账户运行。
- 连接源（`client`）：写入 `~/.ssh/ssh-keyflow/fleet_known_hosts` 和 `fleet_config`，并在 `~/.ssh/config` 开头加入两行带标记的 `Include`。之后即可用 `ssh <节点名>` 以已固定的主机密钥连接。

请确认差异后再输入 `yes`。被改写文件的原内容保存在 `<文件>.ssh-keyflow.bak`。接受名册的新版本后，请再次运行 `fleet apply`；没有变化时不会询问。

- 不写入在受管块之外没有任何密钥的 `authorized_keys`。请先手动放置一个备用（break-glass）密钥，以便块出问题时仍能登录。若明知风险仍要写入，请加 `--no-break-glass`。
- 在 Windows 上，Administrators 组账户由 sshd 读取 `%ProgramData%\ssh\administrators_authorized_keys`。请从以管理员身份运行的终端应用。
- 如果手动编辑过受管块或专用文件，应用会拒绝。要用名册的内容替换时，请加 `--overwrite-edited`。
- `ssh-keyflow fleet apply --remove` 删除 `fleet apply` 写入的块、文件和 `Include`。

## 6. 定期同步名册（未发布）

此步骤是 `main` 上尚未发布的第 4 阶段，v0.12.0 中没有。它用通过 HTTPS 的定期获取代替步骤 4 中的文件复制。适用于已经接受过一次名册的节点（通过步骤 4 或用口令加入）。

每次在管理节点上为名册签名后，把导出的 3 个文件放到通过 HTTPS 提供的位置（S3、GitHub Pages、Web 服务器等）。

```sh
ssh-keyflow fleet export --out ./fleet-publish
```

请逐字节上传这些文件。如果通过 Git 分发，请在 `.gitattributes` 中写入 `* -text`，避免换行被转换。名册已签名，因此无需信任提供它的位置，但节点名、地址和公钥会被读取。

在每个节点上，指定目录 URL 运行：

```sh
ssh-keyflow fleet sync https://keys.example.net/fleet/
```

有新版本时，经过与 `fleet accept` 相同的检查后不经确认即接受。它不写入 SSH 文件，之后请用 `fleet apply` 查看差异并应用。没有变化时什么也不做。要定期运行，请设置以下之一。计划任务可能不继承 shell 的 `PATH`，因此请用绝对路径指定 `ssh-keyflow`，并设置能找到 `ssh-keygen` 的 `PATH`。在 Windows 上用 `Get-Command` 求出绝对路径。

- Linux（cron，`crontab -e`）：

  ```sh
  17 * * * * PATH=/usr/local/bin:/usr/bin:/bin /usr/local/bin/ssh-keyflow fleet sync https://keys.example.net/fleet/
  ```

- macOS（launchd）：保存为 `~/Library/LaunchAgents/net.example.ssh-keyflow-sync.plist`，再用 `launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/net.example.ssh-keyflow-sync.plist` 加载。

  ```xml
  <?xml version="1.0" encoding="UTF-8"?>
  <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
  <plist version="1.0">
  <dict>
    <key>Label</key><string>net.example.ssh-keyflow-sync</string>
    <key>ProgramArguments</key>
    <array>
      <string>/usr/local/bin/ssh-keyflow</string>
      <string>fleet</string><string>sync</string>
      <string>https://keys.example.net/fleet/</string>
    </array>
    <key>EnvironmentVariables</key>
    <dict><key>PATH</key><string>/usr/local/bin:/usr/bin:/bin</string></dict>
    <key>StartInterval</key><integer>3600</integer>
  </dict>
  </plist>
  ```

- Windows（任务计划程序，PowerShell）：

  ```powershell
  $action = New-ScheduledTaskAction -Execute (Get-Command ssh-keyflow).Source -Argument 'fleet sync https://keys.example.net/fleet/'
  $trigger = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Hours 1)
  Register-ScheduledTask -TaskName 'ssh-keyflow fleet sync' -Action $action -Trigger $trigger
  ```

名册更新最多延迟这一间隔。获取失败或被拒绝时退出码为 1，不保存任何内容。名册比 `--max-age`（默认 30 天）旧时，由于发布可能已停止，会在 stderr 输出警告。

## 拒绝与警告

以下情况下，`fleet accept` 不做任何更改，并以退出码 1 结束。

- 根与已固定的根不同、签名不一致、`roster.json` 被修改
- 版本低于已接受的版本、版本相同但内容不同的名册、其他机群的名册
- 目录中有这 3 个文件以外的文件、名册不是规范形式

再次接受同一名册不会做任何更改。名册比 `--max-age`（默认 30 天）更旧，或创建时间超前 5 分钟以上时，会在标准错误中警告并继续处理。在管理节点上运行 `fleet sign` 会更新创建时间。

准确的规则、JSON 和状态格式请参阅[应用契约（中文概要）](../reference/application-contract.md#机群同步第-1-阶段v0120-起)，以及作为正本的[应用契约的机群同步第 1 阶段一节](../../application-contract.md#フリート同期フェーズ1v0120以降)（日语）。应用的规则见[机群同步第 2 阶段](../reference/application-contract.md#机群同步第-2-阶段未发布)，加入的规则见[第 3 阶段](../reference/application-contract.md#机群同步第-3-阶段未发布)，同步的规则见[第 4 阶段](../reference/application-contract.md#机群同步第-4-阶段未发布)。
