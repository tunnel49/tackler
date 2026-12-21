## Why

Tackler's GitHub provider is to manage repository rulesets (tackler#248, under tackler#118),
so that it can take over loom's rulesets (tackler#221). GitHub has exactly one call that changes
a ruleset: `PUT /repos/{owner}/{repo}/rulesets/{id}`, which sends the ruleset whole; there is
no call for one of its rules. Spec `object-writes` forbids every `PUT` to the GitHub API and
asks for a change of its own when a whole-object write is really needed. This is that change.
Issue: tackler#246.

Without it, a changed ruleset could only be deleted and created again, which leaves the branch
unprotected between the two calls and gives the ruleset a new ID.

## What Changes

- `object-writes`: a repository ruleset is written whole, by its ID, like an organization
  policy, since GitHub has no call for one of its rules (the general rule already allows a
  whole-object write where no call for a part exists). That update is the only `PUT` allowed
  to reach the GitHub API; every other `PUT` stays forbidden.
- `github-provider`: "No write replaces a whole object" allows one ruleset's update by its ID,
  and its check still fails on any other `PUT` or a write that names more than one label.

No resource changes here: the ruleset resource comes in tackler#248.

## Capabilities

### New Capabilities

### Modified Capabilities
- `object-writes`: "Only the image push writes whole objects to a registry" allows one
  ruleset's update by its ID, and gains a scenario for the provider tests' check.
- `github-provider`: "A label is read first and only differences are written" (its scenario
  "No write replaces a whole object") allows that update and no other `PUT`.

## Impact

`tests/behaviour/github-provider/` (the whole-object check), `docs/owner-review.md` (the
decision), `docs/design.md` (the object-writes section) and `CLAUDE.md`'s object-writes rule.
