# CLIの使い方

[简体中文](../zh-CN/guides/cli.md) · [English](../en/guides/cli.md) · 日本語

[ドキュメント一覧](../README.md)

## コマンドの例

SSH KeyFlowはCLIだけで操作します。各コマンドの詳細は `--help` を参照してください。引数なしで起動するとヘルプを表示します。

例の名前・パスは自分の環境へ置き換えてください。以下は目的別の例で、全ブロックを続けて実行する手順ではありません。初回は[チュートリアル](../tutorials/first-connection.md)を使ってください。

### ヘルプ・版・一覧

```sh
ssh-keyflow --help
ssh-keyflow --version
ssh-keyflow keys list
ssh-keyflow keys list --json
```

### 鍵の作成・取り込み・公開鍵表示

作成と取り込みは必要な方を選びます。取り込みには公開鍵と秘密鍵の両方のパスが必要です。

```sh
ssh-keyflow keys create --name laptop
ssh-keyflow keys import --name existing --public /absolute/path/id_ed25519.pub --private /absolute/path/id_ed25519
ssh-keyflow keys public --key laptop
```

`keys public` は公開鍵を1行で標準出力へ出します。ファイルのコメントは含めません。リダイレクトやクリップボードへのパイプに使えます。

```sh
ssh-keyflow keys public --key laptop > laptop.pub
ssh-keyflow keys public --key laptop | pbcopy            # macOS
ssh-keyflow keys public --key laptop | Set-Clipboard     # Windows PowerShell
```

### 中断した鍵作成の再開

```sh
ssh-keyflow resume --id creation-example
```

IDは `keys list` に表示される未完了のローカル鍵作成IDに置き換えてください。

## 管理からの削除

```sh
ssh-keyflow keys remove --key existing
```

確認後に鍵を管理対象から外します。鍵ファイル・SSH設定・接続先の公開鍵登録は変更せず、SSHアクセスを失効させません。ファイルが見つからない鍵も管理から削除できます。同じ鍵ペアは `keys import` で再び管理できます（新しいIDになります）。

v0.12.0以降では、ノード記述の接続元鍵に使っている鍵は削除できません。先に `node set` で別の鍵に変更してください。

鍵は固定IDまたは一意の管理名で指定します。曖昧な名前を自動選択しません。変更操作（create / import / remove / resume）には確認用の実端末が必要です。パスフレーズはOSの `ssh-keygen` に直接入力します。`keys list` と `keys public` はリダイレクトでき、読み取りだけで保存領域を作成・移行しません。

## フリートのコマンド（v0.12.0以降）

v0.12.0以降には、署名した名簿をノード間でファイルとして受け渡す `node` / `fleet` コマンドがあります。

```sh
ssh-keyflow node set --name laptop --roles client --key laptop
ssh-keyflow node show --json
ssh-keyflow fleet show --json
```

v0.17.0以降では、`node update` が既存のノード記述のうち指定したフラグのフィールドだけを変更し、ほかは保持します（`node set` は引き続き記述全体を置き換えます）。リストは指定すると全体を置き換えます。変更は、管理ノードでは `fleet sign`、ほかのノードでは `fleet join` で名簿へ送り、配布した版を各ノードで `fleet apply` します。

```sh
ssh-keyflow node update --roles client,remote --addresses laptop.lan --dry-run
ssh-keyflow node update --login-account ""
```

v0.13.0以降のフェーズ2では、`fleet apply` が受け入れた名簿を `authorized_keys`・専用のknown_hosts・SSH configへ適用します（`--dry-run`、`--remove`）。フェーズ3では、`fleet approve` と `fleet join <host[:port]>` が合言葉で認証した1回の接続で新しいノードを加えます（v0.17.0以降は、フリートを固定したノードで `fleet join` を実行すると、名簿の自分の項目を更新します）。フェーズ4では、`fleet sync <https-url>` がHTTPSで配信された名簿の新しい版を確認なしで受け入れます。フェーズ5では、`fleet remove <node-name-or-id>` がノードを除き、`fleet root add <public-key-file>` / `fleet root retire <fingerprint>` がルートを加え・除いた版に署名し、`fleet root use <private-key-file>` が署名に使うルート鍵を切り替え、`fleet accept --repin <dir>` が固定していないルートの名簿を受け入れます。v0.14.0以降の `fleet leave` は、このノードのフリートを状態から除き、ルート鍵ファイルを移して、別のフリートで `fleet init` または `fleet join` を実行できるようにします（`--dry-run`、`--abandon-fleet`）。v0.15.0以降では、`fleet publish-url set <https-url>` が名簿に公開先URLを記録し、管理ノードの署名コマンドが署名の前に公開版を取得します（`--offline` で省略）。`fleet accept --supersede <dir>` は分岐したフリートでこのノードの版を公開版に置き換え、`fleet sync` は管理ノードでも使えます。v0.17.0以降では、`fleet serve` が名簿を受け入れたノードから受け入れ済みの版を平文HTTPで配信し（`--listen`、既定 `:7423`）、`fleet sync <url>` は `https://` と `http://` のどちらのURLも受け付けます。

手順は[フリートの名簿を作成・受け入れる](fleet.md)を参照してください。

## 廃止したコマンド

v0.11.0で `hosts`（add / list / remove / associate / dissociate / guide / pin / unpin）、`tui`、`keys import --public-only` を廃止しました。指定すると使用法エラー（終了コード2）になります。公開鍵の配置とSSH configの設定は自分で行ってください。手順の例は[チュートリアル](../tutorials/first-connection.md)にあります。

## JSONと終了コード

JSONは標準出力、診断は標準エラーへ分けます。`keys list --json` は `keys` と `creations` だけを返します。v0.12.0以降の `node show --json` は `node` と `is_admin`、`fleet show --json` は `fleet` を返します。終了コードは成功0、実行失敗・取消1、引数・使用法エラー2です。

正確な入力・出力仕様は[アプリケーション契約](../application-contract.md#cli)を参照してください。
