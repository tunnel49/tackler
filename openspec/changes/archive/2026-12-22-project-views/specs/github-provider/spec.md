## ADDED Requirements

### Requirement: A project view is created as configured
When a configured `github_project_view` is not in the state, applying SHALL make one view in the
`owner`'s existing project `project`, with exactly the configured name, layout, filter and
grouping. It SHALL make none, and say why, when the project can't be seen, when a field it names
isn't on the project, or when the project already has a view of that name. A board without
`vertical_group_by`, or another layout with one, SHALL fail the plan.

#### Scenario: Missing views are created
- **GIVEN** "a view configuration": a label configuration's provider with only `github_project_view.by_type` (project `2`, `By type`, layout `table`, filter `is:open`, `group_by` `Type`) and `github_project_view.board` (project `2`, `Board`, layout `board`, `vertical_group_by` `Status`)
- **AND**, here and in every scenario about views, a fake GitHub API whose `tunnel49` holds project 2 with the fields `Status`, `Priority` and `Type` and one view, `View 1` (`table`), and which, as GitHub does, leaves `Type` out of GraphQL's answers
- **WHEN** a view configuration is planned and the plan applied
- **THEN** project 2 has the views `By type` and `Board` as configured, and the state holds each one's node ID as `id`
- **AND** exactly two writes were made, one for each view, and `View 1` is unchanged

#### Scenario: A view of the same name is not doubled
- **WHEN** a view configuration with only `github_project_view.board` is planned and the plan applied, and project 2 already has a view `Board`, its view number 2
- **THEN** the apply fails with a message that names `Board` and gives the import id `2/2`
- **AND** no write was made

#### Scenario: A missing project gets no view
- **WHEN** a view configuration with only `github_project_view.board` and `project` `9`, which the fake GitHub API's `tunnel49` doesn't hold, is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's own message
- **AND** no write was made, and the state holds no `github_project_view`

#### Scenario: A field the project doesn't have makes no view
- **WHEN** a view configuration with only `github_project_view.by_type`, its `group_by` `Kind`, is planned and the plan applied
- **THEN** the apply fails with a message that names `Kind` and the fields the project has
- **AND** no write was made

#### Scenario: Columns belong to a board only
- **WHEN** a view configuration whose `board` has no `vertical_group_by`, and in turn one whose `by_type` has the `vertical_group_by` `Status`, is planned
- **THEN** each plan fails with a message that names `vertical_group_by`
- **AND** the fake GitHub API received no request

### Requirement: A project view is read first and only differences are written
A plan that reads the live objects SHALL compare each view with GitHub, and nothing SHALL be
written when it matches. A new `name` or `filter` SHALL change the view in place, writing only
what differs. A new `project`, `layout`, `group_by` or `vertical_group_by` SHALL delete the view
and make it again. A view deleted outside Tackler SHALL be made again. A plan from the state alone
SHALL make no request.

#### Scenario: Matching views are left as they are
- **WHEN** a view configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A new name changes the view in place
- **WHEN** a view configuration is applied, its `Board` is renamed `Kanban`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.board` in place
- **AND** exactly one write was made, which holds the view's new name and no other setting, and the view keeps its node ID

#### Scenario: A filter changed outside Tackler is set back
- **WHEN** a view configuration is applied, the filter of `By type` is changed to `is:closed` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `filter` only
- **AND** exactly one write was made, and the filter is `is:open` again

#### Scenario: A new grouping makes the view again
- **WHEN** a view configuration is applied, the `group_by` of `By type` is changed to `Priority`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to replace `github_project_view.by_type`, forced by `group_by` only
- **AND** project 2 has one view `By type`, grouped by `Priority`, with a new node ID, and `Board` and `View 1` are unchanged

#### Scenario: A grouping changed outside Tackler is shown
- **WHEN** a view configuration is applied, the columns of `Board` are changed to `Priority` and `By type` is grouped by `Status` in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to replace both views, forced by `vertical_group_by` and `group_by`

#### Scenario: A view deleted outside Tackler is created again
- **WHEN** a view configuration is applied, `Board` is deleted in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_project_view.board` and no other change

#### Scenario: Planning views from the state alone makes no request
- **WHEN** a view configuration is applied, its `Board` is renamed `Kanban`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project_view.board` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: A grouping GitHub doesn't show keeps its recorded value
When GitHub shows no grouping for a view and doesn't name the recorded field among the project's
fields either, reading the view SHALL keep the recorded grouping. When it does name that field,
the grouping SHALL be read as gone.

#### Scenario: Only a grouping GitHub can't show is kept
- **WHEN** a view configuration whose `by_type` is applied first with `group_by` `Type`, and in turn with `Priority`, has the grouping of `By type` removed in the fake GitHub API and is planned reading the live objects
- **THEN** the first plan proposes no change
- **AND** the second proposes to replace `github_project_view.by_type`

### Requirement: Views the configuration doesn't hold are left alone
A view SHALL be deleted only when it is in the state and has been taken out of the configuration
or is made again. When a view's project can't be seen, reading the view SHALL fail, naming the
project, and SHALL NOT take the view out of the state.

#### Scenario: A view taken out of the configuration is deleted
- **WHEN** a view configuration is applied, and `github_project_view.by_type` is removed from it and the configuration applied
- **THEN** exactly one write was made, which deleted `By type`
- **AND** `Board` and `View 1` are unchanged

#### Scenario: A view already gone is deleted without error
- **WHEN** a view configuration is applied, `By type` is deleted in the fake GitHub API, and `github_project_view.by_type` is removed from the configuration and applied without reading the live objects
- **THEN** the apply exits 0, no write was made, and the state no longer holds `github_project_view.by_type`

#### Scenario: A project that can't be seen keeps its views in the state
- **WHEN** a view configuration is applied, then project 2 can no longer be seen in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names project `2` and `tunnel49` and holds the fake GitHub API's own message
- **AND** the state still holds both views

### Requirement: A project view is imported by its number
An import of a `github_project_view` by `<project number>/<view number>` SHALL take the view into
the state as GitHub shows it, and SHALL write nothing. A project or view that can't be seen SHALL
fail the import, naming it. An import id of another form SHALL fail before any request, saying the
form it must have.

#### Scenario: A view is imported with no change
- **WHEN** project 2 has a view `Board` as configured, its view number 2, and a view configuration with only `github_project_view.board` and an `import` block taking `2/2` into it is planned and the plan applied
- **THEN** the plan proposes to import `github_project_view.board` and no other change
- **AND** the state holds the view's node ID as `id`, project `2` and the configured settings, and no write was made

#### Scenario: An import of a missing view fails
- **WHEN** a view configuration with only `github_project_view.board` and an `import` block taking `2/7` into it, a view project 2 doesn't have, is planned
- **THEN** the plan fails with a message that names view `7` and project `2`, and no write is made

#### Scenario: A view import id of another form fails
- **WHEN** a view configuration with an `import` block taking `Board`, and in turn `2/Board`, into `github_project_view.board` is planned
- **THEN** each plan fails with a message that says the import id must be the project's number and the view's number
- **AND** the fake GitHub API received no request

### Requirement: GitHub's refusals of project views say what to check
When GitHub refuses a request about a view because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for a view
- **WHEN** a view configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for a view
- **WHEN** a view configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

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
- **THEN** it holds exactly seven resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, and `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`
- **AND** it holds no data source

## REMOVED Requirements

### Requirement: The provider is Tackler's own and offers its six resources only
**Reason**: The provider now offers a seventh resource, `github_project_view`; replaced by "The provider is Tackler's own and offers its seven resources only".
**Migration**: None: the provider still offers the other six as before.
