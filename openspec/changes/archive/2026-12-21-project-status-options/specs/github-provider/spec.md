## ADDED Requirements

### Requirement: Status options are set on the project's existing Status field
Creating a `github_project_status_options` SHALL set the configured options, in their order, on the
Status field of the `owner`'s project `project`, in one write to that field only, never creating a
project or a field. A project or Status field that doesn't exist SHALL fail the apply, naming it.

#### Scenario: Options are set on the existing Status field
- **GIVEN** "a Status configuration": a label configuration's provider with only `github_project_status_options.weave` for project `2`, with the options `Backlog` (`gray`, `Not planned for now`), `Todo` (`blue`), `In progress` (`yellow`) and `Done` (`green`)
- **AND**, here and in every scenario about Status options, a fake GitHub API whose `tunnel49` holds project 2: its Status field has `Todo` (`green`), `In Progress` (`yellow`) and `Done` (`purple`), its item 1 has the Status `In Progress` and item 2 `Done`, and it has a second single-select field, `Priority`
- **WHEN** a Status configuration is planned and the plan applied
- **THEN** the Status field of project 2 has exactly the four configured options, in that order, with their colours and descriptions, and the state holds the field's node ID as `id`
- **AND** exactly one write was made, to that field, and `Priority` is unchanged
- **AND** item 1 has the Status `In progress` and item 2 `Done`

#### Scenario: A missing project's options are not set
- **WHEN** a Status configuration whose `project` is `9`, which the fake GitHub API's `tunnel49` doesn't hold, is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's `Not Found` message
- **AND** no write was made, and the state holds no `github_project_status_options`

#### Scenario: A project without a Status field fails the apply
- **WHEN** a Status configuration whose `project` is `3`, which has no Status field in the fake GitHub API, is planned and the plan applied
- **THEN** the apply fails with a message that names project `3` and says it has no Status field
- **AND** no write was made

### Requirement: Items keep their Status when options change
GitHub changes a field's options only as a whole list. Each write SHALL name every option that
stays as the option GitHub already has, so its items keep it: the option of the same name, ignoring
case, or the one the plan shows renamed at its place in the list. An option SHALL be removed only
when the plan showed it removed; any other option on GitHub that the configuration lacks SHALL fail
the apply, naming it, with nothing written.

#### Scenario: An option the plan didn't show is not removed
- **WHEN** a Status configuration without `Done` is planned and the plan applied with nothing imported; and again, when a Status configuration is applied, its `Todo` is recoloured to `pink` and planned, and the option `Blocked` is added in the fake GitHub API before that plan is applied
- **THEN** each apply fails with a message that names the option (`Done`, then `Blocked`)
- **AND** neither makes a write, and every item keeps its Status

#### Scenario: A renamed option keeps its items
- **WHEN** a Status configuration is applied, its `In progress` is renamed `Doing` at the same place, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_status_options.weave` in place
- **AND** exactly one write was made, and item 1 has the Status `Doing`

#### Scenario: An option taken out is removed as planned
- **WHEN** a Status configuration is applied, `Backlog` is taken out of it, and it is planned reading the live objects and applied
- **THEN** the Status field has `Todo`, `In progress` and `Done` only
- **AND** item 1 has the Status `In progress` and item 2 `Done`

### Requirement: Status options are read first and written only when they differ
A plan that reads the live objects SHALL compare the options and their order with GitHub. Nothing
SHALL be written when they match. A plan from the state alone SHALL make no request.

#### Scenario: Matching Status options are left as they are
- **WHEN** a Status configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: An option changed outside Tackler is set back
- **WHEN** a Status configuration is applied, `Todo` is recoloured to `red` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_status_options.weave` in place, changing `options` only
- **AND** exactly one write was made, `Todo` is `blue` again, and every item keeps its Status

#### Scenario: Planning Status options from the state alone makes no request
- **WHEN** a Status configuration is applied, its `Todo` is recoloured to `pink`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project_status_options.weave` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: Taking Status options out of the configuration changes nothing on GitHub
Destroying a `github_project_status_options` SHALL send no write: the Status field SHALL keep its
options, and only the state SHALL forget the resource.

#### Scenario: Status options taken out are only forgotten
- **WHEN** a Status configuration is applied, and `github_project_status_options.weave` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, the Status field still has the four options, and the state no longer holds the resource

### Requirement: Status options are imported by the project's number
An import of a `github_project_status_options` by the project's number SHALL take the Status
field's options into the state as GitHub has them, and SHALL write nothing. A project that can't be
seen SHALL fail the import, naming it. An import id that isn't a number SHALL fail before any
request, saying that the id must be the project's number.

#### Scenario: Status options are imported with no change
- **WHEN** the Status field of project 2 has the configured options in the fake GitHub API, and a Status configuration with an `import` block taking `2` into `github_project_status_options.weave` is planned and the plan applied
- **THEN** the plan proposes to import `github_project_status_options.weave` and no other change
- **AND** the state holds the field's node ID as `id`, project `2` and the four options, and no write was made

#### Scenario: An import of a missing project's options fails
- **WHEN** a Status configuration for project `9`, which the fake GitHub API's `tunnel49` doesn't hold, with an `import` block taking `9` into `github_project_status_options.weave` is planned
- **THEN** the plan fails with a message that names project `9` and `tunnel49`
- **AND** the state holds no `github_project_status_options`, and no write is made

#### Scenario: A Status options import id that isn't a number fails
- **WHEN** a Status configuration with an `import` block taking `Weave` into `github_project_status_options.weave` is planned
- **THEN** the plan fails with a message that says the import id must be the project's number
- **AND** the fake GitHub API received no request

### Requirement: GitHub's refusals of Status options say what to check
When GitHub refuses a request about Status options because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for Status options
- **WHEN** a Status configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for Status options
- **WHEN** a Status configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

### Requirement: The provider is Tackler's own and offers its six resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project` and `github_project_status_options`, and no other resource
or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its six resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly six resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, and `github_project_status_options`, with the attributes `id`, `project` and `options`
- **AND** it holds no data source

## REMOVED Requirements

### Requirement: The provider is Tackler's own, with the label, repository settings, issue type, repository and project resources
**Reason**: The provider now offers a sixth resource, `github_project_status_options`; replaced by "The provider is Tackler's own and offers its six resources only".
**Migration**: None: the provider still offers the other five as before.
