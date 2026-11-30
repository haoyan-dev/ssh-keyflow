Status: ready-for-human
Blocked by: none

# 01: SPAKE2 P-256 package

Spec criterion 1. `internal/pake`: RFC 9382 SPAKE2-P256-SHA256-HKDF-HMAC on filippo.io/nistec with M and N from §6, scrypt-derived w, transcript, Ke/Ka, KcA/KcB and HMAC confirmations; constant-time compare; reject invalid or identity points. Tests: the RFC's P-256 vectors copied from the RFC text.

## Comments

- 2026-11-30: Done. `internal/pake/spake2.go` implements RFC 9382 SPAKE2-P256-SHA256-HKDF-HMAC on filippo.io/nistec v0.0.4; the RFC Appendix B vectors pass (pA, pB, TT, Ke, Ka, KcA, KcB, both confirmations). Standards review: `Transcript` now takes byte-slice fields only.
