# SSH KeyFlow glossary

[简体中文](../../zh-CN/reference/glossary.md) · English · [日本語](../../../GLOSSARY.md)

> This page is an English overview. The authoritative glossary is the Japanese [GLOSSARY.md](../../../GLOSSARY.md); if they differ, the Japanese page wins.

[Documentation index](../README.md)

SSH KeyFlow is a CLI that manages the SSH key pairs on this machine and shows public keys in a form you can copy. The English documentation uses the terms below consistently.

| English term | Canonical term (GLOSSARY.md) | Meaning | Terms to avoid |
| --- | --- | --- | --- |
| Managed key | 管理対象の鍵（Key） | A key pair on this machine, created by the tool or explicitly imported by the user. Its fixed ID, fingerprint, public and private key paths, private key digest and origin (created or imported) are saved. Private key contents are not saved. | Public-only key (公開鍵のみの鍵, retired in v0.11.0) |
| Import | 取り込み（Import） | Verifying an existing public and private key pair and adding it to management without moving the files. Importing a public key alone is not provided. | |
| Local key creation | ローカル鍵作成（Creation） | Key creation with the native ssh-keygen, together with the saved progress used to resume with the same ID and paths after an interruption. It is the only operation `resume` handles, and it is removed from the state when completed. | |
| Removal from management | 管理からの削除（Removal） | Removing a key from the managed list. Key files, SSH configuration and public keys already placed on other machines are not changed, and SSH access is not revoked. | Local key deletion (ローカル鍵の削除) |
| Local key deletion | ローカル鍵の削除 | Removing public and private key files from the machine running the app. Not part of the current features. | Removal from management (管理からの削除) |
| Manual public key deployment | 手動の公開鍵配置 | The user appending the output of `keys public` to the destination's `authorized_keys` or similar. The app neither performs nor verifies it. | |
| Previous-state backup | 直前状態のバックアップ | `state.json.bak` written when the state is saved: a rolling copy of the bytes of the last valid state. | |
| Migration archive | 移行アーカイブ（Migration archive） | `state.v<N>-<UTC time>.json`, a `state.json` in an older schema (v1 to v3) written out before the first save. It is never overwritten or deleted automatically, and keeps the original bytes, including the v1 / v2 destinations and history not carried over to v3. Restore it manually when downgrading. | Backup (バックアップ; distinguish it from `state.json.bak`) |

For the exact wording of each term, see the authoritative [GLOSSARY.md](../../../GLOSSARY.md#language) (Japanese).

## Fleet sync terms (ADR 0008)

These terms come from [ADR 0008](../../adr/0008-signed-fleet-roster.md) (Japanese, accepted) and are used by v0.12.0 fleet sync phase 1 and v0.13.0 phases 2 to 5.

| English term | Canonical term (GLOSSARY.md) | Meaning | Terms to avoid |
| --- | --- | --- | --- |
| Fleet | フリート（Fleet） | The user's nodes that pin the same fleet root key as their trust anchor. | |
| Node | ノード（Node） | A machine enrolled in the fleet. Its roles are client, remote, or both. | |
| Admin node | 管理ノード（Admin node） | A node that holds the fleet root key and signs the roster. | |
| Client | 接続元（Client） | The role of a machine you SSH from. The public key of a managed key, created or imported, is listed in the roster. | Host (in OpenSSH, `Host`, host keys and `known_hosts` refer to the destination) |
| Remote | 接続先（Remote） | The role of a machine that accepts SSH through sshd. Its existing host public keys are listed in the roster, and client public keys are accepted through the managed block in `authorized_keys`. | Confusing it with the destination records retired in v0.11.0 |
| Fleet root key | フリートルート鍵（Fleet root key） | The passphrase-protected key on an admin node that signs the roster. Every node pins only this public key and any registered backup root public keys as trust anchors. | |
| Pin | 固定（Pin） | Saving the fleet root public key and fleet ID in the state as the trust anchor after the user confirms the fingerprint. The first roster acceptance pins them; later rosters are accepted only when signed by a pinned key. In phase 5 (v0.13.0 and later), the pins follow the roots of each accepted roster. | |
| Node description | ノード記述（Node description） | This machine's name, roles, keys and remote details as a node, saved in the state by `node set` or `node update`. | |
| Node description file | ノード記述ファイル（Node description file） | The unsigned `node.json` written to hand a node description to the admin node. The admin compares its fingerprints with `node show` before adding it to the roster. | |
| Roster | 名簿（Roster） | A versioned document, signed by the fleet root key, listing the nodes with their public keys, host public keys, roles and login accounts. | |
| Managed block | 管理ブロック（Managed block） | A delimited range in `authorized_keys` owned by the tool. Lines outside the block are never changed. | |
| App-owned file | 専用ファイル（App-owned file） | `fleet_known_hosts` and `fleet_config`, which `fleet apply` writes in `~/.ssh/ssh-keyflow/`. Their header holds the fleet ID, version and digest; a same-named file without it, or edited by hand, is not touched. They are separate from v0.10.0's `known_hosts` and `config`. | |
| Marked Include | 印付きInclude（Marked Include） | The marker comment and `Include ~/.ssh/ssh-keyflow/fleet_config` that `fleet apply` adds at the top of `~/.ssh/config`. `fleet apply --remove` deletes only these two lines and keeps an unmarked Include the user wrote. | |
| Break-glass key | 予備の鍵（Break-glass key） | A key in `authorized_keys` that the user keeps outside the managed block so login still works if the block breaks. Without one, `fleet apply` refuses to write as a remote. | |
| Join code | 合言葉（Join code） | The 12 one-time digits that `fleet approve` shows and the new node types into `fleet join`. SPAKE2 authenticates both sides with it, and it serves one connection. | |
| Relay | 中継サーバー（Relay） | An untrusted server that ADR 0008 made the default for passing signed rosters and the join code exchange. [ADR 0009](../../adr/0009-static-roster-distribution.md) (Japanese) drops it: the app provides none, and `fleet sync` fetches the roster from any place served over HTTPS. Whoever serves it can withhold updates but cannot forge keys. Since [ADR 0011](../../adr/0011-lan-roster-serving.md) (Japanese), `fleet sync` also accepts `http://` from a node running `fleet serve`; that is LAN serving, not a relay (v0.17.0 and later). | |
| Roster roots | 名簿のルート（Roster roots） | The fleet root public keys a roster lists (1 to 8); for a roster without `roots` (schema 1), the signing root alone. Each node's pins follow this list (phase 5, v0.13.0 and later). | |
| Backup root key | 予備ルート鍵（Backup root key） | A fleet root key whose private key is kept away from the admin node (for example offline) and that `fleet root add` added to the roster's roots. Every node pins it, so after losing the admin node another node can keep signing with `fleet root use`. | Break-glass key (予備の鍵, a key in `authorized_keys`) |
| Root rotation | ルート鍵の更新（Root rotation） | The procedure of adding a new root with `fleet root add`, switching signing with `fleet root use`, waiting until every node has accepted a version signed by the new root, then removing the old root with `fleet root retire`. There is no dedicated command. | |
| Repin | 再固定（Repin） | Accepting a roster signed by an unpinned root with `fleet accept --repin`, after the user checks the fingerprints, and setting the pins to the roster's roots. Used on a node that missed the version adding a new root. `fleet sync` never repins. | |
| Node removal | ノードの除外（Node removal） | Signing the next roster version without a node with `fleet remove`. There is no revoked list; other nodes drop its keys when they accept the version and run `fleet apply`. | Removal from management (管理からの削除, removing a key from management) |
| Co-admin node | 共同管理ノード（Co-admin node） | A second or further admin node that signs with one of the roster's roots set by `fleet root use`. Each admin node fetches the version at the publish URL before signing and signs on top of versions other admin nodes signed (v0.15.0 and later). | |
| Publish URL | 公開先URL（Publish URL） | The HTTPS location recorded in the roster (schema 3) where versions are published. `fleet publish-url set` sets it; admin nodes fetch from it before signing and every node fetches from it with `fleet sync` (v0.15.0 and later). | |
| Fork | 分岐（Fork） | In a chained roster, two admin nodes signing separately from the same version, producing a version with the same number but different content, or a next version whose previous-version digest does not match. The version a node has not accepted is rejected (v0.15.0 and later). | |
| Supersede | 置き換え（Supersede） | After a fork, replacing this node's version with the published one with `fleet accept --supersede`. On an admin node it first lists the node changes that will be lost. `fleet sync` never supersedes (v0.15.0 and later). | |
| Chain record | チェーン記録（Chain record） | `fleet-chain.json` next to the state, keeping the version, SHA-256 and `previous_sha256` of the newest 32 versions accepted in a fleet with a publish URL. The fetch before signing follows it to check whether an older published version is one this node's version descends from. It is separate from the state (`state.json`); a missing record only narrows what can be compared (v0.16.0 and later). | Backup (バックアップ; it is never used to restore the state) |
| LAN serving | LAN内の配信（LAN serving） | A node that has accepted a roster serving the accepted version's three files read-only over plain HTTP with `fleet serve`, and nodes on the same network fetching them with `fleet sync http://…`. The signature prevents forgery, but anyone who can reach the port can read the roster. It is not a publish URL (v0.17.0 and later). | Relay (中継サーバー) |
