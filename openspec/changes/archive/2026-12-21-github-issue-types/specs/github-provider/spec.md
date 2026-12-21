## ADDED Requirements

### Requirement: A missing issue type is created as configured
Creating a `github_issue_type`, an issue type of the provider's `owner` organization, SHALL
create it with exactly the configured fields and nothing else, and the state SHALL hold GitHub's
ID of it as `id`. ("An issue type configuration": a label configuration's provider with only
`github_issue_type.task`: `Task`, `gray`, `A unit of work`, enabled. The fake's `tunnel49` holds
`Bug` (`red`) and `Feature` (`blue`); issue 1 of `tunnel49/tackler` has `Bug`.)

#### Scenario: A missing issue type is created
- **WHEN** an issue type configuration is planned and the plan applied
- **THEN** `tunnel49` holds the issue type `Task` with colour `gray`, description `A unit of work`, enabled, and the state holds `github_issue_type.task` with that type's ID as its `id`
- **AND** exactly one write was made, which created that type and held no field but the configured ones

### Requirement: An issue type is read first and only differences are written
A plan that reads the live objects SHALL compare each managed issue type with GitHub, and
applying it SHALL write only the attributes that differ, one type per request. Nothing SHALL be
written when the type already matches. A new name SHALL rename the type in place, so the issues
that have it keep it. No request SHALL use `PUT`.

#### Scenario: A matching issue type is left as it is
- **WHEN** an issue type configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: An issue type changed outside Tackler is set back
- **WHEN** an issue type configuration is applied, `Task` is recoloured to `green` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_issue_type.task` in place, changing `color` only
- **AND** exactly one write was made, to `Task` only, holding the colour `gray` and no other attribute, and it was not a `PUT`; the type's colour is `gray` again

#### Scenario: A new name renames the issue type in place
- **WHEN** an issue type configuration is applied, issue 1 is given the type `Task` in the fake GitHub API, and the configuration's `name` is changed to `Chore` and planned reading the live objects and applied
- **THEN** the plan proposes to update `github_issue_type.task` in place, not to replace it
- **AND** exactly one write was made, which renamed `Task` to `Chore` and held no other attribute; no type was deleted or created
- **AND** issue 1 has the type `Chore`, and `tunnel49` has no issue type `Task`

#### Scenario: An issue type deleted outside Tackler is created again
- **WHEN** an issue type configuration is applied, `Task` is deleted in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_issue_type.task`

### Requirement: Issue types the configuration doesn't hold are left alone
The provider SHALL read and change only the issue types in its configuration or its state.

#### Scenario: Other issue types are left alone
- **WHEN** an issue type configuration is planned reading the live objects and applied, then planned again reading the live objects
- **THEN** no write named or changed `Bug` or `Feature`, both are unchanged, and issue 1 still has the type `Bug`

### Requirement: Taking an issue type out of the configuration changes nothing on GitHub
Destroying a `github_issue_type` SHALL send no write: the type SHALL stay as it is, since issues
may have it, and only the state SHALL forget the resource. A type is turned off through
`enabled = false`.

#### Scenario: An issue type taken out is only forgotten
- **WHEN** an issue type configuration is applied, and `github_issue_type.task` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, `tunnel49` still holds `Task` as it was, and the state no longer holds `github_issue_type.task`

### Requirement: An issue type is imported by its name as GitHub has it
An import of a `github_issue_type` by the type's name, as GitHub holds it, SHALL take the type
into the state with the ID, colour, description and enabled state GitHub holds for it, and SHALL
write nothing. A name the organization doesn't have SHALL fail the import, naming it and the
organization, with nothing written and no `github_issue_type` in the state.

#### Scenario: An issue type is imported with no change
- **WHEN** `tunnel49` holds the issue type `Task` (`gray`, `A unit of work`, enabled) in the fake GitHub API, and an issue type configuration with an `import` block taking `Task` into `github_issue_type.task` is planned and the plan applied
- **THEN** the plan proposes to import `github_issue_type.task` and no other change
- **AND** the state holds `github_issue_type.task` with GitHub's ID of `Task` as its `id`, colour `gray`, description `A unit of work` and enabled, and no write was made

#### Scenario: An import of a missing issue type fails
- **WHEN** an issue type configuration with an `import` block taking `Task`, which the fake GitHub API's `tunnel49` doesn't hold, into `github_issue_type.task` is planned
- **THEN** the plan fails with a message that names `Task` and `tunnel49`
- **AND** the state holds no `github_issue_type`, and no write is made

### Requirement: GitHub's refusals of issue types say what to check
When GitHub refuses a request about issue types because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for issue types
- **WHEN** an issue type configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for issue types
- **WHEN** an issue type configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

### Requirement: The provider is Tackler's own, with the label, repository settings and issue type resources
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings` and `github_issue_type` and no other
resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers labels, repository settings and issue types only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly three resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`, and `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`
- **AND** it holds no data source

## REMOVED Requirements

### Requirement: The provider is Tackler's own, with the label and repository settings resources
**Reason**: The provider now offers a third resource, `github_issue_type`; replaced by "The provider is Tackler's own, with the label, repository settings and issue type resources".
**Migration**: None: the provider still offers `github_label` and `github_repository_settings` as before.
