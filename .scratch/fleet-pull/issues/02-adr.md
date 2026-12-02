Status: ready-for-agent
Blocked by: none

# 02: ADR 0011, LAN roster serving

Write `docs/adr/0011-lan-roster-serving.md` (Japanese, as the other ADRs)
recording the spec's decision: `fleet serve` over plain HTTP from any
node with a roster, `fleet sync` accepting `http://`, what stays
HTTPS-only, and the exposure of roster contents to the network. Mark it
as amending ADR 0009, add the back-reference there and the entry in
`docs/adr/README.md`. Run the docs checks.

## Comments
