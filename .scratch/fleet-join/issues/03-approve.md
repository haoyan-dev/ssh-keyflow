Status: ready-for-human
Blocked by: 02

# 03: fleet approve

Spec criteria 2, 3, 5. Listener with --listen/--timeout, address and code display, one connection then exit, node description into a private temporary directory, the fleet add plan and signing, refusal message.

## Comments

- 2026-11-30: Done. Review fixes: the remote address is printed only after key confirmation; only the first line of a refusal is sent; cancellation closes the connection. A version signed after `yes` stays saved when a later step fails; the contract says so (criterion 5 narrowed in the spec).
