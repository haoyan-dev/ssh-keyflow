# Using the CLI

[简体中文](../../zh-CN/guides/cli.md) · English · [日本語](../../guides/cli.md)

[Documentation index](../README.md)

## Command examples

SSH KeyFlow is operated through the CLI only. See `--help` for details of each command. Launching with no arguments shows help.

Replace the names and paths in the examples with your own. The following are examples grouped by purpose, not a procedure that runs every block in sequence. For a first run, use the [tutorial](../tutorials/first-connection.md).

### Help, version and lists

```sh
ssh-keyflow --help
ssh-keyflow --version
ssh-keyflow keys list
ssh-keyflow keys list --json
```

### Creating and importing keys, showing public keys

Choose either creation or import as needed. Importing requires the paths of both the public key and the private key.

```sh
ssh-keyflow keys create --name laptop
ssh-keyflow keys import --name existing --public /absolute/path/id_ed25519.pub --private /absolute/path/id_ed25519
ssh-keyflow keys public --key laptop
```

`keys public` writes the public key as one line to standard output. The comment in the file is not included. You can use it with redirection or pipe it to the clipboard.

```sh
ssh-keyflow keys public --key laptop > laptop.pub
ssh-keyflow keys public --key laptop | pbcopy            # macOS
ssh-keyflow keys public --key laptop | Set-Clipboard     # Windows PowerShell
```

### Resuming an interrupted key creation

```sh
ssh-keyflow resume --id creation-example
```

Replace the ID with an unfinished local key creation ID shown by `keys list`.

## Removal from management

```sh
ssh-keyflow keys remove --key existing
```

After confirmation, the key is removed from management. Key files, SSH configuration and public key registrations on destinations are not changed, and SSH access is not revoked. Keys whose files cannot be found can also be removed from management. You can manage the same key pair again with `keys import` (it gets a new ID).

In v0.12.0 and later, a key used as the client key of the node description cannot be removed. Change it to another key with `node set` first.

Specify a key by fixed ID or unique managed name. Ambiguous names are never selected automatically. Changing operations (create / import / remove / resume) require a real terminal for confirmation. You enter passphrases directly into the OS `ssh-keygen`. `keys list` and `keys public` can be redirected, and reading alone does not create or migrate the storage area.

## Fleet commands (v0.12.0 and later)

v0.12.0 and later have `node` / `fleet` commands that pass a signed roster between nodes as files.

```sh
ssh-keyflow node set --name laptop --roles client --key laptop
ssh-keyflow node show --json
ssh-keyflow fleet show --json
```

In v0.17.0 and later, `node update` changes only the fields of the given flags in the existing node description and keeps the rest (`node set` still replaces the whole description). A given list replaces the stored one. Send the change to the roster with `fleet sign` on the admin node or `fleet join` on another node, then distribute the version and run `fleet apply` on the nodes.

```sh
ssh-keyflow node update --roles client,remote --addresses laptop.lan --dry-run
ssh-keyflow node update --login-account ""
```

In v0.13.0 and later, phase 2 adds `fleet apply`, which applies the accepted roster to `authorized_keys` and app-owned known_hosts and SSH config (`--dry-run`, `--remove`). Phase 3 adds `fleet approve` and `fleet join <host[:port]>`, which add a new node over one connection authenticated by a join code (in v0.17.0 and later, `fleet join` on a node that pins a fleet updates its own entry in the roster). Phase 4 adds `fleet sync <https-url>`, which accepts a newer roster version served over HTTPS without a prompt. Phase 5 adds `fleet remove <node-name-or-id>`, which removes a node, `fleet root add <public-key-file>` / `fleet root retire <fingerprint>`, which sign a version with a root added or removed, `fleet root use <private-key-file>`, which switches the root key a node signs with, and `fleet accept --repin <dir>`, which accepts a roster signed by an unpinned root. In v0.14.0 and later, `fleet leave` removes this node's fleet from its state and moves its root key files aside, so the node can run `fleet init` or `fleet join` for another fleet (`--dry-run`, `--abandon-fleet`). In v0.15.0 and later, `fleet publish-url set <https-url>` records a publish URL in the roster, and the signing commands on an admin node fetch the published version before signing (`--offline` skips this). `fleet accept --supersede <dir>` replaces this node's version with the published one in a forked fleet, and `fleet sync` also runs on admin nodes. In v0.17.0 and later, `fleet serve` serves the accepted version over plain HTTP from any node that has accepted a roster (`--listen`, default `:7423`), and `fleet sync <url>` accepts both `https://` and `http://` URLs.

For the steps, see [Creating and accepting a fleet roster](fleet.md).

## Retired commands

v0.11.0 retired `hosts` (add / list / remove / associate / dissociate / guide / pin / unpin), `tui` and `keys import --public-only`. Specifying them results in a usage error (exit code 2). Deploy public keys and set up your SSH config yourself. Example steps are in the [tutorial](../tutorials/first-connection.md).

## JSON and exit codes

JSON goes to standard output and diagnostics to standard error. `keys list --json` returns only `keys` and `creations`. In v0.12.0 and later, `node show --json` returns `node` and `is_admin`, and `fleet show --json` returns `fleet`. Exit codes are 0 for success, 1 for execution failure or cancellation, and 2 for argument or usage errors.

For the exact input and output specification, see the [application contract](../reference/application-contract.md#cli) (overview) or its [authoritative CLI section](../../application-contract.md#cli) (Japanese).
