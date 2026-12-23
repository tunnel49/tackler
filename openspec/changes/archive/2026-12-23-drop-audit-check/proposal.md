## Why

loom and temple require the check `audit`, but the audit is still a stub that passes everything. It
adds waiting and no safety: a pull request whose audit isn't started can't be merged. loom-e2e
already leaves it out.

## What Changes

- `config/github/rulesets.yaml` no longer lists `audit` for `loom-main` of loom and temple. Their
  other required checks stay.

It comes back once the audit checks something and starts from the pull request (loom#163).

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `github-rulesets`: modifies "Stage 2 manages the rulesets in its configuration" (the scenario that
  lists the configured rulesets) and "Live rulesets are imported and set to their configuration"
  (its scenario says that `audit` is removed too).

## Impact

`config/github/rulesets.yaml` and the tests of the rulesets. Plan shows two rulesets to update.
