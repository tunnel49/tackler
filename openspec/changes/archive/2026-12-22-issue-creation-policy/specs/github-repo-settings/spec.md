## ADDED Requirements

### Requirement: Only collaborators open issues
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan that only
collaborators may open issues.

#### Scenario: Every repository takes issues from collaborators only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom` and `temple` each have `issue_creation_policy` `collaborators_only`
