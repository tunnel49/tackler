## ADDED Requirements

### Requirement: An environment is imported as GitHub has it
An import of a `github_repository_environment` by the id `<repository>/<environment>` SHALL take the environment into
the state as GitHub has it and SHALL write nothing by itself. A plan that reads the live objects SHALL propose no change
while the environment matches. The import SHALL fail, naming what is wrong, when the environment doesn't exist or the id
has another form.

#### Scenario: A live environment is taken over without a write
- **GIVEN** "an environment configuration": a label configuration's provider with only `github_repository_environment.approve` (repository `tackler`, name `approve`, reviewers `["example-owner"]`, `prevent_self_review = false`, `admins_can_bypass = false`, branches `["main"]`) and an `import` block taking `tackler/approve` into it
- **AND**, here and in every scenario about environments unless it says otherwise, a fake GitHub API whose `tunnel49/tackler` holds the environment `approve` exactly so, and which knows the people `example-owner` and `example-second`
- **WHEN** an environment configuration is planned and the plan applied, then planned again reading the live objects
- **THEN** the first plan proposes to import `github_repository_environment.approve` and no other change, and the second proposes no change
- **AND** the state holds it with the `id` `tackler/approve`, and no write was made

#### Scenario: An environment import that finds nothing fails
- **WHEN** an environment configuration that imports `tackler/other`, which the fake GitHub API doesn't hold, is planned, and in turn one that imports `approve`
- **THEN** the first plan fails with a message that names `other` and `tunnel49/tackler`, and the second with one that gives the form `<repository>/<environment>`
- **AND** the state holds no `github_repository_environment`, and no write was made

### Requirement: An environment is set to exactly its configuration
An environment that differs from its configuration SHALL be planned as an update in place that shows each difference,
and applying it SHALL set it as configured. Without `branches`, every branch may use it. While it is being changed, it
SHALL never be without a reviewer that both the old and the new settings name, nor open to a branch that neither
allows. A refusal by GitHub SHALL fail the apply with GitHub's own message.

#### Scenario: An environment changed by hand is set back
- **WHEN** an environment configuration is applied, then in the fake GitHub API the environment gets the reviewer `example-second`, lets administrators bypass it, prevents self-review and allows the branch `other` instead of `main`, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_environment.approve` in place, changing `reviewers`, `admins_can_bypass`, `prevent_self_review` and `branches` only
- **AND** the environment is then as it was first, and a plan reading the live objects proposes no change

#### Scenario: An environment stays protected while it changes
- **WHEN** an environment configuration is applied, and then one with the reviewers `example-owner` and `example-second` and the branches `main` and `release/*` in its place
- **THEN** after every request the fake GitHub API answered, the environment had `example-owner` as a reviewer, couldn't be bypassed by administrators and was open to no other branch than `main` and `release/*`

#### Scenario: Branches are listed or left out
- **WHEN** an environment configuration is applied, then one without `branches`, and then the first again
- **THEN** each plan after the first proposes to change `branches` only
- **AND** every branch may use the environment after the second apply, and only `main` after the third

#### Scenario: An environment needs no reviewer
- **WHEN** an environment configuration is applied, and then one with `reviewers` empty
- **THEN** the second plan proposes to change `reviewers` only, and the environment then has no reviewer, with its branches and `admins_can_bypass` unchanged

#### Scenario: A reviewer who doesn't exist changes nothing
- **WHEN** an environment configuration with the reviewers `example-owner` and `example-nobody` is applied
- **THEN** the apply fails with a message that names `example-nobody`, and no write was made

#### Scenario: A setting GitHub didn't take fails the apply
- **WHEN** the fake GitHub API accepts a write of the environment but leaves administrators able to bypass it, and an environment configuration is applied that has to change `admins_can_bypass` to `false`
- **THEN** the apply fails with a message that names `approve`, `tunnel49/tackler` and `admins_can_bypass`

#### Scenario: A refused environment change fails with GitHub's message
- **WHEN** an environment configuration that has to change the reviewers is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that names `approve` and `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: A missing environment is made, and an existing one never overwritten
A configured environment that is not in the state SHALL be made as configured, open to no branch until its reviewers are
set. If the repository already has one of that name, the apply SHALL fail with nothing written, and say to import it.

#### Scenario: A missing environment is made
- **WHEN** an environment configuration without its `import` block, its name `other`, is planned and the plan applied
- **THEN** `tunnel49/tackler` holds the environment `other` as configured, and the state holds it with the `id` `tackler/other`
- **AND** after every request the fake GitHub API answered, `other` was missing, open to no branch, or as configured

#### Scenario: An existing environment is not overwritten
- **WHEN** an environment configuration without its `import` block, with the reviewer `example-second`, is planned and the plan applied
- **THEN** the apply fails with a message that names `approve` and `tunnel49/tackler`, says that it exists and gives the import id `tackler/approve`
- **AND** no write was made

### Requirement: An environment is never deleted
Taking a `github_repository_environment` out of the configuration, or giving it another name or repository, SHALL leave
the environment on GitHub as it is, with its secrets, and take it out of the state.

#### Scenario: An environment taken out of the configuration stays
- **WHEN** an environment configuration is applied, and then planned without the resource and the plan applied
- **THEN** the state holds no `github_repository_environment`, and `tunnel49/tackler` holds the environment `approve` unchanged
- **AND** no write was made

### Requirement: An environment with a setting Tackler doesn't manage is refused
Reading an environment SHALL fail with a message that names the environment and the setting when it has one the
resource can't hold: a wait timer, a team as a reviewer, a tag among its branches, branches given as "protected
branches", or a rule of another type. Nothing SHALL be written, and the environment SHALL stay in the state.

#### Scenario: A setting Tackler doesn't manage is named
- **WHEN** an environment configuration is planned while the environment has a wait timer of 30 minutes, and in turn a team as a reviewer, the tag `v*` among its branches, only protected branches allowed, and a protection rule of the type `example_rule`
- **THEN** each plan fails with a message that names `approve`, `tunnel49/tackler` and that setting
- **AND** no write was made

### Requirement: A repository the token can't see keeps its environments in the state
When an environment isn't found, reading it SHALL take it out of the state only if its repository can be seen with the
provider's token. Otherwise it SHALL fail with a message that names the repository, and leave the state as it is.

#### Scenario: A hidden repository fails the environment's read
- **WHEN** an environment configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds `github_repository_environment.approve`

#### Scenario: An environment deleted by hand is made again
- **WHEN** an environment configuration is applied, the environment `approve` is deleted in the fake GitHub API, and the configuration without its `import` block is planned reading the live objects
- **THEN** the plan proposes to create `github_repository_environment.approve` and no other change

## MODIFIED Requirements

### Requirement: The provider is Tackler's own and offers only the resources listed
The provider SHALL be installed by OpenTofu as `tunnel49.local/tackler/github` from a local directory, never from a
registry. It SHALL offer only `github_label`, `github_repository_settings`, `github_issue_type`, `github_issue_field`,
`github_repository`, `github_project`, `github_project_status_options`, `github_project_field`, `github_project_view`,
`github_project_repository`, `github_repository_ruleset` and `github_repository_environment`, and no data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers only the resources listed
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly these resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_issue_field`, with the attributes `id`, `name`, `description`, `visibility` and `options`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_field`, with the attributes `id`, `project`, `name` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks`, `require_up_to_date` and `merge_queue`, and `github_repository_environment`, with the attributes `id`, `repository`, `name`, `reviewers`, `prevent_self_review`, `admins_can_bypass` and `branches`
- **AND** it holds no data source
