## ADDED Requirements

### Requirement: A ruleset has a merge queue only where configured
A ruleset SHALL hold a merge queue with exactly the configured settings where `merge_queue` is given, and none
otherwise. `merge_queue` SHALL take all of GitHub's settings: `merge_method`, `grouping_strategy`,
`max_entries_to_build`, `max_entries_to_merge`, `min_entries_to_merge`, `min_entries_to_merge_wait_minutes` and
`check_response_timeout_minutes`. One turned on or changed outside Tackler SHALL show in a plan and be set back.

#### Scenario: A ruleset gets a merge queue where configured
- **WHEN** a ruleset configuration is applied, then planned and applied with a `merge_queue`, then with another `max_entries_to_build` in it, and then again without it
- **THEN** each of these plans proposes to update `github_repository_ruleset.main` in place, changing `merge_queue` only, and each apply makes exactly one write
- **AND** the ruleset `42` then holds the merge queue with exactly the configured settings after the first two and none after the last, nothing else in it changed, and a plan after each proposes no change

#### Scenario: A merge queue turned on outside Tackler is removed
- **WHEN** a ruleset configuration is applied, a merge queue is added to the ruleset `42` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_ruleset.main` in place, removing `merge_queue` and changing nothing else
- **AND** exactly one write was made, and the ruleset is as it was first

#### Scenario: A merge queue with a setting left out is refused
- **WHEN** a ruleset configuration whose `merge_queue` has no `merge_method` is planned
- **THEN** the plan fails with a message that names `merge_method`
- **AND** the fake GitHub API received no request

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
- **THEN** it holds exactly nine resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, and `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks`, `require_up_to_date` and `merge_queue`
- **AND** it holds no data source
