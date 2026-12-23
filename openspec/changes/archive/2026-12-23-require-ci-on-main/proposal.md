## Why

A pull request can be merged into Tackler's `main` while ci is still running, after it failed, or
when its branch no longer holds the latest `main`. In the last case `main` gets files that no Plan
has seen, so the plan made on the branch can't be applied. loom, temple and loom-e2e already
require their checks.

## What Changes

- `github_repository_ruleset` gets the optional setting `require_up_to_date`: the required checks
  count only on a branch that holds the latest `main`. Left out, it is off, as today.
- `config/github/rulesets.yaml` gets a ruleset `main` for tackler that requires the checks `ci`,
  `plan` and `pr-title / pr-title` from GitHub Actions on an up-to-date branch. The other
  repositories' rulesets don't change.

Everything else about the default branch stays with the organization's ruleset `protected-branches`.
A pull request can still change its own ci (tackler#261); this stops merges before ci has passed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `github-provider`: adds "A ruleset requires an up-to-date branch only where configured",
  modifies "The provider is Tackler's own and offers its nine resources only" (the attribute).
- `github-rulesets`: modifies "Stage 2 manages the rulesets in its configuration" (the scenario
  that lists the configured rulesets).

## Impact

`internal/githubprovider`, the `repos` module, `config/github/rulesets.yaml`, the rulesets'
descriptions, their tests, `docs/design.md`. Plan shows one ruleset to create.
