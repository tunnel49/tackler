## Why

loom's and temple's own rulesets, `loom-main` and `backup`, were made by loom's repo-setup, which
is no longer run, so they can only be changed by hand. Stage 2 takes them over as it did
loom-e2e's. Issue: tackler#332.

## What Changes

- `config/github/rulesets.yaml` lists the four rulesets as they are live: `loom-main` with its
  required checks, `audit` among them, and `backup`, for `backup/*` branches, with the rules
  `deletion` and `update`.
- A ruleset there may hold those two rules (`rules`) and no required checks: both are optional.
- `import` blocks and descriptions take the live rulesets into the state. The same Apply removes
  from each `loom-main` the rules that the organization's `default-branch` ruleset holds too;
  `backup` doesn't change.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-rulesets`: a configured ruleset may hold `deletion` and `update`; loom's and temple's
  rulesets are configured and taken over.

## Impact

`config/github/rulesets.yaml`, `tofu/2-github/` (maintenance, imports, `modules/repos`),
`tests/behaviour/stages/`, `docs/design.md`. No new App permission. The first Plan shows four
imports, two of them with an update.
