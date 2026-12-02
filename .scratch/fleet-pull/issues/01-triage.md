Status: ready-for-human
Blocked by: none

# 01: decide the transport, trust and command shape for direct roster distribution

Answer the open questions in `../spec.md` with the user (an ADR may be
needed, since ADR 0009 chose static distribution), record the decisions,
then split the implementation into tickets.

## Comments

- 2026-12-02: Triaged with the user. A new read-only `fleet serve`
  (plain HTTP) on any node with an accepted roster, and `fleet sync`
  accepting `http://`. Needs ADR 0011 amending ADR 0009. Defaults are in
  the spec; work is split into 02-05.
