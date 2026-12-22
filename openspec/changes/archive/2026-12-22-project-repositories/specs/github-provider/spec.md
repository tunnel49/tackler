## ADDED Requirements

### Requirement: A repository is linked to a project as configured
When a configured `github_project_repository` is not in the state, applying SHALL link the
`owner`'s repository `repository` to its existing project `project`, and SHALL write nothing when
it is already linked. It SHALL link nothing, and say why, when the project or the repository can't
be seen.

#### Scenario: Missing links are made
- **GIVEN** "a link configuration": a label configuration's provider with only `github_project_repository.tackler` (project `2`, repository `tackler`) and `github_project_repository.loom` (project `2`, repository `loom`)
- **AND**, here and in every scenario about links, a fake GitHub API whose `tunnel49` holds project 2 and the repositories `tackler`, `loom` and `temple`, with only `temple` linked to project 2
- **WHEN** a link configuration is planned and the plan applied
- **THEN** `tackler`, `loom` and `temple` are linked to project 2, and the state holds each configured repository's node ID as `id`
- **AND** exactly two writes were made, one for each link

#### Scenario: A repository already linked is taken as it is
- **WHEN** a link configuration with only `github_project_repository.tackler` is planned and the plan applied, and `tackler` is already linked to project 2
- **THEN** the apply exits 0, no write was made, and the state holds `github_project_repository.tackler`

#### Scenario: A missing project gets no link
- **WHEN** a link configuration with only `github_project_repository.tackler` and `project` `9`, which the fake GitHub API's `tunnel49` doesn't hold, is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's own message
- **AND** no write was made, and the state holds no `github_project_repository`

#### Scenario: A missing repository is not linked
- **WHEN** a link configuration with only `github_project_repository.tackler`, its `repository` `nowhere`, is planned and the plan applied
- **THEN** the apply fails with a message that names `tunnel49/nowhere` and says it can't be seen
- **AND** no write was made, and the state holds no `github_project_repository`

### Requirement: A project's link is read first and made only when missing
A plan that reads the live objects SHALL look for each link on GitHub, however many repositories
the project is linked to, and nothing SHALL be written when it is there. A link removed outside
Tackler SHALL be made again. A new `project` or `repository` SHALL unlink the old repository and
link the new one. A plan from the state alone SHALL make no request.

#### Scenario: Matching links are left as they are
- **WHEN** a link configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A link beyond GitHub's first page is found
- **WHEN** project 2 is linked to 100 other repositories, which GitHub lists first and answers at most 100 at a time, a link configuration with only `github_project_repository.tackler` is applied and it is planned again reading the live objects
- **THEN** the plan proposes no change

#### Scenario: A link removed outside Tackler is made again
- **WHEN** a link configuration is applied, `tackler` is unlinked from project 2 in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_project_repository.tackler` and no other change

#### Scenario: Another repository replaces the link
- **WHEN** a link configuration with only `github_project_repository.tackler` is applied, its `repository` is changed to `loom`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to replace `github_project_repository.tackler`, forced by `repository` only
- **AND** `loom` and `temple` are linked to project 2, and `tackler` is not

#### Scenario: Planning links from the state alone makes no request
- **WHEN** a link configuration is applied, `github_project_repository.loom` is removed from it, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to delete `github_project_repository.loom` and no other change
- **AND** the fake GitHub API received no request during that plan

### Requirement: Links the configuration doesn't hold are left alone
A repository SHALL be unlinked only when its link is in the state and has been taken out of the
configuration or is replaced. When a link's project or repository can't be seen, reading the link
SHALL fail, naming what can't be seen, and SHALL NOT take the link out of the state.

#### Scenario: A link taken out of the configuration is removed
- **WHEN** a link configuration is applied, and `github_project_repository.tackler` is removed from it and the configuration applied
- **THEN** exactly one write was made, which unlinked `tackler` from project 2
- **AND** `loom` and `temple` are still linked to it

#### Scenario: A link already gone is removed without error
- **WHEN** a link configuration is applied, `tackler` is unlinked from project 2 in the fake GitHub API, and `github_project_repository.tackler` is removed from the configuration and applied without reading the live objects
- **THEN** the apply exits 0, no write was made, and the state no longer holds `github_project_repository.tackler`

#### Scenario: A project that can't be seen keeps its links in the state
- **WHEN** a link configuration is applied, then project 2 can no longer be seen in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names project `2` and `tunnel49` and holds the fake GitHub API's own message
- **AND** the state still holds both links

#### Scenario: A hidden repository keeps its link in the state
- **WHEN** a link configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found, and is left out of project 2's repositories), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds both links

### Requirement: A project's link is imported by project and repository
An import of a `github_project_repository` by `<project number>/<repository>` SHALL take the link
into the state, and SHALL write nothing. A project or repository that can't be seen, or a
repository that isn't linked to the project, SHALL fail the import, naming it. An import id of
another form SHALL fail before any request, saying the form it must have.

#### Scenario: A link is imported with no change
- **WHEN** `tackler` is linked to project 2, and a link configuration with only `github_project_repository.tackler` and an `import` block taking `2/tackler` into it is planned and the plan applied
- **THEN** the plan proposes to import `github_project_repository.tackler` and no other change
- **AND** the state holds the repository's node ID as `id`, project `2` and repository `tackler`, and no write was made

#### Scenario: An import of a missing link fails
- **WHEN** a link configuration with only `github_project_repository.tackler` and an `import` block taking `2/tackler` into it is planned, and `tackler` is not linked to project 2
- **THEN** the plan fails with a message that names `tunnel49/tackler` and project `2`, and no write is made

#### Scenario: A link import id of another form fails
- **WHEN** a link configuration with an `import` block taking `tackler`, and in turn `2/`, `Weave/tackler` and `2/tunnel49/tackler`, into `github_project_repository.tackler` is planned
- **THEN** each plan fails with a message that says the import id must be the project's number and the repository's name
- **AND** the fake GitHub API received no request

### Requirement: GitHub's refusals of a project's links say what to check
When GitHub refuses a request about a link because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for a link
- **WHEN** a link configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for a link
- **WHEN** a link configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

### Requirement: The provider is Tackler's own and offers its eight resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options`,
`github_project_view` and `github_project_repository`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its eight resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly eight resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, and `github_project_repository`, with the attributes `id`, `project` and `repository`
- **AND** it holds no data source

## REMOVED Requirements

### Requirement: The provider is Tackler's own and offers its seven resources only
**Reason**: The provider offers eight resources now.
**Migration**: "The provider is Tackler's own and offers its eight resources only" replaces it.
