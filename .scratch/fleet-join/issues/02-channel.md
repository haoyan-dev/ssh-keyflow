Status: ready-for-human
Blocked by: 01

# 02: Framed AES-GCM channel

Spec criteria 2, 5. Frames (4-byte length, 1 MiB cap), read deadlines, the version line, the handshake order of the protocol section, HKDF per-direction keys, AES-256-GCM with counter nonces and length AAD. Tests over net.Pipe: wrong code, tampered frame, oversized frame, early close.

## Comments

- 2026-11-30: Done. Version line, length-prefixed frames up to 1 MiB, per-direction AES-256-GCM with counter nonces and the length as AAD, 2-minute reads. Spec review: a reset connection after cA counts as a wrong code on Windows too (WSAECONNRESET, WSAECONNABORTED).
