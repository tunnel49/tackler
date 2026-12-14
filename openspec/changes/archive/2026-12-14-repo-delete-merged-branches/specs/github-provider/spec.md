## REMOVED Requirements

### Requirement: The provider is Tackler's own, with the label resource only
**Reason**: The provider now offers a second resource, `github_repository_settings`.
**Migration**: Replaced by "The provider is Tackler's own, with the label and repository settings resources", which keeps the installation scenario.

## MODIFIED Requirements

### Requirement: The provider adopts nothing
The provider SHALL NOT take an existing object into the state by import: an import of a
`github_label` or of a `github_repository_settings` SHALL fail, and nothing SHALL be written.

#### Scenario: An import of a label fails
- **WHEN** a label configuration with an `import` block that takes `bug` into `github_label.smoke` is planned
- **THEN** the plan fails, the state holds no `github_label`, and no write is made

#### Scenario: An import of repository settings fails
- **WHEN** a settings configuration with an `import` block that takes `tackler` into `github_repository_settings.tackler` is planned
- **THEN** the plan fails, the state holds no `github_repository_settings`, and no write is made

## ADDED Requirements

### Requirement: The provider is Tackler's own, with the label and repository settings resources
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label` and `github_repository_settings` and no other resource or data
source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers labels and repository settings only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly two resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, and `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`
- **AND** it holds no data source

### Requirement: Repository settings are set on an existing repository only
Creating a `github_repository_settings` SHALL set only its configured settings on the existing
repository named, in one write holding only them, never creating a repository. A repository that
doesn't exist or can't be seen SHALL fail the apply, naming it, with GitHub's own message. ("A
settings configuration": a label configuration's provider with only
`github_repository_settings.tackler`, `tackler`, `delete_branch_on_merge = true`; on the fake it
is off.)

#### Scenario: The setting is set on the existing repository
- **WHEN** a settings configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` has `delete_branch_on_merge` on, and the state holds `github_repository_settings.tackler` with the `id` `tackler`
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and no other field, and it was not a `PUT`

#### Scenario: A missing repository is not created
- **WHEN** a settings configuration whose `repository` is `nowhere`, which the fake GitHub API doesn't hold, is planned and the plan applied
- **THEN** the apply fails with a message that names `tunnel49/nowhere` and holds the fake GitHub API's `Not Found` message
- **AND** no repository was created, and the state holds no `github_repository_settings`

#### Scenario: A hidden repository fails the apply
- **WHEN** `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found), and a settings configuration is planned and the plan applied
- **THEN** the apply fails with a message that names `tunnel49/tackler` and holds the fake GitHub API's `Not Found` message
- **AND** the state holds no `github_repository_settings`

### Requirement: Repository settings are read first and only differences are written
A plan that reads the live objects SHALL compare each managed repository's settings with
GitHub. Nothing SHALL be written when they match; a setting changed outside Tackler SHALL be
planned as an update in place, and applying it SHALL set it back with one write that holds only
that setting. A repository the token can't see SHALL fail the read with a message that names it,
and SHALL NOT be taken out of the state.

#### Scenario: Matching repository settings are left as they are
- **WHEN** a settings configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A setting changed outside Tackler is set back
- **WHEN** a settings configuration is applied, `delete_branch_on_merge` is turned off on `tunnel49/tackler` in the fake GitHub API, and the settings configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `delete_branch_on_merge` only
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and no other field, and the setting is on again

#### Scenario: A hidden repository fails the settings' read
- **WHEN** a settings configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds `github_repository_settings.tackler`

#### Scenario: Planning repository settings from the state alone makes no request
- **WHEN** a settings configuration is applied, `delete_branch_on_merge` is then set to `false` in it, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: A setting GitHub doesn't show keeps its recorded value
A setting GitHub leaves out of its answer (it shows merge settings only to a token with the
contents permissions, which Tackler's Apps don't hold) SHALL keep the value the state records.

#### Scenario: Settings GitHub doesn't show are kept as recorded
- **WHEN** a settings configuration is applied, and the fake GitHub API then answers `tunnel49/tackler` without `delete_branch_on_merge` (as GitHub does for a token without the contents permissions), and the configuration is planned reading the live objects
- **THEN** the plan proposes no change and no write is made

### Requirement: Taking repository settings out of the configuration changes nothing on GitHub
Destroying a `github_repository_settings` SHALL send no write: the repository and its settings
SHALL stay as they are, and only the state SHALL forget the resource. A change of `repository`
SHALL replace the resource, so the new repository gets the settings and the old one is left as
it is.

#### Scenario: Repository settings taken out are only forgotten
- **WHEN** a settings configuration is applied, and `github_repository_settings.tackler` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, `tunnel49/tackler` still has `delete_branch_on_merge` on, and the state no longer holds `github_repository_settings.tackler`

#### Scenario: A new repository replaces the settings
- **WHEN** a settings configuration is applied, its `repository` is changed to `loom` (which exists in the fake GitHub API with `delete_branch_on_merge` off) and planned reading the live objects and applied
- **THEN** the plan proposes to replace `github_repository_settings.tackler`, naming `repository` as forcing it
- **AND** exactly one write was made, to `tunnel49/loom`, holding `delete_branch_on_merge` only; `tunnel49/loom` has it on and `tunnel49/tackler` still has it on

### Requirement: GitHub's refusals of repository settings say what to check
When GitHub refuses a request about repository settings because the token is not accepted or
lacks a permission, the provider SHALL fail with a message that says which of the two it was,
and that holds GitHub's own message.

#### Scenario: A refused token for repository settings
- **WHEN** a settings configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for repository settings
- **WHEN** a settings configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49/tackler` and holds `Resource not accessible by integration`
