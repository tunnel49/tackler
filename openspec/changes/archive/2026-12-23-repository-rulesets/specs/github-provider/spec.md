## ADDED Requirements

### Requirement: The provider is Tackler's own and offers its nine resources only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`,
`github_repository`, `github_project`, `github_project_status_options`,
`github_project_view`, `github_project_repository` and `github_repository_ruleset`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers its nine resources only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly nine resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge` and `issue_creation_policy`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, and `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules` and `required_checks`
- **AND** it holds no data source

### Requirement: A ruleset is imported as GitHub has it
An import of a `github_repository_ruleset` by the id `<repository>/<ruleset ID>`, where the ID is
GitHub's number for the ruleset, SHALL take the ruleset into the state as GitHub has it and SHALL
write nothing by itself. A plan that reads the live objects SHALL propose no change while the
ruleset matches.

#### Scenario: A ruleset is imported with no change
- **GIVEN** "a ruleset configuration": a label configuration's provider with only `github_repository_ruleset.main` (repository `tackler`, name `main`, include `["~DEFAULT_BRANCH"]`, rules `["deletion"]`, required checks `ci` from the App `15368`) and an `import` block taking `tackler/42` into it
- **AND**, here and in every scenario about rulesets unless it says otherwise, a fake GitHub API whose `tunnel49/tackler` holds the ruleset `42` exactly so, with one role on its bypass list
- **WHEN** a ruleset configuration is planned and the plan applied, then planned again reading the live objects
- **THEN** the first plan proposes to import `github_repository_ruleset.main` and no other change, and the second proposes no change
- **AND** the state holds `github_repository_ruleset.main` with the `id` `tackler/42`, and no write was made

### Requirement: A ruleset import that can't find its ruleset fails
An import of a `github_repository_ruleset` SHALL fail, with nothing written and no
`github_repository_ruleset` in the state, when the ruleset doesn't exist (naming its ID and
repository), when it isn't a branch ruleset (naming its target), or when the id is not
`<repository>/<ruleset ID>` with a number for the ID (giving that form, before any request).

#### Scenario: An import of a missing ruleset fails
- **WHEN** a ruleset configuration that imports `tackler/7`, which the fake GitHub API doesn't hold, is planned
- **THEN** the plan fails with a message that names `7` and `tunnel49/tackler`
- **AND** the state holds no `github_repository_ruleset`, and no write is made

#### Scenario: A ruleset import id of the wrong form fails
- **WHEN** a ruleset configuration that imports `42`, and in turn `tackler/main`, is planned
- **THEN** each plan fails with a message that gives the form `<repository>/<ruleset ID>`
- **AND** the fake GitHub API received no request, and the state holds no `github_repository_ruleset`

#### Scenario: A tag ruleset is not imported
- **WHEN** the ruleset `42` has the target `tag` and a ruleset configuration is planned
- **THEN** the plan fails with a message that names the target `tag`
- **AND** the state holds no `github_repository_ruleset`, and no write is made

### Requirement: A ruleset is set to exactly the configured rules
A ruleset that differs from its configuration SHALL be planned as an update in place, which names
every rule and required check it adds or removes, a rule Tackler has no setting for by its type.
Applying it SHALL make one write, to that ruleset by its ID, after which the ruleset holds exactly
the configured name, enforcement, patterns, rules and required checks. Its bypass list and its ID
SHALL stay as they are. When GitHub refuses the write, the apply SHALL fail with GitHub's own
message.

#### Scenario: A ruleset is taken over with only the configured rules
- **WHEN** the ruleset `42` also holds a `pull_request` rule and the required check `audit` from the App `6158538`, and a ruleset configuration is planned and the plan applied
- **THEN** the plan proposes to import and update `github_repository_ruleset.main`, removing the rule `pull_request` and the required check `audit` and changing nothing else
- **AND** exactly one write was made, to the ruleset `42`, which then holds the rule `deletion` and the required check `ci` from `15368` only, with its bypass list unchanged

#### Scenario: A ruleset changed outside Tackler is set back
- **WHEN** a ruleset configuration is applied, the ruleset `42` is disabled, loses its required check and gets another include pattern in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_ruleset.main` in place, changing `enforcement`, `include` and `required_checks` only
- **AND** exactly one write was made, and the ruleset is as it was first

#### Scenario: A refused ruleset change fails with GitHub's message
- **WHEN** the ruleset `42` also holds a `pull_request` rule, and a ruleset configuration is planned and applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that names the ruleset `main` and `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: A ruleset's configuration holds only rules Tackler can write
The `rules` of a `github_repository_ruleset` SHALL be only `deletion` and `update`; any other
SHALL fail the plan before any request, naming it.

#### Scenario: A rule Tackler can't write is refused in the configuration
- **WHEN** a ruleset configuration whose `rules` also hold `pull_request` is planned
- **THEN** the plan fails with a message that names `pull_request`, `deletion` and `update`
- **AND** the fake GitHub API received no request

### Requirement: A repository the token can't see keeps its rulesets in the state
When a ruleset's repository can't be seen with the provider's token, reading the ruleset SHALL
fail with a message that names the repository, and SHALL NOT take the ruleset out of the state.

#### Scenario: A hidden repository fails the ruleset's read
- **WHEN** a ruleset configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds `github_repository_ruleset.main`

### Requirement: A ruleset is created and deleted as configured
A configured ruleset that is not in the state SHALL be created as a branch ruleset with exactly the
configured name, enforcement, patterns, rules and required checks, and no bypass list. One deleted
outside Tackler SHALL be created again. One taken out of the configuration SHALL be deleted, one
already gone without an error. A new `repository` SHALL replace it. Each SHALL make one write per
ruleset and leave the repository's other rulesets as they are.

#### Scenario: A missing ruleset is created
- **WHEN** a ruleset configuration without its `import` block, its name `checks`, is planned and the plan applied
- **THEN** `tunnel49/tackler` holds the ruleset `checks`, active, for branches, with the include pattern, the rule and the required check configured and no bypass list, and the state holds its `id`
- **AND** exactly one write was made, and the ruleset `42` is unchanged

#### Scenario: A ruleset deleted outside Tackler is created again
- **WHEN** a ruleset configuration is applied, the ruleset `42` is deleted in the fake GitHub API, and the configuration without its `import` block is planned reading the live objects
- **THEN** the plan proposes to create `github_repository_ruleset.main` and no other change

#### Scenario: A ruleset taken out of the configuration is deleted
- **WHEN** a ruleset configuration is applied, then planned without the resource and the plan applied; and, in turn, the same with the ruleset `42` deleted in the fake GitHub API after that plan
- **THEN** each plan proposes to delete `github_repository_ruleset.main`, each apply succeeds, and `tunnel49/tackler` no longer holds the ruleset `42`
- **AND** the state holds no `github_repository_ruleset`

## REMOVED Requirements

### Requirement: The provider is Tackler's own and offers its eight resources only
**Reason**: Replaced by "The provider is Tackler's own and offers its nine resources only".
**Migration**: None; the installation scenario carries over unchanged.
