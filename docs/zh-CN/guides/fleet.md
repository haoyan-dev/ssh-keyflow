# 创建和接受机群名册

简体中文 · [English](../../en/guides/fleet.md) · [日本語](../../guides/fleet.md)

[文档索引](../README.md)

> 本页说明 v0.12.0 加入的机群同步第 1 阶段。v0.11.0 及更早版本中没有此功能。步骤 5（第 2 阶段）、用口令加入（第 3 阶段）、步骤 6（第 4 阶段）和步骤 7（第 5 阶段）是 v0.13.0 加入的功能，v0.12.0 及更早版本中没有。步骤 8（离开机群）是 v0.14.0 加入的功能，v0.13.0 及更早版本中没有。步骤 9（多个管理节点）是 v0.15.0 加入的功能，v0.14.0 及更早版本中没有。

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

### 更改现有的节点描述（v0.17.0 起）

`node set` 替换整个描述，省略的值会丢失。v0.17.0 起，`node update` 只更改指定的字段，保留名称、密钥等其他字段和节点 ID。

```sh
# 为仅作连接源的节点添加连接目标角色
ssh-keyflow node update --roles client,remote --addresses laptop.lan --dry-run
ssh-keyflow node update --roles client,remote --addresses laptop.lan

# 设置登录账户，或恢复为共同账户
ssh-keyflow node update --login-account deploy
ssh-keyflow node update --login-account ""
```

指定 `--roles` 或 `--addresses` 时整体替换列表。`--key` 会把所有已保存的连接源密钥替换为指定的一个；省略时全部保留。如果要保留的密钥不可用，更新会失败且不保存；请恢复该密钥的文件，或用 `--key` 指定另一个可用的受管密钥。去掉角色时，该角色的字段也会去掉。`--sshd-config ""` 恢复为默认的 `sshd_config`，`--port 22` 恢复为默认端口。计划以 `旧 -> 新` 显示每个变化的字段（密钥分为 `old` 和 `new` 两组，每行一个）；没有任何变化时不询问即结束。名册不会自动更改；保存后，输出会按本节点的类型提示做法。在管理节点上运行 `fleet sign`，分发新版本（步骤 4，或步骤 6 的 `fleet sync`），并在各节点上运行 `fleet apply`。在其他节点上，按下文“代替步骤 3 和 4：用口令加入”发送更改：在管理节点上运行 `fleet approve`，在本节点上运行 `fleet join <管理节点>`（两个节点都需为 v0.17.0 或更高版本）。或者按步骤 3 把 `node export` 的目录复制到管理节点，运行 `fleet add` 并分发新版本。其他节点在接受新版本并运行 `fleet apply` 后才会看到变化。不在机群中时不提示。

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

请将显示的名称、角色和指纹与要加入的机器上的 `node show` 核对后，再输入 `yes`。再次添加同一节点时作为替换处理，计划以 `旧 -> 新` 的形式显示变化的字段（密钥分为 `old` 和 `new` 两组，每行一个）。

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

`fleet show` 用 `*` 标出本机，并在“SSH aliases on this node (after fleet apply)”一节中列出运行 `fleet apply`（步骤 5）后本机可用的每个 `ssh <名称>` 及其连接目标。只有具有 remote 角色的节点才是连接目标。列表为空时会说明原因。

`roster.json` 要按签名时的字节原样处理。如果经过 Git 的换行转换或用编辑器修改，会因不是规范形式的名册而被拒绝。

## 代替步骤 3 和 4：用口令加入（v0.13.0 起）

此步骤是 v0.13.0 起的第 3 阶段，v0.12.0 及更早版本中没有。它用同一网络上的一次连接代替步骤 3 和 4 中的文件复制。在新机器上完成步骤 1 的 `node set` 后，在管理节点上运行：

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
- 在已固定机群的机器上运行 `fleet join` 会更新名册中它自己的条目（v0.17.0 起；在 v0.16.0 及更早版本中它不能加入，请用步骤 3 和 4 更新）。用步骤 1 的 `node update`（或 `node set`）更改角色、地址、登录账户或密钥后，在管理节点上运行 `fleet approve`，在本机运行 `fleet join <管理节点地址>`。管理节点的计划以 `旧 -> 新` 的形式显示变化的字段（密钥分为 `old` 和 `new` 两组，每行一个），核对后输入 `yes` 和密码短语。本机在已固定的根之下接受新版本，不要求确认根。然后运行 `fleet apply`（步骤 5）。
  - 更新需要本机和管理节点都为 v0.17.0 或更高版本。v0.16.0 及更早版本的管理节点无法读取请求并直接结束，不会更改任何内容。首次加入仍可与 v0.16.0 及更早版本的管理节点配合使用。
  - 固定了其他机群的机器会被管理节点拒绝。要转到该机群，请先运行 `fleet leave`（步骤 8）。
  - 管理节点和共同管理节点用 `fleet sign` 而不是 `fleet join` 更新自己的条目。
  - 在有发布 URL 的机群中（步骤 9），请在 `fleet approve` 之后用 `fleet export` 发布。

## 5. 将名册应用到 SSH 文件（v0.13.0 起）

此步骤属于 v0.13.0 起的第 2 阶段，v0.12.0 及更早版本中没有。请在每个已接受名册的节点上运行。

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

## 6. 定期同步名册（v0.13.0 起）

此步骤是 v0.13.0 起的第 4 阶段，v0.12.0 及更早版本中没有。它用通过 HTTPS 的定期获取代替步骤 4 中的文件复制。适用于已经接受过一次名册的节点（通过步骤 4 或用口令加入）。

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

### 从局域网内的节点获取（v0.17.0 起）

v0.17.0 起，无需准备 HTTPS 位置，已接受名册的节点（不必是管理节点）可以直接向同一网络中的节点提供名册。在提供名册的节点上运行：

```sh
ssh-keyflow fleet serve
```

它在所有接口的 TCP 端口 7423 上监听，并为本机的每个地址输出一个用于 `fleet sync` 的 URL。`--listen 192.0.2.10:8080` 可更改监听的地址和端口。它在前台运行直到被中断（Ctrl+C），每个请求在 stderr 记录一行。它只提供已接受版本的 3 个文件，并在每次请求时从状态读取，因此 `fleet sign` 或 `fleet sync` 更改版本后无需重启。没有已接受的名册或端口被占用时，以退出码 1 结束。运行期间在本节点上执行 `fleet leave` 时，它会在下一个请求时（没有请求时约 30 秒内）发现，正在处理的请求最多有 5 秒完成，然后以退出码 1 结束。如果按下文设置了常驻运行，除非还会再次加入机群，离开后请按下面每个示例之后的步骤删除该设置。

在其他节点上使用输出的 URL。要定期运行，只需替换上面示例中的 URL。

```sh
ssh-keyflow fleet sync http://192.0.2.10:7423/
```

- **防火墙**：在提供名册的节点上允许入站 TCP 7423。Linux（ufw）运行 `sudo ufw allow 7423/tcp`；Windows 在管理员 PowerShell 中运行 `New-NetFirewallRule -DisplayName 'ssh-keyflow fleet serve' -Direction Inbound -Protocol TCP -LocalPort 7423 -Action Allow -Profile Private`。macOS 启用了应用程序防火墙时，首次监听会询问是否允许传入连接。
- **可被读取的内容**：这是明文 HTTP，能访问该端口的任何人都能读取名册中的节点名、地址和公钥。签名仍会拒绝被篡改的名册，但请只在可信网络中使用，不要暴露到互联网。
- **过旧的版本**：非管理节点提供的是它自己已接受的版本。提供名册的节点停止或落后时，`--max-age` 警告会显示出来。
- **仍为 HTTPS 的部分**：`fleet publish-url set` 的发布 URL 只接受 `https://`。在有发布 URL 的机群中，`fleet serve` 仍可作为把名册送到节点的额外途径使用。

应用不注册服务。要让它持续运行，设置以下之一：

- Linux（systemd 用户服务）：保存为 `~/.config/systemd/user/ssh-keyflow-serve.service`，用 `systemctl --user enable --now ssh-keyflow-serve` 启动。要在未登录时也保持运行，执行 `loginctl enable-linger`。

  ```ini
  [Unit]
  Description=SSH KeyFlow fleet serve

  [Service]
  ExecStart=/usr/local/bin/ssh-keyflow fleet serve
  Restart=on-failure

  [Install]
  WantedBy=default.target
  ```

  离开机群后，除非还会再次加入机群，用 `systemctl --user disable --now ssh-keyflow-serve` 停止它，然后删除 `~/.config/systemd/user/ssh-keyflow-serve.service`。

- macOS（launchd）：保存为 `~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist`，用 `launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist` 加载。

  ```xml
  <?xml version="1.0" encoding="UTF-8"?>
  <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
  <plist version="1.0">
  <dict>
    <key>Label</key><string>net.example.ssh-keyflow-serve</string>
    <key>ProgramArguments</key>
    <array>
      <string>/usr/local/bin/ssh-keyflow</string>
      <string>fleet</string><string>serve</string>
    </array>
    <key>RunAtLoad</key><true/>
    <key>KeepAlive</key><true/>
  </dict>
  </plist>
  ```

  离开机群后，除非还会再次加入机群，用 `launchctl bootout gui/$(id -u)/net.example.ssh-keyflow-serve` 停止它，然后删除 `~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist`。

- Windows（任务计划程序，PowerShell）：在登录时启动，并取消运行时间上限。

  ```powershell
  $action = New-ScheduledTaskAction -Execute (Get-Command ssh-keyflow).Source -Argument 'fleet serve'
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
  $settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero)
  Register-ScheduledTask -TaskName 'ssh-keyflow fleet serve' -Action $action -Trigger $trigger -Settings $settings
  ```

  离开机群后，除非还会再次加入机群，用 `Unregister-ScheduledTask -TaskName 'ssh-keyflow fleet serve' -Confirm:$false` 删除它。

## 7. 备份和轮换根密钥，移除节点（v0.13.0 起）

此步骤是 v0.13.0 起的第 5 阶段，v0.12.0 及更早版本中没有。以下签名命令在管理节点上运行，与 `fleet sign` 一样要求输入 `yes` 和密码短语。`--dry-run` 只显示计划。签名后的版本照常用 `fleet export` 分发，各节点用 `fleet accept` 或 `fleet sync` 接受。

> **升级前先备份**：节点一旦接受了含有两个或更多根的名册（模式 2），v0.12.0 就无法读取它的 `state.json`。升级管理节点前，请把 `~/.ssh/ssh-keyflow/state.json` 复制到其他位置；回退到 v0.12.0 需要这份副本。只要机群只有一个根，名册和各节点的状态都仍可被 v0.12.0 节点读取。添加备用根之前，请先升级所有节点。

### 添加备用根密钥

登记一个离线的备用根密钥，以便失去管理节点后仍能为名册签名。在管理节点以外的机器上创建受密码短语保护的密钥：

```sh
ssh-keygen -t ed25519 -f ./fleet-backup
```

只把 `fleet-backup.pub` 复制到管理节点并添加。只读取公钥，私钥文件会被拒绝。

```sh
ssh-keyflow fleet root add ./fleet-backup.pub
```

输入 `yes` 之前，请把显示的指纹与创建该密钥的机器上 `ssh-keygen -lf fleet-backup.pub` 的结果核对。接受此版本的节点会固定这两个根（可用 `fleet show` 确认）。请离线保存私钥 `fleet-backup`。一个机群最多有 8 个根。

### 轮换根密钥

没有专用命令，按添加、切换、退役的顺序进行。

1. 创建新的根密钥（与上面一样使用 `ssh-keygen -t ed25519`），在管理节点上运行 `ssh-keyflow fleet root add ./new-root.pub`，并把该版本送达所有节点。
2. 在持有新私钥的节点上运行 `ssh-keyflow fleet root use ./new-root`。它会确认 `./new-root.pub` 是已固定的根且私钥有密码短语，在 `yes` 之后把它设为签名密钥。密钥就地使用、不会复制，因此签名时也要把它放在该路径。此时不会签名。
3. 用新根签署一个版本（例如 `fleet sign`），确认所有节点都已接受。
4. 用 `ssh-keyflow fleet root retire SHA256:…` 退役旧根，指纹使用 `fleet show` 显示的形式。正在用于签名的根不能退役。只剩签名根时，名册回到模式 1。

### 失去管理节点时

让另一台固定了备用根的节点成为新的管理节点。该节点需要有通过 `node set`（步骤 1）设置的节点描述。

```sh
ssh-keyflow fleet root use /media/offline/fleet-backup
ssh-keyflow fleet remove old-admin
ssh-keyflow fleet root retire SHA256:…
```

`fleet root use` 之后，该节点成为管理节点：`fleet sign`、`fleet add`、`fleet remove` 和 `fleet root` 会要求备用密钥的密码短语并签名。在 v0.14.0 及更早版本中，该节点上不再能运行 `fleet sync`，如果为它设置过定期同步，请删除（v0.15.0 起可以运行）。用 `fleet remove` 移除失去的管理节点，用 `fleet root retire` 退役它的根，然后把导出的 3 个文件放到同一个 HTTPS 位置。

### 移除节点

```sh
ssh-keyflow fleet remove laptop
```

用名称或节点 ID 指定。管理节点不能移除自身。各节点接受此版本并运行 `fleet apply` 后，该节点的密钥和主机条目会被删除。被移除的节点本身不做更改；如需同时清理它的文件，请在该节点上运行 `fleet apply --remove`。重新加入请使用 `fleet add`（步骤 3）。

### 节点错过了含新根的版本时

没有接受添加新根的版本、却收到由该根签名的版本的节点，会拒绝它并提示 `fleet accept --repin <dir>`。`fleet sync` 也不会接受它。复制管理节点的 `fleet export` 输出，把显示的指纹与管理节点上的 `fleet show` 核对后输入 `yes`。

```sh
ssh-keyflow fleet accept --repin ./roster
```

## 8. 离开机群（v0.14.0 起）

此步骤是 v0.14.0 加入的功能，v0.13.0 及更早版本中没有。它从本节点的状态中删除机群，使该节点可以为另一个机群运行 `fleet init` 或 `fleet join`。如果误运行了 `fleet init`，请按照[故障排除](troubleshooting.md#误运行了-fleet-initv0140-起)操作。

在运行过 `fleet apply` 的节点上，请先删除它写入的内容。`fleet leave` 不写入 SSH 文件，这些内容仍在时会拒绝并提示 `fleet apply --remove`。

```sh
ssh-keyflow fleet apply --remove
ssh-keyflow fleet leave --dry-run
ssh-keyflow fleet leave
```

确认计划后输入 `yes`。

- 只从状态中删除机群（已固定的根、已接受的名册、根密钥的记录）。密钥、节点描述和未完成的创建会保留。
- 在管理节点上，`~/.ssh/ssh-keyflow/fleet/` 中的根密钥文件会被移到 `fleet/left-<机群 ID>-<UTC 时间>/`，并显示该路径。文件不会被删除。`fleet/` 以外的密钥（例如交给 `fleet root use` 的密钥）不会移动，会显示其路径，请自行妥善保管。
- 有其他节点、且没有其他可签名的根的机群的管理节点会被拒绝，因为它离开后没有人能再为该机群签名。请先添加备用根（步骤 7）并在另一节点上运行 `fleet root use`，或者添加 `--abandon-fleet` 放弃该机群。
- 离开不会改变名册，也不会通知其他节点。在有其他节点的机群中，请按计划所示，在管理节点（如果本节点曾是管理节点，则在仍能签名的节点）上运行 `fleet remove <本节点名称>`。
- 在 Windows 上，未提升权限的 Administrators 组账户会附注未检查 `administrators_authorized_keys` 并继续。如果曾应用到该文件，请先在以管理员身份运行的终端中运行 `fleet apply --remove`。

## 9. 从多个管理节点批准（v0.15.0 起）

此步骤适用于 v0.15.0 及更高版本，v0.14.0 及更早版本中没有。它让选定的多台机器（共同管理节点）也能签名，例如用 `fleet approve`。每个管理节点在签名前获取已发布的名册，并在其他管理节点签署的版本之上签名。

> **先升级所有节点**：v0.14.0 及更早版本的节点会以 `upgrade SSH KeyFlow` 拒绝带发布 URL 的名册（模式 3）。请先把所有节点升级到包含此功能的版本，再运行 `fleet publish-url set`。回退到 v0.14.0 或更早版本需要升级前复制的 `~/.ssh/ssh-keyflow/state.json`。

### 设置共同管理节点

在要成为共同管理节点的机器上，创建受密码短语保护的密钥。该机器需要步骤 1 中 `node set` 设置的节点描述，并且必须已接受名册。

```sh
ssh-keygen -t ed25519 -f ~/.ssh/ssh-keyflow/fleet/co-admin
```

把 `co-admin.pub` 复制到管理节点，并添加为根。

```sh
ssh-keyflow fleet root add ./co-admin.pub
```

共同管理节点接受该版本后，在共同管理节点上把它设为签名密钥。

```sh
ssh-keyflow fleet root use ~/.ssh/ssh-keyflow/fleet/co-admin
```

### 设置发布 URL

与步骤 6 相同，确定存放名册的 HTTPS 位置，并在管理节点上设置。

```sh
ssh-keyflow fleet publish-url set https://keys.example.net/fleet/
```

从该版本起，名册为模式 3 并带有发布 URL；`fleet show` 在 Fleet 一节中显示它。此后，每个管理节点都要先用 `fleet export` 把签署的版本放到该位置，再进行下一次签名。各节点的 `fleet sync` 也使用同一个 URL。

### 通过 Git 发布

如果该位置由 Git 提供（例如 GitHub Pages），push 被拒绝就是天然的互斥：另一个管理节点先 push 后，你的 push 在 pull 之前会被拒绝。请在仓库的 `.gitattributes` 中写入 `* -text`，不让换行被转换。

```sh
ssh-keyflow fleet approve
ssh-keyflow fleet export --out ./roster-out
cp ./roster-out/* ~/fleet-publish/
git -C ~/fleet-publish add roster.json roster.json.sig fleet-root.pub
git -C ~/fleet-publish commit -m "Publish the fleet roster"
git -C ~/fleet-publish push
```

`--out` 必须是空目录，因此先导出再复制到仓库。如果 push 被拒绝，说明另一个管理节点先发布了；请转到下面的“机群分叉时”。

### 签名前的获取

在有发布 URL 的机群中，管理节点上的 `fleet sign`、`fleet add`、`fleet remove`、`fleet approve`、`fleet root add`、`fleet root retire` 和 `fleet publish-url set` 会先获取已发布的名册，`--dry-run` 也会获取。

- 如果已发布的版本是其他管理节点的新版本，先接受它，在计划中显示其变更，然后在其上签署新版本。
- 如果已发布的版本就是已接受的版本，直接签名。
- 如果已发布的版本较旧，说明本节点有未发布的版本。签名会继续，但请用 `fleet export` 发布它。如果已发布的版本是另一个管理节点从其他版本发布的，为避免丢失其变更，签名会被拒绝（v0.16.0 起；v0.15.0 只显示通知或警告）。应用会在与状态相同位置的 `fleet-chain.json` 中记录最新的 32 个已接受版本，无论有多少未发布的版本，都沿此记录进行比较。如果已发布的版本落后一个版本，先发布本节点的版本后，另一个管理节点可以用 `fleet accept --supersede` 确认丢失的变更并重做。如果落后两个或更多版本，请查看错误中列出的两个版本中不同的节点，发布本节点的版本后，用 `fleet add` 或 `fleet remove` 重做另一个管理节点的变更。无法沿记录回溯时（未发布的版本超过 32 个、删除了记录等），已发布版本无法比较，只会显示警告，那个管理节点的变更可能会丢失。通过 Git 发布时 push 会被拒绝，因此可以发现；直接通过 HTTPS 发布时，请每次签名后都发布。
- 如果获取失败，命令拒绝且不做任何更改。要在无法访问发布位置的地方签名，请加上 `--offline`。它跳过获取，因此如果其他管理节点已发布了新版本，机群会分叉。

管理节点上现在也可以使用 `fleet sync`。在签名之后、发布之前，该管理节点上的定期 `fleet sync` 会因已发布的版本较旧而失败；发布之后就会成功。

### 机群分叉时

两个管理节点从同一版本签名时，机群会分叉。接受了先发布版本的节点会以 `the fleet forked; rejected` 拒绝另一个版本，并提示 `fleet accept --supersede <dir>`。签名前的获取发现分叉时，也同样拒绝。

保留已发布的版本，在未能发布的管理节点上替换自己的版本。只把发布位置的 `roster.json`、`roster.json.sig` 和 `fleet-root.pub` 下载到一个空目录，然后替换。

```sh
ssh-keyflow fleet accept --supersede ./published
```

在管理节点上，计划会列出会丢失的节点变更（只在本节点版本中的节点、只在已发布版本中的节点、两者不同的节点）。确认后输入 `yes`，然后用 `fleet add` 或 `fleet remove` 重做本节点的变更并发布。接受了未发布版本的其他节点也用 `--supersede` 接受已发布的版本。`fleet sync` 从不替换。

## 拒绝与警告

以下情况下，`fleet accept` 不做任何更改，并以退出码 1 结束。

- 根与已固定的根不同、签名不一致、`roster.json` 被修改
- 版本低于已接受的版本、版本相同但内容不同的名册、其他机群的名册
- 目录中有这 3 个文件以外的文件、名册不是规范形式

再次接受同一名册不会做任何更改。名册比 `--max-age`（默认 30 天）更旧，或创建时间超前 5 分钟以上时，会在标准错误中警告并继续处理。在管理节点上运行 `fleet sign` 会更新创建时间。

准确的规则、JSON 和状态格式请参阅[应用契约（中文概要）](../reference/application-contract.md#机群同步第-1-阶段v0120-起)，以及作为正本的[应用契约的机群同步第 1 阶段一节](../../application-contract.md#フリート同期フェーズ1v0120以降)（日语）。应用的规则见[机群同步第 2 阶段](../reference/application-contract.md#机群同步第-2-阶段v0130-起)，加入的规则见[第 3 阶段](../reference/application-contract.md#机群同步第-3-阶段v0130-起)，同步的规则见[第 4 阶段](../reference/application-contract.md#机群同步第-4-阶段v0130-起)，根密钥和移除节点的规则见[第 5 阶段](../reference/application-contract.md#机群同步第-5-阶段v0130-起)，离开机群的规则见[离开机群](../reference/application-contract.md#离开机群v0140-起)，多个管理节点的规则见[共同管理节点](../reference/application-contract.md#共同管理节点v0150-起)。
