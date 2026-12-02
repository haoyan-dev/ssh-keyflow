Status: ready-for-agent
Blocked by: 02; start after feat/node-update, feat/fleet-rejoin and feat/fleet-serve merge

# 03: fleet show and node show

Spec criteria 1, 2 and 5 for `fleet show` and `node show`, using the
formatter, with the sections, node table, this-node marker, SSH alias
section and the no-remote note from the spec. Tests pin both outputs
for an admin, a member, client-only and client+remote nodes, with and
without a publish URL.

## Comments
