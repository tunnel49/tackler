## Context

GitHub's only call that changes a repository ruleset sends it whole (tackler#246 allows it for
the update, a later change). A ruleset holds rules of many types and a bypass list. This change
imports and reads a ruleset with four on/off rules; changing it, the other rules and the bypass
list come in later changes (tackler#118).

## Decisions

### Decision 1: A ruleset's id is `<repository>/<ruleset ID>`

The id uses GitHub's number for the ruleset, not its name. A name can be changed, and two
rulesets of one repository can share a name when their targets differ. The number never
changes, and the update is sent to it.

Alternative: `<repository>/<name>`, like a label. Rejected for the reasons above.

### Decision 2: A rule Tackler doesn't manage fails the read

GitHub's update replaces the ruleset's whole list of rules. If the provider ignored a rule it
doesn't manage, its next update would drop that rule without a word. So a live ruleset that
holds any other rule fails the read and the import, naming the rule.

Alternative: ignore unknown rules and send them back unchanged in the update. Rejected: it
would keep in the state a ruleset that doesn't say what it holds, and a rule Tackler can't
show in a plan could still change the branch's protection.

### Decision 3: A planned change is refused until later changes add it

The first change only imports and reads. A plan that would create, update or delete a ruleset
fails at plan time, before Apply, so no run fails half-way. The refusal goes away as later
changes add update, create and delete.

### Decision 4: The fake GitHub API gains repository rulesets

The fake serves a repository's rulesets by ID (get), set by tests; it grows create, update and
delete with the changes that need them.

## Risks / Trade-offs

- [A ruleset with a rule Tackler doesn't manage can't be imported until a later change adds
  that rule] → the message names the rule, and nothing is written.
