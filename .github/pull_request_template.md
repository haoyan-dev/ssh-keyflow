## Objective

<!-- One or two sentences: what this PR changes and why. -->

Spec / ticket: <!-- .scratch/<feature>/spec.md, issues/NN-slug.md, or "none" -->

## Verification

Tested commit: <!-- full SHA the results below come from -->

- [ ] `go vet ./...`
- [ ] `go test ./...`
- [ ] `python scripts/check_docs.py` and `python scripts/test_docs.py`
- [ ] Script tests touched by this PR (for example `python scripts/test_release.py`)
- [ ] Other:

<!-- Platforms run locally; anything left to CI. -->

## Reviews

- [ ] Standards review (`docs/agents/coding-standards.md` and documentation rules), by a reviewer that did not write the change
- [ ] Spec review (acceptance criteria met, nothing unrequested), by a reviewer that did not write the change
- [ ] Records only (`.scratch/` and `docs/verification.md`): one review instead of the two above

<!-- Findings and how each was resolved. -->

## Limits

<!-- What was not tested or is out of scope. -->

## Release impact

- [ ] None (documentation, CI or internal only)
- [ ] PATCH (compatible fix)
- [ ] MINOR (compatible feature, or a breaking change during 0.x)
- [ ] Breaking change to the public contract (`docs/application-contract.md`): describe migration below
