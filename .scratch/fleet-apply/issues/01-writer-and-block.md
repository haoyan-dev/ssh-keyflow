Status: ready-for-human
Blocked by: none

# 01: SSH file writer and managed-block format

Spec criteria 1–3. A package that parses and replaces the managed block, builds the digest headers, writes atomically with a backup, refuses links and detects a change between plan and write.

## Comments

- 2026-11-30: Done in 47c8b57 and the review-fix commit on `feat/fleet-apply`. `internal/sshfiles` holds the block parser, owned header, Include, atomic `Commit` with one backup, link refusal and the diff. Review fix: an unmarked Include listing `fleet_config` among several files now counts.
