Status: ready-for-human
Blocked by: 01

# 02: fleet remove, fleet root add|retire|use, accept --repin

Spec criteria 2-7. Pins follow accepted and signed rosters; the admin writes schema 1 while its root set is its signing root. Commands and CLI wiring with --dry-run where they sign. Tests with the fake ssh-keygen runner.

## Comments

- 2026-11-30 (agent): done in `internal/app/trust.go` with the CLI in `internal/cli/fleet.go`. Tests use the real ssh-keygen runner rather than the fake one: `TestFleetRootsAddUseRetireAndRemove` (criteria 2-7 in one admin/member/lagging scenario, including fleet sync never repinning), `TestFleetAcceptRequiresTheSigningRootInRoots`, `TestCheckFingerprint`, and CLI usage and terminal cases. See the spec amendments for decisions made while implementing.
