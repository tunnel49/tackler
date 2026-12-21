## ADDED Requirements

### Requirement: The provider is Tackler's own, with the label, repository settings and ruleset resources
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings` and `github_repository_ruleset` and
no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers labels, repository settings and rulesets only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly three resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`; `github_repository_settings`, with the attributes `id`, `repository` and `delete_branch_on_merge`; and `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `target`, `enforcement`, `include`, `exclude`, `deletion`, `non_fast_forward`, `required_linear_history` and `update`
- **AND** it holds no data source

### Requirement: A ruleset is imported as GitHub has it
An import of a `github_repository_ruleset` by the id `<repository>/<ruleset ID>`, where the ID
is GitHub's number for the ruleset, SHALL take the ruleset into the state as GitHub has it,
and SHALL write nothing; a later plan SHALL propose no change while it matches.
("A ruleset configuration": the label configuration's provider with only
`github_repository_ruleset.main`: `tackler`, `main`, `branch`, `active`,
include `["~DEFAULT_BRANCH"]`, `deletion` and `non_fast_forward` on.)

#### Scenario: A ruleset is imported with no change
- **WHEN** `tunnel49/tackler` holds the ruleset `main` with ID `42` in the fake GitHub API, exactly as a ruleset configuration describes it, and that configuration with an `import` block taking `tackler/42` into `github_repository_ruleset.main` is planned and the plan applied, then planned again reading the live objects
- **THEN** the first plan proposes to import `github_repository_ruleset.main` and no other change, and the second proposes no change
- **AND** the state holds `github_repository_ruleset.main` with the `id` `tackler/42`, and no write was made

### Requirement: A ruleset import that can't find its ruleset fails
An import of a `github_repository_ruleset` SHALL fail, with nothing written and no
`github_repository_ruleset` in the state, when the ruleset doesn't exist (naming its ID and
repository), or when the id is not `<repository>/<ruleset ID>` with a number for the ID
(giving that form, before any request).

#### Scenario: An import of a missing ruleset fails
- **WHEN** a ruleset configuration with an `import` block taking `tackler/7`, which the fake GitHub API doesn't hold, into `github_repository_ruleset.main` is planned
- **THEN** the plan fails with a message that names `7` and `tunnel49/tackler`
- **AND** the state holds no `github_repository_ruleset`, and no write is made

#### Scenario: A ruleset import id of the wrong form fails
- **WHEN** a ruleset configuration with an `import` block taking `42`, and in turn `tackler/main`, into `github_repository_ruleset.main` is planned
- **THEN** each plan fails with a message that gives the form `<repository>/<ruleset ID>`
- **AND** the fake GitHub API received no request, and the state holds no `github_repository_ruleset`

### Requirement: A ruleset with a rule Tackler doesn't manage is refused
The resource SHALL manage only the rules `deletion`, `non_fast_forward`,
`required_linear_history` and `update`. When the live ruleset holds any other rule, importing
or reading it SHALL fail with a message that names that rule's type and the ruleset, and
nothing SHALL be written.

#### Scenario: An import of a ruleset with a rule Tackler doesn't manage fails
- **WHEN** `tunnel49/tackler` holds the ruleset `main` with ID `42` and a `required_status_checks` rule in the fake GitHub API, and a ruleset configuration with an `import` block taking `tackler/42` into `github_repository_ruleset.main` is planned
- **THEN** the plan fails with a message that names `required_status_checks` and the ruleset `main`
- **AND** the state holds no `github_repository_ruleset`, and no write is made

### Requirement: A repository the token can't see keeps its rulesets in the state
When a ruleset's repository can't be seen with the provider's token, reading the ruleset SHALL
fail with a message that names the repository, and SHALL NOT take the ruleset out of the state.

#### Scenario: A hidden repository fails the ruleset's read
- **WHEN** a ruleset is imported as in "A ruleset is imported with no change", then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds `github_repository_ruleset.main`

### Requirement: The provider doesn't change a ruleset yet
A plan that would create, update or delete a `github_repository_ruleset` SHALL fail with a
message that names the ruleset and says the provider doesn't change rulesets yet, before any
write. Only an import and no change are planned.

#### Scenario: A planned change to a ruleset is refused
- **WHEN** a ruleset is imported as in "A ruleset is imported with no change", and the configuration's enforcement is then set to `evaluate` and planned; and, in turn, a ruleset configuration with no `import` block is planned
- **THEN** each plan fails with a message that names `github_repository_ruleset.main` and says rulesets aren't changed yet
- **AND** no write is made, and the ruleset in the fake GitHub API is unchanged

## REMOVED Requirements

### Requirement: The provider is Tackler's own, with the label and repository settings resources
**Reason**: Replaced by "The provider is Tackler's own, with the label, repository settings and
ruleset resources", which offers a third resource type. A MODIFIED block can't rename its
scenario "The provider offers labels and repository settings only", which would no longer hold.
**Migration**: None; the installation scenario carries over unchanged.
