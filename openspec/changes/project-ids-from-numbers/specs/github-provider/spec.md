## MODIFIED Requirements

### Requirement: Status options are set on the project's existing Status field
Creating a `github_project_status_options` SHALL set the configured options, in their order, on the
Status field of the `owner`'s project `project`, in one write to that field only, never creating a
project or a field. The state's `id` SHALL be the project's number. A project or Status field that doesn't exist SHALL fail the apply, naming it.

#### Scenario: Options are set on the existing Status field
- **GIVEN** "a Status configuration": a label configuration's provider with only `github_project_status_options.weave` for project `2`, with the options `Backlog` (`gray`, `Not planned for now`), `Todo` (`blue`), `In progress` (`yellow`) and `Done` (`green`)
- **AND**, here and in every scenario about Status options, a fake GitHub API whose `tunnel49` holds project 2: its Status field has `Todo` (`green`), `In Progress` (`yellow`) and `Done` (`purple`), its item 1 has the Status `In Progress` and item 2 `Done`, and it has a second single-select field, `Priority`
- **WHEN** a Status configuration is planned and the plan applied
- **THEN** the Status field of project 2 has exactly the four configured options, in that order, with their colours and descriptions, and the state holds `2` as `id`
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

### Requirement: Status options are imported by the project's number
An import of a `github_project_status_options` by the project's number SHALL take the Status
field's options into the state as GitHub has them, and SHALL write nothing. A project that can't be
seen SHALL fail the import, naming it. An import id that isn't a number SHALL fail before any
request, saying that the id must be the project's number.

#### Scenario: Status options are imported with no change
- **WHEN** the Status field of project 2 has the configured options in the fake GitHub API, and a Status configuration with an `import` block taking `2` into `github_project_status_options.weave` is planned and the plan applied
- **THEN** the plan proposes to import `github_project_status_options.weave` and no other change
- **AND** the state holds `2` as `id`, project `2` and the four options, and no write was made

#### Scenario: An import of a missing project's options fails
- **WHEN** a Status configuration for project `9`, which the fake GitHub API's `tunnel49` doesn't hold, with an `import` block taking `9` into `github_project_status_options.weave` is planned
- **THEN** the plan fails with a message that names project `9` and `tunnel49`
- **AND** the state holds no `github_project_status_options`, and no write is made

#### Scenario: A Status options import id that isn't a number fails
- **WHEN** a Status configuration with an `import` block taking `Weave` into `github_project_status_options.weave` is planned
- **THEN** the plan fails with a message that says the import id must be the project's number
- **AND** the fake GitHub API received no request

### Requirement: A project view is created as configured
When a configured `github_project_view` is not in the state, applying SHALL make one view in the
`owner`'s existing project `project`, with exactly the configured name, layout, filter and
grouping. The state's `id` SHALL be `<project number>/<view number>`. It SHALL make none, and say why, when the project can't be seen, when a field it names
isn't on the project, or when the project already has a view of that name. A board without
`vertical_group_by`, or another layout with one, SHALL fail the plan.

#### Scenario: Missing views are created
- **GIVEN** "a view configuration": a label configuration's provider with only `github_project_view.by_type` (project `2`, `By type`, layout `table`, filter `is:open`, `group_by` `Type`) and `github_project_view.board` (project `2`, `Board`, layout `board`, `vertical_group_by` `Status`)
- **AND**, here and in every scenario about views, a fake GitHub API whose `tunnel49` holds project 2 with the fields `Status`, `Priority` and `Type` and one view, `View 1` (`table`), and which, as GitHub does, leaves `Type` out of GraphQL's answers
- **WHEN** a view configuration is planned and the plan applied
- **THEN** project 2 has the views `By type` and `Board` as configured, and the state holds `2/` and each one's view number as `id`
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
and make it again. A view gone since the plan SHALL fail its change, naming it. A view deleted outside Tackler SHALL be made again. A plan from the state alone
SHALL make no request.

#### Scenario: Matching views are left as they are
- **WHEN** a view configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A new name changes the view in place
- **WHEN** a view configuration is applied, its `Board` is renamed `Kanban`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.board` in place
- **AND** exactly one write was made, which holds the view's new name and no other setting, and the view and the state's `id` keep its number

#### Scenario: A filter changed outside Tackler is set back
- **WHEN** a view configuration is applied, the filter of `By type` is changed to `is:closed` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `filter` only
- **AND** exactly one write was made, and the filter is `is:open` again

#### Scenario: A new grouping makes the view again
- **WHEN** a view configuration is applied, the `group_by` of `By type` is changed to `Priority`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to replace `github_project_view.by_type`, forced by `group_by` only
- **AND** project 2 has one view `By type`, grouped by `Priority`, with a new node ID, the state holds `2/` and its view number as `id`, and `Board` and `View 1` are unchanged

#### Scenario: A grouping changed outside Tackler is shown
- **WHEN** a view configuration is applied, the columns of `Board` are changed to `Priority` and `By type` is grouped by `Status` in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to replace both views, forced by `vertical_group_by` and `group_by`

#### Scenario: A view deleted outside Tackler is created again
- **WHEN** a view configuration is applied, `Board` is deleted in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_project_view.board` and no other change

#### Scenario: A view gone since the plan is not changed
- **WHEN** a view configuration is applied, its `Board` is renamed `Kanban` and planned reading the live objects, and `Board` is deleted in the fake GitHub API before that plan is applied
- **THEN** the apply fails with a message that names `Board` and project `2`
- **AND** no write was made

#### Scenario: Planning views from the state alone makes no request
- **WHEN** a view configuration is applied, its `Board` is renamed `Kanban`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project_view.board` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: A project view is imported by its number
An import of a `github_project_view` by `<project number>/<view number>` SHALL take the view into
the state as GitHub shows it, and SHALL write nothing. A project or view that can't be seen SHALL
fail the import, naming it. An import id of another form SHALL fail before any request, saying the
form it must have.

#### Scenario: A view is imported with no change
- **WHEN** project 2 has a view `Board` as configured, its view number 2, and a view configuration with only `github_project_view.board` and an `import` block taking `2/2` into it is planned and the plan applied
- **THEN** the plan proposes to import `github_project_view.board` and no other change
- **AND** the state holds `2/2` as `id`, project `2` and the configured settings, and no write was made

#### Scenario: An import of a missing view fails
- **WHEN** a view configuration with only `github_project_view.board` and an `import` block taking `2/7` into it, a view project 2 doesn't have, is planned
- **THEN** the plan fails with a message that names view `7` and project `2`, and no write is made

#### Scenario: A view import id of another form fails
- **WHEN** a view configuration with an `import` block taking `Board`, and in turn `2/Board`, into `github_project_view.board` is planned
- **THEN** each plan fails with a message that says the import id must be the project's number and the view's number
- **AND** the fake GitHub API received no request
