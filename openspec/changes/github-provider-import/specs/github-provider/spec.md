## ADDED Requirements

### Requirement: A label is imported as GitHub has it
An import of a `github_label` by the id `<repository>/<name>` SHALL take the label into the
state with the colour and description GitHub holds for it, and SHALL write nothing. A plan
that imports it SHALL then propose only the differences between that label and the
configuration.

#### Scenario: A label is imported with no change
- **WHEN** a label configuration whose `github_label.smoke` is `bug` with colour `d73a4a` and no description, with an `import` block taking `tackler/bug` into it, is planned and the plan applied
- **THEN** the plan proposes to import `github_label.smoke` and no other change
- **AND** the state holds `github_label.smoke` with the `id` `tackler/bug`, colour `d73a4a` and description `""`, and no write was made

#### Scenario: An imported label that differs is updated in place
- **WHEN** the same configuration with colour `0e8a16` is planned and the plan applied
- **THEN** the plan proposes to import `github_label.smoke` and update it in place, changing `color` only
- **AND** exactly one write was made, to `bug`, holding the colour `0e8a16` and no other attribute

### Requirement: A label import that can't find its label fails
An import of a `github_label` SHALL fail, with nothing written and no `github_label` in the
state, when the label doesn't exist (naming the label and its repository), when its repository
can't be seen (naming the repository), or when the id is not `<repository>/<name>` (giving that
form, before any request).

#### Scenario: An import of a missing label fails
- **WHEN** a label configuration with an `import` block taking `tackler/nothing`, which the fake GitHub API doesn't hold, into `github_label.smoke` is planned
- **THEN** the plan fails with a message that names `nothing` and `tunnel49/tackler`
- **AND** the state holds no `github_label`, and no write is made

#### Scenario: An import from a hidden repository fails
- **WHEN** `tunnel49/tackler` is hidden in the fake GitHub API, and a label configuration with an `import` block taking `tackler/bug` into `github_label.smoke` is planned
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state holds no `github_label`, and no write is made

#### Scenario: An import id without a repository fails
- **WHEN** a label configuration with an `import` block taking `bug` into `github_label.smoke` is planned
- **THEN** the plan fails with a message that gives the form `<repository>/<name>`
- **AND** the fake GitHub API received no request, and the state holds no `github_label`

### Requirement: Repository settings are imported as GitHub has them
An import of a `github_repository_settings` by the id `<repository>` SHALL take the
repository's settings into the state as GitHub shows them, and SHALL write nothing. When
GitHub doesn't show a setting to the token, the import SHALL fail with a message that names the
setting and the repository, and nothing SHALL be written or kept in the state: Tackler records
only settings it has read. A repository that can't be seen SHALL fail the import, naming it.

#### Scenario: Repository settings are imported with no change
- **WHEN** `tunnel49/tackler` has `delete_branch_on_merge` on in the fake GitHub API, and a settings configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned and the plan applied
- **THEN** the plan proposes to import `github_repository_settings.tackler` and no other change
- **AND** the state holds `github_repository_settings.tackler` with the `id` `tackler` and `delete_branch_on_merge` on, and no write was made

#### Scenario: A setting GitHub doesn't show fails the import
- **WHEN** the fake GitHub API answers `tunnel49/tackler` without `delete_branch_on_merge`, and a settings configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned
- **THEN** the plan fails with a message that names `delete_branch_on_merge` and `tunnel49/tackler`
- **AND** the state holds no `github_repository_settings`, and no write is made

## REMOVED Requirements

### Requirement: The provider adopts nothing
**Reason**: Tackler takes over existing GitHub objects through the sealed import flow (spec
`stage-import`), which needs the provider to import them.
**Migration**: None. No stage imports a GitHub object today; one that does so goes through a
committed description and an approved Apply, as `stage-import` requires.
