## Context

Decision 3 of `repository-rulesets` always wrote "branch must be up to date" off and didn't read it.

## Decisions

1. **`require_up_to_date` has no default, and a read leaves it unset while it is off and the state
   doesn't record it.** The rulesets already in the state don't have it. A default of `false` would
   plan an update of each, and Apply's plan, which reads the live rulesets, wouldn't agree with
   Plan's. One turned on by hand is still read, and a plan sets it back.
2. **It belongs to the ruleset, not to each check**, as on GitHub.
