## Context

GitHub changes a repository ruleset only with a `PUT` to it that holds its whole list of rules
(allowed by `object-writes`). The rulesets Tackler takes over are loom's `loom-main` (deletion,
force pushes, linear history, a pull request rule, required checks) and `backup` (update and
deletion). The organization's ruleset `default-branch` holds all of `loom-main` but the required
checks, with the same or stricter values and no bypass.

## Decisions

1. **The id is `<repository>/<ruleset ID>`**, GitHub's number: a name can change, and two
   rulesets can share one.
2. **Only the rules a repository's own ruleset needs can be configured**: `deletion` and `update`
   (`backup`) and the required checks. Pull requests, linear history and force pushes are the
   organization ruleset's business. A rule type the resource can't write is still read into `rules` by its type, and no
   configuration may name it, so the plan shows its removal (`- "pull_request"`) before it
   happens. Alternatives: refuse such a ruleset (then `loom-main` can't be taken over), or model
   every parameter (much code for a rule no repository's own ruleset needs).
3. **Required checks are a map from the check's name to its App's ID.** GitHub's two other
   parameters (branch must be up to date, not enforced on creation) are always written off, as
   they are everywhere today, and not read; a change of them by hand isn't seen.
4. **The write leaves out `bypass_actors` and `target`**, so GitHub keeps them. GitHub shows the
   bypass list only to a token that may change the ruleset, which Plan's isn't, so a managed list
   could never be compared in a plan.
5. **Only branch rulesets.** A tag or push ruleset fails the import: without its target in the
   state it would look like a branch's.
6. **A ruleset taken out of the configuration is deleted**, as a label is: the plan names it, and a
   rule nobody configures any more would block pull requests with nothing saying why. To leave one
   on GitHub, forget it with a `removed` block. Create belongs in the first version: without it a
   stage that holds an imported ruleset can't be planned from an empty state.
