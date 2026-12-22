## ADDED Requirements

### Requirement: The wiki, merge methods and auto-merge are set where configured
Where a `github_repository_settings` turns the wiki, a merge method or auto-merge on or off,
applying SHALL set it on the repository, and a change outside Tackler SHALL be written back with
nothing else. ("An on/off configuration": a settings configuration that also sets `has_wiki` and
`allow_rebase_merge` to `false`, and `allow_squash_merge`, `allow_merge_commit` and
`allow_auto_merge` to `true`; on the fake all but auto-merge are on.)

#### Scenario: On/off settings are set with the other settings
- **WHEN** an on/off configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` has no wiki, takes squash and merge commits but no rebase merges, and allows auto-merge
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and the five on/off settings and no other field

#### Scenario: A wiki turned on outside Tackler is turned off again
- **WHEN** an on/off configuration is applied, the wiki is turned on for `tunnel49/tackler` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `has_wiki` only
- **AND** exactly one write was made, holding `has_wiki` and no other field, and the wiki is off again

### Requirement: On/off settings Tackler doesn't manage are left as they are
An on/off setting that isn't configured, or no longer configured, SHALL stay as it is on GitHub.
One the state doesn't record SHALL be planned without reading it, and one GitHub doesn't show to
the token SHALL keep its recorded value.

#### Scenario: On/off settings added to recorded settings plan alike with and without GitHub
- **WHEN** a settings configuration is applied, the five settings are set to the on/off configuration's values on `tunnel49/tackler` in the fake GitHub API, and an on/off configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing the five on/off settings only

#### Scenario: Merge methods GitHub doesn't show are kept as recorded
- **WHEN** an on/off configuration is applied, the fake GitHub API then answers `tunnel49/tackler` without its merge settings, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: On/off settings taken out of the configuration stay on GitHub
- **WHEN** an on/off configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still has the on/off configuration's settings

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
- **THEN** it holds exactly eight resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge` and `allow_auto_merge`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, and `github_project_repository`, with the attributes `id`, `project` and `repository`
- **AND** it holds no data source
