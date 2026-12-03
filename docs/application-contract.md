# Application contract

[简体中文](zh-CN/reference/application-contract.md) · [English](en/reference/application-contract.md) · 日本語

## Source-hosted one-line installers

`install.sh` (POSIX sh on Linux/macOS) and `install.ps1` (Windows PowerShell 5.1
or PowerShell 7) are served separately from `main` through
`raw.githubusercontent.com/haoyan-dev/ssh-keyflow/main/`. They consume the existing
Portable release archives, including v0.2.0, without changing release assets.
The one-line entry points are `curl -fsSL <install.sh URL> | sh` and
`irm <install.ps1 URL> | iex`. Source delivery follows `main`; version selection
controls the Portable release downloaded by the installer.

The default repository is `haoyan-dev/ssh-keyflow`. `--repository` / `-Repository`
or `SSH_KEYFLOW_REPOSITORY` override it. Latest resolution requires a stable,
nondraft, nonprerelease version; explicit `--version` / `-Version` may select a
prerelease. OS/CPU selection supports the same six targets as Portable archives.
Download the archive and SHA256SUMS, require one matching checksum, and reject
unexpected members, links and nonregular archive entries before installation.
Both executable and `THIRD_PARTY_NOTICES.txt` are installed.

Default locations are `$HOME/.local/bin` and
`$env:LOCALAPPDATA/Programs/ssh-keyflow`. Both installers retain the v0.1.0
ownership formats and add notice ownership (`notices-hash` in the POSIX receipt
directory, `noticesHash` in Windows receipt JSON). An intact legacy receipt with
no notices upgrades directly. Unowned, changed, or missing owned files stop
installation/removal. A failed replacement or receipt write restores previous
executable, notices and ownership hashes.

PATH changes require terminal consent or explicit `--add-to-path` /
`-AddToPath`. Piped source is never read as an answer. Noninteractive execution
without consent leaves profiles unchanged and prints a full launch path and
manual PATH command. PowerShell also treats host refusal to prompt under
`-NonInteractive` as declined consent. PowerShell argument parsing and
installation run in a child scope, including under `Invoke-Expression`, to
preserve caller variables, strict mode and error preferences.
Profile changes use same-filesystem staging and atomic replacement, preserving
existing metadata and recovery copies until ownership is recorded. A PATH setup
failure restores the profile and the previous executable, notices and receipt.
PATH stanzas remain idempotent and byte-owned; uninstall removes only the exact,
unique owned stanza, executable, notices and receipt. Existing v0.1.0 stanzas
remain owned across upgrades. SSH keys, state, SSH configurations and remote
registrations are never modified. Application shutdown is required before
update/removal; PATH profile persistence takes effect in a new shell.

Isolated tests use loopback HTTP through `SSH_KEYFLOW_RELEASE_URL` and
`SSH_KEYFLOW_API_URL`. Normal defaults use HTTPS GitHub endpoints.

## Portable release

`scripts/package_release.py --version <tag> [--output <empty-directory>]` builds Windows/Linux/macOS amd64/arm64 with CGO disabled, VCS stamping disabled, trimpath and injected `main.version`. Existing nonempty output is refused. `--binaries <directory>` instead packages six prebuilt OS_ARCH binaries for artifact tests. Assets are staged before publication to the output directory.

The release contains exactly six archives and `SHA256SUMS` (seven assets), with no installer. Windows archives are zip; Linux/macOS archives are tar.gz. Each contains only its platform executable and `THIRD_PARTY_NOTICES.txt`. Unix executable mode is 0755, notice mode is 0644, tar uid/gid are zero. The manifest has six unique archive basenames with SHA256, two spaces, and LF. Notices retain dependency license/copyright text including platform-specific modules and Unicode data; collection evidence is in `docs/third-party-notices.md`.

Portable means freely placed executables. Storage remains `<Home>/.ssh/ssh-keyflow`; moving/replacing/removing the executable neither migrates data nor changes SSH keys, state, config, remote registrations, PATH, profiles or installer receipts. End users need OS OpenSSH, not Go. They exit the application before manual replacement/removal and retain the notice document when redistributing the binary.

Old v0.1.0 installers require one archive member and therefore reject the new archives. Use the new source-hosted installer for intact v0.1.0 installations. Manual binary replacement also invalidates the old ownership digest, so updates/removal may be rejected. The installation guide (`docs/guides/installation.md`) documents manual maintenance and optional manual cleanup of the exact owned PATH stanza; no automatic repair of changed receipts/profiles is added.

CI runs Go and Portable artifact tests on three OSes plus actual six-target crossbuilds. Release workflow uploads the seven staged assets after CI; implementation itself does not tag/push/publish. Fixture artifact tests and crossbuilds do not establish native runtime behavior on every target.

## 現行機能の範囲（v0.11.0以降）

SSH KeyFlowはこの端末のSSH鍵ペアの管理に絞ったCLIである。Ed25519鍵の作成、既存の鍵ペアの取り込み、中断した作成の再開、管理からの削除、一覧、コピー用の公開鍵表示を提供する。ADR 0007により、接続先（`hosts`）と関連付け、手動設定ガイド・スニペット・ssh-agentステップ、ホスト鍵の固定、端末UI、公開鍵のみの取り込みをv0.11.0で廃止した。意図的な非互換変更であり、v0.10.0以前のバイナリに遡って適用しない。配布・インストーラー・公開手順は維持する。

アプリはSSHプロセス、リモート認証・プローブ、リモート登録、スクリプト生成を行わない。`~/.ssh/config`、`~/.ssh/known_hosts`、Include、過去の専用configを読まず、編集・再生成・削除しない。v0.10.0以前が作った `<Home>/.ssh/ssh-keyflow/known_hosts`（ホスト鍵の固定ファイル）と、利用者がガイドから追記したSSH configの行も、そのまま残す。公開鍵を接続先へ配置するのは利用者の手動作業で、`keys public` の出力をコピーして使う。

v0.12.0で、ADR 0008のフリート同期フェーズ1（`node` / `fleet` コマンド、状態スキーマv4）を加えた。範囲と規則は[フリート同期フェーズ1](#フリート同期フェーズ1v0120以降)に記載し、v0.11.0以前の版には適用しない。フェーズ1もSSH接続・リモート登録を行わず、SSHファイルを書き込まない。

v0.13.0以降の[フリート同期フェーズ2](#フリート同期フェーズ2v0130以降)では、`fleet apply` が利用者の確認後に、`authorized_keys` の管理ブロック、`~/.ssh/ssh-keyflow/` の `fleet_known_hosts` と `fleet_config`、`~/.ssh/config` の印付きIncludeに限って書き込む。上記のSSHファイルを編集しない規則は、それ以外の行とファイルに引き続き適用する。

v0.13.0以降の[フリート同期フェーズ3](#フリート同期フェーズ3v0130以降)では、`fleet approve` が実行中だけTCPポートを開き、`fleet join` がそこへ接続して、合言葉で認証した通信で名簿を受け渡す。v0.13.0以降の[フリート同期フェーズ4](#フリート同期フェーズ4v0130以降)では、`fleet sync` が指定した `https://` のURLから名簿を取得する。これ以外にネットワーク接続はしない（v0.15.0以降の[共同管理ノード](#共同管理ノードv0150以降)では、署名前の取得が加わる）。

v0.13.0以降の[フリート同期フェーズ5](#フリート同期フェーズ5v0130以降)では、`fleet remove` がノードを除いた版に、`fleet root add` / `fleet root retire` がルートを加えた・除いた版に署名し、`fleet root use` が署名に使うルート鍵を切り替え、`fleet accept --repin` が固定していないルートの名簿を受け入れる。ネットワーク接続とSSHファイルの書き込みは増えない。

v0.14.0以降の[フリートを離れる](#フリートを離れるv0140以降)では、`fleet leave` がこのノードの状態からフリートを除き、ルート鍵ファイルを `fleet/left-<フリートID>-<UTC時刻>/` へ移す。ネットワーク接続とSSHファイルの書き込みは増えない。

v0.15.0以降の[共同管理ノード](#共同管理ノードv0150以降)では、名簿スキーマ3が公開先URL（`publish_url`）と前の版のSHA-256（`previous_sha256`）を持ち、`fleet publish-url set` が公開先URLを設定する。公開先URLを持つフリートでは、管理ノードの署名コマンドが署名の前に公開された版を `fleet sync` と同じ方法で取得し、`--offline` でこれを省ける。`fleet sync` は管理ノードでも使え、`fleet accept --supersede` が分岐した版を置き換える。SSHファイルの書き込みは増えない。

v0.17.0以降の[LAN内の配信](#lan内の配信v0170以降)では、`fleet serve` が実行中だけTCPポート（既定7423）を開いて受け入れ済みの名簿を平文HTTPで配信し、`fleet sync` が `http://` のURLからも取得する。SSHファイルの書き込みは増えない。

## CLI

`cli.Run(ctx, args, cli.Options{Home, Version, Input, Output, Error, Runner}) int` が入口となり、`cmd/ssh-keyflow` が終了コードを返す。Homeの解決は必要な操作まで遅延する。

| コマンド | 入力 |
| --- | --- |
| `keys list` | 任意の `--json`。管理対象の鍵と未完了のローカル作成を表示 |
| `keys public` | 必須 `--key`。公開鍵のアルゴリズムとblobを1行で表示し、ファイルのコメントは含めない |
| `keys create` | 必須 `--name`。Ed25519鍵ペアを作成 |
| `keys import` | 必須 `--name`、`--public`、`--private`。既存の鍵ペアを検証して管理対象にする。ファイルは移動しない |
| `keys remove` | 必須 `--key`。管理対象から外し、鍵ファイルを保持 |
| `resume` | 必須 `--id`。未完了のローカル作成だけを再開 |

v0.12.0以降の `node` / `fleet` コマンドは[フリート同期フェーズ1](#フリート同期フェーズ1v0120以降)を参照。`keys remove` は、ノード記述の接続元鍵に使われている鍵を実行失敗（1）として拒否し、先に `node set` で変更するよう案内する。

鍵は固定IDまたは一意の完全一致管理名で解決する。曖昧・不在の対象は拒否する。`hosts`、`tui`、`register`、`unregister`、`registrations list`、`keys delete`、`--public-only`、`--new-key`、`--auth`、`--identity`、`--configure` は提供せず、指定すると使用法エラーになる。

変更操作（create / import / remove / resume）はストレージ初期化・プロセス実行より前に実端末入力を要求し、共通の `app.Run` へ明示的なRequestと確認関数を渡す。前後の空白を除いた完全一致 `yes` のみ承認する。`ReadConfirmation` は1行を1バイトずつ読み、後続のネイティブパスフレーズ入力を先読みしない。秘密値や無条件承認のフラグは設けない。

終了コードは成功0、実行失敗・取消1、引数・使用法エラー2。曖昧・不在の対象も引数エラーで、stderrに該当コマンドのusageを出す。実行時診断にはusageを付けない。`--help` と `--version` はHome解決・依存コマンド確認・保存を行わない。版表示は `SSH KeyFlow <version>`。引数なしの起動は端末の種類にかかわらずヘルプを出して0で終了する。

list・公開鍵はリダイレクトでき、書き込み可能性やSSHコマンドのプローブを行わない。listの通常出力は、管理対象の鍵と未完了のローカル作成を人が読める一覧で示す。JSONは改行で終わる1オブジェクトで、`keys` と `creations` の2フィールドだけを持つ。配列はnullでなく空配列とし、要素のフィールド名は保存スキーマに一致する。要確認情報と移行の予告はstderrだけに出し、検証できた状態レコードは読み取り可能とする。不正な状態は1を返してJSONを出さず元ファイルを保持する。`keys public` は末尾に改行を付けたコピー用テキストをstdoutへ出す。出力失敗は実行失敗とする。

v0.17.0以降、テキスト出力は人が読むためのもので、スクリプトが頼れるのは `--json` の出力、終了コード、`--version` の出力、`keys public` の出力だけとする。そのほかのテキストの文言と配置はMINORリリースで変わることがあり、変更はリリースノートで示す。

## 共通バックエンド

`app.Request{Operation, Name, PublicPath, PrivatePath, Key, Resume}` のOperationは `create` / `import` / `remove` / `resume`。未知のOperationは引数エラーとする。`app.Run` は明示的なRequestを要求し、変更対象をロック下でも再解決・再検証する。`remove` は `ssh-keygen` を確認せず、欠損した鍵ファイルの管理情報も整理できる。

`app.Snapshot(Options)` は `View{State, Review}` を返し、保存領域の初期化・依存コマンドのプローブ・移行を行わない。Reviewには鍵ファイルの欠落・置換と、旧スキーマの状態を次の変更で移行する旨の予告を含める。`app.PublicKey(home, keyRef)` は対象鍵の指紋を再検査し、`<type> <base64>` を返す。

管理からの削除は実端末と完全一致 `yes` の確認後、鍵のレコードだけを状態から除く。鍵ファイル・SSH設定・接続先の公開鍵登録は変更せず、アクセス失効を意味しない。削除したレコードは保持しない。同じ鍵ペアは再取り込みで新しいIDとして管理できる。

## 保存スキーマと互換性

保存領域は `<Home>/.ssh/ssh-keyflow`。`state.json`、生成鍵用 `keys/`、更新式の `state.json.bak`、一時的な `state.lock`、旧スキーマから移行したときの `state.v<N>-<UTC時刻>.json`、公開先URLを持つフリートのチェーン記録 `fleet-chain.json`（[署名前の取得](#署名前の取得)、v0.16.0以降）を使う。状態がない場合は空状態を返すだけで、読み取り時にファイルを作成しない。

v0.11.0が書き込む唯一のスキーマはv3で、`version`、必須配列 `keys`、任意配列 `creations` だけを持つ。v0.12.0以降（フェーズ1）はv4だけを書き込む。v4はv3のフィールドに任意の `node` と `fleet` を加え、`version` は4とする（[状態スキーマv4](#状態スキーマv4)）。

| レコード | 保存フィールド |
| --- | --- |
| Key | `id`, `name`, `fingerprint`, `public_path`, `private_path`, `private_sha256`, `origin`, `created` なら `created_at`、`imported` なら `imported_at` |
| Creation | `id`, `key_id`, `name`, `private_path`, `public_path`, `created_at`, `stage`（`planned` / `pending`）, 任意の `private_sha256` / `fingerprint` |

鍵IDは固定のランダム `key-<128-bit hex>`、指紋はOpenSSH公開blobのSHA256形式、パスは絶対パス。インポートは `origin: imported` と非ゼロのUTC RFC3339Nano `imported_at`、作成は `origin: created` と `created_at` を保存する。秘密鍵ダイジェストはパスフレーズを求めず置換を検出するためのもので、秘密鍵の内容を保存しない。完了した作成は、鍵の追加と同じ保存で `creations` から除く。

v3の読み込みは厳格で、不正・後続付きJSON、重複・大文字小文字違いのフィールド、未知フィールド、未対応バージョン、`keys` の欠落、不正メタデータ、重複したID・指紋・パスを拒否し、自動復元・上書きしない。v4の読み込みも同じ規則に従う。

### v1 / v2からの移行

v1とv2（v0.10.0以前）は読み込み時にメモリ上でv3へ変換する。読み込みだけではファイルを変更しない。旧スキーマの読み込みも厳格で、未知フィールド、型の誤った配列、後続付きJSON、必須配列（`keys` / `hosts` / `registrations`）の欠落を拒否する。変換では秘密鍵パスを持つ鍵と未完了のローカル作成だけを引き継ぎ、次のものは引き継がない。

- 接続先・関連付け・アーカイブ済みの削除レコード（`hosts` / `associations` / `removed_keys` / `removed_hosts`）
- 旧登録・接続確認・設定・SSH config編集・オンボーディング・削除の記録と履歴（`registrations` / `history` / `configs` / `config_edits` / `onboardings` / `deleted_keys` / `deletions`）
- 公開鍵のみの鍵と、未完了の旧鍵削除がある鍵
- 鍵の `connection_check`、接続先の `config_key_id` などの旧フィールド

予告には、空でない記録の種類ごとの件数を挙げる。未完了のSSH config編集は対象パスを個別に挙げ、そのファイルを手動で確認するよう案内する。`keys list` は移行前にこの予告をstderrへ出す。変更コマンド（create / import / remove / resume）は、ロック取得後、確認プロンプトの前に同じ予告を表示するため、確認は移行も含めた承認になる。最初の成功した状態保存は、元の `state.json` のバイト列を同じディレクトリの新しい `state.v<N>-<UTC時刻>.json`（衝突時は数値suffix）へ排他的に書き出してから、`.bak` 更新とv3の保存を行う。アーカイブの作成に失敗した場合は状態を変更しない。前回の試行で同じバイト列のアーカイブが既にあれば、再試行はそれを再利用し、同一のアーカイブを増やさない。アーカイブは上書き・自動削除しないため、引き継がない記録もディスク上に残る。

旧バイナリはv3を読めない。ダウングレードする場合は、アプリを終了し、アーカイブを `state.json` として手動で戻す。移行後に作成・取り込みした鍵は戻した状態に含まれない。

## フリート同期フェーズ1（v0.12.0以降）

この節はv0.12.0以降に適用し、v0.11.0以前の版には含まれない。設計判断は[ADR 0008](adr/0008-signed-fleet-roster.md)。フェーズ1は、フリートルート鍵で署名した名簿をファイルとして別のノードへ渡し、受け取ったノードが固定したルート公開鍵で検証するところまでを扱う。`authorized_keys`・known_hosts・SSH configの書き込み、ネットワーク経由の参加・同期、失効、鍵の更新は含まない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `node set` | 必須 `--name`、`--roles`（`client` / `remote` の1つ以上をカンマ区切りの1値で）。接続元は必須 `--key`。接続先は必須 `--addresses`（カンマ区切りの1値）、任意 `--port`、`--login-account`、`--sshd-config`。任意 `--dry-run` | この端末のノード記述を作成・置換する。初回にノードIDを生成し、以後は保持する |
| `node update`（v0.17.0以降） | `node set` と同じフラグで、すべて任意。`--dry-run` 以外に1つ以上 | 既存のノード記述のうち、指定したフィールドだけを変更し、ほかのフィールドとノードIDを保持する。ノード記述を作成しない |
| `node show` | 任意 `--json` | この端末のノード記述と、管理ノードかどうかを表示 |
| `node export` | 必須 `--out <dir>` | ノード記述ファイル `node.json` を書き出す |
| `fleet init` | 必須 `--login-account`、任意 `--dry-run` | 管理ノード用。フリートルート鍵を作成・固定し、このノードだけを含む名簿の版1に署名する |
| `fleet sign` | 任意 `--dry-run` | 管理ノード用。この端末の現在のノード記述で次の版に署名する。変更がなくても `created_at` を更新する |
| `fleet add <dir>` | 任意 `--dry-run` | 管理ノード用。`<dir>/node.json` のノードを追加・置換し、次の版に署名する |
| `fleet show` | 任意 `--json`、`--max-age <日数>`（1〜36500、既定30） | 受け入れた名簿、固定したルートの指紋、版、経過日数を表示 |
| `fleet export` | 必須 `--out <dir>` | 受け入れた名簿・署名・ルート公開鍵の3ファイルを書き出す。管理ノード以外でも使え、パスフレーズを求めない |
| `fleet accept <dir>` | 任意 `--max-age <日数>`（既定30）、`--dry-run` | 名簿を検証し、確認後に受け入れる。初回はルート公開鍵を固定する |

リスト値のフラグ（`--roles`、`--addresses`）は1つのカンマ区切り値で指定し、繰り返すと使用法エラーとする。ノード名は小文字のDNSラベル1つ（63文字以下）、アカウント名は英数字・`.`・`_`・`-` の64文字以下、アドレスは小文字のDNS名か正規形のIPアドレス（ポート・角括弧なし、1〜16件、重複不可）。接続元の役割には `--key` が必須で、それ以外では指定できない。`--addresses`・`--port`・`--login-account`・`--sshd-config` は接続先の役割でだけ指定できる。`--port 22` は省略と同じに扱う。接続元鍵は作成・取り込みのどちらの管理対象の鍵でもよい。接続先のホスト公開鍵は `sshd_config`（既定はUnixで `/etc/ssh/sshd_config`、Windowsで `%ProgramData%\ssh\sshd_config`）の `HostKey` 行と Include から読み、`HostKey` 行がなければ既定のディレクトリ（`/etc/ssh` または `%ProgramData%\ssh`。`--sshd-config` の指定に関係しない）の `ssh_host_{rsa,ecdsa,ed25519}_key.pub` を読む。相対パスの Include も既定のディレクトリを基準とする。存在しない公開鍵は飛ばして計画に表示し、1つも読めなければ失敗する。秘密のホスト鍵は開かない。`--sshd-config` を指定した場合、そのファイルがなければ失敗する。

`node update`（v0.17.0以降）は、コマンドラインに現れたフラグだけを指定したものとして扱い、空の値と省略を区別する。保存したノード記述を要求に戻し（接続元鍵はすべて固定ID、既定の `sshd_config` のパスは既定として扱う）、指定したフラグで上書きしてから、`node set` と同じ規則で検査・計画する。リスト（`--roles`、`--addresses`）は指定すれば全体を置き換え、省略すれば保持する。追加・削除用のフラグはない。`--key` は、保存した接続元鍵が複数あっても、全体を指定した1つに置き換える。省略して `client` を保つ場合は、保存した鍵をすべて順序どおりに保持し（v0.17.0とv0.17.1は、IDが最小の1つ以外を外す）、1つでも使えなければ何も保存せず実行失敗（1）とする。外す鍵は検査しない。`--login-account ""` はフリート共通のアカウントへ、`--sshd-config ""` はプラットフォームの既定へ、`--port 22` は既定のポートへ戻す。役割を外すと、その役割のフィールドも外す（`client` なら接続元鍵、`remote` ならアドレス・ポート・ログインアカウント・`sshd_config` のパス・ホスト鍵）。結果の役割にない役割用のフラグを指定した場合（空の値を含む）は使用法エラーとする。`client` を加えるときに保存した鍵がなければ `--key` が、`remote` を加えるときは `--addresses` が必要で、ないと使用法エラーとしてそのフラグを示す。`--name`・`--roles`・`--key`・`--addresses` の空の値、範囲外の `--port`、`--dry-run` 以外のフラグがない場合も使用法エラーとする。ノード記述がなければ `node set` を案内して実行失敗（1）とし、ストレージを初期化しない。結果が接続先の役割を持つ間は、`node set` と同じく毎回 `sshd_config` からホスト鍵を読み直す。計画は変わる各フィールドの旧と新の値を示し（鍵は指紋）、何も変わらなければノード記述が変わらない旨を表示して、確認・実端末なしで0で終了する。保存した記述はノードIDを保ち、`updated_at` を更新する。状態スキーマはv4のまま。名簿は変わらないため、保存後にノードの種類に応じた手順を1つ案内する。管理ノードでは、`fleet sign` の後に新しい版を配布し（`fleet export` と `fleet accept`、または `fleet sync`）、各ノードで `fleet apply` を実行する手順。`fleet init` が未完了なら、`fleet init` を完了する手順だけ。フリートを固定した、管理ノード以外のノードでは、管理ノードでの `fleet approve` とこのノードでの `fleet join <管理ノード>`（両ノードともv0.17.0以降）、または `node export` の後にディレクトリを管理ノードへコピーして `fleet add` を実行し、新しい版を配布する手順。ほかのノードには、受け入れて `fleet apply` を実行した後に反映される。フリートのないノードでは案内しない。`node set` の動作、JSON、名簿の形式は変わらない。

### 端末・確認・終了コード

終了コードはv0.11.0と同じで、成功0、実行失敗・取消1、使用法エラー2。存在しない・読めない `<dir>`、上記のフラグ値の誤り、不在・曖昧な `--key`（`node set`、v0.17.0以降の `node update`）は使用法エラーとする。状態を変更するコマンド（`node set`、`node update`（v0.17.0以降）、`fleet init`、`fleet sign`、`fleet add`、`fleet accept`）は計画を表示してから実端末で完全一致 `yes` を求め、承認前には副作用を起こさない。`--dry-run` は確認以外の計画（`ssh-keygen` の版確認、`fleet accept` の署名検証と拒否の検査を含む）を行って結果を表示し、確認・書き込み・ストレージ初期化をしない。計画が成功すれば0、検査で拒否すれば1で終了する。実端末は不要。`fleet init`・`fleet sign`・`fleet add` は `ssh-keygen` のパスフレーズ入力のため、`node set` は確認のため、計画の前に実端末を要求する。`fleet accept` は計画の後、確認が必要な場合だけ実端末を要求するため、受け入れ済みと同じ名簿の再受け入れは端末なしで成功する。`node update` も同じく、計画の後、変更がある場合だけ実端末を要求するため、変更のない実行は端末なしで成功する。書き出し（`node export`、`fleet export`）は状態を変えないため確認しない。`--out` は存在しないか空の通常ディレクトリとし、空でない・リンクの場合は何も書かずに失敗する。ファイルは排他的に作成（モード0644）し、途中で失敗したら書いたファイルを削除する。

読み取り（`node show`、`fleet show`、書き出し、`fleet accept --dry-run`）はストレージを初期化せず、状態を移行しない。移行の予告と警告はstderrにだけ出す。

### 名簿とファイル

名簿とノード記述ファイルの形式は次のとおり。

- 名簿は `format`（`ssh-keyflow-roster`）、`schema`（1。v0.13.0以降のフェーズ5では2も使う）、`fleet_id`、`version`（1以上、署名ごとに1増える）、`created_at`（秒精度のUTC、`Z`付き）、共通の `login_account`、`id` 順の `nodes`（1〜1000件）を持つJSON文書。各ノードは `id`、`name`、`roles`、接続先の任意 `login_account`（共通アカウントと同じなら省略）・`addresses`・任意 `port`（22なら省略）・`host_keys`、接続元の `client_keys` を持つ。公開鍵はコメントなしの `<type> <base64>`。
- 署名は名簿のバイト列そのものを対象とし、正規形だけを受け入れる。UTF-8（BOMなし）、LF改行、末尾の改行1つ、タブなし、2スペースのインデント、1行に1メンバー（`"name": value`）、上記のフィールド順で、1 MiB以下。省略した任意フィールドは `null` にせず出力しない。文字列配列はバイト順（`roles` は `client`、`remote` の順）。アプリは正規化しないため、CRLFや再整形は拒否される。未知・重複・大文字小文字違いのフィールドも拒否する。v0.12.0は `schema` が2以上の名簿を、v0.13.0とv0.14.0（フェーズ5）は3以上の名簿を、アプリの更新を求めて拒否する（スキーマ2の `roots` は[名簿のルート](#名簿のルート)）。v0.15.0以降の版はスキーマ3まで読み、4以上を拒否する（[名簿スキーマ3](#名簿スキーマ3)）。
- `fleet export` は `roster.json`、`roster.json.sig`（名前空間 `ssh-keyflow-roster` の `ssh-keygen -Y sign` 署名）、`fleet-root.pub`（コメントなしの1行 `ssh-ed25519 <base64>`）を書き出す。`node export` は署名のない `node.json`（`format` が `ssh-keyflow-node`、`schema` 1、`node` 1件）を書き出す。共通アカウントと同じノードのアカウントは `fleet add` が省略する。

### 管理ノードの操作

`fleet init` は先に `node set` を要求し、ネイティブ `ssh-keygen` でパスフレーズ付きEd25519のフリートルート鍵を `~/.ssh/ssh-keyflow/fleet/root_ed25519`（と `.pub`）に作成する。空のパスフレーズは拒否し、作った鍵を破棄する。既存のファイルは再利用・置換しない。状態にはルート鍵のパスと指紋だけを保存し、秘密鍵の内容を状態・出力に含めない。鍵を固定した後に版1の署名が失敗した場合は、`fleet init` を再実行すると同じ鍵で版1に署名する。未完了の間、`fleet sign` と `fleet accept` は拒否し、`fleet show` は警告する。`fleet init` は一度だけ実行でき、名簿を受け入れたノードでは拒否する（v0.14.0以降の[`fleet leave`](#フリートを離れるv0140以降)でフリートを離れた後は、新しいフリートを作れる）。

`fleet sign` と `fleet add` は受け入れた名簿から次の版を作り、`ssh-keygen` がパスフレーズを端末で直接求める。アプリは `SSH_ASKPASS` を設定しない。署名後に固定したルートで検証してから、署名・名簿・SHA-256を1回の保存で受け入れ済みとする。失敗した場合は何も保存しない。`fleet add` は名前・役割・各鍵の指紋を表示し、対象の端末の `node show` と照合するよう求める。既知のIDは置換として、変わる項目の前後の値を示し、確認の文言も置換とする。管理ノード自身のID、別IDで使用中の名前、別ノードと同じ鍵は拒否する。ノードの削除はフェーズ1にない。

### 受け入れの規則

`fleet accept` はすべての検査を確認より前に行い、どの失敗でも状態を変えない。

1. `<dir>` は前記の3ファイルだけを含み、それぞれ通常ファイルである。
2. 固定済みのルートがある場合、`fleet-root.pub` はそのいずれかと一致しなければならない。ない場合は初回の固定の候補とする。
3. 署名を `ssh-keygen -Y verify` で検証する。一時ファイルはシステムの一時ディレクトリ内の新しいディレクトリに公開データだけを書き、終了時に削除する。署名ファイルのCRLFはLFとして保存する。
4. 名簿を厳格に解析し、正規形を要求する。固定済みのフリートでは `fleet_id` が一致しなければならない。
5. 受け入れ済みより低い版と、同じ版で内容（SHA-256）が異なる名簿は拒否する。同じ版・同じバイト列は確認なしで成功し、何も書き込まない。
6. `created_at` が `--max-age` より古い場合と、5分を超えて未来の場合はstderrに警告する。終了コードは変えない。
7. 版・作成時刻・ノード数と、受け入れ済みの名簿からの変更（共通アカウント、追加・置換・削除されたノード）を表示する。初回はルート公開鍵の指紋とフリートIDも表示し、管理ノードの `fleet show` と照合するよう求め、確認の文言にも指紋を含める。
8. `yes` の後、初回のルートの固定とフリートID、受け入れた版・SHA-256・名簿・署名を1回で保存する。

`fleet init` が未完了の管理ノードは、名簿を受け入れずに `fleet init` の再実行を案内する。

### 自動処理向けJSON

改行で終わる1オブジェクトをstdoutへ出し、警告はJSONに含めない。

- `node show --json`：`{"node": <ノード>, "is_admin": <bool>}`。ノードは名簿のノードと同じフィールド名を持ち、`client_keys` には接続元鍵の公開鍵を出す。`node set` の前は `{"node":null,"is_admin":false}`。
- `fleet show --json`：`{"fleet": {"roots": [{"fingerprint": "SHA256:…"}], "sha256": "<名簿バイト列のSHA-256、16進>", "roster": <名簿オブジェクト>}}`。`fleet_id`・`version`・`created_at` は `roster` から読む。フェーズ1の `roots` は常に1要素で、v0.13.0以降（フェーズ5）では固定したすべてのルート（1〜8要素）。受け入れ前は `{"fleet":null}`。

### OpenSSHの要件

署名と検証にはOpenSSH 8.4以上が必要で、PATH上の最初の `ssh-keygen` と同じディレクトリの `ssh -V` で版を確認し、満たさなければ失敗する。1つのコマンドの中では同じ `ssh-keygen` を使い、`--dry-run` の出力と署名・検証のエラーにそのパスと版を表示する。これは `fleet init`・`fleet sign`・`fleet add`・`fleet accept`（`--repin` を含む）・`fleet approve`・`fleet join`・`fleet sync`・`fleet remove`・`fleet root add`・`fleet root retire`・`fleet publish-url set`（v0.15.0以降）・`fleet root use`（パスフレーズの確認。すでに署名に使っている鍵を指定した場合を除く）の要件で、`fleet apply`・`fleet show`・`fleet export` と `node` コマンドには不要。鍵の管理コマンドの要件は変わらない。

### 状態スキーマv4

v4はv3の `version`・`keys`・`creations` に、任意の `node` と `fleet` を加える。

| レコード | 保存フィールド |
| --- | --- |
| Node | `id`, `name`, `roles`, `updated_at`, 任意の `login_account`, `addresses`, `port`, `client_key_ids`, `host_keys`, `sshd_config` |
| Fleet | `id`, `roots`（`public_key`, `fingerprint`, `pinned_at`）, 管理ノードだけの `root_key`（`fingerprint`, `public_path`, `private_path`）, 任意の `accepted`（`version`, `sha256`, `roster`, `signature`, `accepted_at`） |

`client_key_ids` は管理対象の鍵のIDで、公開鍵そのものは鍵ファイルから読む。`accepted.roster` は受け入れた名簿のバイト列をそのまま保持し、`fleet export` はこれと署名を書き出す。ノードの接続元鍵になっている鍵は `keys remove` で外せない。

v3の状態は読み込みだけでは変更しない。`keys list`・`node show`・`fleet show`・書き出しと変更コマンドの `--dry-run` は、次の変更でv4へ移行することをstderrに予告し、変更コマンドは確認の前に同じ予告を表示する。最初の成功した保存はv1 / v2と同じ規則で元の `state.json` を `state.v3-<UTC時刻>.json` へ排他的に書き出してからv4を保存する。v3のレコードはすべて引き継ぐ。v0.12.0以降はv1 / v2の状態も直接v4へ移行し、引き継ぐ範囲は[v1 / v2からの移行](#v1--v2からの移行)と同じ。

v0.11.0以前はv4を読めない。戻す場合は、アプリを終了して現在の `~/.ssh/ssh-keyflow/` を別の場所へ保管し、アーカイブを `state.json` として戻す。移行後のノード記述・フリート・受け入れた名簿・作成や取り込みをした鍵は戻した状態に含まれず、`fleet/` のルート鍵ファイルは状態から参照されなくなる。そのファイルを残したままv4で `fleet init` を再実行すると、既存ファイルとして拒否する。`state.json.bak` は直前状態の更新式バックアップで、移行直後はv3だが次の変更でv4に置き換わるため、戻す用途にはアーカイブを使う。

フリートルート鍵の秘密鍵は再作成できず、失うと同じフリートの次の版に署名できない。管理ノードでは `~/.ssh/ssh-keyflow/fleet/` を状態と合わせてアクセス制限された場所へ保管する。予備のルート鍵とルートの更新はフェーズ1にない。

## フリート同期フェーズ2（v0.13.0以降）

この節はv0.13.0以降に適用し、v0.12.0以前の版には含まれない。設計判断は[ADR 0008](adr/0008-signed-fleet-roster.md)の「適用」。フェーズ2は、受け入れた名簿をこのノードのSSHファイルへ適用する。フリートの範囲に限ってADR 0001とADR 0007の「SSHファイルを編集しない」を改め、フリート外の鍵は従来どおり `keys public` の出力を利用者が手で配置する。参加・同期・失効・鍵の更新、`AuthorizedKeysCommand`、`sshd_config` の変更は含まず、状態スキーマはv4のまま変えない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet apply` | 任意 `--remove`、`--dry-run`、`--overwrite-edited`、`--no-break-glass`、`--max-age <日数>`（1〜36500、既定30） | 受け入れた名簿のこのノードの項目に従って、管理ブロック・専用ファイル・Includeを書き込む。`--remove` は `fleet apply` が書いたものをすべて削除する |

- 望ましい状態はローカルのノード記述ではなく、受け入れた名簿にあるこのノードの役割で決まる。`remote` があれば `authorized_keys` の管理ブロックを、`client` があれば専用ファイルとIncludeを書き、持たない役割のファイルは片付ける。名簿にないノードは、管理ノードでの `fleet add` を案内して失敗する。
- どのファイルにもこのノード自身の項目は書かない。`--remove` は名簿を必要とせず、すべてのファイルの望ましい状態を空にする。
- `fleet accept` はSSHファイルを書かない。適用は利用者が `fleet apply` を実行したときだけ行う。

### 端末・確認・終了コード

- 計画として、変更する各ファイルの差分（前後1行の文脈付き）と注意事項を表示し、実端末で完全一致の `yes` を1回求める。1回の確認ですべてのファイルを書く。変更がない場合は確認せず、端末も要らない。`--dry-run` は同じ差分を表示して何も書かず、ストレージも初期化しない。
- 名簿が `--max-age` より古い場合などは、`fleet show` と同じ警告をstderrへ出して続ける。
- 終了コードは成功0、実行失敗・取消・拒否1、引数・使用法エラー2。拒否は確認の前に判定し、何も変更しない。書き込み途中の失敗では、書き終えたファイルをエラーで示す。

### ファイルの形式

接続先の管理ブロック（ファイルがCRLFならCRLF、それ以外はLF）:

```text
# BEGIN ssh-keyflow fleet <フリートID> roster <版> sha256:<hex> (managed; do not edit)
<type> <base64> ssh-keyflow:<ノード名>
# END ssh-keyflow fleet <フリートID>
```

- 本文は、このノード以外で `client` 役割を持つ各ノードの接続元鍵1つにつき1行。`<hex>` は各行の後にLFを付けて連結した本文のSHA-256。
- 新しいブロックはファイルの末尾に追加し、既存のブロックはその位置で置き換える。ブロック外の行はバイト単位で保持する。唯一の例外として、改行のない最終行の後にブロックを追加するときは改行を足し、差分でそのことを示す。
- ダイジェストと一致しない本文（手で編集したブロック）は `--overwrite-edited` なしでは置き換えも削除もしない。終わりのない開始行、終わりだけの行、入れ子、同じフリートの重複ブロック、読めない開始行は要確認として拒否する。別のフリートのブロックがあるファイルには書かず、`--remove` はどのフリートのブロックも削除する。

接続元の専用ファイル（`~/.ssh/ssh-keyflow/` 内）:

- `fleet_known_hosts`: このノード以外の各接続先のホスト鍵1つにつき `<ノードID> <type> <base64>`。
- `fleet_config`: このノード以外の接続先ごとに `Host <ノード名>`、`HostName`（名簿の最初のアドレス）、`Port`、`User`（ノードの上書きまたは共通のログインアカウント）、`HostKeyAlias <ノードID>`、`UserKnownHostsFile ~/.ssh/ssh-keyflow/fleet_known_hosts`、`StrictHostKeyChecking yes`、このノードの接続元鍵ごとの `IdentityFile`、`IdentitiesOnly yes`。名簿にあるこのノードの接続元鍵のうち、この端末で管理している鍵が1つもなければ失敗する。
- 両ファイルは `# ssh-keyflow fleet <フリートID> roster <版> sha256:<hex> (managed; do not edit)` で始まり、ダイジェストはそれ以降の行を対象とする。この見出しのない同名ファイルは書き込まずに拒否し（`--remove` では注記して残す）、本文が変わったファイルは `--overwrite-edited` なしでは扱わない。別のフリートの見出しを持つファイルには書かず（片付けでは注記して残す）、`--remove` は削除する。v0.10.0の `known_hosts` と `config` は読まず、流用しない。

`~/.ssh/config` のInclude（ファイルの先頭2行。ファイルがなければ作る）:

```text
# ssh-keyflow: fleet aliases (fleet apply --remove deletes these two lines)
Include ~/.ssh/ssh-keyflow/fleet_config
```

- `client` 役割でだけ追加し、二重には追加しない。印のない同じファイルのIncludeが既にあれば、それを使って注記する。`--remove` または `client` 役割がなくなったときに、印の付いた2行だけを削除する。印のないIncludeは手で消すよう注記する。

### 書き込みの安全条件

- 各ファイルは同じディレクトリの一時ファイルへ書いてからrenameで置き換え、モード（Windowsでは保護フラグを含むDACL）を保つ。新しいファイルはモード0600で作る。置き換え・削除の前の内容は `<ファイル>.ssh-keyflow.bak` に1つだけ保持し、適用のたびに置き換える。
- シンボリックリンクや通常ファイル以外は拒否する。計画を表示した後でファイルが変わった場合は、そのファイルを書かずに失敗する。
- 書く順序は、接続元なら `fleet_known_hosts`、`fleet_config`、Includeの順、片付けではInclude、`fleet_config`、`fleet_known_hosts` の順で、`authorized_keys` は最後。sshが存在しないファイルをIncludeする状態を作らない。

### 接続先の対象と拒否

- 対象はログインアカウント（ノードの上書きまたは名簿の共通値）の `~/.ssh/authorized_keys`。現在のユーザーがログインアカウントと違う場合は、接続先としての適用を拒否する。Windowsではドメイン部分を除き、大文字小文字を区別せずに比べる。
- WindowsでAdministratorsグループのアカウントでは、sshdが読む `%ProgramData%\ssh\administrators_authorized_keys` を対象とする。昇格したプロセスからだけ書き、所有者をAdministrators、継承を切ったDACLをAdministratorsとSYSTEMのフルコントロールだけに設定する。昇格していなければ、管理者として実行し直すよう案内して何も変更しない。接続先として書かない場合（`--remove`、または名簿に `remote` 役割がない場合）は、このファイルを調べなかったことを注記して他のファイルを処理する。残ったブロックは昇格した端末で再実行して消す。UACによる自己昇格はしない。
- 管理ブロックの外に鍵の行が1つもない場合、ブロックの不具合でアカウントへ入れなくなるのを防ぐため、`--no-break-glass` なしでは適用を拒否する。`--remove` の後に鍵が残らない場合は注記する。

`fleet apply` にJSON出力はない。

## フリート同期フェーズ3（v0.13.0以降）

この節はv0.13.0以降に適用し、v0.12.0以前の版には含まれない。設計判断は[ADR 0008](adr/0008-signed-fleet-roster.md)の「参加」。フェーズ3は、ファイルを手で運ばずに新しいノードをフリートへ加える。管理ノードがTCPで待ち受けて合言葉を表示し、新しいノードがそれを入力する（ADRの「`join` が合言葉を表示する」の向きを、待ち受ける側が表示する形に具体化した）。中継サーバー、同期、失効、鍵の更新は含まず、状態スキーマはv4のまま変えない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet approve` | 任意 `--listen <host:port>`（既定 `:7422`）、`--timeout <期間>`（1m〜1h、既定10m） | 管理ノードで1回だけの参加を待ち受ける。受け取ったノードを `fleet add` と同じ計画で示し、`yes` とパスフレーズの後に次の版へ署名して、名簿・署名・ルート公開鍵を送る |
| `fleet join <host[:port]>` | ポートの既定は7422。合言葉は端末から入力し、引数では受け取らない | このノードの `node.json` を送り、受け取った名簿を `fleet accept` と同じ計画で示し、`yes` の後にルートを固定して受け入れる |

- `fleet approve` は `fleet init` を終えた管理ノード専用。待ち受けたポート、このマシンのループバックとリンクローカル以外のアドレス、12桁の合言葉（`4821-9067-3315` の形）を表示し、`--timeout` の間に最初の1接続だけを受け付けて、結果にかかわらず終了する。v0.17.0以降、公開先URLを持つフリートでは、署名した後に（最初の参加でも[項目の更新](#参加による項目の更新v0170以降)でも）`fleet export` でその版を公開するよう表示する。
- `fleet join` は `node set` 済みのノード専用。v0.16.0以前では、まだフリートを固定していないノード専用で、固定済みなら `node export`・`fleet add`・`fleet export`・`fleet accept` の手順を案内して失敗する（v0.14.0以降では、別のフリートに参加するには先に[`fleet leave`](#フリートを離れるv0140以降)を実行するよう加えて案内する）。v0.17.0以降では、フリートルート鍵を持つノードだけを `fleet sign` を案内して拒否し、ほかの固定済みのノードは自分の項目を更新する（[参加による項目の更新](#参加による項目の更新v0170以降)）。合言葉の空白と `-` は無視する。
- `fleet add` の拒否（管理ノード自身のID、使用中の名前、重複した鍵など）と `fleet accept` の検証（受け取ったルートによる署名、正規形の名簿）はそのまま適用し、加えて受け取った名簿にこのノードが含まれることを要求する。管理ノードでの拒否・辞退は理由を新しいノードへ送る。
- 受け入れた後、`fleet join` は `fleet apply` で名簿をこのノードのSSHファイルへ書くよう案内する。SSHファイルは書かない。

### 参加による項目の更新（v0.17.0以降）

この項はv0.17.0以降に適用し、v0.16.0以前の版には含まれない。フリートを固定したノードでは、`fleet join <host[:port]>` が同じフリートの管理ノードの `fleet approve` へ現在のノード記述を送り、名簿の自分の項目の更新とする。新しいコマンドは設けない。`node set` または `node update` の後に、ファイルを手で運ばずに変更を名簿へ届けるために使う。固定するフリートを変えること（引き続き `fleet leave` の後に `fleet join`）と、署名せずに名簿を届けることは含まない。

- 参加の要求は任意の `fleet_id` を持ち、フリートを固定したノードだけがそのフリートIDを送る。最初の参加では送らない。
- `fleet approve` は、`fleet_id` が自分のフリートと異なる要求を、計画を示す前に拒否し、参加するノードで先に `fleet leave` を実行するよう理由を送る。同じフリートなら、受け取った記述は従来どおり `fleet add` の計画を通る（公開先URLを持つフリートでの[署名前の取得](#署名前の取得)を含む）。既知のノードIDは置き換えとして、変わる項目の前後の値を示し、変更のない項目も `fleet add` と同じく `created_at` を新しくした次の版に署名する。認証は合言葉と、管理ノードでの計画の確認（`yes` とパスフレーズ）で足り、名簿にあるクライアント鍵を持つことの証明は求めない。クライアント鍵を替えた更新もできる。
- ノード側では、受け取った名簿を固定したルートのもとで `fleet accept` の計画に通す。ルートの固定し直しと分岐した版の置き換えは行わず（`--repin`・`--supersede` に当たる受け入れはしない）、それが必要な名簿は、管理ノードが署名した版の番号と `fleet accept` の理由を示して拒否し、管理ノードの `fleet export`（公開先URLがあれば、公開された3ファイル）で取得してから `fleet accept --repin <dir>` または `fleet accept --supersede <dir>` を実行するよう案内する。ルートの確認は求めず、受け入れの `yes` は求める。受け取った名簿が別のフリートのものなら、`fleet leave` を案内して拒否する。受け取った名簿には、このノードが自分のIDで含まれなければならない。受け入れた後は `fleet apply` で名簿をこのノードのSSHファイルへ書くよう案内する。
- フリートルート鍵を持つノード（管理ノード・共同管理ノード）は、通信する前に拒否し、自分の項目は `fleet sign` で変えるよう案内する。
- 参加の通信は未知のフィールドを拒否するため、更新には管理ノードもv0.17.0以降が必要で、v0.16.0以前の管理ノードは要求を読めずにセッションを終える（何も署名せず、ノード側も何も変えない）。このとき更新するノードは、管理ノードが判断を送らずに接続を閉じたこと、管理ノードがv0.17.0より前の版なら更新を読めないので、管理ノードを更新するか `node export`・`fleet add`・`fleet export`・`fleet accept` で項目を更新することを案内して失敗する（v0.17.0以降の管理ノードでも、利用者が計画やパスフレーズで中断したときなどに同じ表示になる）。`fleet_id` を送らない最初の参加は、v0.16.0以前の管理ノードとも従来どおり使える。

### 端末・確認・終了コード

- 両コマンドとも実端末を必要とし（合言葉、`yes`、`fleet approve` ではネイティブ `ssh-keygen` のパスフレーズ）、`--dry-run` とJSON出力はない。どちらの側も自分の `yes` の前に状態を変えない。
- 終了コードは成功0、失敗・拒否・辞退・時間切れ・合言葉の誤り1、引数・使用法エラー2。

### 通信と安全性

- 開いたポートは `fleet approve` の実行中だけ待ち受け、1接続で閉じる。合言葉を知らない相手は接続できても鍵確認で失敗し、その接続でセッションが終わる。1つの合言葉で試せるのは1回（約2^-40）で、誤った合言葉では何も表示・保存しない。再試行には `fleet approve` を実行し直して新しい合言葉を使う。
- 認証はRFC 9382の `SPAKE2-P256-SHA256-HKDF-HMAC`（識別子 `ssh-keyflow join` と `ssh-keyflow approve`、AAD `ssh-keyflow join v1`）。合言葉の数字をscrypt（N=32768、r=8、p=1、塩 `ssh-keyflow fleet join v1`、40バイト）で導いて群の位数で割った余りを `w` とする。鍵確認の後は、方向ごとにHKDF-SHA256で導いた鍵のAES-256-GCMで通信する。
- 通信の形式はプロトコル版1: 双方が `ssh-keyflow-join 1` の行を送り、4バイトのビッグエンディアン長と本体のフレーム（最大1 MiB）を交換する。読み込みの期限は2分、相手側の利用者を待つ2つの読み込み（管理ノードの判断と、新しいノードの受け入れ結果）は15分。時間切れ、切断、大きすぎるフレーム、認証に失敗したフレームはセッションを終え、その時点までに署名していない変更は保存しない。
- 新しいノードは受け入れ結果を管理ノードへ知らせる。これは表示のためだけで、管理ノードは署名済みの版を取り消さない。管理ノードが `yes` の後に署名した版は、その後の送信の失敗、新しいノードの辞退・受け入れの失敗があっても保存されたまま残り、管理ノードの終了コードは送信に失敗した場合だけ1になる。新しいノードは `fleet export` と `fleet accept` で後から受け入れられる。

## フリート同期フェーズ4（v0.13.0以降）

この節はv0.13.0以降に適用し、v0.12.0以前の版には含まれない。設計判断は[ADR 0009](adr/0009-static-roster-distribution.md)（[ADR 0008](adr/0008-signed-fleet-roster.md)の配布を更新）。フェーズ4は、管理ノードが `fleet export` の3ファイルをHTTPSで配信される任意の場所に置き、各ノードが `fleet sync` で新しい版を取得して受け入れる形にする。中継サーバー、自動の適用、スケジューラーへの登録、失効、鍵の更新は含まず、状態スキーマはv4のまま変えない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet sync <https-url>` | 任意 `--max-age <日数>`（既定30）、`--dry-run` | `<https-url>` から `roster.json`・`roster.json.sig`・`fleet-root.pub` を取得し、`fleet accept` と同じ検証の後、新しい版を確認なしで受け入れる |

- `<https-url>` は3ファイルを置いたディレクトリの絶対URLで、`https://` だけを受け付ける。末尾の `/` がなければ補う。別のスキーム、ユーザー情報、クエリ、フラグメントを含むURLは使用法エラーとする。URLは状態に保存しない。v0.17.0以降は `http://` も受け付ける（[LAN内の配信](#lan内の配信v0170以降)）。
- フリートを固定して名簿を受け入れたノード専用。ルートを固定せず、取得したルートは固定済みのルートと一致しなければならない。未固定のノード（先に `fleet join` か `fleet accept` を使う）と、フリートルート鍵を持つ管理ノードは、通信する前に拒否する。v0.15.0以降の版は管理ノードを拒否しない（[管理ノードの同期](#管理ノードの同期)）。
- `fleet accept` の検証（固定したルートによる署名、正規形、同じフリート、ロールバックの拒否、同じ版で同じバイト列、古さの警告）をそのまま適用する。新しい版は確認・実端末なしで保存し、`fleet apply` で名簿をこのノードのSSHファイルへ書くよう案内する。受け入れ済みと同じ版は何も書かずに成功する。`--dry-run` は取得と検証だけを行い、保存しない。SSHファイルは書かない。
- 終了コードは成功（受け入れ・変更なし・`--dry-run`）0、取得の失敗・拒否・その他の失敗1、引数・使用法エラー2。失敗では何も保存しない。古さの警告は標準エラーへ出し、終了コードを変えない。

### 通信

- 各ファイルをGETで取得し、状態200だけを受け付ける。リダイレクトは5回までで、すべて `https://` でなければならない（v0.17.0以降の規則は[LAN内の配信](#lan内の配信v0170以降)）。各ファイルの期限は30秒、大きさの上限は `fleet accept` と同じ（名簿1 MiB）。プロキシは標準の環境変数に従う。
- 取得したファイルはシステムの一時ディレクトリの新しいディレクトリへ書き、終了時に削除する。公開データだけを扱う。
- 配信する側は名簿を偽造できないが、更新を止められる（`--max-age` の警告で検知する）。配信する場所は名簿の内容（ノード名・アドレス・公開鍵）を読める。
- 配信するファイルは `fleet export` の出力のバイト列のままとする。改行の変換や再整形をした名簿は、正規形でないか署名と一致しないため拒否される。

## フリート同期フェーズ5（v0.13.0以降）

この節はv0.13.0以降に適用し、v0.12.0以前の版には含まれない。設計判断は[ADR 0008](adr/0008-signed-fleet-roster.md)の段階5。フェーズ5は、名簿にフリートのルート公開鍵の一覧を持たせ、受け入れた名簿に合わせて各ノードの固定を変える。これにより、ノードの除外、予備ルート鍵の登録、ルート鍵の更新、管理ノードを失った後の復旧を扱う。失効の一覧、OpenSSHの証明書とKRL、自動の適用、ノードの鍵の更新（`node set` と `fleet add` で行う）は含まず、状態スキーマはv4のまま変えない。ネットワーク接続とSSHファイルの書き込みは増えない。ADR 0008の段階5にある署名付きのインストーラー用チェックサムは見送った（2026-11-30）。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet remove <ノード名またはID>` | 任意 `--dry-run` | 管理ノード用。そのノードを除いた次の版に署名する |
| `fleet root add <公開鍵ファイル>` | 任意 `--dry-run` | 管理ノード用。ルートを1つ加えた次の版に署名する |
| `fleet root retire <指紋>` | 任意 `--dry-run` | 管理ノード用。ルートを1つ除いた次の版に署名する |
| `fleet root use <秘密鍵ファイル>` | 任意 `--dry-run` | 名簿を受け入れたノード用。固定したルートの秘密鍵を、このノードの署名鍵にする |
| `fleet accept --repin <dir>` | `fleet accept` と同じ | 固定していないルートが署名した名簿を、確認の後に受け入れ、固定を名簿のルートに合わせる |

- `fleet remove` は名簿のノード名またはノードIDで対象を選ぶ。管理ノード自身（署名する名簿に必ず含まれる）と、名簿にないノードは拒否する。ほかのノードがその版を受け入れて `fleet apply` を実行すると、除いたノードの接続元鍵とホストの項目が消える。除いたノード自身の状態とSSHファイルは変えない。再び加えるには通常の `fleet add` を使う。失効の一覧は持たない。
- `fleet root add` は公開鍵だけを読む（たとえば別のマシンで `ssh-keygen -t ed25519` により作ったオフラインの予備ルート鍵の `.pub`）。ファイルは `ssh-ed25519` の公開鍵1行で、コメントは除く。秘密鍵のファイルは内容を表示せずに拒否する。Ed25519以外の鍵、すでに名簿のルートである鍵、9つ目のルートは拒否する。計画は加えるルートの指紋を表示し、秘密鍵を持つマシンの `ssh-keygen -lf` と照合するよう求める。
- `fleet root retire` の `<指紋>` は `fleet show` が表示する形（`SHA256:` と43文字のbase64）で、形の誤りは使用法エラーとする。名簿のルートでない指紋と、このノードが署名に使うルートは拒否する（最後のルートは必ず署名に使うルートなので、これも拒否される）。署名に使うルートだけが残ると、名簿はスキーマ1に戻る。
- `fleet root use` は、フリートを固定して名簿を受け入れたノードであればどこでも使える。`<秘密鍵ファイル>.pub` は固定したルートでなければならず、秘密鍵は通常ファイルで、パスフレーズ付きでなければならない（`fleet init` と同じく、空のパスフレーズで開けないことをネイティブ `ssh-keygen` で確かめる）。鍵はその場所のまま使い、状態にはパスと指紋だけを保存して、コピーも内容の読み込みもしない。変更するのは `state.json` だけで、この時点では署名しない。次の `fleet sign`・`fleet add`・`fleet remove`・`fleet root add`・`fleet root retire`・`fleet approve` がこの鍵のパスフレーズを求める。署名鍵を持たなかったノードは管理ノードになり、v0.14.0以前では以後 `fleet sync` を拒否する（v0.15.0以降では拒否しない）。置き換えた前の署名鍵のルートは、`fleet root retire` まで固定したまま残る。同じ鍵がすでに署名鍵なら、何もせず確認なしで成功する。
- 署名鍵を持つノードが、その署名鍵のルートを含まない名簿を受け入れると、署名鍵の記録（`root_key`）を状態から除き、そのノードは署名しなくなる。受け入れの計画にその旨を表示する。

### 端末・確認・終了コード

- `fleet remove`・`fleet root add`・`fleet root retire` は `fleet sign` と同じく、計画の前に実端末を要求し、`yes` の後にネイティブ `ssh-keygen` がパスフレーズを端末で直接求めて署名する。署名を固定したルートで検証してから1回で保存する。
- `fleet root use` と `fleet accept --repin` は、計画の後で確認が必要な場合だけ実端末を要求する。
- `--dry-run` は計画だけを表示し、確認・保存をせず、実端末を必要としない。
- 終了コードは成功・変更なし0、実行失敗・拒否・辞退1、使用法エラー（フラグの誤り、形の誤った指紋、引数の不足）2。どの失敗でも何も保存しない。

### 名簿のルート

- 名簿のスキーマ2は、`login_account` と `nodes` の間に任意の `roots` を持つ。`roots` はコメントなしの `ssh-ed25519 <base64>` 1〜8行の配列で、重複なく、バイト順に並べる。スキーマ1は `roots` を持たず、スキーマ2は `roots` を必須とする。そのほかの形式と正規形は[名簿とファイル](#名簿とファイル)と同じ。
- 名簿のルートは `roots`、`roots` がなければ署名したルート（`fleet-root.pub`）だけとする。名簿のルートに署名したルートを含まない名簿は、受け入れで拒否する。v0.13.0とv0.14.0はスキーマ1と2を読み、3以上はアプリの更新を求めて拒否する。v0.15.0以降の版はスキーマ3も読む（[名簿スキーマ3](#名簿スキーマ3)）。
- 管理ノードは、名簿のルートが署名に使うルートだけの間はスキーマ1を書く。予備ルート鍵を加えない限り、フリートはv0.12.0のノードでも使える。ルートが2つ以上になるとスキーマ2を書き、v0.12.0のノードは `upgrade SSH KeyFlow` としてその名簿を拒否する。
- 固定は名簿に従う。固定したルートが署名した名簿を受け入れると（`fleet accept`・`fleet join`・`fleet sync`）、固定をその名簿のルートに合わせる。すでに固定したルートは `pinned_at` を保ち、新しいルートは受け入れた時刻で固定し、名簿にないルートの固定を外す。受け入れの計画は固定・解除するルートの指紋を表示する。管理ノードの固定は、自分が署名した名簿に合わせて変わる。
- `fleet export` と `fleet approve` は、受け入れた名簿に署名したルート（署名から読む）を `fleet-root.pub` として送る。`fleet show --json` の `roots` は固定したすべてのルートを並べる。

### 再固定

- 固定していないルートが署名した名簿は、`--repin` なしでは拒否し、エラーで `fleet accept --repin <dir>` を案内する。新しいルートを加えた版を受け入れなかったノードで起きる。
- `--repin` を付けると、署名したルートと、名簿が加えて固定する・固定を外すルートの指紋を、初回の受け入れと同じく表示し、管理ノードの `fleet show` と照合するよう求める。確認の文言にも署名したルートの指紋を含め、`yes` の後に固定を名簿のルートに合わせる。同じフリートID、ロールバックの拒否、実端末の要件は `fleet accept` と同じ。
- `fleet sync` は再固定しない。

### 手順

専用のコマンドはなく、次の順に既存のコマンドを使う。各段階で、名簿を `fleet export` と `fleet accept`、または `fleet sync` で全ノードへ届ける。

- 予備ルート鍵: 別のマシンでパスフレーズ付きのEd25519鍵を作り、その `.pub` を管理ノードで `fleet root add` に渡す。秘密鍵はオフラインで保管する。
- ルート鍵の更新: `fleet root add <新しい鍵.pub>`、全ノードがその版を受け入れた後、新しい秘密鍵を持つノードで `fleet root use <新しい鍵>`、そこで署名した版を全ノードが受け入れた後に `fleet root retire <古い指紋>`。
- 管理ノードを失った後の復旧: 固定した予備ルート鍵の秘密鍵を持つ別のノードで `fleet root use <予備の鍵>` を実行し、そこで `fleet sign` または `fleet add` で署名する。そのノードには `node set` によるノード記述が必要。失った管理ノードは `fleet remove` で、そのルートは `fleet root retire` で除く。
- ノードの除外: `fleet remove` の後、各ノードが受け入れて `fleet apply` を実行する。

### 戻しの制限

スキーマ2の名簿を受け入れたノードの `state.json` は、v0.12.0では読めない（受け入れた名簿を拒否する）。管理ノードを更新する前に `state.json` を別の場所へ控える。ダウングレードにはその控えが必要で、控えた後の受け入れ・署名は戻した状態に含まれない。フリートのルートが1つの間は、各ノードの状態はv0.12.0でも読める。

## フリートを離れる（v0.14.0以降）

この節はv0.14.0以降に適用し、v0.13.0以前の版には含まれない。`fleet leave` は、このノードが固定したフリートを状態から除き、別のフリートで `fleet init` または `fleet join` を実行できるようにする。既存のフリートに参加するはずの端末で誤って `fleet init` を実行した場合の復旧を主な用途とする。ほかのノードへの通知、鍵ファイルの削除、SSHファイルの書き込み、状態スキーマの変更は含まない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet leave` | 任意 `--dry-run`、`--abandon-fleet` | このノードの状態からフリートを除き、`fleet/` 内のルート鍵ファイルを新しいディレクトリへ移す |

- 変更するのは状態の `fleet`（固定したルート、受け入れた名簿、`root_key`）だけで、これを除く。`version`・`keys`・`creations`・`node` は保持し、状態スキーマはv4のまま変えない。保存はほかの変更と同じく、直前の状態を `state.json.bak` に残す。
- `root_key` がある場合、その秘密鍵と公開鍵のファイルのうち `~/.ssh/ssh-keyflow/fleet/` の下にあるものを、新しいディレクトリ `fleet/left-<フリートID>-<YYYYMMDDTHHMMSSZ>/`（状態のアーカイブと同じUTC時刻の形式）へ同じボリューム内のrenameで移し、そのパスを表示する。鍵ファイルは削除しない。ディレクトリは排他的に作り、同名のディレクトリがあれば失敗する。
- `fleet/` の外にあるルート鍵ファイル（`fleet root use` でその場所のまま使っているリムーバブルメディア上の鍵など）は移さず、計画と結果でパスを示して、利用者が保管・削除するよう案内する。ルート鍵ファイルが既にない場合は、場所にかかわらず計画で既にないことを示して飛ばす。鍵ファイルを失ったノードも離れられる。移すファイルがある場合、`fleet/` とその親のディレクトリがリンクや通常のディレクトリ以外であれば、鍵がリンク先へ移るのを防ぐため要確認として拒否する。
- 移動は状態の保存より前に行う。移動に失敗した場合は、移したファイルを戻して新しいディレクトリを削除し、何も保存しない。移動の後に状態の保存に失敗した場合もファイルを戻す。戻せなかった場合は、要確認であることと両方のパスを表示する。
- 受け入れた名簿がこのノードとほかのノードを含む場合（`--abandon-fleet` で離れる場合を除く）、計画と結果で `fleet remove <名簿にあるこのノードの名前>` を実行するよう案内する。実行する場所は、署名鍵を持たないノードでは管理ノード、署名鍵を持つノードでは、まだフリートに署名できるノードとする。離れても名簿は変わらず、ほかのノードはこのノードの項目を持ち続ける。
- 離れた後は `fleet show` がフリートなしを示し、`node show --json` の `is_admin` は `false` になる。`fleet init` の「固定済みのフリートがある」「ルート鍵ファイルが既にある」という拒否と、`fleet join` の「フリートを固定済み」という拒否は、どちらも当たらなくなる（v0.17.0以降の `fleet join` は、フリートを固定したノードのうちフリートルート鍵を持つノードだけを拒否する）。

### 拒否

次の場合は、確認の前に終了コード1で拒否し、何も変更しない。

- `fleet apply` が書いたもの（`authorized_keys` の管理ブロック、`fleet_known_hosts`、`fleet_config`、`~/.ssh/config` の印付きInclude）が残っている。計画は `fleet apply --remove` の計画をそのまま使い、何かを変更する場合は対象のファイルを挙げて、先に `fleet apply --remove` を実行するよう案内する。手で編集した管理ブロックなどでその計画自体が失敗した場合も、同じく `fleet apply --remove` を案内して拒否する。`fleet leave` はSSHファイルを書かない。
- このノードがフリートの唯一の署名者である。すなわち、署名鍵（`root_key`）を持ち、受け入れた名簿にこのノード以外のノードがあり、固定したルートに署名鍵のルート以外がない。離れると誰もこのフリートの次の版に署名できなくなるため、`--abandon-fleet` なしでは拒否し、先に `fleet root add` と別のノードでの `fleet root use` で署名できるノードを用意するよう案内する。`--abandon-fleet` を付けると、フリートに署名できなくなり、ほかのノードは最後の名簿のまま残ることを計画に示して続ける。ノードが自分だけのフリート（誤った `fleet init` の場合）と、`fleet init` が未完了で名簿のない管理ノードは、このフラグなしで離れられる。
- 受け入れた名簿を解析できない。

`fleet apply --remove` の計画が注記だけを出す場合（印のないInclude、WindowsでAdministratorsグループのアカウントが昇格せずに実行したため `administrators_authorized_keys` を調べなかった場合）は、拒否せずに注記を計画に表示して続ける。`fleet apply` をそのファイルへ書いていた場合は、先に昇格した端末で `fleet apply --remove` を実行する。

### 端末・確認・終了コード

- 計画を表示してから、実端末で完全一致の `yes` を求める。実端末は `fleet accept` や `fleet root use` と同じく、確認が必要になった時点でだけ要求する。フリートを固定していないノードでは、離れるものがないと表示して確認なしで0で終了する。拒否は実端末の確認より前に判定する。
- `--dry-run` は計画だけを表示し、確認・移動・保存をせず、実端末を必要としない。計画が成功すれば0、拒否すれば1で終了する。
- 終了コードは成功・離れるものなし0、実行失敗・拒否・辞退（実端末でない場合を含む）1、使用法エラー（未知のフラグ、余分な引数）2。
- ネットワーク接続はせず、ほかのノードの状態も変えない。JSON出力はない。

## 共同管理ノード（v0.15.0以降）

この節はv0.15.0以降に適用し、v0.14.0以前の版には含まれない。設計判断は[ADR 0010](adr/0010-co-admin-nodes.md)。共同管理ノードは、署名鍵がフリートのルートの1つである管理ノードで、既存の `fleet root add`（管理ノード）と `fleet root use`（共同管理ノード）で用意する。新しい役割や信頼モデルは設けない。複数の管理ノードが順に署名できるよう、名簿に公開先URLと前の版のダイジェストを持たせ、署名の前に公開された版を取得する。公開コマンド、中継サーバー、範囲を限った管理ノード、k-of-nの署名、ルートの持ち主の表示は含まず、状態スキーマはv4のまま変えない。SSHファイルの書き込みは増えない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet publish-url set <https-url>` | 任意 `--dry-run`、`--offline` | 管理ノード用。公開先URLを `<https-url>` にした次の版に署名する |
| `fleet accept --supersede <dir>` | `fleet accept` と同じ | 公開先URLを持つフリートで、受け入れ済みの版から分岐した名簿を、確認の後に受け入れ済みの版と置き換えて受け入れる |

- `fleet sign`・`fleet add <dir>`・`fleet remove`・`fleet approve`・`fleet root add`・`fleet root retire`・`fleet publish-url set` は任意 `--offline` を受け付ける。`--offline` は[署名前の取得](#署名前の取得)を省き、公開された版を確かめていないこと、分岐した場合はどちらかの版を置き換える必要があることをstderrに警告する。公開先URLのないフリートでは何もしない。`fleet init` には `--offline` はない。
- `<https-url>` は `fleet sync` と同じく、3ファイルを置くディレクトリの絶対URLで、`https://` だけを受け付け（v0.17.0以降の `fleet sync` と異なり `http://` は受け付けない）、末尾の `/` がなければ補う。別のスキーム、ユーザー情報、クエリ、フラグメントを含むURL、正規形でないURL、2048バイトを超えるURLは使用法エラーとする。
- すでに設定されている公開先URLを指定すると、実行失敗として拒否する。初めて設定する版の計画は、名簿がスキーマ3になり、それより前のSSH KeyFlowが `upgrade SSH KeyFlow` として拒否するため、先に全ノードを更新するよう示す。設定済みのURLを変える版の計画は、新旧のURLを示す。公開先URLを外すコマンドはない。
- `fleet show` は公開先URLを表示する。`fleet show --json` は名簿オブジェクトの `publish_url` に含め、最上位のフィールドは加えない。
- `fleet root use` の計画は、`fleet sync` がほかの管理ノードの新しい版を受け入れることを示す。

### 名簿スキーマ3

- 名簿のスキーマ3は、`version` と `created_at` の間に `previous_sha256`、`login_account` と `roots` の間に `publish_url` を持つ。フィールド順は `format`、`schema`、`fleet_id`、`version`、`previous_sha256`、`created_at`、`login_account`、`publish_url`、`roots`、`nodes`。
- `previous_sha256` は、その版を重ねた元の受け入れ済み名簿のSHA-256（小文字の16進64文字）。版1は持たず、版2以降は必須とする。
- `publish_url` は公開先URLで、スキーマ3では必須とする。値は上記の `<https-url>` の規則を満たす正規形（末尾 `/` 付き、2048バイト以下）とする。
- スキーマ3の `roots` は任意で、規則はスキーマ2と同じ。スキーマ1と2は `previous_sha256` と `publish_url` を持たない。そのほかの形式と正規形は[名簿とファイル](#名簿とファイル)と同じ。
- 管理ノードは内容を表せる最も低いスキーマで書く。公開先URLがあればスキーマ3、なければルートが2つ以上でスキーマ2、それ以外はスキーマ1。このバイナリはスキーマ1〜3を読み、4以上はアプリの更新を求めて拒否する。

### 署名前の取得

受け入れ済みの名簿に公開先URLがある管理ノードでは、署名コマンド（`fleet sign`・`fleet add <dir>`・`fleet remove`・`fleet approve`・`fleet root add`・`fleet root retire`・`fleet publish-url set`）は、`--offline` がなければ、計画の前に公開先URLから3ファイルを `fleet sync` と同じ方法と検証（固定したルートによる署名、正規形、同じフリート）で取得する。`--dry-run` でも取得する。公開先URLを変える `fleet publish-url set` は、受け入れ済みの名簿にある変更前のURLから取得する。

- 公開版が受け入れ済みの版より古い：このノードに未公開の版がある。受け入れ済みの名簿の `previous_sha256` からチェーン記録をたどり、受け入れ済みの版がつながる同じ番号の版のSHA-256と公開版のSHA-256を比べる（v0.16.0以降。v0.15.0は比べずに、1つ前なら通知、2つ以上前なら警告を示して続ける）。
  - 一致する（このノード自身の版）：この版を `fleet export` で公開するよう計画に示して続ける。
  - 異なる：ほかの管理ノードが別の版から公開した版で、この上に署名するとその変更が失われるため、署名を拒否して何も変えない。
    - 1つ前なら、エラーは先にこのノードの版を `fleet export` で公開するよう示す。公開すれば、公開版を受け入れたノードはこれを分岐として拒否し、ほかの管理ノードは `fleet accept --supersede` で失われる変更を確かめてやり直せる。
    - 2つ以上前なら、公開版を受け入れたノードはこのノードの版を2つ以上先の版として分岐とせずに受け入れる。エラーは、このノードの版を `fleet export` で公開してから、ほかの管理ノードの変更を `fleet add`・`fleet remove` でやり直すよう示し、2つの版で異なるノードを `fleet accept --supersede` の計画と同じ分け方で示す。
  - たどれない（記録がない、壊れている、記録より前の版）：比べられない旨の警告と公開の指示を計画に示して続ける。
- チェーン記録（`fleet-chain.json`、状態と同じ場所）：公開先URLを持つ名簿を受け入れた状態を保存するたびに、受け入れた版と同じ保存で置き換えた版の番号・SHA-256・`previous_sha256` を加え、受け入れ済みの版から `previous_sha256` でつながる版だけを新しい順に32件残す（ほかのフリートや置き換えた分岐の版は残さない）。`state.json` より先に書き、記録の書き込みに失敗した保存は状態を変えない。残す版がない保存（受け入れ済みの名簿がなくなる `fleet leave` など）で削除する。記録が欠けても壊れていても比べられる範囲が狭まるだけで、受け入れ済みの名簿からダイジェストでつながらない項目は使わない。状態スキーマはv4のままで、v0.15.0はこのファイルを読まないため、戻してもそのまま使える。
- 公開版が受け入れ済みの版と同じ：その旨を計画に示して続ける。
- 公開版が新しく、受け入れ済みの版につながる（ちょうど1つ先で `previous_sha256` が受け入れ済みの版のSHA-256と一致する、または2つ以上先）：先にそれを受け入れ（固定も名簿のルートに従う）、受け入れた版の変更を計画に示し、その上に署名する。`fleet approve` も拒否せずにこうする。
- 公開版が分岐している（[分岐と置き換え](#分岐と置き換え)）：拒否し、公開先の `roster.json`・`roster.json.sig`・`fleet-root.pub` を `<dir>` へ取得するよう案内する。
- 公開版がこのノードの署名鍵のルートを含まない：拒否し、`fleet sync <公開先URL>` で受け入れるよう案内する。
- 取得・検証に失敗した：拒否し、`fleet export` でこのノードの版を公開するか、`--offline` で確かめずに署名するよう案内する。
- 取得した版の古さの警告は出さない。どの拒否でも何も保存しない。

公開先URLを持つ版に署名する計画は、次にどの管理ノードが署名するよりも前に、この版を `fleet export` で公開先に置くよう示す。公開は利用者の手順で、公開先へ書き込むコマンドはない。

### 管理ノードの同期

`fleet sync` は管理ノードを拒否しない。フリートを固定して名簿を受け入れたノードであれば、固定したいずれかのルートが署名した新しい版を、[フリート同期フェーズ4](#フリート同期フェーズ4v0130以降)と同じ規則で受け入れる。署名鍵のルートを含まない版を受け入れると、フェーズ5と同じく署名鍵の記録を除く。管理ノードが署名してから公開するまでの間、その管理ノードでの `fleet sync` は公開版が古いためロールバックとして失敗し（終了コード1）、公開した後は成功する。`fleet sync` は再固定も置き換えもしない。

### 分岐と置き換え

- 受け入れ済みの名簿か受け取った名簿のどちらかが公開先URLを持つ場合、すべてのノードの受け入れ（`fleet accept`・`fleet sync`・署名前の取得）は、次の名簿を分岐として拒否する。
  - 受け入れ済みと同じ版で、SHA-256が異なる。
  - 受け入れ済みの版Nに対する版N+1で、`previous_sha256` が受け入れ済みの版のSHA-256と一致しない。
- 分岐のエラーは `the fleet forked; rejected` とし、`fleet accept --supersede <dir>` を案内する。2つ以上先の版は前の版とのつながりを確かめない。受け入れ済みより古い版はロールバックとして、`--supersede` があっても拒否する。
- 既知の制限：管理ノードAが未公開の版を持つ間にもう一方の管理ノードBが公開し、Aがチェーン記録でその版までたどれない（未公開の版が32を超える、記録を消した、v0.15.0以前で受け入れた版をたどる）と、Aは比べられないため警告だけを示して署名を続ける（v0.15.0では、未公開の版が2つなら通知だけ、3つ以上なら警告だけを示す）。たどれないのは公開版がAの版より2つ以上前のときだけで、Aの版を公開すると、Bの版を受け入れたノードは2つ以上先の版としてつながりを確かめずに受け入れ、Bの変更は失われる。Aの版はBの版より新しいため、`--supersede` では戻せない。Gitで公開すると、Aのpushはpullするまで拒否されるため、この場合に気づける。HTTPSで直接公開する場合は、署名のたびに公開する。
- 公開先URLを持たないフリートでは、同じ版で内容が異なる名簿をv0.14.0と同じく案内なしで拒否し、`--supersede` は効果を持たない。
- `fleet accept --supersede <dir>` は、分岐した名簿を受け入れ済みの版と置き換えて受け入れる。その他の検証は `fleet accept` と同じ。管理ノードでは、計画に失われるノードの変更を、このノードの版だけにあるノード、受け取った版だけにあるノード、両方で異なるノード、共通アカウントの違いに分けて示し（なければ失われる変更がないと示す）、利用者がこのノードの変更をやり直せるようにする。一般ノードでは通常の受け入れと同じ変更を示す。確認の文言は置き換える版と受け取った版の番号を含む。
- 分岐していない名簿では、`--supersede` は通常の `fleet accept` と同じに動く。

### 端末・確認・終了コード

- `fleet publish-url set` は `fleet sign` と同じく、`--dry-run` でなければ計画の前に実端末を要求し、`yes` の後にネイティブ `ssh-keygen` がパスフレーズを求めて署名する。
- `fleet accept --supersede` は、計画の後で確認が必要な場合だけ実端末を要求する。
- 署名前の取得で受け入れた版と署名した版は、`yes` の後に1回で保存する。
- 終了コードは成功・変更なし0、実行失敗・拒否・辞退1、使用法エラー2。実行失敗・拒否には、取得の失敗、分岐、署名鍵のルートを含まない公開版、すでに設定されている公開先URL、ロールバックを含む。使用法エラーには `fleet publish-url set` の形の誤ったURLを含む。

### 更新と戻しの制限

- v0.14.0以前のノードはスキーマ3の名簿を `upgrade SSH KeyFlow` として拒否する。`fleet publish-url set` の前に、すべてのノードをこの機能を含む版へ更新する。
- スキーマ3の名簿を受け入れたノードの `state.json` は、v0.14.0以前では読めない（受け入れた名簿を拒否する）。更新の前に `state.json` を別の場所へ控える。ダウングレードにはその控えが必要で、控えた後の受け入れ・署名は戻した状態に含まれない。
- 公開先URLを持たないフリートの名簿・状態は、v0.14.0と変わらない。動作も変わらないが、管理ノードでの `fleet sync` は拒否せずに同期する（[管理ノードの同期](#管理ノードの同期)）。

## LAN内の配信（v0.17.0以降）

この節はv0.17.0以降に適用し、v0.16.0以前の版には含まれない。設計判断は[ADR 0011](adr/0011-lan-roster-serving.md)（[ADR 0009](adr/0009-static-roster-distribution.md)のHTTPSに限る配布を更新）。名簿を受け入れたノードが `fleet serve` で3ファイルを平文HTTPで配信し、同じネットワークのほかのノードが `fleet sync http://...` で取得する。HTTPSの配信場所を用意せずに、手作業のコピーをなくす。サービスとしての登録、書き込み、認証、TLSは含まず、状態スキーマはv4のまま変えない。SSHファイルの書き込みは増えない。

### コマンド

| コマンド | 入力 | 効果 |
| --- | --- | --- |
| `fleet serve` | 任意 `--listen <host:port>`（既定 `:7423`） | 受け入れ済みの版の `roster.json`・`roster.json.sig`・`fleet-root.pub` を平文HTTPで配信する。中断されるまで前面で動く |
| `fleet sync <url>` | [フリート同期フェーズ4](#フリート同期フェーズ4v0130以降)と同じ | `<url>` に `https://` に加えて `http://` を受け付ける |

- `fleet serve` は名簿を受け入れたノード（管理ノードに限らない）で使う。3ファイルは `fleet export` が書くバイト列のままで、要求ごとに状態から読む。`fleet sign`・`fleet accept`・`fleet sync` などで受け入れ済みの版が変わると、再起動なしで次の要求から新しい版を返す。実行中にこのノードがフリートを離れて（`fleet leave`）受け入れた名簿がなくなると、それに気づいた要求には404を返し、実行中の要求を最大5秒待って終えてから、その旨のエラーを標準エラーへ1行出して終了コード1で終わる。`state.json` がない場合もフリートがないものとして同じく扱う。要求がなくても約30秒ごとに状態を確かめ、同じく終わる。
- 起動時に、配信を始めた版、`fleet sync` に渡すURL（すべてのインターフェースで待ち受ける場合は、このマシンのループバックとリンクローカル以外のアドレスごとに `http://<アドレス>:<ポート>/`）、ファイアウォールでポートを許可する注意、ポートに届く相手が名簿を読めることを標準出力へ表示する。
- 状態を変えないため、確認も実端末も要らず、`--dry-run` とJSON出力はない。状態の移行の予告は標準エラーへ出す。アプリはサービスとして登録しない。常駐のさせ方はガイドに載せる。
- `fleet sync` の `http://` のURLにも、`https://` と同じ形の規則（絶対URL、ユーザー情報・クエリ・フラグメントなし、末尾の `/` の補完）を適用する。取得後の検証、確認なしの受け入れ、再固定しないこと、SSHファイルを書かないことは変わらない。
- `fleet publish-url set` と[署名前の取得](#署名前の取得)は `https://` だけのまま。`fleet serve` はノードへ届けるための追加の経路で、公開先ではない。

### 通信

- `/roster.json`・`/roster.json.sig`・`/fleet-root.pub` への `GET` と `HEAD` だけに状態200で応じる。ほかのメソッドには405（`Allow: GET, HEAD`）、ほかのパスには404を返す。状態を読めない（壊れた `state.json` など）要求と、受け入れた名簿を書き出せない（署名したルートが固定されていないなど、アプリが書かない状態）要求には500を返して標準エラーへ記録し、配信は続ける。一覧、書き込み、ほかの状態は返さない。応答は `Cache-Control: no-store` を持つ。
- 要求ごとに、UTC時刻・接続元・メソッド・パス・状態を1行で標準エラーへ記録する。
- `fleet sync` のリダイレクトは5回までで、`https://` か `http://` でなければならない。それまでのいずれか（最初のURLを含む）が `https://` だった場合、`http://` へのリダイレクトを拒否する。
- 平文HTTPのため、ポートに届くものは名簿の内容（ノード名・アドレス・公開鍵）を読め、経路上で改ざん・遮断できる。改ざんは署名の検証で拒否され、遮断や古い版の配信（管理ノードでないノードが配信する版の遅れを含む）は `--max-age` の警告で検知する。信頼できるネットワークでだけ使う。

### 終了コード

- `fleet serve` は、受け入れた名簿がない、または待ち受けられない（ポートが使用中など）とき、待ち受ける前に1で終了する。実行中にこのノードがフリートを離れたときも1で終了する。状態を一時的に読めないだけでは終了しない。引数・使用法エラー（余分な引数、未知のフラグ）は2。Ctrl+Cなどの中断ではOSの既定どおりに終了し、その終了コードは契約に含めない。
- `fleet sync` の終了コードは[フリート同期フェーズ4](#フリート同期フェーズ4v0130以降)と同じ。v0.16.0以前は `http://` のURLを使用法エラー（2）とする。

### 更新と戻しの制限

- 名簿・状態の形式は変わらない。v0.16.0以前のノードも `fleet serve` が配信する版を `fleet accept` で受け入れられるが、`fleet sync http://` は使えない。戻しても状態はそのまま使える。

## ローカル鍵の安全条件と保存

作成はネイティブ `ssh-keygen -t ed25519` を使い、空のパスフレーズも許容する。生成先は `keys/id_ed25519_<安全化した管理名>_<UTC時刻>` と衝突時の数値suffix。両パスと保存済み予約を調べ、確認後にも再検査する。既存ファイルを上書き・自動採用しない。

副作用前に作成意図・固定ID・パスを `planned` として保存し、`pending` で生成を記録する。再開は同じパスを使い、ファイルなしなら生成、秘密鍵のみならネイティブ `ssh-keygen -y` で導出して欠けた公開鍵を排他的に新規作成する。ペアがあれば再生成せず照合する。公開鍵のみ、空・非通常ファイル、記録済み指紋・ダイジェストの変更、観測済みファイルの消失は要確認で停止する。部分ファイルを自動削除せず、未完了の作成があれば別の鍵ペアを新規作成しない。

取り込みは明示した公開鍵を `ssh-keygen -l -E sha256` で検証し、秘密鍵から `ssh-keygen -y` で導いた公開鍵の指紋と一致させる。元ファイルは移動・書き換えない。保存前に指紋と秘密鍵ダイジェストを再検査し、欠落・置換を成功と扱わない。ローカル鍵ファイルの削除や自動整理のAPIは設けない。

変更全体は `state.WithLock` の排他 `state.lock` で保護し、確認・作成・保存中も保持する。LockedStoreはロック外で使わず、ロックを入れ子にしない。既存ロックを自動削除せず、変更時だけ書き込み可能性を確認する。状態は検証後、同一ディレクトリの一時ファイルへ書き込み・同期し、直前の正当な状態を原子的に `.bak` へ保存してから `state.json` を置き換える。バックアップ失敗時は現在状態を置き換えない。利用者は操作中に対象鍵パスを並行編集しない。

## 検証と公開

CONTRIBUTINGのGoテスト・vet、Portable / インストーラーテスト、6ターゲットビルドを適用する。テストは一時ホームと代替プロセスを使い、実ユーザーのSSHデータ、PATH、プロファイル、接続先を変更しない。旧スキーマの非変更読込と予告、アーカイブと縮小した移行、正確な直前バックアップ、読み取りの非変更性、鍵作成再開と同一性検証、廃止したコマンドの使用法エラーを確認対象に含める。

結果・対象コミット・環境・未検証範囲は `docs/verification.md` に記録する。過去の自動登録・ガイド・TUI・ホスト鍵固定の検証記録は履歴であり、現行機能の契約ではない。クロスビルドは各OS実機でのネイティブ鍵作成の実行証拠と区別する。

公開はmainへ統合・検証済みのコミットに対する注釈付き `vMAJOR.MINOR.PATCH` タグを使う。準備PRの統合から、最終候補の検証、タグ作成・公開、公開後の監査とその記録の統合までの手順・完了条件・承認範囲は [AGENTS.mdのTags and releases](../AGENTS.md#tags-and-releases) を正とする。準備記録は検証したソースのコミットを参照し、最終タグのコミットはタグ・リリース情報と公開後の記録に残す。監査文書の追加でmainがタグより先へ進んでも、公開済みタグはビルド元を指したまま保持する。`v*` タグのpushはCI後の自動公開を開始する。プレリリースはlatestにせず、安定版latestはより新しい安定版へ進める。公開済みタグ・バイナリアセットは不変で、修正は新バージョンで出す。公開後に配布物・チェックサム・内部バージョン・タグ・ソースコミットの一致を確認する。開発ビルドは引き続き `dev` と表示する。
