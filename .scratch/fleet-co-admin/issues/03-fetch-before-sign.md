Status: ready-for-human
Blocked by: 02

# 03: Fetch before sign and fleet sync on admin nodes

Spec criteria 2, 4 and 5. Every signing command fetches the published
export first when `publish_url` is set, accepts a newer chained version,
and plans on top of it; `--offline` skips the fetch. `fleet sync` accepts
newer versions on admin nodes. Tests with an `httptest` TLS server and two
admin states.

## Comments

- 2026-12-01: Implemented. New `internal/app/coadmin.go`:
  `runSigningChange` wraps every signing command on a node with a
  `publish_url` (`fleet sign`, `fleet add`, `fleet remove`, `fleet root
  add|retire`, `fleet publish-url set`, `fleet approve`). It fetches the
  three export files over https (shared `fetchExport` with `fleet sync`,
  same limits and redirect rules) and verifies them against the pins. A
  newer version (rollback and same-version rules unchanged) is accepted
  first, in the same locked save as the signature, and the plan shows
  "Fetched roster version N from URL, signed by root X" with the root and
  node changes; the new version chains to it. The same version is a
  notice. An older published version is a notice to publish and signing
  continues (not covered by the spec). A fetch failure refuses, exit 1,
  naming `--offline`. A same-version fork refuses with a hint for
  `fleet accept --supersede` (ticket 04). New `--offline` flag on the
  signing commands; it skips the fetch with a stderr warning. Plans with a
  publish URL end with "After signing, publish this version at URL with
  fleet export...". `fleet sync` no longer refuses admin nodes (it keeps
  the rollback rule, so a scheduled sync fails between signing and
  publishing). `FleetOptions` gains `Offline` and `Client`; `Client` moved
  out of `SyncOptions`. Tests: `TestCoAdminCatchesUpBeforeSigning` (two
  admin states, TLS `httptest` server on a mutable publish directory:
  catch-up via `fleet add` and `fleet approve`, older-published notice,
  fetch failure, `--offline`, admin sync, fork detection), CLI cases for
  where `--offline` parses. No JSON or exit-code change.
