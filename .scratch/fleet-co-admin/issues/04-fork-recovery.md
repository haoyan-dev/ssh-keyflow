Status: ready-for-agent
Blocked by: 03

# 04: Fork detection and fleet accept --supersede

Spec criterion 3. Reject N+1 whose `previous_sha256` is not the accepted
digest, with the `--supersede` hint; `--supersede` on admins lists the lost
node additions and removals; `fleet sync` never supersedes.

## Comments
