## ADDED Requirements

### Requirement: Merge commits take the pull request's title and description
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan squash and merge
commits that take the pull request's title and description.

#### Scenario: Every repository's merge commits take the pull request's title and description
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom` and `temple` each have both titles `PR_TITLE` and both messages `PR_BODY`
