Status: wontfix (deferred)
Blocked by: none

# 04: signed installer checksums

Spec criterion 9. Separate branch and PR. release.yml signs SHA256SUMS with ssh-keygen -Y sign (namespace ssh-keyflow-release) from a GitHub secret and publishes SHA256SUMS.sig; install.sh and install.ps1 embed the public key and verify before the SHA-256 check, failing closed from the first signed version; contract and verification docs.

## Comments

- 2026-11-30 (agent): deferred by the user. The installers are fetched from this same repository, so anyone who can change the repository can change the embedded public key too; a signature would only guard against release assets swapped after publication, or downloads from a mirror. For a single-maintainer project with a protected main, that does not justify a release key that must never be lost or leaked. Reopen it if releases are mirrored or swapped assets become a concern.
