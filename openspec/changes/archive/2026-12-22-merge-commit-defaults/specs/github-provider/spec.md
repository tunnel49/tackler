## ADDED Requirements

### Requirement: Merge commits' title and message are set where configured
Where a `github_repository_settings` sets the title or message of squash or merge commits,
applying SHALL set them on the repository. A change outside Tackler SHALL be written back, a
message always together with its title. ("A merge commit configuration": a settings
configuration that also sets `squash_merge_commit_title` and `merge_commit_title` to `PR_TITLE`,
and both messages to `PR_BODY`; on the fake they are GitHub's defaults.)

#### Scenario: Merge commit settings are set with the other settings
- **WHEN** a merge commit configuration is planned and the plan applied
- **THEN** squash and merge commits on `tunnel49/tackler` take `PR_TITLE` and `PR_BODY`
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and the four merge commit settings and no other field

#### Scenario: A message changed outside Tackler is set back with its title
- **WHEN** a merge commit configuration is applied, `squash_merge_commit_message` is set to `COMMIT_MESSAGES` on `tunnel49/tackler` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `squash_merge_commit_message` only
- **AND** exactly one write was made, holding `squash_merge_commit_title` and `squash_merge_commit_message` and no other field, and the message is `PR_BODY` again

### Requirement: Merge commit settings Tackler doesn't manage are left as they are
A merge commit setting that isn't configured, or no longer configured, SHALL stay as it is on
GitHub. One the state doesn't record SHALL be planned without reading it, and one GitHub doesn't
show to the token SHALL keep its recorded value.

#### Scenario: Merge commit settings added to recorded settings plan alike with and without GitHub
- **WHEN** a settings configuration is applied, the four settings are set to `PR_TITLE` and `PR_BODY` on `tunnel49/tackler` in the fake GitHub API, and a merge commit configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing the four merge commit settings only

#### Scenario: Merge commit settings GitHub doesn't show are kept as recorded
- **WHEN** a merge commit configuration is applied, the fake GitHub API then answers `tunnel49/tackler` without its merge settings, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: Merge commit settings taken out of the configuration stay on GitHub
- **WHEN** a merge commit configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and squash and merge commits on `tunnel49/tackler` still take `PR_TITLE` and `PR_BODY`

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
- **THEN** it holds exactly eight resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title` and `merge_commit_message`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, and `github_project_repository`, with the attributes `id`, `project` and `repository`
- **AND** it holds no data source
