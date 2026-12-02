Status: ready-for-human
Blocked by: none

# 02: ADR 0011, LAN roster serving

Write `docs/adr/0011-lan-roster-serving.md` (Japanese, as the other ADRs)
recording the spec's decision: `fleet serve` over plain HTTP from any
node with a roster, `fleet sync` accepting `http://`, what stays
HTTPS-only, and the exposure of roster contents to the network. Mark it
as amending ADR 0009, add the back-reference there and the entry in
`docs/adr/README.md`. Run the docs checks.

## Comments
- 2026-12-02: Added `docs/adr/0011-lan-roster-serving.md` (状態: 採用, v0.17.0で実装; 更新: ADR 0009), the 0011 row in `docs/adr/README.md`, and the back-reference on ADR 0009's 状態 line. It records `fleet serve` over plain HTTP from any node with a roster, `fleet sync` accepting `http://`, the downgrade-redirect refusal, what stays `https://`-only (publish URL, fetch before signing), no service registration, and that anyone who can reach the port can read the roster. Commit 055dda9; `python scripts/check_docs.py` and `python scripts/test_docs.py` passed there and again on 82194ed. The en/zh-CN ADR README has no copy (ADRs are Japanese only), so nothing else needed updating.
- 2026-12-02 (review fixes): The sync bullet now says a redirect to `http://` is refused once any earlier hop, including the starting URL, was `https://`, which matches the code. Commit ba6ff40; `python scripts/check_docs.py` and `python scripts/test_docs.py` passed there.
