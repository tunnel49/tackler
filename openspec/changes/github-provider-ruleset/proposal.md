## Why

Tackler is to take over loom's repository rulesets (tackler#221, under tackler#118), and its
GitHub provider has no resource for them. Taking over starts with adopting the rulesets that
exist, so this first, small change lets the provider import a ruleset and read it; changing,
creating and deleting rulesets come in later changes. Issue: tackler#248.

## What Changes

- New resource `github_repository_ruleset`: one ruleset of an existing repository of the
  provider's owner. It holds `id` (`<repository>/<ruleset ID>`), `repository`, `name`,
  `target`, `enforcement`, `include` and `exclude` (ref patterns), and four on/off rules:
  `deletion`, `non_fast_forward`, `required_linear_history` and `update`.
- Import by the id `<repository>/<ruleset ID>`: it reads the ruleset as GitHub has it and
  writes nothing. A missing ruleset or a malformed id fails the import.
- The resource manages those four rules only: a live ruleset that holds any other rule fails
  the import and the read, naming the rule.
- A repository the token can't see fails the read and keeps the ruleset in the state.
- Any planned create, update or delete of a ruleset is refused for now, naming it.
- The provider offers three resource types instead of two.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "The provider is Tackler's own, with the label, repository settings
  and ruleset resources" (replacing the two-resource requirement, removed), "A ruleset is
  imported as GitHub has it", "A ruleset import that can't find its ruleset fails", "A ruleset
  with a rule Tackler doesn't manage is refused", "A repository the token can't see keeps its
  rulesets in the state" and "The provider doesn't change a ruleset yet".

## Impact

`internal/githubprovider` (new resource), `internal/testsupport/githubapi` (rulesets),
`tests/behaviour/github-provider/`, `docs/design.md`, `CLAUDE.md`, `docs/owner-review.md`.
Follow-ups: update in place (tackler#254), create and delete (tackler#255), the pull
request rule, required checks and bypass list (tackler#256).
