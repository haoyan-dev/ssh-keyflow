Status: ready-for-agent
Blocked by: none

# 01: Prepare and integrate v0.13.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it. The user
merges the preparation PR.

Also set the leftover `ready-for-agent` statuses of merged work to
`ready-for-human`: `.scratch/fleet-sync/issues/06-phase1-docs.md` (shipped in
v0.12.0) and the specs of `.scratch/fleet-sync`, `.scratch/fleet-apply`,
`.scratch/fleet-join` and `.scratch/fleet-static-sync`.
