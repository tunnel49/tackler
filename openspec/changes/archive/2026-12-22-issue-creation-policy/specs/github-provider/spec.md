## ADDED Requirements

### Requirement: Who may open issues is set where configured
Where a `github_repository_settings` sets `issue_creation_policy` (`all` or
`collaborators_only`), applying SHALL set it on the repository, and a change outside Tackler SHALL
be written back with nothing else. A refusal SHALL fail with GitHub's message. ("An issue policy
configuration": a settings configuration that also sets it to `collaborators_only`; on the fake it
is `all`.)

#### Scenario: The issue policy is set with the other settings
- **WHEN** an issue policy configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` takes issues from collaborators only and has `delete_branch_on_merge` on
- **AND** exactly two writes were made: one holding `delete_branch_on_merge` and one holding the issue policy, each with no other setting

#### Scenario: An issue policy changed outside Tackler is set back
- **WHEN** an issue policy configuration is applied, the issue policy is set to `all` on `tunnel49/tackler` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `issue_creation_policy` only
- **AND** exactly one write was made, holding the issue policy and no other setting, and it is `collaborators_only` again

#### Scenario: A refused issue policy fails with GitHub's message
- **WHEN** a settings configuration is applied, and an issue policy configuration is applied in its place while the fake GitHub API refuses writes with `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: An issue policy Tackler doesn't manage is left as it is
An `issue_creation_policy` that isn't configured, or no longer configured, SHALL stay as it is on
GitHub. One the state doesn't record SHALL be planned without reading it, and one GitHub doesn't
show to the token SHALL keep its recorded value.

#### Scenario: An issue policy added to recorded settings plans alike with and without GitHub
- **WHEN** a settings configuration is applied, the issue policy is set to `collaborators_only` on `tunnel49/tackler` in the fake GitHub API, and an issue policy configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing `issue_creation_policy` only

#### Scenario: An issue policy GitHub doesn't show is kept as recorded
- **WHEN** an issue policy configuration is applied, the fake GitHub API then answers without the issue policy of `tunnel49/tackler`, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: An issue policy taken out of the configuration stays on GitHub
- **WHEN** an issue policy configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still takes issues from collaborators only

## MODIFIED Requirements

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
- **THEN** it holds exactly eight resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge` and `issue_creation_policy`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, and `github_project_repository`, with the attributes `id`, `project` and `repository`
- **AND** it holds no data source
