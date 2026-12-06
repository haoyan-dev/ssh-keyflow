## Workflow

- Align before building. For a change in behaviour, settle the objective, scope, acceptance criteria and open questions with the user in the glossary's terms, then write the spec and tickets (Agent skills below). Record research findings and decision rationale that later work needs in the spec. Settle a question you can answer by running something by running it, not by asking.
- Build one ticket at a time, test first: a failing test for the next behaviour, the smallest code that passes, then refactor. Run the touched package's tests while working; run `go vet ./...` and `go test ./...` before committing.
- Prove a user-visible change on the real CLI with `.claude/skills/verify/SKILL.md`; passing tests are not that proof.
- Before committing, reread the diff and delete what the ticket does not need: dead code, comments that restate code, speculative options, debug output.
- Review every change on two separate axes. Standards: `docs/agents/coding-standards.md` and `docs/maintaining/documentation.md`. Spec: the ticket's acceptance criteria and the spec, including anything built that was not asked for. Each review runs in a fresh context that did not write the change. If no independent reviewer can run, report the review as blocked; your own reading, tests and CI do not replace it. Resolve every finding, and recheck the must-fix ones until they are resolved.
- Exception: a records-only change (only `.scratch/` and `docs/verification.md`) gets one reviewer covering both axes in one round, rechecking only must-fix findings. Fix smaller findings before the final push without another review. Leave wording or line wrapping found wrong after that push.
- Tie each result to the full SHA tested and its environment. Rerun what a later change affects.
- A defect found outside the ticket gets its own ticket, not a silent fix.
- Map dependencies between tasks and run independent ones in parallel. Brief a delegated agent with the goal, the artifacts to read, what is ruled out and when it is done; it hands back through artifacts and their status.
- Before reporting completion, finish verification, reviews, ticket statuses, checks of the artifacts produced, and workspace cleanup. Report decisions, findings, blockers and results.

## Branch management

- Use `main` as the stable integration branch. Make changes on short-lived work branches and integrate them through pull requests.
- Before editing, check the current branch and working tree. Reuse a branch only when it belongs to the same task; otherwise create a branch from the latest fetched `origin/main`. If the remote cannot be reached, record the base commit and report that it was not refreshed.
- Name branches `<type>/<short-kebab-case-description>`, using `feat`, `fix`, `docs`, `refactor`, `test`, or `chore`; include a local ticket number when applicable.
- Keep each branch and pull request focused on one objective. Preserve existing uncommitted changes; use a separate worktree when switching tasks would mix unrelated work.
- Do not open a pull request only to record that another one merged or that cleanup is done; GitHub records merges. Before requesting merge, write the tracker as it should read once merged. Batch other records-only changes into the next related pull request, except urgent ones such as a failed audit. Batched records do not count as a second objective.
- For parallel work, give each worker a separate branch and worktree. Use a temporary integration branch such as `implement/<feature-or-version>` only when the task requires coordinated integration, and merge it into `main` through a pull request.
- Before requesting merge, resolve conflicts, review the final diff, and complete the applicable verification against the final branch state. Fill in the PR template with the tested commit and results; rerun affected checks after further changes.
- Update a work branch from `origin/main` before merging when needed to resolve conflicts or validate integration. Rebase only private, unshared commits; merge updates into shared branches to preserve collaborators' history.
- Proceed without asking on reversible work inside the agreed scope. Obtain authorization before pushing, merging, tagging, changing branch protection or deleting remote branches unless the agreed task already authorizes it, and before anything that changes the objective, scope or risk.
- Merge only after required CI checks and reviews pass, using the repository's configured merge method.
- Once reviews are done and the head is final, offer the user auto-merge instead of waiting for CI: `gh pr merge <n> --auto --merge --match-head-commit <sha>`. Say that it merges at once if CI has already passed. Waiting or running checks are fine; never offer it if a required check was skipped or cancelled, or will not run on this head. The user's approval covers that head only. If the branch must change afterwards, first run `gh pr merge <n> --disable-auto`, then ask again for the new head.
- Keep `main` and shared branch history intact. Obtain explicit approval before rewriting published history or force-pushing; use `--force-with-lease` for an authorized force-push.
- After confirmed merge, delete only task-owned branches and worktrees whose changes are integrated and whose working trees are clean. Preserve unmerged work.

## Versioning

- SSH KeyFlow is one component, in 0.x development: a compatible fix is PATCH; a compatible feature or a breaking change is MINOR. Full rules: `.claude/skills/release/SKILL.md`.
- The public contract is `docs/application-contract.md`: CLI commands, flags, exit codes, `--json` output, configuration, supported state upgrades, and installation and runtime requirements. Breaking a promised upgrade path is breaking even when command syntax is unchanged. Forward migration and downgrade compatibility are separate promises; document backup, migration and rollback limits. Name each breaking change and its migration steps in the spec and the PR.

## Tags and releases

- An explicit request to create a release tag, including "mainにマージ、バージョンをタグする", authorizes the tag, its push and the automatic release. Honor narrower instructions such as "local tag only" or "do not publish"; stop there and report the remaining phases as pending. A request to implement changes or to review this policy does not authorize a release, and a release request does not cover the records PRs that follow it.
- For any release, prerelease, retry or audit, follow `.claude/skills/release/SKILL.md`. It holds the steps, the completion criteria of each phase and the version rules, as part of this policy.

## Agent skills

### Issue tracker

Track issues and specifications in local Markdown under `.scratch/`.
Read docs/agents/issue-tracker.md when creating or consulting tickets.

### Triage labels

Use the five standard triage labels.
Read docs/agents/triage-labels.md when classifying issues.

### Domain docs

Maintain a single domain context.
Read docs/agents/domain.md before design work or code investigation.
