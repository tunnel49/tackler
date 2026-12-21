## ADDED Requirements

### Requirement: A project's title and description are set on the existing project only
Creating a `github_project` (the `owner`'s project `number`) SHALL set fields that differ
on that project in one write, never creating one; the state SHALL hold its node ID as `id`. A
number the organization lacks SHALL fail, naming both, with GitHub's message. ("A project
configuration": a label configuration's provider with only `github_project.weave`: `2`,
`Weave`, `Planning across loom and the product repos`; the fake's `tunnel49` holds project 2
`Loom` (`Old`) and project 3 `Direction`.)

#### Scenario: The title and description are set on the existing project
- **WHEN** a project configuration is planned and the plan applied
- **THEN** project 2 of `tunnel49` has the title `Weave` and the short description `Planning across loom and the product repos`, and the state holds `github_project.weave` with project 2's node ID as its `id`
- **AND** exactly one write was made, to project 2, holding the title and short description and no other field; no project was created

#### Scenario: A missing project is not created
- **WHEN** a project configuration whose `number` is `9`, which the fake GitHub API's `tunnel49` doesn't hold, is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's `Not Found` message
- **AND** no project was created, and the state holds no `github_project`

### Requirement: A project is read first and only differences are written
A plan that reads the live objects SHALL compare each managed project with GitHub, and applying
it SHALL write only the attributes that differ, one project per request. Nothing SHALL be
written when the project already matches. No request SHALL use `PUT`. A plan from the state
alone SHALL make no request.

#### Scenario: A matching project is left as it is
- **WHEN** a project configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A project title changed outside Tackler is set back
- **WHEN** a project configuration is applied, project 2 is retitled `Loom` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project.weave` in place, changing `title` only
- **AND** exactly one write was made, to project 2 only, holding the title `Weave` and no other attribute, and it was not a `PUT`; the project's title is `Weave` again

#### Scenario: Planning a project from the state alone makes no request
- **WHEN** a project configuration is applied, its `title` is then changed to `Weft`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project.weave` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: Projects the configuration doesn't hold are left alone
The provider SHALL read and change only the projects in its configuration or its state.

#### Scenario: Other projects are left alone
- **WHEN** a project configuration is planned reading the live objects and applied, then planned again reading the live objects
- **THEN** no write named project 3 or its node ID, and project 3 is unchanged

### Requirement: Taking a project out of the configuration changes nothing on GitHub
Destroying a `github_project` SHALL send no write: the project SHALL stay as it is, with its
items, views and history, and only the state SHALL forget the resource.

#### Scenario: A project taken out is only forgotten
- **WHEN** a project configuration is applied, and `github_project.weave` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, project 2 still has the title `Weave`, and the state no longer holds `github_project.weave`

### Requirement: A project is imported by its number as GitHub has it
An import of a `github_project` by the project's number SHALL take the project into the state
with the node ID, number, title and short description GitHub holds for it, and SHALL write
nothing. A number the organization doesn't have SHALL fail the import, naming it and the
organization. An import id that isn't a number SHALL fail before any request, saying that the
id must be the project's number. Either failure SHALL leave no `github_project` in the state.

#### Scenario: A project is imported with no change
- **WHEN** project 2 of `tunnel49` has the title `Weave` and the short description `Planning across loom and the product repos` in the fake GitHub API, and a project configuration with an `import` block taking `2` into `github_project.weave` is planned and the plan applied
- **THEN** the plan proposes to import `github_project.weave` and no other change
- **AND** the state holds `github_project.weave` with project 2's node ID as its `id`, number `2`, title `Weave` and that short description, and no write was made

#### Scenario: An import of a missing project fails
- **WHEN** a project configuration with an `import` block taking `9`, which the fake GitHub API's `tunnel49` doesn't hold, into `github_project.weave` is planned
- **THEN** the plan fails with a message that names project `9` and `tunnel49`
- **AND** the state holds no `github_project`, and no write is made

#### Scenario: An import id that isn't a number fails
- **WHEN** a project configuration with an `import` block taking `Weave` into `github_project.weave` is planned
- **THEN** the plan fails with a message that says the import id must be the project's number
- **AND** the fake GitHub API received no request, and the state holds no `github_project`

### Requirement: GitHub's refusals of projects say what to check
When GitHub refuses a request about projects because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for projects
- **WHEN** a project configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for projects
- **WHEN** a project configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

### Requirement: The provider is Tackler's own, with the label, repository settings, issue type and project resources
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type` and
`github_project` and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers labels, repository settings, issue types and projects only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly four resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, and `github_project`, with the attributes `id`, `number`, `title` and `short_description`
- **AND** it holds no data source

## REMOVED Requirements

### Requirement: The provider is Tackler's own, with the label, repository settings and issue type resources
**Reason**: The provider now offers a fourth resource, `github_project`; replaced by "The provider is Tackler's own, with the label, repository settings, issue type and project resources".
**Migration**: None: the provider still offers `github_label`, `github_repository_settings` and `github_issue_type` as before.
