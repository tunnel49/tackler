## ADDED Requirements

### Requirement: An issue field is made as configured
Creating a `github_issue_field` SHALL make a single-select issue field of the `owner` organization
with the configured name, description and options, in their order, visible to everyone who can see the
issue (`visibility` `all`), in one write. A single-select field that already has that name SHALL be
taken over instead: what differs from the configuration is written, in one write, and nothing when
nothing differs. A field of that name and another data type SHALL fail the apply, naming it, with
nothing written. The state's `id` SHALL be GitHub's number of the field.

#### Scenario: A missing issue field is made
- **GIVEN** "an issue field configuration": a label configuration's provider with only `github_issue_field.capture_kind`, with the name `Capture kind`, the description `What was captured` and the options `Signal` (`orange`, `Something seen`), `Idea` (`blue`) and `Chore` (`gray`)
- **AND**, here and in every scenario about issue fields, a fake GitHub API whose `tunnel49` holds the single-select issue field `Priority`, with the options `High` and `Low`, and the issue field `Target date` of the data type `date`; issue 1 of `tunnel49/tackler` has the value `High` in `Priority`
- **WHEN** an issue field configuration is planned and the plan applied
- **THEN** `tunnel49` has a single-select issue field `Capture kind` with the configured description, the visibility `all` and exactly the three configured options, in that order, with their colours and descriptions, and the state holds its number as `id`
- **AND** exactly one write was made

#### Scenario: An issue field that is already there is taken over
- **WHEN** `tunnel49` already has a single-select issue field `Capture kind` that only members can see, with the options `Signal` (`red`) and `Idea` (`blue`), issue 1 has the value `Signal` in it, and an issue field configuration is planned and the plan applied
- **THEN** `tunnel49` has one issue field `Capture kind`, with the configured description, the visibility `all` and the three configured options, and issue 1 has the value `Signal`
- **AND** exactly one write was made, and the state holds the number the field had before as `id`

#### Scenario: An issue field already as configured is taken over without a write
- **WHEN** `tunnel49` already has the issue field `Capture kind` exactly as configured, with the visibility `all`, and an issue field configuration is planned and the plan applied
- **THEN** the apply exits 0, no write was made, and the state holds `github_issue_field.capture_kind`

#### Scenario: An issue field of another data type is not taken over
- **WHEN** an issue field configuration whose `name` is `Target date` is planned and the plan applied
- **THEN** the apply fails with a message that names `Target date` and says it isn't a single-select field
- **AND** no write was made, and the state holds no `github_issue_field`

### Requirement: Issues keep their value when an issue field changes
A new name, description or list of options SHALL change a `github_issue_field` in place, and issues
SHALL keep their values: each write of the options names every option that stays as the option GitHub
already has, which is the one of the same name, ignoring case, or the one the plan shows renamed at
its place in the list. An option SHALL be removed only when the plan showed it removed. Any other
option on GitHub that the write would leave out SHALL fail the apply, naming it, with nothing written.

#### Scenario: Options changed, moved and added keep the issues' values
- **WHEN** an issue field configuration is applied, issue 1 gets the value `Signal`, and the options are changed to `Idea` (`blue`), `Question` (`pink`), `Signal` (`green`, `Seen in use`) and `Chore` (`gray`), in that order, and planned reading the live objects and applied
- **THEN** the plan proposes to update `github_issue_field.capture_kind` in place, changing `options` only
- **AND** exactly one write was made, the field has exactly those four options in that order, and issue 1 has the value `Signal`

#### Scenario: A renamed option of an issue field keeps its issues
- **WHEN** an issue field configuration is applied, issue 1 gets the value `Signal`, `Signal` is renamed `Observation` at the same place, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_issue_field.capture_kind` in place
- **AND** exactly one write was made, and issue 1 has the value `Observation`

#### Scenario: A renamed issue field keeps its issues
- **WHEN** an issue field configuration is applied, issue 1 gets the value `Signal`, the `name` is changed to `Kind of capture`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_issue_field.capture_kind` in place, changing `name` only
- **AND** exactly one write was made, which held the new name and nothing else
- **AND** `tunnel49` has the issue field `Kind of capture` and no `Capture kind`, and issue 1 has the value `Signal` in it

#### Scenario: An option taken out of an issue field is removed as planned
- **WHEN** an issue field configuration is applied, issue 1 gets the value `Signal`, `Idea` is taken out of the options, and it is planned reading the live objects and applied
- **THEN** the field has the options `Signal` and `Chore` only, and issue 1 has the value `Signal`

#### Scenario: An option of an issue field that the plan didn't show is not removed
- **WHEN** `tunnel49` already has a single-select issue field `Capture kind` with the options `Signal` and `Archive`, and an issue field configuration is planned and the plan applied; and again, when an issue field configuration is applied, its `Idea` is recoloured to `green` and planned, and the option `Archive` is added in the fake GitHub API before that plan is applied
- **THEN** each apply fails with a message that names `Archive`
- **AND** neither makes a write, and every issue keeps its value

### Requirement: A rename that could be a removal fails the plan
When a changed list of options both lacks names that the state holds and has names that the state
lacks, the plan SHALL take them as renames only if each new name stands at the place of a missing one
and each missing one has a new name at its place. Otherwise the plan SHALL fail with a message that
names the missing and the new options and says to rename an option at its place, and to add, move or
remove options in a separate change.

#### Scenario: A rename together with a new, a moved or a removed option fails the plan
- **WHEN** an issue field configuration is applied, and planned without reading the live objects with the options, in turn: `Question`, `Observation`, `Idea`, `Chore` (`Signal` renamed, and one added before it); `Idea`, `Chore`, `Observation` (`Signal` renamed and moved); `Observation`, `Idea` (`Signal` renamed, and `Chore` taken out)
- **THEN** each plan fails with a message that names `Signal` and `Observation`, the first one also `Question` and the last one also `Chore`
- **AND** the fake GitHub API received no request during those plans

### Requirement: An issue field is read first and only differences are written
A plan that reads the live objects SHALL compare the field's name, description, visibility, options and
their order with GitHub. A write SHALL hold only those of them that differ, and nothing SHALL be
written when they match. A field deleted on GitHub SHALL be planned to be made again, and one deleted
after the plan SHALL fail an update. When the organization's issue fields can't be read, the plan SHALL
fail and the state SHALL keep the field. A plan from the state alone SHALL make no request.

#### Scenario: A matching issue field is left as it is
- **WHEN** an issue field configuration is applied, then planned again reading the live objects, while the fake GitHub API lists the field's options in another order than that of their `priority`
- **THEN** the plan proposes no change and no write is made

#### Scenario: An issue field changed outside Tackler is set back
- **WHEN** an issue field configuration is applied, and in turn `Idea` is recoloured to `red` and the field is made visible to members only in the fake GitHub API, and the configuration is each time planned reading the live objects and applied
- **THEN** the plan proposes to update `github_issue_field.capture_kind` in place, changing `options` only, then `visibility` only
- **AND** each apply makes exactly one write, which holds only what the plan changes, and the field is as configured again

#### Scenario: An issue field deleted outside Tackler is made again
- **WHEN** an issue field configuration is applied, the field `Capture kind` is deleted in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to create `github_issue_field.capture_kind`, and `tunnel49` has the issue field `Capture kind` again

#### Scenario: An issue field gone since the plan is not changed
- **WHEN** an issue field configuration is applied, its `Idea` is recoloured to `green` and planned, and the field is deleted in the fake GitHub API before that plan is applied
- **THEN** the apply fails with a message that names `Capture kind` and says it can't be found
- **AND** no write was made

#### Scenario: Issue fields that can't be read fail the plan
- **WHEN** an issue field configuration is applied, the fake GitHub API answers 404 with the message `Not Found` to a request for the issue fields of `tunnel49`, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49` and holds `Not Found`, and the state still holds `github_issue_field.capture_kind`

#### Scenario: Planning an issue field from the state alone makes no request
- **WHEN** an issue field configuration is applied, its `Idea` is recoloured to `pink`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_issue_field.capture_kind` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: Issue fields the configuration doesn't hold are left alone
The provider SHALL change only the issue fields in its configuration or its state.

#### Scenario: Other issue fields are left alone
- **WHEN** an issue field configuration is planned and applied, its `Idea` is recoloured to `green`, and it is planned reading the live objects and applied
- **THEN** no write named or changed `Priority` or `Target date`, both are unchanged, and issue 1 still has the value `High` in `Priority`

### Requirement: Taking an issue field out of the configuration changes nothing on GitHub
Destroying a `github_issue_field` SHALL send no write: the field SHALL stay with its options and the
issues' values, and only the state SHALL forget the resource.

#### Scenario: An issue field taken out is only forgotten
- **WHEN** an issue field configuration is applied, issue 1 gets the value `Signal`, and `github_issue_field.capture_kind` is removed from the configuration and it is applied
- **THEN** the apply exits 0, no write was made, `tunnel49` still has the issue field `Capture kind` as it was, issue 1 has the value `Signal`, and the state no longer holds the resource

### Requirement: GitHub's refusals of an issue field say what to check
When GitHub refuses a request about an issue field because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for an issue field
- **WHEN** an issue field configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for an issue field
- **WHEN** an issue field configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

## MODIFIED Requirements

### Requirement: The provider is Tackler's own and offers only the resources listed
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resources `github_label`, `github_repository_settings`, `github_issue_type`, `github_issue_field`,
`github_repository`, `github_project`, `github_project_status_options`, `github_project_field`,
`github_project_view`, `github_project_repository` and `github_repository_ruleset`, and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers only the resources listed
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly these resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_issue_field`, with the attributes `id`, `name`, `description`, `visibility` and `options`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_field`, with the attributes `id`, `project`, `name` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, and `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks`, `require_up_to_date` and `merge_queue`
- **AND** it holds no data source
