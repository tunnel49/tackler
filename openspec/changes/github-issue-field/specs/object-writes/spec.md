## MODIFIED Requirements

### Requirement: A Status field's options are written as one list that keeps their IDs
The options of a GitHub Project's single-select field, its Status field among them, the options of an
organization's single-select issue field, and a repository's topics SHALL be the only sets of items
Tackler's GitHub provider writes as a whole list: GitHub has no call for one option or one topic.
Every write of the options of a field that exists SHALL name each option that stays by the ID GitHub
has for it, so no item of a project and no issue loses its value.

#### Scenario: The options that stay are named by their IDs
- **WHEN** Status options are changed as in `github-provider`'s "A renamed option keeps its items"
- **THEN** the one write holds the field's four options, each with the ID GitHub had for it before the write

#### Scenario: The options of a project's own field are named by their IDs
- **WHEN** a project field is changed as in `github-provider`'s "A renamed option of a project field keeps its items"
- **THEN** the one write holds the field's three options, each with the ID GitHub had for it before the write

#### Scenario: The options of an issue field are named by their IDs
- **WHEN** an issue field is changed as in `github-provider`'s "A renamed option of an issue field keeps its issues"
- **THEN** the one write holds the field's three options, each with the ID GitHub had for it before the write
