## Why

weave ran no check on pull requests, so a fix could merge there without a Task that says what it was meant to do. Three
did on 2026-12-26, and one of them changed more than its description told. loom's check `pr-title` fails a pull request
that closes no issue, except a `chore` or `docs`, but in weave a red one doesn't hold the merge.

Task: [tackler#430](https://github.com/tunnel49/tackler/issues/430).

## What Changes

- `config/github/rulesets.yaml` gives weave a ruleset `main`, which requires `pr-title / pr-title`.

The other repositories' rulesets don't change. A pull request in weave that was opened before its check existed needs a
push or an edit before it can merge.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-rulesets`: modifies "Stage 2 manages the rulesets in its configuration".

## Impact

`config/github/rulesets.yaml`, the tests of stage 2 and `docs/design.md`. It needs an Apply of `2-github`, whose plan
shows one new ruleset. The check has to be on weave's `main` before that: a required check that never runs stops every
merge.
