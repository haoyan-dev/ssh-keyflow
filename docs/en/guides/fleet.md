# Creating and accepting a fleet roster

[简体中文](../../zh-CN/guides/fleet.md) · English · [日本語](../../guides/fleet.md)

[Documentation index](../README.md)

> This page describes fleet sync phase 1, added in v0.12.0. It is not in v0.11.0 or earlier. Step 5 (phase 2), joining with a code (phase 3), step 6 (phase 4) and step 7 (phase 5) were added in v0.13.0 and are not in v0.12.0 or earlier. Step 8 (leaving a fleet) was added in v0.14.0 and is not in v0.13.0 or earlier. Step 9 (several admin nodes) was added in v0.15.0 and is not in v0.14.0 or earlier.

A fleet is a set of your machines (nodes) that pin the same fleet root key as their trust anchor. The admin node signs the roster (the list of nodes and public keys), and the other nodes receive the roster as files and accept it after verifying it with the pinned root public key. Phase 1 stops at creating and distributing the roster; it does not write `authorized_keys`, known_hosts or SSH config. Step 5's `fleet apply` applies the roster to them. For terms, see the [glossary](../reference/glossary.md).

## Prerequisites

- Signing and verification require OpenSSH 8.4 or later. The first `ssh-keygen` on PATH is used, and its version is checked with `ssh -V` in the same directory. `--dry-run`, for example `fleet init --dry-run`, shows the path and version of the `ssh-keygen` that will be used.
- Commands that change the state show a plan, then ask for `yes` on a real terminal. With `--dry-run`, only the plan is shown and nothing is changed.
- The first time anything in v0.12.0 or later changes the state (not only fleet commands, but also key creation and so on), the v0.11.0 `state.json` (schema v3) is kept as `state.v3-<UTC time>.json` and the state is then saved as v4. v0.11.0 and earlier cannot read v4. Read [Data, migration and recovery](data-and-recovery.md) first.

## 1. Set the node description on each machine

A client is the side that connects over SSH; a remote is the side that is connected to. A client needs a managed key (`keys create` or `keys import`).

```sh
# A node that is only a client
ssh-keyflow node set --name laptop --roles client --key laptop

# A node that is both a client and a remote
ssh-keyflow node set --name desk --roles client,remote --key desk --addresses desk.lan,192.0.2.10
ssh-keyflow node show
```

A remote's host public keys are read from the `HostKey` lines of `sshd_config` (default `/etc/ssh/sshd_config` on Unix, `%ProgramData%\ssh\sshd_config` on Windows). If it is elsewhere, specify `--sshd-config`. Specify `--port` if the port is not 22, and `--login-account` if it differs from the shared login account. Give list values as one comma-separated value.

### Change an existing node description (v0.17.0 and later)

`node set` replaces the whole description, so any value left out is dropped. In v0.17.0 and later, `node update` changes only the given fields and keeps the others, such as the name and key, and the node ID.

```sh
# Add the remote role to a client-only node
ssh-keyflow node update --roles client,remote --addresses laptop.lan --dry-run
ssh-keyflow node update --roles client,remote --addresses laptop.lan

# Set a login account, or return to the common account
ssh-keyflow node update --login-account deploy
ssh-keyflow node update --login-account ""
```

A given `--roles` or `--addresses` replaces the whole list. `--key` replaces all saved client keys with the one named; without it, all of them are kept. If a kept key is unusable, the update fails without saving; restore that key's files, or name another usable managed key with `--key`. Dropping a role also drops its fields. `--sshd-config ""` returns to the default `sshd_config`, and `--port 22` to the default port. The plan shows each changed field as `old -> new` (keys as an `old` and a `new` list, one key per line); when nothing changes, it ends without asking. The roster does not change by itself; after saving, the output names the path for this node. On the admin node, run `fleet sign`, distribute the new version (step 4, or `fleet sync` in step 6) and run `fleet apply` on the nodes. On another node, send the change as in "Instead of 3 and 4: join with a code" below: run `fleet approve` on the admin node and `fleet join <admin>` here (both nodes need v0.17.0 or later). Or copy the `node export` directory to the admin node as in step 3, run `fleet add` and distribute the new version. Other nodes see the change after accepting it and running `fleet apply`. Outside a fleet there is no reminder.

## 2. Create the fleet on the admin node

Choose one machine to sign the roster.

```sh
ssh-keyflow fleet init --login-account user --dry-run
ssh-keyflow fleet init --login-account user
```

`--login-account` is the shared login account used on all remotes. The fleet root key is created at `~/.ssh/ssh-keyflow/fleet/root_ed25519`, and `ssh-keygen` asks for its passphrase directly. An empty passphrase is not allowed. This key cannot be recreated, so back up the whole `~/.ssh/ssh-keyflow/` to an access-restricted location.

If only signing failed, running the same command again signs version 1 with the key already created. After changing the admin node's own node description, sign the next version with `fleet sign`.

## 3. Add other nodes to the roster

On the machine to add, write the node description file and copy it to the admin node.

```sh
ssh-keyflow node export --out ./desk-node
```

On the admin node, add it and sign the next version.

```sh
ssh-keyflow fleet add ./desk-node
```

Compare the name, roles and fingerprints shown with `node show` on the machine being added, then enter `yes`. Adding the same node again is a replacement, and the plan shows each changed field as `old -> new` (keys as an `old` and a `new` list, one key per line).

## 4. Distribute and accept the roster

On the admin node, write the roster and copy it to the machine that will accept it.

```sh
ssh-keyflow fleet export --out ./roster
```

This creates three files: `roster.json`, `roster.json.sig` and `fleet-root.pub`. `--out` must be a missing or empty directory. On the accepting machine, run the following.

```sh
ssh-keyflow fleet accept ./roster --dry-run
ssh-keyflow fleet accept ./roster
ssh-keyflow fleet show
```

The first time, the root public key fingerprint and fleet ID are shown. Check that they match `fleet show` on the admin node, then enter `yes`. This pins the root, and after that only rosters signed by the pinned root are accepted.

`fleet show` marks this node with `*`, and its "SSH aliases on this node (after fleet apply)" section lists each `ssh <name>` this machine can use after `fleet apply` (step 5) and where it connects. Only nodes with the remote role are targets. When the list is empty, it says why.

`roster.json` is handled as the signed bytes. If Git line-ending conversion or an editor changes it, it is rejected as a non-canonical roster.

## Instead of 3 and 4: join with a code (v0.13.0 and later)

This step is phase 3, added in v0.13.0, and is not in v0.12.0 or earlier. It replaces copying files in steps 3 and 4 with one connection on the same network. After `node set` (step 1) on the new machine, run this on the admin node:

```sh
ssh-keyflow fleet approve
```

It shows the listening port (default 7422), this machine's addresses and a 12-digit join code such as `4821-9067-3315`. Allow connections to the port in your firewall. On the new machine, run the command with one of the shown addresses and type the code:

```sh
ssh-keyflow fleet join 192.0.2.10
```

The admin node shows the same plan as `fleet add`. Compare the name, roles and fingerprints with `node show` on the new machine, then enter `yes` and the passphrase. The new machine then shows the root fingerprint and fleet ID; compare them with `fleet show` on the admin node before entering `yes`.

- A code serves one connection. After a typo or a timeout (default 10 minutes, `--timeout`), run `fleet approve` again for a new code. Someone without the code who connects ends that one attempt.
- The code is typed on the terminal, never passed as an argument, so it stays out of shell history.
- On a machine that already pins a fleet, `fleet join` updates its own entry in the roster (v0.17.0 and later; in v0.16.0 and earlier it cannot join; update it with steps 3 and 4). After changing roles, addresses, the login account or keys with `node update` (or `node set`) in step 1, run `fleet approve` on the admin node and `fleet join <admin node address>` on this machine. The admin node's plan shows each changed field as `old -> new` (keys as an `old` and a `new` list, one key per line); compare them, then enter `yes` and the passphrase. This machine accepts the new version under its pinned roots without a root confirmation. Then run `fleet apply` (step 5).
  - An update needs v0.17.0 or later on both this machine and the admin node. A v0.16.0 or earlier admin node cannot read the request and ends without changing anything. A first join works with v0.16.0 and earlier admin nodes.
  - A machine that pins another fleet is refused by the admin node. To move to that fleet, run `fleet leave` (step 8) first.
  - Admin and co-admin nodes update their own entry with `fleet sign`, not `fleet join`.
  - In a fleet with a publish URL (step 9), publish with `fleet export` after `fleet approve`.

## 5. Apply the roster to SSH files (v0.13.0 and later)

This step is phase 2, added in v0.13.0, and is not in v0.12.0 or earlier. Run it on each node that accepted the roster.

```sh
ssh-keyflow fleet apply --dry-run
ssh-keyflow fleet apply
```

It writes according to this node's roles in the roster.

- Remote (`remote`): it writes a managed block (from `# BEGIN ssh-keyflow fleet …` to `# END …`) listing the other clients' keys in the login account's `~/.ssh/authorized_keys`. Lines outside the block are not changed. Run it as the login account.
- Client (`client`): it writes `~/.ssh/ssh-keyflow/fleet_known_hosts` and `fleet_config`, and adds two marked `Include` lines at the top of `~/.ssh/config`. After that, `ssh <node-name>` connects with the pinned host key.

Check the diff, then enter `yes`. The previous content of each rewritten file is kept in `<file>.ssh-keyflow.bak`. After accepting a new roster version, run `fleet apply` again; when nothing changes, it asks nothing.

- It does not write an `authorized_keys` with no key outside the managed block. Place a spare (break-glass) key there by hand first, so you can still log in if the block breaks. To write anyway, add `--no-break-glass`.
- On Windows, for an account in the Administrators group sshd reads `%ProgramData%\ssh\administrators_authorized_keys`. Apply from a terminal run as administrator.
- If you edited the managed block or the app-owned files by hand, apply refuses. To replace them with the roster's content, add `--overwrite-edited`.
- `ssh-keyflow fleet apply --remove` deletes the block, files and `Include` that `fleet apply` wrote.

## 6. Sync the roster on a schedule (v0.13.0 and later)

This step is phase 4, added in v0.13.0, and is not in v0.12.0 or earlier. It replaces copying the files in step 4 with a scheduled fetch over HTTPS. Use it on a node that has accepted a roster once (through step 4 or joining with a code).

Each time you sign the roster on the admin node, put the three exported files somewhere served over HTTPS (S3, GitHub Pages, a web server).

```sh
ssh-keyflow fleet export --out ./fleet-publish
```

Upload the files byte for byte. If you distribute them through Git, put `* -text` in `.gitattributes` so line endings are not converted. The roster is signed, so you need not trust the host serving it, but node names, addresses and public keys can be read there.

On each node, run it with the directory URL.

```sh
ssh-keyflow fleet sync https://keys.example.net/fleet/
```

A newer version is accepted without a prompt after the same checks as `fleet accept`. No SSH file is written, so review and apply it with `fleet apply` afterwards. With no change it does nothing. To run it on a schedule, set up one of the following. Schedulers may not inherit your shell's `PATH`, so give `ssh-keyflow` as an absolute path and set a `PATH` that finds `ssh-keygen`. On Windows, `Get-Command` finds the absolute path.

- Linux (cron, `crontab -e`):

  ```sh
  17 * * * * PATH=/usr/local/bin:/usr/bin:/bin /usr/local/bin/ssh-keyflow fleet sync https://keys.example.net/fleet/
  ```

- macOS (launchd): save as `~/Library/LaunchAgents/net.example.ssh-keyflow-sync.plist` and load it with `launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/net.example.ssh-keyflow-sync.plist`.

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

- Windows (Task Scheduler, PowerShell):

  ```powershell
  $action = New-ScheduledTaskAction -Execute (Get-Command ssh-keyflow).Source -Argument 'fleet sync https://keys.example.net/fleet/'
  $trigger = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Hours 1)
  Register-ScheduledTask -TaskName 'ssh-keyflow fleet sync' -Action $action -Trigger $trigger
  ```

Roster updates arrive with a delay of up to this interval. A failed fetch or a rejection exits 1 and saves nothing. A roster older than `--max-age` (default 30 days) gives a warning on stderr, because publishing may have stopped.

### Fetch from a node on the LAN (v0.17.0 and later)

In v0.17.0 and later, instead of setting up an HTTPS location, a node that has accepted the roster (it need not be the admin node) can serve it directly to nodes on the same network. On the serving node, run:

```sh
ssh-keyflow fleet serve
```

It listens on TCP port 7423 on every interface and prints a URL for `fleet sync` for each address of this machine. `--listen 192.0.2.10:8080` changes the address and port. It runs in the foreground until interrupted (Ctrl+C) and logs one line per request to stderr. It serves only the three files of the accepted version and reads them from the state on each request, so no restart is needed when `fleet sign` or `fleet sync` changes the version. It exits 1 when no roster is accepted or the port is in use. If you run `fleet leave` on this node while it runs, it notices at the next request (or within about 30 seconds without one), gives running requests at most 5 seconds to finish and exits 1. If you keep it running as below, remove that setup after leaving, unless you join a fleet again; each example below ends with how.

On the other nodes, use a printed URL. To run it on a schedule, replace the URL in the examples above.

```sh
ssh-keyflow fleet sync http://192.0.2.10:7423/
```

- **Firewall**: on the serving node, allow incoming TCP 7423. On Linux (ufw), run `sudo ufw allow 7423/tcp`; on Windows, run `New-NetFirewallRule -DisplayName 'ssh-keyflow fleet serve' -Direction Inbound -Protocol TCP -LocalPort 7423 -Action Allow -Profile Private` in an administrator PowerShell. On macOS with the application firewall on, the first listen asks whether to allow incoming connections.
- **What can be read**: this is plain HTTP, so anyone who can reach the port can read the roster's node names, addresses and public keys. The signature still rejects an altered roster, but use it only on a trusted network and do not expose it to the Internet.
- **Stale versions**: a non-admin node serves the version it has accepted. If the serving node stops or falls behind, the `--max-age` warning shows it.
- **What stays HTTPS**: the `fleet publish-url set` publish URL is `https://` only. In a fleet with a publish URL, `fleet serve` still works as an extra way to reach nodes.

The app does not install a service. To keep it running, set up one of these:

- Linux (systemd user service): save as `~/.config/systemd/user/ssh-keyflow-serve.service` and start it with `systemctl --user enable --now ssh-keyflow-serve`. To keep it running while you are logged out, run `loginctl enable-linger`.

  ```ini
  [Unit]
  Description=SSH KeyFlow fleet serve

  [Service]
  ExecStart=/usr/local/bin/ssh-keyflow fleet serve
  Restart=on-failure

  [Install]
  WantedBy=default.target
  ```

  After leaving the fleet, unless you join a fleet again, stop it with `systemctl --user disable --now ssh-keyflow-serve`, then delete `~/.config/systemd/user/ssh-keyflow-serve.service`.

- macOS (launchd): save as `~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist` and load it with `launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist`.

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

  After leaving the fleet, unless you join a fleet again, stop it with `launchctl bootout gui/$(id -u)/net.example.ssh-keyflow-serve`, then delete `~/Library/LaunchAgents/net.example.ssh-keyflow-serve.plist`.

- Windows (Task Scheduler, PowerShell): start at logon with no run-time limit.

  ```powershell
  $action = New-ScheduledTaskAction -Execute (Get-Command ssh-keyflow).Source -Argument 'fleet serve'
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
  $settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero)
  Register-ScheduledTask -TaskName 'ssh-keyflow fleet serve' -Action $action -Trigger $trigger -Settings $settings
  ```

  After leaving the fleet, unless you join a fleet again, remove it with `Unregister-ScheduledTask -TaskName 'ssh-keyflow fleet serve' -Confirm:$false`.

## 7. Back up and rotate the root key, and remove nodes (v0.13.0 and later)

This step is phase 5, added in v0.13.0, and is not in v0.12.0 or earlier. Run the signing commands below on the admin node; like `fleet sign`, they ask for `yes` and the passphrase. `--dry-run` shows the plan only. Distribute each signed version as before with `fleet export`, and each node accepts it with `fleet accept` or `fleet sync`.

> **Back up before you upgrade**: once a node accepts a roster with two or more roots (schema 2), v0.12.0 cannot read its `state.json`. Before upgrading the admin node, copy `~/.ssh/ssh-keyflow/state.json` elsewhere; going back to v0.12.0 needs that copy. While the fleet has a single root, the roster and every node's state stay readable by v0.12.0 nodes. Upgrade every node before adding a backup root.

### Add a backup root key

Register an offline backup root key so the roster can still be signed if you lose the admin node. On a machine other than the admin node, create a passphrase-protected key:

```sh
ssh-keygen -t ed25519 -f ./fleet-backup
```

Copy only `fleet-backup.pub` to the admin node and add it. Only the public key is read; a private key file is refused.

```sh
ssh-keyflow fleet root add ./fleet-backup.pub
```

Compare the fingerprint shown with `ssh-keygen -lf fleet-backup.pub` on the machine that made the key before typing `yes`. Nodes that accept this version pin both roots (check with `fleet show`). Keep the private key `fleet-backup` offline. A fleet has at most 8 roots.

### Rotate the root key

There is no dedicated command: add, switch, then retire.

1. Make a new root key (with `ssh-keygen -t ed25519` as above), run `ssh-keyflow fleet root add ./new-root.pub` on the admin node, and get that version to every node.
2. On the node that holds the new private key, run `ssh-keyflow fleet root use ./new-root`. It checks that `./new-root.pub` is a pinned root and that the private key has a passphrase, and after `yes` makes it the signing key. The key is used in place, not copied, so keep it at that path for signing. Nothing is signed at this point.
3. Sign a version with the new root (for example `fleet sign`) and check that every node has accepted it.
4. Retire the old root with `ssh-keyflow fleet root retire SHA256:…`, using the fingerprint as `fleet show` prints it. The root you sign with cannot be retired. When only the signing root is left, the roster returns to schema 1.

### If you lose the admin node

Make another node that pins the backup root the new admin node. It needs a node description from `node set` (step 1).

```sh
ssh-keyflow fleet root use /media/offline/fleet-backup
ssh-keyflow fleet remove old-admin
ssh-keyflow fleet root retire SHA256:…
```

After `fleet root use`, this node is an admin node: `fleet sign`, `fleet add`, `fleet remove` and `fleet root` sign with the backup key's passphrase. In v0.14.0 and earlier `fleet sync` no longer runs there, so remove any schedule you set up for it (in v0.15.0 and later it does run). Remove the lost admin node with `fleet remove` and its root with `fleet root retire`, then put the three exported files at the same HTTPS location.

### Remove a node

```sh
ssh-keyflow fleet remove laptop
```

Give the name or node ID. The admin node cannot remove itself. When each node accepts this version and runs `fleet apply`, the node's keys and host entries are removed. The removed node itself is not changed; to clean up its files too, run `fleet apply --remove` there. To add it back, use `fleet add` (step 3).

### If a node missed the version with a new root

A node that did not accept the version adding a new root, and then receives a version signed by that root, rejects it and points to `fleet accept --repin <dir>`. `fleet sync` does not accept it either. Copy the admin node's `fleet export` output, compare the fingerprints shown with `fleet show` on the admin node, then type `yes`.

```sh
ssh-keyflow fleet accept --repin ./roster
```

## 8. Leave a fleet (v0.14.0 and later)

This step was added in v0.14.0 and is not in v0.13.0 or earlier. It removes this node's fleet from its state so the node can run `fleet init` or `fleet join` for another fleet. If you ran `fleet init` by mistake, follow [Troubleshooting](troubleshooting.md#i-ran-fleet-init-by-mistake-v0140-and-later).

On a node where you ran `fleet apply`, remove what it wrote first. `fleet leave` writes no SSH files, and while they remain it refuses and points to `fleet apply --remove`.

```sh
ssh-keyflow fleet apply --remove
ssh-keyflow fleet leave --dry-run
ssh-keyflow fleet leave
```

Review the plan, then type `yes`.

- Only the fleet (pinned roots, accepted roster, root key record) is removed from the state. Keys, the node description and unfinished creations are kept.
- On the admin node, the root key files in `~/.ssh/ssh-keyflow/fleet/` are moved into `fleet/left-<fleet-id>-<UTC time>/` and the path is printed. They are not deleted. A key outside `fleet/` (such as one given to `fleet root use`) is not moved; its path is shown so you can secure it yourself.
- An admin node of a fleet with other nodes and no other root that can sign is refused, because after it leaves nobody can sign the fleet. First add a backup root (step 7) and run `fleet root use` on another node, or add `--abandon-fleet` to abandon the fleet.
- Leaving does not change the roster, and other nodes are not notified. In a fleet with other nodes, run `fleet remove <this node's name>` as the plan says, on the admin node (or, if this node was an admin node, on a node that can still sign).
- On Windows, an Administrators-group account without elevation continues with a note that `administrators_authorized_keys` was not checked. If you applied to that file, run `fleet apply --remove` from a terminal run as administrator first.

## 9. Approve from several admin nodes (v0.15.0 and later)

This step applies to v0.15.0 and later, and is not in v0.14.0 or earlier. It lets chosen machines (co-admin nodes) sign, for example with `fleet approve`. Before signing, each admin node fetches the published roster and signs on top of any version another admin node signed.

> **Upgrade every node first**: v0.14.0 and earlier nodes reject a roster with a publish URL (schema 3) with `upgrade SSH KeyFlow`. Upgrade every node to a release with this feature before running `fleet publish-url set`. Going back to v0.14.0 or earlier needs a copy of `~/.ssh/ssh-keyflow/state.json` made before the upgrade.

### Set up a co-admin node

On the machine that becomes a co-admin node, create a passphrase-protected key. That machine needs a node description from `node set` in step 1, and must have accepted the roster.

```sh
ssh-keygen -t ed25519 -f ~/.ssh/ssh-keyflow/fleet/co-admin
```

Copy `co-admin.pub` to the admin node and add it as a root.

```sh
ssh-keyflow fleet root add ./co-admin.pub
```

Once the co-admin node has accepted that version, make the key its signing key there.

```sh
ssh-keyflow fleet root use ~/.ssh/ssh-keyflow/fleet/co-admin
```

### Set the publish URL

As in step 6, choose the HTTPS location for the roster and set it on an admin node.

```sh
ssh-keyflow fleet publish-url set https://keys.example.net/fleet/
```

From this version on the roster is schema 3 and carries the publish URL; `fleet show` shows it in its Fleet section. From then on, every admin node puts each version it signs at this location with `fleet export` before the next signing. Use the same URL for `fleet sync` on every node.

### Publish through Git

When the location is served from Git, such as GitHub Pages, a rejected push is a natural lock: if the other admin node pushed first, your push is rejected until you pull. Put `* -text` in the repository's `.gitattributes` so that line endings are never converted.

```sh
ssh-keyflow fleet approve
ssh-keyflow fleet export --out ./roster-out
cp ./roster-out/* ~/fleet-publish/
git -C ~/fleet-publish add roster.json roster.json.sig fleet-root.pub
git -C ~/fleet-publish commit -m "Publish the fleet roster"
git -C ~/fleet-publish push
```

`--out` must be an empty directory, so export first and then copy into the repository. If the push is rejected, the other admin node published first; go to "If the fleet forks" below.

### The fetch before signing

In a fleet with a publish URL, `fleet sign`, `fleet add`, `fleet remove`, `fleet approve`, `fleet root add`, `fleet root retire` and `fleet publish-url set` on an admin node first fetch the published roster, with `--dry-run` too.

- If the published version is a newer version from another admin node, it is accepted first, its changes are shown in the plan, and the new version is signed on top of it.
- If the published version is the accepted version, signing goes ahead.
- If the published version is older, this node has an unpublished version. Signing goes ahead, but publish it with `fleet export`. If another admin node published it from another version, signing is refused so that its changes are not lost (v0.16.0 and later; v0.15.0 shows only a notice or a warning). The app records the newest 32 accepted versions in `fleet-chain.json` next to the state and follows it to compare, however many versions are unpublished. If the published version is one behind, publish this node's version first; the other admin node can then review the lost changes with `fleet accept --supersede` and redo them. If it is two or more behind, review the nodes the two versions disagree on, listed in the error, publish this node's version, then redo the other admin node's changes with `fleet add` or `fleet remove`. When the record cannot be followed that far (more than 32 unpublished versions, a removed record and so on), the published version cannot be compared, only a warning is shown, and that admin node's changes can be lost. Publishing through Git catches this because the push is rejected; when publishing directly over HTTPS, publish after every signature.
- If the fetch fails, the command refuses and changes nothing. To sign where the publish location cannot be reached, add `--offline`. It skips the fetch, so if another admin node has published a newer version, the fleet forks.

`fleet sync` now also works on admin nodes. Between signing and publishing, a scheduled `fleet sync` on that admin node fails because the published version is older; it succeeds once you publish.

### If the fleet forks

When two admin nodes sign from the same version, the fleet forks. A node that accepted the version published first rejects the other with `the fleet forked; rejected` and names `fleet accept --supersede <dir>`. A fork found by the fetch before signing is refused the same way.

Keep the published version, and on the admin node that could not publish, replace its own version. Download only `roster.json`, `roster.json.sig` and `fleet-root.pub` from the publish location into an empty directory and supersede.

```sh
ssh-keyflow fleet accept --supersede ./published
```

On an admin node, the plan lists the node changes that are lost (nodes only in this node's version, nodes only in the published version, and nodes that differ). Review it, type `yes`, then redo this node's changes with `fleet add` or `fleet remove` and publish. Other nodes that accepted the unpublished version accept the published one with `--supersede` too. `fleet sync` never supersedes.

## Rejections and warnings

In the following cases, `fleet accept` changes nothing and exits with code 1.

- A root different from the pinned one, a signature mismatch, or a modified `roster.json`
- A version lower than the accepted one, the same version with different content, or a roster from another fleet
- A directory with files other than the three, or a non-canonical roster

Accepting the same roster again changes nothing. If the roster is older than `--max-age` (default 30 days) or its creation time is more than 5 minutes in the future, a warning goes to standard error and processing continues. Running `fleet sign` on the admin node updates the creation time.

For the exact rules, JSON and state format, see the [application contract](../reference/application-contract.md#fleet-sync-phase-1-v0120-and-later) (overview) or its [authoritative section](../../application-contract.md#フリート同期フェーズ1v0120以降) (Japanese). For the apply rules, see [fleet sync phase 2](../reference/application-contract.md#fleet-sync-phase-2-v0130-and-later); for joining, [phase 3](../reference/application-contract.md#fleet-sync-phase-3-v0130-and-later); for sync, [phase 4](../reference/application-contract.md#fleet-sync-phase-4-v0130-and-later); for root keys and node removal, [phase 5](../reference/application-contract.md#fleet-sync-phase-5-v0130-and-later); for leaving a fleet, [leaving a fleet](../reference/application-contract.md#leaving-a-fleet-v0140-and-later); for several admin nodes, [co-admin nodes](../reference/application-contract.md#co-admin-nodes-v0150-and-later).
