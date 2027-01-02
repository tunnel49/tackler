## Why

weave holds Rust code since 2 January 2027, and its check `ci` formats, lints and tests it. The factory is to build there
next. A red `ci` doesn't hold a merge yet, so code that fails its tests could reach weave's `main`.

Task: [weave#143](https://github.com/tunnel49/weave/issues/143).

## What Changes

- `config/github/rulesets.yaml` has weave's ruleset `main` require `ci` too, beside `pr-title / pr-title`.

The other repositories' rulesets don't change. A pull request in weave that was opened before its check existed needs a
push before it can merge.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-rulesets`: modifies "Stage 2 manages the rulesets in its configuration".

## Impact

`config/github/rulesets.yaml`, the tests of stage 2 and `docs/design.md`. It needs an Apply of `2-github`, whose plan changes one ruleset.
