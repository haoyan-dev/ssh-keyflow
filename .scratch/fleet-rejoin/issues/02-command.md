Status: done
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
- 2026-12-02: Done in 9a99e9ad601499a2fb840f453c7ac81e1a6ea15d on `feat/fleet-rejoin`. `internal/app/join.go`: `joinRequest` gains optional `fleet_id`; `fleet join` on a node with `root_key` points to `fleet sign` before reading the code; a pinned node sends `fleet_id`, and `acceptJoined` runs the `fleet accept` plan with `withoutTrustChanges()` (no re-pin, no supersede), refuses a roster of another fleet naming `fleet leave`, and still requires its own ID. `ApproveJoin` refuses a mismatched `fleet_id` before any plan and sends the reason; after signing in a fleet with a publish URL it prints a `fleet export` reminder. Tests in `internal/app/join_test.go`: roles/addresses update (replacement plan, pins unchanged, no root prompt, `fleet apply` line), unchanged entry, client key rotation, publish reminder with fetch before signing, other fleet refused by the admin (both states unchanged), node with `root_key`, a version needing `--repin` (root add + root use on the admin), node-side other-fleet check through a fake admin over the real pake channel, first join sends only `node`, and the existing first-join end-to-end test. Tested at 9a99e9ad601499a2fb840f453c7ac81e1a6ea15d on Windows 11, Go toolchain of the worktree, OpenSSH ssh-keygen on PATH: `go vet ./...` ok, `go test ./... -count=1` ok (all 8 packages). Not tested: a real v0.16.0 admin node receiving `fleet_id` (covered by reasoning: `receiveJSON` uses `DisallowUnknownFields`), and `--supersede` refusal on the join path (same `checkVersion` path as `fleet accept`, not exercised separately).
