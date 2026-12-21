## ADDED Requirements

### Requirement: A Status field's options are written as one list that keeps their IDs
The options of a GitHub Project's Status field SHALL be the only set of items Tackler's GitHub
provider writes as a whole list: GitHub has no call for one option. Every such write SHALL name
each option that stays by the ID GitHub has for it, so no item of the project loses its Status.

#### Scenario: The options that stay are named by their IDs
- **WHEN** Status options are changed as in `github-provider`'s "A renamed option keeps its items"
- **THEN** the one write holds the field's four options, each with the ID GitHub had for it before the write
