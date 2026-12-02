# fleet serve: sync the roster from a node on the LAN, without an HTTPS host

Status: ready-for-human (merged in PR #77 as `f9638e7`; targeted for v0.17.0)
Branch: `feat/fleet-serve` from `b234e66` (PR #74)
Target release: v0.17.0 (MINOR in 0.x)

## Background (2026-12-02)

Today a signed roster reaches the other nodes in one of two ways:

- `fleet export` on the admin node, copy the three files by hand, then
  `fleet accept` on each node.
- Upload the `fleet export` output to an HTTPS location (S3, GitHub
  Pages, a web server) after each signing, and run `fleet sync <url>` on
  each node, usually on a schedule.

A user with a few machines on the same network found both heavy: the
first needs copying after every change, the second needs hosting set up.
`fleet sync` accepts only `https://` (`internal/app/sync.go:38`).
ADR 0009 chose static HTTPS distribution and ruled out an app-run relay
because it would be an Internet-facing service.

## Decisions from the user (2026-12-02)

- **`fleet serve` plus `fleet sync http://`.** A node that has the
  roster runs `fleet serve`, a read-only plain-HTTP server for the three
  signed files; other nodes run `fleet sync http://<ip>:<port>/` by hand
  or on a schedule. The signature prevents forgery; anyone who can reach
  the port can read node names, addresses and public keys.
- This needs a new ADR that amends ADR 0009.

## Decisions made in this spec (defaults)

- **Who can serve.** Any node that has accepted a roster, admin or not.
  It serves its accepted version: `roster.json`, `roster.json.sig` and
  `fleet-root.pub`, byte for byte as `fleet export` writes them. They are
  read from the state on each request, so after `fleet sign`,
  `fleet accept` or `fleet sync` the new version is served without a
  restart.
- **HTTP surface.** `GET` and `HEAD` for those three paths under `/`;
  everything else is 404 (other methods 405). No directory listing, no
  writes, no other state. Each request is logged to stderr in one line.
- **Listening.** Default port 7423 (next to `fleet approve`'s 7422), all
  interfaces; `--listen <host:port>` overrides. It prints the URLs to use
  with `fleet sync` (one per local address, as `fleet approve` prints
  them), and the firewall note. It runs in the foreground until
  interrupted; it exits 1 if the port cannot be bound or no roster is
  accepted. Like ADR 0009's scheduler rule, the app does not install a
  service; the guides show how to keep it running.
- **No confirmation.** It changes nothing, so it asks nothing and needs
  no terminal.
- **`fleet sync`.** Accepts `http://` as well as `https://`. Redirects
  stay limited to the same count; an `https://` URL never follows a
  redirect to `http://`. Everything after the fetch (checks, no prompt,
  no re-pin, no SSH file) is unchanged.
- **Publish URL.** `fleet publish-url set` and the fetch before signing
  stay `https://`-only. A co-admin fleet keeps its publish URL; `fleet
  serve` is an extra way to reach nodes, not a publish location.
- **Freshness.** A non-admin server may be behind; `--max-age` warnings
  on the syncing nodes cover a stopped server as they do a stopped
  publisher.
- **Compatibility.** Compatible feature (MINOR): `fleet sync` accepts a
  wider set of URLs; nothing that worked changes.

## Acceptance criteria

1. On a node with an accepted roster, `fleet serve` serves exactly the
   three files of that version over HTTP and prints usable sync URLs.
2. After that node accepts or signs a newer version, the next request
   returns it without restarting `fleet serve`.
3. On another node, `fleet sync http://<ip>:7423/` accepts a newer
   version under the existing checks; a tampered file is rejected as
   with HTTPS.
4. Any other path or method is refused; nothing in the state changes.
5. With no accepted roster, or a port in use, `fleet serve` exits 1.
6. `https://` → `http://` redirects are refused.
7. ADR 0011 records the decision and amends ADR 0009. The application
   contract (Japanese authoritative, en and zh-CN overviews), fleet
   guides (ja, en, zh-CN; step 6 and a LAN alternative) and tests are
   updated; `go vet ./...`, `go test ./...` and the docs checks pass.

## Decisions made while implementing (2026-12-02)

- **Method before path.** A method other than `GET`/`HEAD` gets 405 on any
  path; only a `GET`/`HEAD` of an unknown path gets 404.
- **Roster gone while serving (decided by the user, 2026-12-02).** If the
  node leaves its fleet while `fleet serve` runs, the request that finds
  no fleet or no accepted roster (a missing `state.json` included) gets
  404, and the server stops gracefully (running requests get at most 5 s
  to finish) and returns `ErrLeftFleet`, which the CLI prints as the one
  stderr line before exiting 1; the server logs no line of its own about
  it. Without requests, a check about every 30 s stops an idle server the
  same way. A state that cannot be read is not leaving: it gets 500 and
  serving continues (the check skips it too). An accepted roster whose
  signing root is missing from the pins (the app never writes such a
  state) gets 500 with the export error logged, instead of the earlier
  404. This replaces the
  earlier decision that requests get 404 and the server keeps running.
- **Downgrade rule.** A redirect to `http://` is refused once any hop so
  far was `https://` (covers `https://` → `http://` and
  `http://` → `https://` → `http://`). `http://` → `http://` and
  `http://` → `https://` are followed.
- **Interrupt.** No signal handling was added; Ctrl+C ends the process as
  the OS does and that exit code is not in the contract. `ServeRoster`
  returns nil when its context is cancelled (used by tests).
- **`--listen` validation.** Not checked as a usage error; an address that
  cannot be bound exits 1, as with `fleet approve --listen`.
- **Response headers.** `Cache-Control: no-store`,
  `X-Content-Type-Options: nosniff`, `application/json` for
  `roster.json` and `text/plain; charset=utf-8` for the other two.
- **Existing tests.** Two assertions that listed `fleet sync http://...`
  as invalid had to change, since that is the feature (`TestCheckSyncURL`,
  one usage-error case in `internal/cli/fleet_test.go`). The HTTPS
  behaviour tests are unchanged.
- **`docs/guides/cli.md`** (ja/en/zh-CN) now has a v0.17.0 sentence on
  `fleet serve` and `fleet sync <url>`, appended to the command-summary
  paragraph that other v0.17.0 branches also edit. The coordinator
  resolves the conflict at integration. (This replaces the earlier
  decision to leave it out.)
- **Unreadable state.** A request when `state.json` cannot be read
  (such as a corrupt file) gets 500, and serving continues. Documented
  in the contract (ja/en/zh-CN).
- **Saves while serving (Windows).** `fleet serve` reads `state.json` with
  `os.ReadFile`, which on Windows opens it without `FILE_SHARE_DELETE`,
  so a concurrent save's rename could fail with access denied. The fix
  is on the writer side: `atomicWrite` renames through `replaceFile`,
  which on Windows retries `ERROR_ACCESS_DENIED` and
  `ERROR_SHARING_VIOLATION` up to 10 times with a backoff from 5 ms
  doubling to at most 250 ms (nine waits, about 1.07 s in total). This covers every
  state write, including `state.json.bak`. Other platforms rename once.
- **Stopping.** On cancellation `ServeRoster` calls `Shutdown` with a 5 s
  timeout, then `Close`, and returns only after that, so running requests
  finish and log. net/http's own messages go through `http.Server.ErrorLog`
  to the same stderr, in the request log's format (UTC time first), quoted
  with `strconv.Quote` so a multi-line message stays on one line and
  control characters (terminal escapes) are escaped.

## Related

- `.scratch/fleet-rejoin`: updating a node's entry over the network.
- `docs/adr/0009-static-roster-distribution.md`.

## Dependencies

01 triage → 02 ADR → 03 serve, 04 sync over http:// → 05 docs.

## Comments

- 2026-12-02: PR #74 review. The full redirect rule (refuse `http://`
  once any earlier hop was `https://`), the other URL rules for
  `http://`, the listening port in the contract's network statement,
  `--listen` errors (exit 1, as `fleet approve`) and the all-interfaces
  default (justified in ADR 0011) are settled on `feat/fleet-serve`.
