## ADDED Requirements

### Requirement: Who may open pull requests is set where configured
Where a `github_repository_settings` sets `pull_request_creation_policy` (`all` or
`collaborators_only`), applying SHALL set it on the repository. A change of it outside Tackler
SHALL be planned as an update in place and written back with nothing else. ("A policy
configuration": a settings configuration that also sets it to `collaborators_only`; on the fake
it is `all`.)

#### Scenario: The policy is set with the other settings
- **WHEN** a policy configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` takes pull requests from collaborators only and has `delete_branch_on_merge` on
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and `pull_request_creation_policy` and no other field

#### Scenario: A policy changed outside Tackler is set back
- **WHEN** a policy configuration is applied, the policy is set to `all` on `tunnel49/tackler` in the fake GitHub API, and the policy configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `pull_request_creation_policy` only
- **AND** exactly one write was made, holding `pull_request_creation_policy` and no other field, and the policy is `collaborators_only` again

### Requirement: A policy Tackler hasn't set is planned without reading it
Settings recorded without a policy SHALL plan to set a configured one, whether or not the plan
reads the live objects, also when GitHub has that value already.

#### Scenario: A policy added to recorded settings plans alike with and without GitHub
- **WHEN** a settings configuration is applied, the policy is set to `collaborators_only` on `tunnel49/tackler` in the fake GitHub API, and a policy configuration is planned once from the state alone and once reading the live objects, and the second plan applied
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing `pull_request_creation_policy` only, to `collaborators_only`
- **AND** planning the policy configuration again reading the live objects proposes no change

### Requirement: A policy that isn't configured is left as it is
Where the configuration sets no `pull_request_creation_policy`, or no longer sets one, the
repository SHALL keep the policy it has, and no change of it SHALL be planned or written.

#### Scenario: A policy that isn't configured is left alone
- **WHEN** a settings configuration is applied, the policy is set to `collaborators_only` on `tunnel49/tackler` in the fake GitHub API, and the settings configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: A policy taken out of the configuration stays on GitHub
- **WHEN** a policy configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still takes pull requests from collaborators only

## MODIFIED Requirements

### Requirement: Repository settings are imported as GitHub has them
An import of a `github_repository_settings` by the id `<repository>` SHALL take the
repository's settings into the state as GitHub shows them, and SHALL write nothing. When
GitHub doesn't show `delete_branch_on_merge` to the token, the import SHALL fail with a message
that names it and the repository, and nothing SHALL be written or kept in the state. A
repository that can't be seen SHALL fail the import, naming it. The import SHALL NOT record a `pull_request_creation_policy`.

#### Scenario: Repository settings are imported with no change
- **WHEN** `tunnel49/tackler` has `delete_branch_on_merge` on in the fake GitHub API, and a settings configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned and the plan applied
- **THEN** the plan proposes to import `github_repository_settings.tackler` and no other change
- **AND** the state holds `github_repository_settings.tackler` with the `id` `tackler` and `delete_branch_on_merge` on, and no write was made

#### Scenario: A setting GitHub doesn't show fails the import
- **WHEN** the fake GitHub API answers `tunnel49/tackler` without `delete_branch_on_merge`, and a settings configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned
- **THEN** the plan fails with a message that names `delete_branch_on_merge` and `tunnel49/tackler`
- **AND** the state holds no `github_repository_settings`, and no write is made

#### Scenario: An imported repository's policy is set by the apply
- **WHEN** `tunnel49/tackler` has `delete_branch_on_merge` on and the policy `all` in the fake GitHub API, and a policy configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned and the plan applied
- **THEN** the plan proposes to import `github_repository_settings.tackler` and update it in place, changing `pull_request_creation_policy` only
- **AND** exactly one write was made, holding `pull_request_creation_policy` and no other field

### Requirement: The provider is Tackler's own and offers its seven resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options` and
`github_project_view`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its seven resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly seven resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge` and `pull_request_creation_policy`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, and `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`
- **AND** it holds no data source
