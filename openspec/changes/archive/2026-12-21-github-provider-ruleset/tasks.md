## 1. Schema

- [x] 1.1 Scenario: The provider offers labels, repository settings and rulesets only
- [x] 1.2 Scenario: OpenTofu installs the provider from a local directory (unchanged; still passes)

## 2. Import and read

- [x] 2.1 Scenario: A ruleset is imported with no change
- [x] 2.2 Scenario: An import of a missing ruleset fails
- [x] 2.3 Scenario: A ruleset import id of the wrong form fails
- [x] 2.4 Scenario: An import of a ruleset with a rule Tackler doesn't manage fails
- [x] 2.5 Scenario: A hidden repository fails the ruleset's read

## 3. No change yet

- [x] 3.1 Scenario: A planned change to a ruleset is refused

## 4. Documentation

- [x] 4.1 Update docs/design.md's provider section, CLAUDE.md's provider line and add a docs/owner-review.md entry (id by ruleset ID, unmanaged rules refused, no change yet)
