Status: ready-for-human
Blocked by: none

# 01: roster schema 2 with roots

Spec criterion 1. `internal/roster`: optional `roots` (1 to 8 sorted unique ssh-ed25519 lines, no comment) between `login_account` and `nodes`; schema 1 forbids it, schema 2 requires it; a root-set helper (roots, or the signing root). Canonical round-trip tests.

## Comments

- 2026-11-30 (agent): done. `roster.Schema` = 2 (newest read), `PlainSchema` = 1, `MaxRoots` = 8, `RootSet`, `WithRoots`, and `SignatureKey` (the signer key named in an SSHSIG). Tests: `TestRootsNeedSchema2`; the newer-schema test uses schema 3.
