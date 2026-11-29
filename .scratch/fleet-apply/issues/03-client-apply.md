Status: ready-for-human
Blocked by: 01

# 03: Client apply and Include

Spec criteria 1, 5. Write fleet_known_hosts and fleet_config, and insert or remove the marked Include in ~/.ssh/config.

## Comments

- 2026-11-30: Done. Review fixes: `IdentitiesOnly yes` is always written, and apply fails when no roster client key of this node is managed here; an app-owned file of another fleet is refused (noted on cleanup, deleted by `--remove`).
