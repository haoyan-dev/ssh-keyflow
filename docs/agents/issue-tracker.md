# Issue tracker: local Markdown

Specs and tickets are Markdown files under `.scratch/<feature-slug>/`; this is the only tracker location. GitHub Issues hold outside reports; link them from the spec and back.

- Spec: `spec.md` — objective, scope, acceptance criteria, decisions with their date and who made them.
- Tickets: `issues/<NN>-<slug>.md`, numbered from `01` in dependency order, one per file. "Publish to the tracker" means writing these files.
- Each ticket is a vertical slice: a thin path through every layer it touches, verifiable on its own and small enough for one fresh context. Prefactoring comes first. A wide mechanical change uses expand, migrate in batches, contract.

## Ticket template

```markdown
Status: ready-for-agent
Blocked by: none

# NN: Title

## What to build

The user-visible behaviour, not a list of layers.

## Acceptance criteria

- [ ] ...

## Comments
```

- `Blocked by:` lists ticket numbers that must be `done` first. Work any ticket whose blockers are all done.
- `Status:` is one of the triage roles in `triage-labels.md`, or `done` once the work is merged into `main`. A ticket abandoned on purpose is `wontfix` with the reason in a comment. A spec's `Status:` becomes `done` when all its tickets are `done` or `wontfix`.
- Comments are dated (`- YYYY-MM-DD: ...`) and record decisions, blockers and evidence pointers (PR, commit, CI run), not implementation diaries; the diff and PR already hold those.
- Check the boxes as criteria are met, and set `done` in the PR that merges the work (AGENTS.md: write the tracker as it should read once merged).
