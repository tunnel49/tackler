## ADDED Requirements

### Requirement: A ruleset requires an up-to-date branch only where configured
A ruleset's required checks SHALL count only on a branch that is up to date with the one it merges
into where `require_up_to_date` is `true`, and on any branch otherwise. The setting turned on
outside Tackler SHALL show in a plan and be set back.

#### Scenario: A ruleset requires an up-to-date branch where configured
- **WHEN** a ruleset configuration is applied, then planned and applied with `require_up_to_date = true`, then again without it, and then once more after the setting is turned on in the fake GitHub API
- **THEN** each of these plans proposes to update `github_repository_ruleset.main` in place, changing `require_up_to_date` only, and each apply makes exactly one write
- **AND** the ruleset `42` then requires an up-to-date branch after the first of them and not after the others, nothing else in it changed, and a plan after each proposes no change

## MODIFIED Requirements

### Requirement: The provider is Tackler's own and offers its nine resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options`,
`github_project_view`, `github_project_repository` and `github_repository_ruleset`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its nine resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly nine resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, and `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks` and `require_up_to_date`
- **AND** it holds no data source
