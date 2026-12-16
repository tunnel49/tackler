# Proposal

## Why

A pull request can change what a stage plans without anyone seeing it until Plan runs against
the live organization after the merge, and a refactor promises to change nothing that any stage
plans. Proving that today means committing recorded plans and tests that read them (PR 178:
3,190 lines of JSON, dead once it merges). ci already has the whole history and each pull
request's merge base, so it can plan every stage there and at the head with the test inputs and
stand-in providers, and show the difference (tunnel49/tackler#179).

## What Changes

- ci, on a pull request's normal track, plans every stage at the pull request's merge base and
  at its head, each with the head's planning scenario for the stage (test inputs, stand-in
  providers: no Google Cloud, no GitHub), and its run page (and log) lists per stage the planned
  objects added, removed or changed, by address and attribute names, never values, or says the
  plans are the same.
- A pull request whose title is a Conventional Commit of type `refactor` fails ci when any stage
  plans differently, naming the objects; other pull requests only report.
- A stage the merge base can't plan (it didn't exist, or the head's scenario doesn't fit it) is
  reported with OpenTofu's own message and is not a failure, except for a refactor.
- A planning scenario per stage, kept once in the head, used for both trees.

## Capabilities

### New Capabilities
- `plan-compare`: ci's comparison of what each stage plans at a pull request's merge base and
  at its head. Requirements added: "ci compares each stage's plan with the merge base's", "The
  comparison names objects and attributes, never values", "A refactor plans nothing
  different", "A stage the merge base can't plan is reported", "The head must plan every
  stage", "ci runs the comparison on a pull request's normal track".

### Modified Capabilities

## Impact

- New command `cmd/plan-compare`, logic in `internal/plancompare` (standard library only).
- `.github/workflows/ci.yaml`: a new step on pull requests (normal track), the title passed
  through the environment; permissions unchanged (contents: read).
- New planning scenarios `tests/behaviour/stages/<stage>/whole-plan.tftest.hcl`.
- ci takes longer on a pull request: every stage is initialized and planned twice.
- PR 178 can drop its committed plans and the tests that read them.
