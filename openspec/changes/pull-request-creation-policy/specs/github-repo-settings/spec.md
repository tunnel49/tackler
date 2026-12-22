## MODIFIED Requirements

### Requirement: Stage 2 plans the configured repository settings
For each repository that `config/github/repos.yaml` lists, the `repos` module of stage 2 SHALL
plan exactly one `github_repository_settings` with the listed `delete_branch_on_merge` and
`pull_request_creation_policy`, and no other. A repository that lists no
`pull_request_creation_policy` SHALL be planned without one. (In the scenarios, "the test inputs" are `github-labels`' with `none` as the `repos`
token too; "the test repositories" list `tackler` with it `true` and `loom` with it `false`;
"planned" and "applied" use a stand-in GitHub provider unless a scenario says otherwise.)

#### Scenario: Each configured repository's settings are planned
- **WHEN** stage 2 is planned with the test inputs and the test repositories
- **THEN** exactly two repository settings are planned: for `tackler` with `delete_branch_on_merge` true, and for `loom` with `delete_branch_on_merge` false
- **AND** each sets only its repository and `delete_branch_on_merge`, and no `pull_request_creation_policy`

#### Scenario: Every repository deletes merged branches
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** exactly three repository settings are planned, for `tackler`, `loom` and `temple`, each with `delete_branch_on_merge` true

#### Scenario: Every repository takes pull requests from collaborators only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom` and `temple` each have `pull_request_creation_policy` `collaborators_only`
