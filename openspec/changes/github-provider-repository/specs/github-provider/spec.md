## ADDED Requirements

### Requirement: A missing repository is created as configured
Creating a `github_repository` SHALL create it in the provider's owner with the configured name
and visibility: with a README, so it has a default branch, or generated from its `template` of
the same owner. ("A repository configuration": a label configuration's provider with only
`github_repository.weft`, `name = "weft"`, `visibility = "public"`; the fake GitHub API
doesn't hold `tunnel49/weft`, and holds `tunnel49/loom-template` as a template.)

#### Scenario: A missing repository is created with a README
- **WHEN** a repository configuration is planned and the plan applied
- **THEN** `tunnel49/weft` exists, is public and has a README on its default branch, and the state holds `github_repository.weft` with the `id` `weft`
- **AND** exactly one write was made, which created `tunnel49/weft`

#### Scenario: A repository is generated from its template
- **WHEN** a repository configuration with `template = "loom-template"` is planned and the plan applied
- **THEN** `tunnel49/weft` exists, is public and was generated from `tunnel49/loom-template`
- **AND** exactly one write was made, which generated `tunnel49/weft`

### Requirement: A repository that can't be created as configured is not created
A template that doesn't exist or isn't a template SHALL fail the apply, naming the template and
holding GitHub's own message, with nothing created. A name that already exists SHALL fail the
apply with GitHub's own message and say to import the repository instead, leaving it unchanged.

#### Scenario: A template that can't be used fails the apply
- **WHEN** a repository configuration with `template = "tackler"` (which exists in the fake GitHub API and is not a template) is planned and the plan applied
- **THEN** the apply fails with a message that names `tunnel49/tackler` and holds the fake GitHub API's message
- **AND** `tunnel49/weft` doesn't exist, and the state holds no `github_repository`

#### Scenario: A repository that already exists is not changed
- **WHEN** the fake GitHub API holds `tunnel49/weft` as a private repository, and a repository configuration is planned and the plan applied
- **THEN** the apply fails with a message that holds the fake GitHub API's message and says to import `weft` instead
- **AND** `tunnel49/weft` is still private, and the state holds no `github_repository`

### Requirement: A repository is read first and only differences are written
A plan that reads the live objects SHALL compare each managed repository's name and visibility
with GitHub. Nothing SHALL be written when they match; a visibility changed outside Tackler
SHALL be planned as an update in place and set back with one write holding only the
visibility. `template` SHALL matter only at creation: changing it later, or setting it on an
imported repository, SHALL be planned as an update in place of `template` alone, and applying
it SHALL write nothing to GitHub (OpenTofu plans every configured value it doesn't ignore, so
the state records the template the configuration names).

#### Scenario: A matching repository is left as it is
- **WHEN** a repository configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A visibility changed outside Tackler is set back
- **WHEN** a repository configuration is applied, `tunnel49/weft` is made private in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository.weft` in place, changing `visibility` only
- **AND** exactly one write was made, to `tunnel49/weft`, holding the visibility `public` and no other field, and the repository is public again

#### Scenario: A new template writes nothing
- **WHEN** a repository configuration is applied, `template = "loom-template"` is then added to it, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository.weft` in place, changing `template` only
- **AND** no write is made, and the state records `template` as `loom-template`

### Requirement: A repository is renamed in place
A new `name` for a managed repository SHALL rename it in place with one write holding only the
name, and SHALL never replace it.

#### Scenario: A new name renames the repository in place
- **WHEN** a repository configuration is applied, its `name` is changed to `warp` and planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository.weft` in place, not to replace it
- **AND** exactly one write was made, which renamed `tunnel49/weft` to `tunnel49/warp` and held no other field; no repository was created or deleted
- **AND** the state holds `github_repository.weft` with the `id` `warp`

### Requirement: Tackler never deletes or re-creates a repository
A repository the token can't see (deleted, renamed outside Tackler, or hidden from the token)
SHALL fail the read with a message that names it and says it can't be seen, and SHALL stay in
the state. Destroying a `github_repository` SHALL send no write: the repository SHALL stay, and
only the state SHALL forget it. A plan made without reading the live objects SHALL send no
request.

#### Scenario: A repository that can't be seen fails the read
- **WHEN** a repository configuration is applied, then `tunnel49/weft` is hidden in the fake GitHub API (it answers not found), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/weft` and says it can't be seen
- **AND** the state still holds `github_repository.weft`, and no write is made

#### Scenario: Planning a repository from the state alone makes no request
- **WHEN** a repository configuration is applied, its `visibility` is then changed to `private`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_repository.weft` in place
- **AND** the fake GitHub API received no request during that plan

#### Scenario: A repository taken out is only forgotten
- **WHEN** a repository configuration is applied, and `github_repository.weft` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, `tunnel49/weft` still exists, and the state no longer holds `github_repository.weft`

### Requirement: A repository is imported as GitHub has it
An import of a `github_repository` by the id `<name>` SHALL take the repository's name and
visibility into the state as GitHub has them, and SHALL write nothing; a configured `template`
is then planned as a change of it. A
repository that can't be seen SHALL fail the import, naming it, with nothing written and no
`github_repository` in the state.

#### Scenario: A repository is imported with no change
- **WHEN** the fake GitHub API holds `tunnel49/weft` as a public repository, and a repository configuration with `template = "loom-template"` and an `import` block taking `weft` into `github_repository.weft` is planned and the plan applied
- **THEN** the plan proposes to import `github_repository.weft` and to update `template` alone
- **AND** the state holds `github_repository.weft` with the `id` `weft`, visibility `public` and `template` `loom-template`, and no write was made

#### Scenario: An import of a repository that can't be seen fails
- **WHEN** a repository configuration with an `import` block taking `weft`, which the fake GitHub API doesn't hold, into `github_repository.weft` is planned
- **THEN** the plan fails with a message that names `tunnel49/weft` and says it can't be seen
- **AND** the state holds no `github_repository`, and no write is made

### Requirement: GitHub's refusals of a repository say what to check
When GitHub refuses a request about a repository because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for a repository
- **WHEN** a repository configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for a repository
- **WHEN** a repository configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49/weft` and holds `Resource not accessible by integration`

## MODIFIED Requirements

### Requirement: The provider is Tackler's own, with the label and repository settings resources
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings` and `github_repository`, and no other
resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers labels and repository settings only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly three resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`; `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`; and `github_repository`, with the attributes `id`, `name`, `visibility` and `template`
- **AND** it holds no data source
