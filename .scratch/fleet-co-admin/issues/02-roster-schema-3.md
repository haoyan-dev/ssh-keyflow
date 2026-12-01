Status: ready-for-human
Blocked by: 01

# 02: Roster schema 3

Spec criteria 1 and 6. `previous_sha256` and `publish_url` in
`internal/roster`, canonical round trip and validation, the
lowest-schema rule on the admin, `fleet publish-url set <url>`, refusal of
schema 3 by older readers tested through the existing upgrade message.

## Comments

- 2026-12-01: Implemented. `internal/roster`: schema 3 (`ChainSchema`) with
  `previous_sha256` (after `version`) and `publish_url` (after
  `login_account`), `ValidPublishURL`, `LowestSchema`; `WithRoots` sets the
  lowest schema; `PlainSchema`/`RootsSchema` name schemas 1 and 2. The admin
  template (`adminRoster`, `planEdit` via `chainNext`) names the accepted
  digest as `previous_sha256` only with a `publish_url`; `sign` refuses a
  publish_url roster that does not chain to the accepted one. New
  `fleet publish-url set <https-url>` (signing command; URL normalised like
  `fleet sync`, malformed URL is a usage error, exit 2; the same URL again is
  refused). Tests: schema 3 round trip and field order, validation cases,
  lowest-schema rule, a schema-2 reader refusing schema 3 with the upgrade
  message, `TestFleetPublishURLSetWritesSchema3`, CLI usage/terminal cases.
