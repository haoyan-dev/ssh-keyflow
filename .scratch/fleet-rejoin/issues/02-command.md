Status: ready-for-agent
Blocked by: none

# 02: fleet join updates the entry of a node pinning the same fleet

Spec criteria 1-5. In `internal/app/join.go`, replace the "already pins"
refusal: a node with `root_key` points to `fleet sign`; otherwise send
the optional `fleet_id` in `joinRequest`. In `ApproveJoin`, refuse a
mismatched `fleet_id` before any plan and send the reason. On the node,
run the received roster through the `fleet accept` plan under the pinned
roots (no re-pin, no supersede), require its own ID, and refuse a
different fleet naming `fleet leave`. Add the publish reminder after an
approve in a fleet with a publish URL. Tests: update of roles/addresses,
unchanged entry, key rotation, other fleet (both sides), node with
`root_key`, a roster that would need `--repin`, first join unchanged.

## Comments
