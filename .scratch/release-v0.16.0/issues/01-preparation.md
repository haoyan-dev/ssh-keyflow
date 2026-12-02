Status: ready-for-human
Blocked by: none

# 01: Prepare and integrate v0.16.0

Complete spec criterion 1 and separate standards/specification reviews.
Use the tested source SHA, not a self-referential preparation commit SHA.
Reuse evidence only when the inputs and conditions support it.

Also mark the merged `fleet-co-admin` spec's tickets 06 and 07 as targeted
for v0.16.0.

## Comments

- 2026-12-02: preparation written on `docs/release-v0.16.0-prep` against
  the tested source `56faf026ec1652c2cb81e6571fbd53c73905f360`. Added the
  notes and the record in `docs/verification.md`; changed the tickets 06
  and 07 "unreleased" notices to v0.16.0 in all three locales; marked them
  targeted for v0.16.0 in the `fleet-co-admin` spec. Local Go, script and
  packaging checks passed on a clean worktree of `56faf02`; docs checks
  passed on the preparation tree.
- 2026-12-02: separate standards and spec reviews of `4bad258`.
  - Spec: the claims match `56faf02`; no blocking findings.
  - Standards: two hard findings, both fixed: the refusal is now classified
    explicitly as a breaking change to the exit code, and the notes say
    ADR 0010 is Japanese only. Also fixed: member nodes keep the chain
    record. Details are in the preparation record. Remaining: merge the
    preparation PR after CI passes.
- 2026-12-02: PR #71 merged as `b4d00a5` after CI run 46804269744 passed on
  `38ebc38`; the user merged it. Done.
