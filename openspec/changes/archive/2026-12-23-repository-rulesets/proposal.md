## Why

Each repository's own merge rules were written by loom's repo-setup, which is no longer run, so
a rule that has to change (loom-e2e still required a check that rarely starts) can only be
changed by hand. Tackler is to manage them (tackler#118). The organization's ruleset
`default-branch` already protects every default branch; what a repository's own ruleset adds is
its required checks. Issue: tackler#248.

## What Changes

- New resource `github_repository_ruleset`: one branch ruleset of an existing repository, with
  its name, enforcement, include and exclude patterns, its rules `deletion` and
  `update` (what the `backup` rulesets hold) and its required checks, each pinned to the App that
  reports it.
- It is imported by `<repository>/<ruleset ID>`, and set to what is configured with one write to
  that ruleset. Its bypass list is left as it is.
- Any other rule the ruleset holds is shown in the plan by name, as a rule to be removed.
- A configured ruleset that doesn't exist is created, with no bypass list; one taken out of the
  configuration is deleted.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "A ruleset is imported as GitHub has it", "A ruleset import that can't
  find its ruleset fails", "A ruleset is set to exactly the configured rules", "A ruleset's
  configuration holds only rules Tackler can write", "A repository the token can't see keeps its
  rulesets in the state" and "A ruleset is created and deleted as configured"; replaces "The provider is
  Tackler's own and offers its eight resources only" by the same with nine.

## Impact

`internal/githubprovider`, `internal/testsupport/githubapi`, `tests/behaviour/github-provider/`,
`docs/design.md`, `docs/owner-review.md`, `CLAUDE.md`. No stage uses the resource yet: nothing
to apply. No new App permission.
