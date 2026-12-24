## REMOVED Requirements

### Requirement: The provider is Tackler's own and offers its nine resources only
**Reason**: the provider gets a tenth resource, `github_app_installation_repository`.
**Migration**: replaced by "The provider is Tackler's own and offers its ten resources only".

## ADDED Requirements

### Requirement: The provider is Tackler's own and offers its ten resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options`,
`github_project_view`, `github_project_repository`, `github_repository_ruleset` and
`github_app_installation_repository`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its ten resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly ten resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks` and `require_up_to_date`, and `github_app_installation_repository`, with the attributes `id`, `installation` and `repository`
- **AND** it holds no data source

### Requirement: A repository is added to an App's installation as configured
When a configured `github_app_installation_repository` is not in the state, applying SHALL add the
`owner`'s repository `repository` to the App installation with the number `installation`, with one
write that names that repository only. A repository the installation already holds SHALL be taken into
the state as it is. When the repository can't be seen, nothing SHALL be written.

#### Scenario: Missing repositories are added
- **GIVEN** "an installation configuration": a label configuration's provider with only `github_app_installation_repository.tackler` (installation `4711`, repository `tackler`) and `github_app_installation_repository.loom` (installation `4711`, repository `loom`)
- **AND**, here and in every scenario about installations, a fake GitHub API whose `tunnel49` holds the repositories `tackler`, `loom` and `temple`, and the App installation 4711 on selected repositories, which holds only `temple`
- **WHEN** an installation configuration is planned and the plan applied
- **THEN** installation 4711 holds `tackler`, `loom` and `temple`, and the state holds `4711/tackler` and `4711/loom` as the `id`s
- **AND** exactly two writes were made, one for each added repository

#### Scenario: A repository already there is taken as it is
- **WHEN** installation 4711 already holds `tackler`, and an installation configuration with only `github_app_installation_repository.tackler` is planned and the plan applied
- **THEN** the apply exits 0, the state holds `github_app_installation_repository.tackler`, and installation 4711 holds `tackler` and `temple`

#### Scenario: A repository that can't be seen is not added
- **WHEN** an installation configuration with only `github_app_installation_repository.tackler`, its `repository` `nowhere`, is planned and the plan applied
- **THEN** the apply fails with a message that names `tunnel49/nowhere` and says it can't be seen
- **AND** no write was made, and the state holds no `github_app_installation_repository`

### Requirement: What an installation holds is taken from the state
GitHub doesn't show an App's token which repositories another App's installation holds. A plan that
reads the live objects SHALL therefore keep a recorded `github_app_installation_repository` as
recorded, and SHALL fail when its repository can't be seen, without taking it out of the state. A plan
from the state alone SHALL make no request.

#### Scenario: An unchanged installation plans no change
- **WHEN** an installation configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A hidden repository stays in the state
- **WHEN** an installation configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds both resources

#### Scenario: Planning installations from the state alone makes no request
- **WHEN** an installation configuration is applied, `github_app_installation_repository.loom` is removed from it, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to delete `github_app_installation_repository.loom` and no other change
- **AND** the fake GitHub API received no request during that plan

### Requirement: A repository is removed from an installation only when taken out
A repository SHALL be removed from an installation only when its resource is in the state and has been
taken out of the configuration or is replaced; a new `installation` or `repository` SHALL replace it.
When GitHub refuses the removal, whatever its answer, the apply SHALL fail with GitHub's own message and
the state SHALL keep the resource.

#### Scenario: A repository taken out is removed
- **WHEN** an installation configuration is applied, and `github_app_installation_repository.tackler` is removed from it and the configuration applied
- **THEN** exactly one write was made, which removed `tackler` from installation 4711
- **AND** the installation still holds `loom` and `temple`

#### Scenario: Another repository replaces the first
- **WHEN** an installation configuration with only `github_app_installation_repository.tackler` is applied, its `repository` is changed to `loom`, and it is planned and applied
- **THEN** the plan proposes to replace `github_app_installation_repository.tackler`, forced by `repository` only
- **AND** installation 4711 holds `loom` and `temple`, and not `tackler`

#### Scenario: A refused removal keeps the repository in the state
- **WHEN** an installation configuration is applied, `github_app_installation_repository.tackler` is removed from it, and it is applied while the fake GitHub API answers the removal with 422, and in turn with 404, each with a message of its own
- **THEN** each apply fails with a message that names installation `4711` and `tunnel49/tackler` and holds the fake GitHub API's own message
- **AND** the state still holds `github_app_installation_repository.tackler`

### Requirement: GitHub's refusals about an installation say what to check
When GitHub refuses a request about an installation's repository because the token is not accepted or
lacks a permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for an installation
- **WHEN** an installation configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for an installation
- **WHEN** an installation configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names installation `4711` and `tunnel49`, and holds `Resource not accessible by integration`
