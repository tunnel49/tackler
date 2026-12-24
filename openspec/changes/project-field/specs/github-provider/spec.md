## REMOVED Requirements

### Requirement: The provider is Tackler's own and offers its nine resources only
**Reason**: the provider gets another resource, `github_project_field`, and a number in the name has to change with each one.
**Migration**: replaced by "The provider is Tackler's own and offers only the resources listed".

## ADDED Requirements

### Requirement: The provider is Tackler's own and offers only the resources listed
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options`, `github_project_field`,
`github_project_view`, `github_project_repository` and `github_repository_ruleset`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers only the resources listed
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly these resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_field`, with the attributes `id`, `project`, `name` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, and `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks`, `require_up_to_date` and `merge_queue`
- **AND** it holds no data source

### Requirement: A project field is made as configured
Creating a `github_project_field` SHALL make a single-select field with the configured name and
options, in their order, in the `owner`'s existing project `project`, in one write. A single-select
field that already has that name SHALL be taken over instead, its options set as configured. The
state's `id` SHALL be the field's node ID. A project that doesn't exist, or a field of that name and
another type, SHALL fail the apply, naming it, with nothing written.

#### Scenario: A missing project field is made
- **GIVEN** "a field configuration": a label configuration's provider with only `github_project_field.kind` for project `2`, with the name `Kind` and the options `Design` (`purple`, `What should be built`), `Code` (`blue`) and `Other` (`gray`)
- **AND**, here and in every scenario about project fields, a fake GitHub API whose `tunnel49` holds project 2, with the Status field, the text field `Notes` and two items, and no project 9
- **WHEN** a field configuration is planned and the plan applied
- **THEN** project 2 has a single-select field `Kind` with exactly the three configured options, in that order, with their colours and descriptions, and the state holds its node ID as `id`
- **AND** exactly one write was made, and the fields `Status` and `Notes` are unchanged

#### Scenario: A project field that is already there is taken over
- **WHEN** project 2 already has a single-select field `Kind` with the options `Design` (`red`) and `Code` (`blue`), item 1 has the value `Design` in it, and a field configuration is planned and the plan applied
- **THEN** project 2 has one field `Kind`, with the three configured options, and item 1 has the value `Design`
- **AND** exactly one write was made

#### Scenario: A field of another type is not taken over
- **WHEN** a field configuration whose `name` is `Notes` is planned and the plan applied
- **THEN** the apply fails with a message that names `Notes` and project `2` and says it isn't a single-select field
- **AND** no write was made, and the state holds no `github_project_field`

#### Scenario: A missing project gets no field
- **WHEN** a field configuration whose `project` is `9` is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's `Not Found` message
- **AND** no write was made, and the state holds no `github_project_field`

### Requirement: Items keep their value when a project field changes
A new name or new options SHALL change a `github_project_field` in place, and its items SHALL keep
their values: each write names every option that stays as the option GitHub already has, which is the
one of the same name, ignoring case, or the one the plan shows renamed at its place in the list. An
option SHALL be removed only when the plan showed it removed; any other option on GitHub that the
configuration lacks SHALL fail the apply, naming it, with nothing written.

#### Scenario: A renamed option of a project field keeps its items
- **WHEN** a field configuration is applied, item 1 gets the value `Design`, `Design` is renamed `Proposal` at the same place, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_field.kind` in place
- **AND** exactly one write was made, and item 1 has the value `Proposal`

#### Scenario: A renamed project field keeps its items
- **WHEN** a field configuration is applied, item 1 gets the value `Design`, the `name` is changed to `PR kind`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_field.kind` in place, changing `name` only
- **AND** project 2 has the field `PR kind` and no field `Kind`, and item 1 has the value `Design` in it

#### Scenario: An option of a project field that the plan didn't show is not removed
- **WHEN** a field configuration is applied, its `Code` is recoloured to `green` and planned, and the option `Archive` is added in the fake GitHub API before that plan is applied
- **THEN** the apply fails with a message that names `Archive`
- **AND** it makes no write, and every item keeps its value

### Requirement: A project field is read first and written only when it differs
A plan that reads the live objects SHALL compare the field's name, options and their order with
GitHub, and nothing SHALL be written when they match. A field deleted on GitHub SHALL be planned to
be made again; a project that can't be seen SHALL fail the plan. A plan from the state alone SHALL
make no request.

#### Scenario: A matching project field is left as it is
- **WHEN** a field configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A project field changed outside Tackler is set back
- **WHEN** a field configuration is applied, `Code` is recoloured to `red` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_field.kind` in place, changing `options` only
- **AND** exactly one write was made, and `Code` is `blue` again

#### Scenario: A project field deleted outside Tackler is made again
- **WHEN** a field configuration is applied, the field `Kind` is deleted in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to create `github_project_field.kind`, and project 2 has the field `Kind` again

#### Scenario: A project field's project that can't be seen fails the plan
- **WHEN** a field configuration is applied, project 2 is hidden in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names project `2` and `tunnel49`, and the state still holds `github_project_field.kind`

#### Scenario: Planning a project field from the state alone makes no request
- **WHEN** a field configuration is applied, its `Code` is recoloured to `pink`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project_field.kind` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: Taking a project field out of the configuration changes nothing on GitHub
Destroying a `github_project_field` SHALL send no write: the field SHALL stay with its options and
its items' values, and only the state SHALL forget the resource.

#### Scenario: A project field taken out is only forgotten
- **WHEN** a field configuration is applied, and `github_project_field.kind` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, project 2 still has the field `Kind`, and the state no longer holds the resource

### Requirement: GitHub's refusals of a project field say what to check
When GitHub refuses a request about a project field because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for a project field
- **WHEN** a field configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for a project field
- **WHEN** a field configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`
