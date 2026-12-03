# フリートの名簿を作成・受け入れる

[简体中文](../zh-CN/guides/fleet.md) · [English](../en/guides/fleet.md) · 日本語

[ドキュメント一覧](../README.md)

> このページはv0.12.0で加わったフリート同期フェーズ1を説明します。v0.11.0以前の版にはありません。手順5（フェーズ2）、合言葉による参加（フェーズ3）、手順6（フェーズ4）、手順7（フェーズ5）はv0.13.0で加わり、v0.12.0以前の版にはありません。手順8（フリートを離れる）はv0.14.0で加わり、v0.13.0以前の版にはありません。手順9（複数の管理ノード）はv0.15.0で加わり、v0.14.0以前の版にはありません。

フリートは、同じフリートルート鍵を信頼の起点として固定した、自分の端末（ノード）の集まりです。管理ノードが名簿（ノードと公開鍵の一覧）に署名し、ほかのノードはファイルで受け取った名簿を、固定したルート公開鍵で検証してから受け入れます。フェーズ1は名簿を作って配るところまでで、`authorized_keys`・known_hosts・SSH configは書き込みません。それらへの適用は手順5の `fleet apply` が行います。用語は[用語集](../../GLOSSARY.md)を参照してください。

## 前提

- 署名と検証にはOpenSSH 8.4以上が必要です。PATH上の最初の `ssh-keygen` を使い、同じディレクトリの `ssh -V` で版を確認します。`fleet init --dry-run` などの `--dry-run` で、使われる `ssh-keygen` のパスと版を確認できます。
- 状態を変更するコマンドは、計画を表示してから実端末で `yes` を求めます。`--dry-run` を付けると計画だけを表示し、何も変更しません。
- v0.12.0以降で初めて状態を変更すると（フリートのコマンドに限らず、鍵の作成なども含みます）、v0.11.0の `state.json`（スキーマv3）は `state.v3-<UTC時刻>.json` へ保管されてからv4で保存されます。v0.11.0以前はv4を読めません。事前に[データ・移行・復旧](data-and-recovery.md)を確認してください。

## 1. 各端末でノード記述を設定する

接続元（`client`）はSSHで接続する側、接続先（`remote`）は接続される側です。接続元には管理対象の鍵が必要です（`keys create` または `keys import`）。

```sh
# 接続元だけのノード
ssh-keyflow node set --name laptop --roles client --key laptop

# 接続元と接続先を兼ねるノード
ssh-keyflow node set --name desk --roles client,remote --key desk --addresses desk.lan,192.0.2.10
ssh-keyflow node show
```

接続先のホスト公開鍵は `sshd_config` の `HostKey` 行（既定はUnixで `/etc/ssh/sshd_config`、Windowsで `%ProgramData%\ssh\sshd_config`）から読みます。別の場所なら `--sshd-config` を指定します。ポートが22以外なら `--port`、共通のログインアカウントと違う場合は `--login-account` を指定します。リスト値はカンマ区切りの1つの値で指定します。

### 既存のノード記述を変更する（v0.17.0以降）

`node set` は記述全体を置き換えるため、省略した値は消えます。v0.17.0以降では、`node update` で指定したフィールドだけを変更し、名前・鍵などほかのフィールドとノードIDを保持できます。

```sh
# 接続元だけのノードに接続先の役割を加える
ssh-keyflow node update --roles client,remote --addresses laptop.lan --dry-run
ssh-keyflow node update --roles client,remote --addresses laptop.lan

# ログインアカウントを設定する／共通のアカウントへ戻す
ssh-keyflow node update --login-account deploy
ssh-keyflow node update --login-account ""
```

`--roles` と `--addresses` は指定すると全体を置き換えます。`--key` は、保存した接続元鍵が複数あっても、全体を指定した1つに置き換えます。省略すると、保存した鍵をすべて保持します。使えない鍵があると保存せずに失敗するので、その鍵のファイルを元に戻すか、ほかに使える管理対象の鍵を `--key` で指定してください。役割を外すと、その役割のフィールドも外れます。`--sshd-config ""` は既定の `sshd_config` へ、`--port 22` は既定のポートへ戻します。計画は変わるフィールドを `旧 -> 新` で示し（鍵は `old` と `new` に分けて1行に1つ）、何も変わらなければ確認せずに終わります。名簿は自動では変わりません。保存後の出力が、ノードの種類に応じた手順を案内します。管理ノードでは `fleet sign` で署名し、手順4か手順6（`fleet sync`）で新しい版を配布して、各ノードで `fleet apply` を実行します。ほかのノードでは、下の「3〜4の代わりに: 合言葉で参加する」のとおり、管理ノードで `fleet approve`、このノードで `fleet join <管理ノード>` を実行して変更を送ります（両ノードともv0.17.0以降）。または手順3のとおり `node export` のディレクトリを管理ノードへコピーして `fleet add` を実行し、新しい版を配布します。ほかのノードには、受け入れて `fleet apply` を実行した後に反映されます。フリートに参加していなければ案内は出ません。

## 2. 管理ノードでフリートを作成する

名簿に署名する端末を1台選びます。

```sh
ssh-keyflow fleet init --login-account user --dry-run
ssh-keyflow fleet init --login-account user
```

`--login-account` は全接続先で使う共通のログインアカウントです。フリートルート鍵は `~/.ssh/ssh-keyflow/fleet/root_ed25519` に作られ、`ssh-keygen` がパスフレーズを直接求めます。空のパスフレーズは使えません。この鍵は再作成できないため、`~/.ssh/ssh-keyflow/` ごとアクセス制限された場所へ保管してください。

署名だけが失敗した場合は、同じコマンドを再実行すると作成済みの鍵で版1に署名します。管理ノード自身のノード記述を変えたら `fleet sign` で次の版に署名します。

## 3. ほかのノードを名簿に加える

追加する端末でノード記述ファイルを書き出し、管理ノードへコピーします。

```sh
ssh-keyflow node export --out ./desk-node
```

管理ノードで追加し、次の版に署名します。

```sh
ssh-keyflow fleet add ./desk-node
```

表示された名前・役割・指紋を、追加する端末の `node show` と照合してから `yes` と入力してください。同じノードを再度追加すると置換になり、計画は変わる項目を `旧 -> 新` の形で示します（鍵は `old` と `new` に分けて1行に1つ）。

## 4. 名簿を配って受け入れる

管理ノードで名簿を書き出し、受け入れる端末へコピーします。

```sh
ssh-keyflow fleet export --out ./roster
```

`roster.json`・`roster.json.sig`・`fleet-root.pub` の3ファイルができます。`--out` は存在しないか空のディレクトリにしてください。受け入れる端末で次を実行します。

```sh
ssh-keyflow fleet accept ./roster --dry-run
ssh-keyflow fleet accept ./roster
ssh-keyflow fleet show
```

初回はルート公開鍵の指紋とフリートIDが表示されます。管理ノードの `fleet show` と一致することを確認してから `yes` と入力してください。この操作でルートが固定され、以後は固定したルートの署名だけを受け入れます。

`fleet show` は自分の行を `*` で示し、「SSH aliases on this node (after fleet apply)」の節に、手順5の `fleet apply` の後にこの端末から使える `ssh <名前>` と接続先を一覧します。remote 役割のノードだけが接続先になります。一覧が空のときは、その理由も表示します。

`roster.json` は署名されたバイト列のまま扱います。Gitの改行変換やエディタで変更すると、正規形でない名簿として拒否されます。

## 3〜4の代わりに: 合言葉で参加する（v0.13.0以降）

この手順はv0.13.0以降のフェーズ3で、v0.12.0以前の版にはありません。手順3と4のファイルのコピーを、同じネットワーク上での1回の接続に置き換えます。新しい端末で手順1の `node set` を済ませてから、管理ノードで次を実行します。

```sh
ssh-keyflow fleet approve
```

待ち受けるポート（既定7422）、このマシンのアドレス、`4821-9067-3315` のような12桁の合言葉が表示されます。ファイアウォールでこのポートへの接続を許可してください。新しい端末で、表示されたアドレスを指定して実行し、合言葉を入力します。

```sh
ssh-keyflow fleet join 192.0.2.10
```

管理ノードには `fleet add` と同じ計画が表示されます。名前・役割・指紋を新しい端末の `node show` と照合してから `yes` とパスフレーズを入力してください。続いて新しい端末にルート公開鍵の指紋とフリートIDが表示されるので、管理ノードの `fleet show` と照合してから `yes` と入力します。

- 合言葉は1回の接続にだけ使えます。誤って入力した場合や時間切れ（既定10分、`--timeout`）の場合は、`fleet approve` を実行し直して新しい合言葉を使ってください。合言葉を知らない相手が接続しても、その1回で終わります。
- 合言葉は引数で渡さず、端末で入力します。シェルの履歴に残りません。
- すでにフリートを固定した端末で `fleet join` を実行すると、名簿の自分の項目を更新します（v0.17.0以降。v0.16.0以前では参加できないため、手順3と4で更新します）。手順1の `node update`（または `node set`）で役割・アドレス・ログインアカウント・鍵を変えた後、管理ノードで `fleet approve`、この端末で `fleet join <管理ノードのアドレス>` を実行します。管理ノードの計画は変わる項目を `旧 -> 新` の形（鍵は `old` と `new` に分けて1行に1つ）で示すので、照合してから `yes` とパスフレーズを入力します。この端末は固定したルートのまま新しい版を受け入れ、ルートの確認は求めません。続けて手順5の `fleet apply` を実行してください。
  - 更新にはこの端末と管理ノードの両方でv0.17.0以降が必要です。v0.16.0以前の管理ノードは要求を読めずに終了し、何も変わりません。初めての参加はv0.16.0以前の管理ノードでも使えます。
  - 別のフリートを固定した端末は、管理ノードで拒否されます。そのフリートへ移るには、先に手順8の `fleet leave` を実行します。
  - 管理ノード・共同管理ノード自身の項目は `fleet join` ではなく `fleet sign` で更新します。
  - 公開先URLのあるフリート（手順9）では、`fleet approve` の後に `fleet export` で公開してください。

## 5. 名簿をSSHファイルへ適用する（v0.13.0以降）

この手順はv0.13.0以降のフェーズ2で、v0.12.0以前の版にはありません。名簿を受け入れた各ノードで実行します。

```sh
ssh-keyflow fleet apply --dry-run
ssh-keyflow fleet apply
```

名簿にあるこのノードの役割に従って書き込みます。

- 接続先（`remote`）: ログインアカウントの `~/.ssh/authorized_keys` に、ほかの接続元の鍵を並べた管理ブロック（`# BEGIN ssh-keyflow fleet …` から `# END …` まで）を書きます。ブロックの外の行は変えません。ログインアカウントとして実行してください。
- 接続元（`client`）: `~/.ssh/ssh-keyflow/fleet_known_hosts` と `fleet_config` を書き、`~/.ssh/config` の先頭に印付きのInclude 2行を加えます。その後は `ssh <ノード名>` で、固定したホスト鍵を使って接続できます。

差分を確認してから `yes` と入力してください。書き換えたファイルの前の内容は `<ファイル>.ssh-keyflow.bak` に残ります。名簿の新しい版を受け入れたら、もう一度 `fleet apply` を実行します。変更がなければ何も尋ねません。

- 管理ブロックの外に鍵が1つもない `authorized_keys` には書きません。ブロックに不具合があってもログインできるよう、先に予備の鍵（break-glass）を手で置いてください。承知の上で書く場合は `--no-break-glass` を付けます。
- WindowsでAdministratorsグループのアカウントは、sshdが `%ProgramData%\ssh\administrators_authorized_keys` を読みます。管理者として実行した端末から適用してください。
- 管理ブロックや専用ファイルを手で編集した場合は拒否します。名簿の内容で置き換えるときは `--overwrite-edited` を付けます。
- `ssh-keyflow fleet apply --remove` は、`fleet apply` が書いたブロック・ファイル・Includeを削除します。

## 6. 名簿を定期的に同期する（v0.13.0以降）

この手順はv0.13.0以降のフェーズ4で、v0.12.0以前の版にはありません。手順4のファイルのコピーを、HTTPSでの定期的な取得に置き換えます。名簿を一度受け入れた（手順4か合言葉での参加を済ませた）ノードで使えます。

管理ノードで名簿に署名するたびに、書き出した3ファイルをHTTPSで配信される場所（S3、GitHub Pages、Webサーバーなど）へ置きます。

```sh
ssh-keyflow fleet export --out ./fleet-publish
```

ファイルはバイト列のまま置いてください。Gitで配る場合は `.gitattributes` に `* -text` を書き、改行を変換させないでください。名簿は署名されているため配信する場所を信頼する必要はありませんが、ノード名・アドレス・公開鍵は読まれます。

各ノードで、ディレクトリのURLを指定して実行します。

```sh
ssh-keyflow fleet sync https://keys.example.net/fleet/
```

新しい版があれば、`fleet accept` と同じ検証の後に確認なしで受け入れます。SSHファイルは書かないため、その後 `fleet apply` で差分を確認して適用してください。変更がなければ何もしません。定期的に実行するには、次のどれかを設定します。スケジューラーはシェルの `PATH` を引き継がないことがあるため、`ssh-keyflow` は絶対パスで指定し、`ssh-keygen` が見つかる `PATH` を設定してください。Windowsでは `Get-Command` で絶対パスを求めます。

- Linux（cron、`crontab -e`）:

  ```sh
  17 * * * * PATH=/usr/local/bin:/usr/bin:/bin /usr/local/bin/ssh-keyflow fleet sync https://keys.example.net/fleet/
  ```

- macOS（launchd）: `~/Library/LaunchAgents/net.example.ssh-keyflow-sync.plist` に保存し、`launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/net.example.ssh-keyflow-sync.plist` で読み込みます。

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

- Windows（タスクスケジューラー、PowerShell）:

  ```powershell
  $action = New-ScheduledTaskAction -Execute (Get-Command ssh-keyflow).Source -Argument 'fleet sync https://keys.example.net/fleet/'
  $trigger = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Hours 1)
  Register-ScheduledTask -TaskName 'ssh-keyflow fleet sync' -Action $action -Trigger $trigger
  ```

名簿の更新が届くまでの遅れは、最大でこの間隔です。取得の失敗や拒否は終了コード1になり、何も保存しません。名簿が `--max-age`（既定30日）より古い場合は、配信が止まっている可能性があるため標準エラーに警告します。

### LAN内のノードから取得する（v0.17.0以降）

v0.17.0以降は、HTTPSの配信場所を用意する代わりに、名簿を受け入れたノード（管理ノードでなくてもかまいません）が同じネットワークのノードへ直接配信できます。配信するノードで実行します。

```sh
ssh-keyflow fleet serve
```

すべてのインターフェースのTCPポート7423で待ち受け、`fleet sync` に渡すURLをこのマシンのアドレスごとに表示します。`--listen 192.0.2.10:8080` のように待ち受けるアドレスとポートを変えられます。中断する（Ctrl+C）まで前面で動き、要求ごとに1行を標準エラーへ記録します。配信するのは受け入れ済みの版の3ファイルだけで、要求ごとに状態から読むため、`fleet sign` や `fleet sync` で版が変わっても再起動は要りません。名簿を受け入れていない場合や、ポートが使用中の場合は終了コード1で終わります。実行中にこのノードで `fleet leave` を実行した場合も、次の要求（要求がなければ約30秒以内）で気づき、実行中の要求を最大5秒待って終えてから終了コード1で終わります。常駐させている場合は、再びフリートに加わる予定がなければ、離れた後に下の各設定例の後にある手順で設定も削除してください。

ほかのノードでは、表示されたURLを使います。定期的な実行は上の設定例のURLを置き換えるだけです。

```sh
ssh-keyflow fleet sync http://192.0.2.10:7423/
```

- **ファイアウォール**：配信するノードで、受信のTCP 7423を許可します。Linux（ufw）は `sudo ufw allow 7423/tcp`、Windowsは管理者のPowerShellで `New-NetFirewallRule -DisplayName 'ssh-keyflow fleet serve' -Direction Inbound -Protocol TCP -LocalPort 7423 -Action Allow -Profile Private` を実行します。macOSでアプリケーションファイアウォールが有効なら、初回の待ち受けで受信を許可するか尋ねられます。
- **読めるもの**：平文のHTTPのため、ポートに届く相手は誰でも名簿のノード名・アドレス・公開鍵を読めます。署名があるため改ざんされた名簿は拒否されますが、信頼できるネットワークでだけ使い、インターネットへ公開しないでください。
- **古い版**：管理ノードでないノードが配信する版は、そのノードが受け入れた版です。配信するノードが止まったり遅れたりした場合は、`--max-age` の警告で分かります。
- **HTTPSのままのもの**：`fleet publish-url set` の公開先URLは `https://` だけです。公開先URLのあるフリートでも、`fleet serve` はノードへ届ける追加の経路として使えます。

アプリはサービスとして登録しません。常に動かすには、次のどれかを設定します。

- Linux（systemdのユーザーサービス）: `~/.config/systemd/user/ssh-keyflow-serve.service` に保存し、`systemctl --user enable --now ssh-keyflow-serve` で起動します。ログインしていない間も動かすには `loginctl enable-linger` を実行します。

  ```ini
  [Unit]
  Description=SSH KeyFlow fleet serve

  [Service]
  ExecStart=/usr/local/bin/ssh-keyflow fleet serve
  Restart=on-failure

  [Install]
  WantedBy=default.target
  ```

  フリートを離れ、再び加わる予定がなければ、`systemctl --user disable --now ssh-keyflow-serve` で止めてから `~/.config/systemd/user/ssh-keyflow-serve.service` を削除します。

- macOS（launchd）: `~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist` に保存し、`launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist` で読み込みます。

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

  フリートを離れ、再び加わる予定がなければ、`launchctl bootout gui/$(id -u)/net.example.ssh-keyflow-serve` で止めてから `~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist` を削除します。

- Windows（タスクスケジューラー、PowerShell）: ログオン時に起動し、実行時間の上限をなくします。

  ```powershell
  $action = New-ScheduledTaskAction -Execute (Get-Command ssh-keyflow).Source -Argument 'fleet serve'
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
  $settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero)
  Register-ScheduledTask -TaskName 'ssh-keyflow fleet serve' -Action $action -Trigger $trigger -Settings $settings
  ```

  フリートを離れ、再び加わる予定がなければ、`Unregister-ScheduledTask -TaskName 'ssh-keyflow fleet serve' -Confirm:$false` で削除します。

## 7. ルート鍵を予備・更新し、ノードを除く（v0.13.0以降）

この手順はv0.13.0以降のフェーズ5で、v0.12.0以前の版にはありません。以下の署名するコマンドは管理ノードで実行し、手順6の `fleet sync` と同じく `yes` とパスフレーズを求めます。`--dry-run` で計画だけを確認できます。署名した版は、これまでどおり `fleet export` で配り、各ノードが `fleet accept` か `fleet sync` で受け入れます。

> **戻す前に控える**: ルートが2つ以上ある名簿（スキーマ2）を一度受け入れたノードの `state.json` は、v0.12.0では読めません。管理ノードを更新する前に `~/.ssh/ssh-keyflow/state.json` を別の場所へ控えてください。v0.12.0へ戻すにはその控えが必要です。ルートが1つの間は、名簿もノードの状態もv0.12.0のノードで読めます。予備ルート鍵を加える前に、すべてのノードを更新してください。

### 予備ルート鍵を加える

管理ノードを失っても名簿に署名できるよう、オフラインの予備ルート鍵を登録します。管理ノードとは別のマシンで、パスフレーズ付きの鍵を作ります。

```sh
ssh-keygen -t ed25519 -f ./fleet-backup
```

`fleet-backup.pub` だけを管理ノードへコピーして加えます。公開鍵だけを読み、秘密鍵のファイルは拒否します。

```sh
ssh-keyflow fleet root add ./fleet-backup.pub
```

表示された指紋を、鍵を作ったマシンの `ssh-keygen -lf fleet-backup.pub` と照合してから `yes` と入力してください。この版を受け入れたノードは、両方のルートを固定します（`fleet show` で確認できます）。秘密鍵 `fleet-backup` はオフラインで保管してください。ルートは最大8つです。

### ルート鍵を更新する

専用のコマンドはなく、加える・切り替える・除くの順に行います。

1. 新しいルート鍵を作り（上と同じ `ssh-keygen -t ed25519`）、管理ノードで `ssh-keyflow fleet root add ./new-root.pub` を実行して、その版を全ノードへ届けます。
2. 新しい秘密鍵を持つノードで `ssh-keyflow fleet root use ./new-root` を実行します。`./new-root.pub` が固定したルートで、秘密鍵がパスフレーズ付きであることを確かめてから、`yes` の後にこの鍵を署名鍵にします。鍵はその場所のまま使い、コピーしないため、署名するときもそのパスに置いておきます。この時点では何も署名しません。
3. `fleet sign` などで新しいルートが署名した版を作り、全ノードが受け入れたことを確かめます。
4. `ssh-keyflow fleet root retire SHA256:…` で古いルートを除きます。指紋は `fleet show` に表示される形で指定します。署名に使っているルートは除けません。署名に使うルートだけが残ると、名簿はスキーマ1に戻ります。

### 管理ノードを失ったとき

予備ルート鍵を固定した別のノードを、新しい管理ノードにします。そのノードには手順1の `node set` によるノード記述が必要です。

```sh
ssh-keyflow fleet root use /media/offline/fleet-backup
ssh-keyflow fleet remove old-admin
ssh-keyflow fleet root retire SHA256:…
```

`fleet root use` の後、このノードは管理ノードになり、`fleet sign`・`fleet add`・`fleet remove`・`fleet root` で予備の鍵のパスフレーズを求めて署名します。v0.14.0以前では `fleet sync` は使えなくなるため、定期的な同期を設定していたら外してください（v0.15.0以降では使えます）。失った管理ノードは `fleet remove` で、そのルートは `fleet root retire` で除き、書き出した3ファイルを同じHTTPSの場所へ置きます。

### ノードを除く

```sh
ssh-keyflow fleet remove laptop
```

名前かノードIDで指定します。管理ノード自身は除けません。各ノードがこの版を受け入れて `fleet apply` を実行すると、そのノードの鍵とホストの項目が消えます。除いたノード自身は変更しないため、そのノードのファイルも片付けるときは、そこで `fleet apply --remove` を実行してください。再び加えるときは手順3の `fleet add` を使います。

### 新しいルートの版を受け取り損ねたとき

新しいルートを加えた版を受け入れずに、そのルートが署名した版を受け取ったノードは、`fleet accept --repin <dir>` を案内して拒否します。`fleet sync` もこの名簿を受け入れません。管理ノードの `fleet export` の出力をコピーし、表示された指紋を管理ノードの `fleet show` と照合してから `yes` と入力してください。

```sh
ssh-keyflow fleet accept --repin ./roster
```

## 8. フリートを離れる（v0.14.0以降）

この手順はv0.14.0で加わり、v0.13.0以前の版にはありません。このノードのフリートを状態から除き、別のフリートで `fleet init` または `fleet join` を実行できるようにします。誤って `fleet init` を実行した場合の手順は[トラブルシューティング](troubleshooting.md#誤って-fleet-init-を実行したv0140以降)にあります。

`fleet apply` を実行したノードでは、先に書いたものを削除します。`fleet leave` はSSHファイルを書かず、残っていれば `fleet apply --remove` を案内して拒否します。

```sh
ssh-keyflow fleet apply --remove
ssh-keyflow fleet leave --dry-run
ssh-keyflow fleet leave
```

計画を確認してから `yes` と入力してください。

- 状態から除くのはフリート（固定したルート、受け入れた名簿、ルート鍵の記録）だけです。鍵・ノード記述・未完了の作成は残ります。
- 管理ノードでは、`~/.ssh/ssh-keyflow/fleet/` のルート鍵ファイルを `fleet/left-<フリートID>-<UTC時刻>/` へ移し、そのパスを表示します。削除はしません。`fleet/` の外にある鍵（`fleet root use` で指定した鍵など）は移さずにパスを示すので、自分で保管してください。
- ほかのノードがある管理ノードで、ほかに署名できるルートがない場合は拒否します。離れると誰もこのフリートに署名できなくなるためです。先に手順7で予備ルート鍵を加えて別のノードで `fleet root use` を実行するか、フリートを放棄する場合は `--abandon-fleet` を付けます。
- 離れても名簿は変わらず、ほかのノードへは何も通知しません。ほかのノードがあるフリートでは、計画に表示されるとおり `fleet remove <このノードの名前>` を、管理ノード（このノードが管理ノードだった場合は、まだ署名できるノード）で実行してください。
- WindowsでAdministratorsグループのアカウントが昇格せずに実行すると、`administrators_authorized_keys` を調べなかったことを注記して続けます。そのファイルへ適用していた場合は、先に管理者として実行した端末で `fleet apply --remove` を実行してください。

## 9. 複数の管理ノードで承認する（v0.15.0以降）

この手順はv0.15.0以降の機能で、v0.14.0以前の版にはありません。決めた複数の端末（共同管理ノード）から `fleet approve` などで署名できるようにします。各管理ノードは署名の前に公開された名簿を取得し、ほかの管理ノードが署名した版の上に署名します。

> **先に全ノードを更新する**: 公開先URLを設定した名簿（スキーマ3）は、v0.14.0以前のノードが `upgrade SSH KeyFlow` として拒否します。この機能を含む版へすべてのノードを更新してから `fleet publish-url set` を実行してください。v0.14.0以前へ戻すには、更新の前に控えた `~/.ssh/ssh-keyflow/state.json` が必要です。

### 共同管理ノードを用意する

共同管理ノードにする端末で、パスフレーズ付きの鍵を作ります。この端末には手順1の `node set` によるノード記述が必要で、名簿を受け入れている必要があります。

```sh
ssh-keygen -t ed25519 -f ~/.ssh/ssh-keyflow/fleet/co-admin
```

`co-admin.pub` を管理ノードへコピーし、ルートとして加えます。

```sh
ssh-keyflow fleet root add ./co-admin.pub
```

その版を共同管理ノードが受け入れてから、共同管理ノードで署名鍵にします。

```sh
ssh-keyflow fleet root use ~/.ssh/ssh-keyflow/fleet/co-admin
```

### 公開先URLを設定する

手順6と同じく、名簿を置くHTTPSの場所を決め、管理ノードで設定します。

```sh
ssh-keyflow fleet publish-url set https://keys.example.net/fleet/
```

この版から名簿はスキーマ3になり、公開先URLを持ちます。`fleet show` はFleetの節に表示します。以後、どの管理ノードも、署名した版を `fleet export` でこの場所へ置いてから、次の署名をします。各ノードの `fleet sync` にも同じURLを使います。

### Gitで公開する

GitHub PagesなどGitから配信する場所なら、pushの拒否が自然な排他になります。もう一方の管理ノードが先にpushすると、pullするまで自分のpushは拒否されます。リポジトリには `.gitattributes` に `* -text` を書き、改行を変換させないでください。

```sh
ssh-keyflow fleet approve
ssh-keyflow fleet export --out ./roster-out
cp ./roster-out/* ~/fleet-publish/
git -C ~/fleet-publish add roster.json roster.json.sig fleet-root.pub
git -C ~/fleet-publish commit -m "Publish the fleet roster"
git -C ~/fleet-publish push
```

`--out` は空のディレクトリにする必要があるため、書き出してからリポジトリへコピーします。pushが拒否されたら、もう一方の管理ノードが先に公開しています。下の「分岐したとき」に進んでください。

### 署名の前の取得

公開先URLを持つフリートでは、管理ノードの `fleet sign`・`fleet add`・`fleet remove`・`fleet approve`・`fleet root add`・`fleet root retire`・`fleet publish-url set` は、まず公開された名簿を取得します。`--dry-run` でも取得します。

- 公開された版がほかの管理ノードの新しい版なら、先にそれを受け入れ、その変更を計画に示してから、その上に署名します。
- 公開された版が受け入れ済みの版と同じなら、そのまま署名します。
- 公開された版が古いなら、このノードに未公開の版があります。署名は続けますが、`fleet export` で公開してください。公開された版が、ほかの管理ノードが別の版から公開したものなら、その変更を失わないよう署名は拒否されます（v0.16.0以降。v0.15.0は通知か警告だけを示します）。アプリは受け入れた版を状態と同じ場所の `fleet-chain.json` に新しい順に32件記録し、未公開の版が何個あってもこれをたどって比べます。公開された版が1つ前なら、先にこのノードの版を公開すると、ほかの管理ノードは `fleet accept --supersede` で失われる変更を確かめてやり直せます。2つ以上前なら、エラーに示された2つの版で異なるノードを見て、このノードの版を公開してから、ほかの管理ノードの変更を `fleet add`・`fleet remove` でやり直してください。記録でたどれない（未公開の版が32を超える、記録を消したなど）ときは、比べられないため警告だけが出て、その変更は失われることがあります。Gitで公開すればpushが拒否されて気づけますが、HTTPSで直接公開する場合は署名のたびに公開してください。
- 取得できない場合は何も変更せず拒否します。公開先に届かない場所で署名するときは `--offline` を付けます。取得を省くため、ほかの管理ノードが新しい版を公開していると、フリートが分岐します。

管理ノードの `fleet sync` も使えるようになりました。署名してから公開するまでの間、その管理ノードの定期的な `fleet sync` は公開された版が古いため失敗しますが、公開すれば成功します。

### 分岐したとき

2台の管理ノードが同じ版から署名すると、フリートが分岐します。先に公開された版を受け入れたノードは、もう一方の版を `the fleet forked; rejected` として拒否し、`fleet accept --supersede <dir>` を案内します。署名前の取得で分岐を見つけた場合も、同じく拒否します。

公開されている版を残し、公開できなかった方の管理ノードで自分の版を置き換えます。公開先の `roster.json`・`roster.json.sig`・`fleet-root.pub` だけを空のディレクトリへダウンロードし、置き換えます。

```sh
ssh-keyflow fleet accept --supersede ./published
```

管理ノードでは、計画に失われるノードの変更（このノードの版だけにあるノード、公開された版だけにあるノード、両方で異なるノード）が表示されます。確認してから `yes` と入力し、このノードで行った変更を `fleet add` や `fleet remove` でやり直して、公開してください。公開されていない版を受け入れたほかのノードも、同じく `--supersede` で公開された版を受け入れます。`fleet sync` は置き換えません。

## 拒否と警告

次の場合、`fleet accept` は何も変更せず終了コード1で終了します。

- 固定したルートと異なるルート、署名の不一致、変更された `roster.json`
- 受け入れ済みより低い版、同じ版で内容が異なる名簿、別のフリートの名簿
- 3ファイル以外のファイルがあるディレクトリ、正規形でない名簿

同じ名簿を再び受け入れても何も変更しません。名簿が `--max-age`（既定30日）より古い場合や作成時刻が5分を超えて未来の場合は、標準エラーに警告して処理を続けます。管理ノードで `fleet sign` を実行すると作成時刻が更新されます。

正確な規則・JSON・状態の形式は[アプリケーション契約](../application-contract.md#フリート同期フェーズ1v0120以降)を、適用の規則は[フェーズ2の節](../application-contract.md#フリート同期フェーズ2v0130以降)を、参加の規則は[フェーズ3の節](../application-contract.md#フリート同期フェーズ3v0130以降)を、同期の規則は[フェーズ4の節](../application-contract.md#フリート同期フェーズ4v0130以降)を、ルート鍵とノードの除外の規則は[フェーズ5の節](../application-contract.md#フリート同期フェーズ5v0130以降)を、フリートを離れる規則は[フリートを離れる節](../application-contract.md#フリートを離れるv0140以降)を、複数の管理ノードの規則は[共同管理ノードの節](../application-contract.md#共同管理ノードv0150以降)を参照してください。
