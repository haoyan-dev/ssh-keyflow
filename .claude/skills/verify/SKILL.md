---
name: verify
description: Prove an SSH KeyFlow change works by running the real CLI in an isolated home. Use before committing or reporting any change a user can see (command output, --json, exit codes, files written), after unit tests pass.
---

# Verify

Run the built binary the way a user would and compare what it does with the ticket's acceptance criteria.

1. Build into `.tmp/` (gitignored), with a version so the build is recognizable:
   `go build -trimpath -ldflags "-X main.version=v0.0.0-verify" -o .tmp/verify/ssh-keyflow ./cmd/ssh-keyflow`
   (add `.exe` on Windows).
2. Make an empty home, for example `.tmp/verify/home`, and run every command with both `HOME` and `USERPROFILE` set to it. Never run a changing command against the real home: it writes `~/.ssh` and keyflow state.
3. Run the commands the change touches, in text and `--json` form. Record the exact command, exit code, stdout and stderr. Check exit codes against `docs/agents/coding-standards.md`.
4. Look at the home afterwards: expected files and only those, file modes 0600 and directories 0700 on Unix, a `<file>.ssh-keyflow.bak` beside each SSH file an `sshfiles` write replaced, and `state.json.bak` only after a save that replaced an existing `state.json`.
5. Interactive prompts need a real terminal; if you cannot drive one, say so and list the prompt as unverified rather than skipping it silently.
6. Delete `.tmp/verify/` when done.

Report what you ran, on which commit, and what you could not run (other OSes, real SSH connections, native key agents). Cross-builds, native runs and real SSH connections are different evidence; name which one you have.
