Status: ready-for-human
Blocked by: 01

# 02: Remote apply and Windows ACL

Spec criteria 1, 4. Build the remote block from the roster; pick the user or administrators file; check the login account; set and verify the Administrators/SYSTEM ACL on Windows.

## Comments

- 2026-11-30: Done. The Administrators/SYSTEM ACL is now read back and verified after it is set (spec review). An unelevated admin without the `remote` role skips the admin file with a note, like `--remove`; spec criterion 4 amended. The ACL test runs only elevated (Windows CI).
