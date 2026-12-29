# github-provider Specification

## Purpose

Tackler's own OpenTofu provider for GitHub, the only thing that talks to GitHub for Tackler's
stages: how OpenTofu installs it, and what its `github_label`, `github_repository_settings`,
`github_issue_type`, `github_repository`, `github_project`, `github_project_status_options`,
`github_project_view`, `github_project_repository` and `github_repository_ruleset` resources read and write on the GitHub API.

Conventions used in the scenarios below. "A label configuration" is an OpenTofu configuration
that requires the provider as `tunnel49.local/tackler/github`, configures it once with
`owner = "tunnel49"` and `token` from an ephemeral variable, and declares the resource
`github_label.smoke` with `repository = "tackler"`, `name = "tackler:smoke"`,
`color = "0e8a16"` and `description = "Proves the path"`. OpenTofu runs it with the provider
built from this repository and installed from a local directory, against the fake GitHub API,
in which repository `tunnel49/tackler` exists and also holds the labels `bug` (`d73a4a`) and
`loom:working` (`fbca04`), and issue 1 of `tunnel49/tackler` carries `bug`. "Applied" means a
plan of it was applied, so the state holds `github_label.smoke`. A "write" is a request to the
fake GitHub API other than `GET` or a GraphQL query. The token is `read-token` for plans and `write-token` for
applies unless a scenario says otherwise. How the provider is built and found, and which
requests it sends, are in design.md; the scenarios state only what results.

## Requirements

### Requirement: A missing label is created as configured
Applying a plan that creates a label SHALL create it in its repository with exactly the
configured name, colour and description, and nothing else about it. A label SHALL carry no mark
of Tackler: the state is the record of what Tackler manages.

#### Scenario: A missing label is created
- **WHEN** a label configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` holds `tackler:smoke` with colour `0e8a16` and description `Proves the path`
- **AND** exactly one write was made, which created that label

#### Scenario: A label carries no mark of Tackler
- **WHEN** a label configuration is applied
- **THEN** the label's name, colour and description in the fake GitHub API are exactly those configured, and the request that created it held no other field

### Requirement: A label is read first and only differences are written
A plan that reads the live objects SHALL compare each managed label with GitHub, and applying it
SHALL write only the attributes that differ, one label per request. Nothing SHALL be written
when the label already matches. No request SHALL use `PUT` or address a repository's whole set
of labels other than to create one label, except the two `PUT`s to the GitHub API that
`object-writes` allows: one ruleset by its ID, and one repository's topics.

#### Scenario: A matching label is left as it is
- **WHEN** a label configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A label changed outside Tackler is set back
- **WHEN** a label configuration is applied, `tackler:smoke` is recoloured to `ff0000` in the fake GitHub API, and the label configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_label.smoke` in place, changing `color` only
- **AND** exactly one write was made, to `tackler:smoke` only, holding the colour `0e8a16` and no other attribute, and the label's colour is `0e8a16` again

#### Scenario: A label deleted outside Tackler is created again
- **WHEN** a label configuration is applied, `tackler:smoke` is deleted in the fake GitHub API, and the label configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_label.smoke`

#### Scenario: No write replaces a whole object
- **WHEN** any scenario of this spec runs
- **THEN** the fake GitHub API receives no `PUT` request during it but to one ruleset by its ID or to one repository's topics, and no write that names more than one label

### Requirement: A plan from the state alone calls GitHub not at all
A plan made without reading the live objects SHALL send no request to GitHub, whatever token the
provider is given, so a stage can be planned with the placeholder token `none`. An empty token
SHALL stop the provider before any request.

#### Scenario: Planning from the state alone makes no request
- **WHEN** a label configuration is applied, its colour is then changed to `1d76db` and a second resource `github_label.other` named `tackler:other` is added, and the configuration is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_label.smoke` and create `github_label.other`
- **AND** the fake GitHub API received no request during that plan

#### Scenario: An empty token stops before any request
- **WHEN** a label configuration is planned reading the live objects with an empty token
- **THEN** the plan fails with a message that says the token is empty
- **AND** the fake GitHub API received no request

### Requirement: The token is given at apply and never kept
The provider's token SHALL be given anew when a saved plan is applied, and every write SHALL
carry the token given at apply. No token SHALL be kept in a saved plan or in the state.

#### Scenario: A saved plan is applied with the apply's token
- **WHEN** a label configuration is planned with `read-token` and saved, and the saved plan is applied with `write-token`
- **THEN** the label was created, and every write carried `write-token`
- **AND** neither `read-token` nor `write-token` appears in the saved plan's file or in the state

### Requirement: A label is renamed in place
A new name for a managed label SHALL rename it in place, so the issues that carry it keep it.
Only a new repository SHALL replace a label: GitHub can't move a label between repositories.

#### Scenario: A new name renames the label in place
- **WHEN** a label configuration is applied, issue 1 is given `tackler:smoke` in the fake GitHub API, and the configuration's `name` is changed to `tackler:proof` and planned reading the live objects and applied
- **THEN** the plan proposes to update `github_label.smoke` in place, not to replace it
- **AND** exactly one write was made, which renamed `tackler:smoke` to `tackler:proof` and held no other attribute; no label was deleted or created
- **AND** issue 1 carries `tackler:proof`, and the repository has no label `tackler:smoke`

#### Scenario: A new repository replaces the label
- **WHEN** a label configuration is applied, its `repository` is changed to `loom` (which exists in the fake GitHub API) and planned reading the live objects and applied
- **THEN** the plan proposes to replace `github_label.smoke`, naming `repository` as forcing it
- **AND** `tackler:smoke` was deleted from `tunnel49/tackler` and created in `tunnel49/loom`

### Requirement: Labels the configuration doesn't hold are left alone
The provider SHALL read, change and delete only labels in its configuration or its state. A
label SHALL be deleted only when it is in the state and has been taken out of the
configuration.

#### Scenario: Other labels are left alone
- **WHEN** a label configuration is planned reading the live objects and applied, then planned again reading the live objects
- **THEN** no request named `bug` or `loom:working`, both are unchanged, and issue 1 still carries `bug`

#### Scenario: A label taken out of the configuration is deleted
- **WHEN** a label configuration is applied, and `github_label.smoke` is removed from it and the configuration applied
- **THEN** exactly one write was made, which deleted `tackler:smoke`
- **AND** `bug` and `loom:working` are unchanged

#### Scenario: A label already gone is deleted without error
- **WHEN** a label configuration is applied, `tackler:smoke` is deleted in the fake GitHub API, and `github_label.smoke` is removed from the configuration and applied without reading the live objects
- **THEN** the apply exits 0 and the state no longer holds `github_label.smoke`

### Requirement: A repository the token can't see keeps its labels in the state
When a label's repository can't be seen with the provider's token, reading the label SHALL fail
with a message that names the repository, and SHALL NOT take the label out of the state.

#### Scenario: A hidden repository fails the read
- **WHEN** a label configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds `github_label.smoke`

### Requirement: GitHub's refusals say what to check
When GitHub refuses a request because the token is not accepted or lacks a permission, the
provider SHALL fail with a message that says which of the two it was.

#### Scenario: A refused token
- **WHEN** a label configuration is planned reading the live objects and the fake GitHub API answers 401
- **THEN** the plan fails with a message that says the token was refused

#### Scenario: A missing permission
- **WHEN** a label configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes
- **THEN** the apply fails with a message that says a permission was refused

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
GitHub doesn't show `delete_branch_on_merge` to the token, the import SHALL fail with a message
that names it and the repository, and nothing SHALL be written or kept in the state. A
repository that can't be seen SHALL fail the import, naming it. The import SHALL NOT record a `pull_request_creation_policy`.

#### Scenario: Repository settings are imported with no change
- **WHEN** `tunnel49/tackler` has `delete_branch_on_merge` on in the fake GitHub API, and a settings configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned and the plan applied
- **THEN** the plan proposes to import `github_repository_settings.tackler` and no other change
- **AND** the state holds `github_repository_settings.tackler` with the `id` `tackler` and `delete_branch_on_merge` on, and no write was made

#### Scenario: A setting GitHub doesn't show fails the import
- **WHEN** the fake GitHub API answers `tunnel49/tackler` without `delete_branch_on_merge`, and a settings configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned
- **THEN** the plan fails with a message that names `delete_branch_on_merge` and `tunnel49/tackler`
- **AND** the state holds no `github_repository_settings`, and no write is made

#### Scenario: An imported repository's policy is set by the apply
- **WHEN** `tunnel49/tackler` has `delete_branch_on_merge` on and the policy `all` in the fake GitHub API, and a policy configuration with an `import` block taking `tackler` into `github_repository_settings.tackler` is planned and the plan applied
- **THEN** the plan proposes to import `github_repository_settings.tackler` and update it in place, changing `pull_request_creation_policy` only
- **AND** exactly one write was made, holding `pull_request_creation_policy` and no other field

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
visibility.

#### Scenario: A matching repository is left as it is
- **WHEN** a repository configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A visibility changed outside Tackler is set back
- **WHEN** a repository configuration is applied, `tunnel49/weft` is made private in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository.weft` in place, changing `visibility` only
- **AND** exactly one write was made, to `tunnel49/weft`, holding the visibility `public` and no other field, and the repository is public again

### Requirement: A template matters only at creation
Changing `template` after creation, or setting it on an imported repository, SHALL be planned
as an update in place of `template` alone, and applying it SHALL write nothing to GitHub: the
state records the template the configuration names.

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

### Requirement: Items keep their Status when options change
GitHub changes a field's options only as a whole list. Each write SHALL name every option that
stays as the option GitHub already has, so its items keep it: the option of the same name, ignoring
case, or the one the plan shows renamed at its place in the list. An option SHALL be removed only
when the plan showed it removed; any other option on GitHub that the configuration lacks SHALL fail
the apply, naming it, with nothing written.

#### Scenario: An option the plan didn't show is not removed
- **WHEN** a Status configuration without `Done` is planned and the plan applied with nothing imported; and again, when a Status configuration is applied, its `Todo` is recoloured to `pink` and planned, and the option `Blocked` is added in the fake GitHub API before that plan is applied
- **THEN** each apply fails with a message that names the option (`Done`, then `Blocked`)
- **AND** neither makes a write, and every item keeps its Status

#### Scenario: A renamed option keeps its items
- **WHEN** a Status configuration is applied, its `In progress` is renamed `Doing` at the same place, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_status_options.weave` in place
- **AND** exactly one write was made, and item 1 has the Status `Doing`

#### Scenario: An option taken out is removed as planned
- **WHEN** a Status configuration is applied, `Backlog` is taken out of it, and it is planned reading the live objects and applied
- **THEN** the Status field has `Todo`, `In progress` and `Done` only
- **AND** item 1 has the Status `In progress` and item 2 `Done`

### Requirement: Status options are read first and written only when they differ
A plan that reads the live objects SHALL compare the options and their order with GitHub. Nothing
SHALL be written when they match. A plan from the state alone SHALL make no request.

#### Scenario: Matching Status options are left as they are
- **WHEN** a Status configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: An option changed outside Tackler is set back
- **WHEN** a Status configuration is applied, `Todo` is recoloured to `red` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_status_options.weave` in place, changing `options` only
- **AND** exactly one write was made, `Todo` is `blue` again, and every item keeps its Status

#### Scenario: Planning Status options from the state alone makes no request
- **WHEN** a Status configuration is applied, its `Todo` is recoloured to `pink`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project_status_options.weave` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: Taking Status options out of the configuration changes nothing on GitHub
Destroying a `github_project_status_options` SHALL send no write: the Status field SHALL keep its
options, and only the state SHALL forget the resource.

#### Scenario: Status options taken out are only forgotten
- **WHEN** a Status configuration is applied, and `github_project_status_options.weave` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, the Status field still has the four options, and the state no longer holds the resource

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

### Requirement: GitHub's refusals of Status options say what to check
When GitHub refuses a request about Status options because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for Status options
- **WHEN** a Status configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for Status options
- **WHEN** a Status configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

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
the state as GitHub shows it, its `id` the import id, and SHALL write nothing. A project or view
that can't be seen SHALL fail the import, naming it. An import id of another form SHALL fail
before any request, saying the form it must have.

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

### Requirement: A repository is linked to a project as configured
When a configured `github_project_repository` is not in the state, applying SHALL link the
`owner`'s repository `repository` to its existing project `project`, and SHALL write nothing when
it is already linked. It SHALL link nothing, and say why, when the project or the repository can't
be seen.

#### Scenario: Missing links are made
- **GIVEN** "a link configuration": a label configuration's provider with only `github_project_repository.tackler` (project `2`, repository `tackler`) and `github_project_repository.loom` (project `2`, repository `loom`)
- **AND**, here and in every scenario about links, a fake GitHub API whose `tunnel49` holds project 2 and the repositories `tackler`, `loom` and `temple`, with only `temple` linked to project 2
- **WHEN** a link configuration is planned and the plan applied
- **THEN** `tackler`, `loom` and `temple` are linked to project 2, and the state holds each configured repository's node ID as `id`
- **AND** exactly two writes were made, one for each link

#### Scenario: A repository already linked is taken as it is
- **WHEN** a link configuration with only `github_project_repository.tackler` is planned and the plan applied, and `tackler` is already linked to project 2
- **THEN** the apply exits 0, no write was made, and the state holds `github_project_repository.tackler`

#### Scenario: A missing project gets no link
- **WHEN** a link configuration with only `github_project_repository.tackler` and `project` `9`, which the fake GitHub API's `tunnel49` doesn't hold, is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's own message
- **AND** no write was made, and the state holds no `github_project_repository`

#### Scenario: A missing repository is not linked
- **WHEN** a link configuration with only `github_project_repository.tackler`, its `repository` `nowhere`, is planned and the plan applied
- **THEN** the apply fails with a message that names `tunnel49/nowhere` and says it can't be seen
- **AND** no write was made, and the state holds no `github_project_repository`

### Requirement: A project's link is read first and made only when missing
A plan that reads the live objects SHALL look for each link on GitHub, however many repositories
the project is linked to, and nothing SHALL be written when it is there. A link removed outside
Tackler SHALL be made again. A new `project` or `repository` SHALL unlink the old repository and
link the new one. A plan from the state alone SHALL make no request.

#### Scenario: Matching links are left as they are
- **WHEN** a link configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A link beyond GitHub's first page is found
- **WHEN** project 2 is linked to 100 other repositories, which GitHub lists first and answers at most 100 at a time, a link configuration with only `github_project_repository.tackler` is applied and it is planned again reading the live objects
- **THEN** the plan proposes no change

#### Scenario: A link removed outside Tackler is made again
- **WHEN** a link configuration is applied, `tackler` is unlinked from project 2 in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_project_repository.tackler` and no other change

#### Scenario: Another repository replaces the link
- **WHEN** a link configuration with only `github_project_repository.tackler` is applied, its `repository` is changed to `loom`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to replace `github_project_repository.tackler`, forced by `repository` only
- **AND** `loom` and `temple` are linked to project 2, and `tackler` is not

#### Scenario: Planning links from the state alone makes no request
- **WHEN** a link configuration is applied, `github_project_repository.loom` is removed from it, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to delete `github_project_repository.loom` and no other change
- **AND** the fake GitHub API received no request during that plan

### Requirement: Links the configuration doesn't hold are left alone
A repository SHALL be unlinked only when its link is in the state and has been taken out of the
configuration or is replaced. When a link's project or repository can't be seen, reading the link
SHALL fail, naming what can't be seen, and SHALL NOT take the link out of the state.

#### Scenario: A link taken out of the configuration is removed
- **WHEN** a link configuration is applied, and `github_project_repository.tackler` is removed from it and the configuration applied
- **THEN** exactly one write was made, which unlinked `tackler` from project 2
- **AND** `loom` and `temple` are still linked to it

#### Scenario: A link already gone is removed without error
- **WHEN** a link configuration is applied, `tackler` is unlinked from project 2 in the fake GitHub API, and `github_project_repository.tackler` is removed from the configuration and applied without reading the live objects
- **THEN** the apply exits 0, no write was made, and the state no longer holds `github_project_repository.tackler`

#### Scenario: A project that can't be seen keeps its links in the state
- **WHEN** a link configuration is applied, then project 2 can no longer be seen in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names project `2` and `tunnel49` and holds the fake GitHub API's own message
- **AND** the state still holds both links

#### Scenario: A hidden repository keeps its link in the state
- **WHEN** a link configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found, and is left out of project 2's repositories), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds both links

### Requirement: A project's link is imported by project and repository
An import of a `github_project_repository` by `<project number>/<repository>` SHALL take the link
into the state, and SHALL write nothing. A project or repository that can't be seen, or a
repository that isn't linked to the project, SHALL fail the import, naming it. An import id of
another form SHALL fail before any request, saying the form it must have.

#### Scenario: A link is imported with no change
- **WHEN** `tackler` is linked to project 2, and a link configuration with only `github_project_repository.tackler` and an `import` block taking `2/tackler` into it is planned and the plan applied
- **THEN** the plan proposes to import `github_project_repository.tackler` and no other change
- **AND** the state holds the repository's node ID as `id`, project `2` and repository `tackler`, and no write was made

#### Scenario: An import of a missing link fails
- **WHEN** a link configuration with only `github_project_repository.tackler` and an `import` block taking `2/tackler` into it is planned, and `tackler` is not linked to project 2
- **THEN** the plan fails with a message that names `tunnel49/tackler` and project `2`, and no write is made

#### Scenario: A link import id of another form fails
- **WHEN** a link configuration with an `import` block taking `tackler`, and in turn `2/`, `Weave/tackler` and `2/tunnel49/tackler`, into `github_project_repository.tackler` is planned
- **THEN** each plan fails with a message that says the import id must be the project's number and the repository's name
- **AND** the fake GitHub API received no request

### Requirement: GitHub's refusals of a project's links say what to check
When GitHub refuses a request about a link because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for a link
- **WHEN** a link configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for a link
- **WHEN** a link configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

### Requirement: Who may open pull requests is set where configured
Where a `github_repository_settings` sets `pull_request_creation_policy` (`all` or
`collaborators_only`), applying SHALL set it on the repository. A change of it outside Tackler
SHALL be planned as an update in place and written back with nothing else. ("A policy
configuration": a settings configuration that also sets it to `collaborators_only`; on the fake
it is `all`.)

#### Scenario: The policy is set with the other settings
- **WHEN** a policy configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` takes pull requests from collaborators only and has `delete_branch_on_merge` on
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and `pull_request_creation_policy` and no other field

#### Scenario: A policy changed outside Tackler is set back
- **WHEN** a policy configuration is applied, the policy is set to `all` on `tunnel49/tackler` in the fake GitHub API, and the policy configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `pull_request_creation_policy` only
- **AND** exactly one write was made, holding `pull_request_creation_policy` and no other field, and the policy is `collaborators_only` again

### Requirement: A policy Tackler hasn't set is planned without reading it
Settings recorded without a policy SHALL plan to set a configured one, whether or not the plan
reads the live objects, also when GitHub has that value already.

#### Scenario: A policy added to recorded settings plans alike with and without GitHub
- **WHEN** a settings configuration is applied, the policy is set to `collaborators_only` on `tunnel49/tackler` in the fake GitHub API, and a policy configuration is planned once from the state alone and once reading the live objects, and the second plan applied
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing `pull_request_creation_policy` only, to `collaborators_only`
- **AND** planning the policy configuration again reading the live objects proposes no change

### Requirement: A policy that isn't configured is left as it is
Where the configuration sets no `pull_request_creation_policy`, or no longer sets one, the
repository SHALL keep the policy it has, and no change of it SHALL be planned or written.

#### Scenario: A policy that isn't configured is left alone
- **WHEN** a settings configuration is applied, the policy is set to `collaborators_only` on `tunnel49/tackler` in the fake GitHub API, and the settings configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: A policy taken out of the configuration stays on GitHub
- **WHEN** a policy configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still takes pull requests from collaborators only

### Requirement: Merge commits' title and message are set where configured
Where a `github_repository_settings` sets the title or message of squash or merge commits,
applying SHALL set them on the repository. A change outside Tackler SHALL be written back, a
message always together with its title. ("A merge commit configuration": a settings
configuration that also sets `squash_merge_commit_title` and `merge_commit_title` to `PR_TITLE`,
and both messages to `PR_BODY`; on the fake they are GitHub's defaults.)

#### Scenario: Merge commit settings are set with the other settings
- **WHEN** a merge commit configuration is planned and the plan applied
- **THEN** squash and merge commits on `tunnel49/tackler` take `PR_TITLE` and `PR_BODY`
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and the four merge commit settings and no other field

#### Scenario: A message changed outside Tackler is set back with its title
- **WHEN** a merge commit configuration is applied, `squash_merge_commit_message` is set to `COMMIT_MESSAGES` on `tunnel49/tackler` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `squash_merge_commit_message` only
- **AND** exactly one write was made, holding `squash_merge_commit_title` and `squash_merge_commit_message` and no other field, and the message is `PR_BODY` again

### Requirement: Merge commit settings Tackler doesn't manage are left as they are
A merge commit setting that isn't configured, or no longer configured, SHALL stay as it is on
GitHub. One the state doesn't record SHALL be planned without reading it, and one GitHub doesn't
show to the token SHALL keep its recorded value.

#### Scenario: Merge commit settings added to recorded settings plan alike with and without GitHub
- **WHEN** a settings configuration is applied, the four settings are set to `PR_TITLE` and `PR_BODY` on `tunnel49/tackler` in the fake GitHub API, and a merge commit configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing the four merge commit settings only

#### Scenario: Merge commit settings GitHub doesn't show are kept as recorded
- **WHEN** a merge commit configuration is applied, the fake GitHub API then answers `tunnel49/tackler` without its merge settings, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: Merge commit settings taken out of the configuration stay on GitHub
- **WHEN** a merge commit configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and squash and merge commits on `tunnel49/tackler` still take `PR_TITLE` and `PR_BODY`

### Requirement: The wiki, merge methods and auto-merge are set where configured
Where a `github_repository_settings` turns the wiki, a merge method or auto-merge on or off,
applying SHALL set it on the repository, and a change outside Tackler SHALL be written back with
nothing else. ("An on/off configuration": a settings configuration that also sets `has_wiki` and
`allow_rebase_merge` to `false`, and `allow_squash_merge`, `allow_merge_commit` and
`allow_auto_merge` to `true`; on the fake all but auto-merge are on.)

#### Scenario: On/off settings are set with the other settings
- **WHEN** an on/off configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` has no wiki, takes squash and merge commits but no rebase merges, and allows auto-merge
- **AND** exactly one write was made, to `tunnel49/tackler`, holding `delete_branch_on_merge` and the five on/off settings and no other field

#### Scenario: A wiki turned on outside Tackler is turned off again
- **WHEN** an on/off configuration is applied, the wiki is turned on for `tunnel49/tackler` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `has_wiki` only
- **AND** exactly one write was made, holding `has_wiki` and no other field, and the wiki is off again

### Requirement: On/off settings Tackler doesn't manage are left as they are
An on/off setting that isn't configured, or no longer configured, SHALL stay as it is on GitHub.
One the state doesn't record SHALL be planned without reading it, and one GitHub doesn't show to
the token SHALL keep its recorded value.

#### Scenario: On/off settings added to recorded settings plan alike with and without GitHub
- **WHEN** a settings configuration is applied, the five settings are set to the on/off configuration's values on `tunnel49/tackler` in the fake GitHub API, and an on/off configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing the five on/off settings only

#### Scenario: Merge methods GitHub doesn't show are kept as recorded
- **WHEN** an on/off configuration is applied, the fake GitHub API then answers `tunnel49/tackler` without its merge settings, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: On/off settings taken out of the configuration stay on GitHub
- **WHEN** an on/off configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still has the on/off configuration's settings

### Requirement: Who may open issues is set where configured
Where a `github_repository_settings` sets `issue_creation_policy` (`all` or
`collaborators_only`), applying SHALL set it on the repository, and a change outside Tackler SHALL
be written back with nothing else. A refusal SHALL fail with GitHub's message. ("An issue policy
configuration": a settings configuration that also sets it to `collaborators_only`; on the fake it
is `all`.)

#### Scenario: The issue policy is set with the other settings
- **WHEN** an issue policy configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` takes issues from collaborators only and has `delete_branch_on_merge` on
- **AND** exactly two writes were made: one holding `delete_branch_on_merge` and one holding the issue policy, each with no other setting

#### Scenario: An issue policy changed outside Tackler is set back
- **WHEN** an issue policy configuration is applied, the issue policy is set to `all` on `tunnel49/tackler` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `issue_creation_policy` only
- **AND** exactly one write was made, holding the issue policy and no other setting, and it is `collaborators_only` again

#### Scenario: A refused issue policy fails with GitHub's message
- **WHEN** a settings configuration is applied, and an issue policy configuration is applied in its place while the fake GitHub API refuses writes with `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: An issue policy Tackler doesn't manage is left as it is
An `issue_creation_policy` that isn't configured, or no longer configured, SHALL stay as it is on
GitHub. One the state doesn't record SHALL be planned without reading it, and one GitHub doesn't
show to the token SHALL keep its recorded value.

#### Scenario: An issue policy added to recorded settings plans alike with and without GitHub
- **WHEN** a settings configuration is applied, the issue policy is set to `collaborators_only` on `tunnel49/tackler` in the fake GitHub API, and an issue policy configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing `issue_creation_policy` only

#### Scenario: An issue policy GitHub doesn't show is kept as recorded
- **WHEN** an issue policy configuration is applied, the fake GitHub API then answers without the issue policy of `tunnel49/tackler`, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: An issue policy taken out of the configuration stays on GitHub
- **WHEN** an issue policy configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still takes issues from collaborators only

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

### Requirement: A ruleset requires an up-to-date branch only where configured
A ruleset's required checks SHALL count only on a branch that is up to date with the one it merges
into where `require_up_to_date` is `true`, and on any branch otherwise. The setting turned on
outside Tackler SHALL show in a plan and be set back.

#### Scenario: A ruleset requires an up-to-date branch where configured
- **WHEN** a ruleset configuration is applied, then planned and applied with `require_up_to_date = true`, then again without it, and then once more after the setting is turned on in the fake GitHub API
- **THEN** each of these plans proposes to update `github_repository_ruleset.main` in place, changing `require_up_to_date` only, and each apply makes exactly one write
- **AND** the ruleset `42` then requires an up-to-date branch after the first of them and not after the others, nothing else in it changed, and a plan after each proposes no change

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

### Requirement: A repository's topics are set where configured
Where a `github_repository_settings` sets `topics`, applying SHALL give the repository exactly
those topics, and a change outside Tackler SHALL be written back with nothing else. The order
SHALL not matter. A refusal SHALL fail with GitHub's message. ("A topics configuration": a
settings configuration that also sets `topics` to `loom` and `factory`; on the fake
`tunnel49/tackler` has the topic `old`.)

#### Scenario: The topics are set with the other settings
- **WHEN** a topics configuration is planned and the plan applied
- **THEN** `tunnel49/tackler` has exactly the topics `loom` and `factory` and has `delete_branch_on_merge` on
- **AND** exactly two writes were made: one holding `delete_branch_on_merge` only and one holding the topics only

#### Scenario: A topic added outside Tackler is taken off
- **WHEN** a topics configuration is applied, `tunnel49/tackler` is given the topics `loom`, `factory` and `extra` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_settings.tackler` in place, changing `topics` only
- **AND** exactly one write was made, holding the topics only, and they are `loom` and `factory` again

#### Scenario: Topics in another order are no change
- **WHEN** a topics configuration is applied, the fake GitHub API then answers with the same topics in the opposite order, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: Configured without topics, a repository has none
- **WHEN** a topics configuration is applied, and then one whose `topics` is empty is applied in its place
- **THEN** `tunnel49/tackler` has no topic

#### Scenario: Refused topics fail with GitHub's message
- **WHEN** a settings configuration is applied, and a topics configuration is applied in its place while the fake GitHub API refuses writes with `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: Topics Tackler doesn't manage are left as they are
Topics that aren't configured, or no longer configured, SHALL stay as they are on GitHub. Topics
the state doesn't record SHALL be planned without reading them.

#### Scenario: Topics added to recorded settings plan alike with and without GitHub
- **WHEN** a settings configuration is applied, `tunnel49/tackler` is given the topics `loom` and `factory` in the fake GitHub API, and a topics configuration is planned once from the state alone and once reading the live objects
- **THEN** both plans propose to update `github_repository_settings.tackler` in place, changing `topics` only

#### Scenario: Topics taken out of the configuration stay on GitHub
- **WHEN** a topics configuration is applied, and then a settings configuration is applied in its place
- **THEN** the second apply made no write, and `tunnel49/tackler` still has the topics `loom` and `factory`

### Requirement: A ruleset has a merge queue only where configured
A ruleset SHALL hold a merge queue with exactly the configured settings where `merge_queue` is given, and none
otherwise. `merge_queue` SHALL take all of GitHub's settings: `merge_method`, `grouping_strategy`,
`max_entries_to_build`, `max_entries_to_merge`, `min_entries_to_merge`, `min_entries_to_merge_wait_minutes` and
`check_response_timeout_minutes`. One turned on or changed outside Tackler SHALL show in a plan and be set back.

#### Scenario: A ruleset gets a merge queue where configured
- **WHEN** a ruleset configuration is applied, then planned and applied with a `merge_queue`, then with another `max_entries_to_build` in it, and then again without it
- **THEN** each of these plans proposes to update `github_repository_ruleset.main` in place, changing `merge_queue` only, and each apply makes exactly one write
- **AND** the ruleset `42` then holds the merge queue with exactly the configured settings after the first two and none after the last, nothing else in it changed, and a plan after each proposes no change

#### Scenario: A merge queue turned on outside Tackler is removed
- **WHEN** a ruleset configuration is applied, a merge queue is added to the ruleset `42` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_ruleset.main` in place, removing `merge_queue` and changing nothing else
- **AND** exactly one write was made, and the ruleset is as it was first

#### Scenario: A merge queue with a setting left out is refused
- **WHEN** a ruleset configuration whose `merge_queue` has no `merge_method` is planned
- **THEN** the plan fails with a message that names `merge_method`
- **AND** the fake GitHub API received no request

### Requirement: The provider is Tackler's own and offers only the resources listed
The provider SHALL be installed by OpenTofu as `tunnel49.local/tackler/github` from a local directory, never from a
registry. It SHALL offer only `github_label`, `github_repository_settings`, `github_issue_type`, `github_issue_field`,
`github_repository`, `github_project`, `github_project_status_options`, `github_project_field`, `github_project_view`,
`github_project_repository`, `github_repository_ruleset` and `github_repository_environment`, and no data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers only the resources listed
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly these resource types: `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, `github_repository_settings`, with the attributes `id`, `repository`, `delete_branch_on_merge`, `pull_request_creation_policy`, `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title`, `merge_commit_message`, `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` and `topics`, `github_issue_type`, with the attributes `id`, `name`, `description`, `color` and `enabled`, `github_issue_field`, with the attributes `id`, `name`, `description`, `visibility` and `options`, `github_repository`, with the attributes `id`, `name`, `visibility` and `template`, `github_project`, with the attributes `id`, `number`, `title` and `short_description`, `github_project_status_options`, with the attributes `id`, `project` and `options`, `github_project_field`, with the attributes `id`, `project`, `name` and `options`, `github_project_view`, with the attributes `id`, `project`, `name`, `layout`, `filter`, `group_by` and `vertical_group_by`, `github_project_repository`, with the attributes `id`, `project` and `repository`, `github_repository_ruleset`, with the attributes `id`, `repository`, `name`, `enforcement`, `include`, `exclude`, `rules`, `required_checks`, `require_up_to_date` and `merge_queue`, and `github_repository_environment`, with the attributes `id`, `repository`, `name`, `reviewers`, `prevent_self_review`, `admins_can_bypass` and `branches`
- **AND** it holds no data source

### Requirement: A project field is made as configured
Creating a `github_project_field` SHALL make a single-select field with the configured name and
options, in their order, in the `owner`'s existing project `project`, in one write. A single-select
field that already has that name SHALL be taken over instead, its options set as configured. The
state's `id` SHALL be the field's node ID. A project that doesn't exist, or a field of that name and
another type, SHALL fail the apply, naming it, with nothing written.

#### Scenario: A missing project field is made
- **GIVEN** "a field configuration": a label configuration's provider with only `github_project_field.kind` for project `2`, with the name `Kind` and the options `Design` (`purple`, `What should be built`), `Code` (`blue`) and `Other` (`gray`)
- **AND**, here and in every scenario about project fields, a fake GitHub API whose `tunnel49` holds project 2, with the Status field, the text field `Notes` and two items, and no project 9
- **WHEN** a field configuration is planned and the plan applied
- **THEN** project 2 has a single-select field `Kind` with exactly the three configured options, in that order, with their colours and descriptions, and the state holds its node ID as `id`
- **AND** exactly one write was made, and the fields `Status` and `Notes` are unchanged

#### Scenario: A project field that is already there is taken over
- **WHEN** project 2 already has a single-select field `Kind` with the options `Design` (`red`) and `Code` (`blue`), item 1 has the value `Design` in it, and a field configuration is planned and the plan applied
- **THEN** project 2 has one field `Kind`, with the three configured options, and item 1 has the value `Design`
- **AND** exactly one write was made

#### Scenario: A field of another type is not taken over
- **WHEN** a field configuration whose `name` is `Notes` is planned and the plan applied
- **THEN** the apply fails with a message that names `Notes` and project `2` and says it isn't a single-select field
- **AND** no write was made, and the state holds no `github_project_field`

#### Scenario: A missing project gets no field
- **WHEN** a field configuration whose `project` is `9` is planned and the plan applied
- **THEN** the apply fails with a message that names project `9` and `tunnel49` and holds the fake GitHub API's `Not Found` message
- **AND** no write was made, and the state holds no `github_project_field`

### Requirement: Items keep their value when a project field changes
A new name or new options SHALL change a `github_project_field` in place, and its items SHALL keep
their values: each write names every option that stays as the option GitHub already has, which is the
one of the same name, ignoring case, or the one the plan shows renamed at its place in the list. An
option SHALL be removed only when the plan showed it removed; any other option on GitHub that the
configuration lacks SHALL fail the apply, naming it, with nothing written.

#### Scenario: A renamed option of a project field keeps its items
- **WHEN** a field configuration is applied, item 1 gets the value `Design`, `Design` is renamed `Proposal` at the same place, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_field.kind` in place
- **AND** exactly one write was made, and item 1 has the value `Proposal`

#### Scenario: A renamed project field keeps its items
- **WHEN** a field configuration is applied, item 1 gets the value `Design`, the `name` is changed to `PR kind`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_field.kind` in place, changing `name` only
- **AND** project 2 has the field `PR kind` and no field `Kind`, and item 1 has the value `Design` in it

#### Scenario: An option of a project field that the plan didn't show is not removed
- **WHEN** a field configuration is applied, its `Code` is recoloured to `green` and planned, and the option `Archive` is added in the fake GitHub API before that plan is applied
- **THEN** the apply fails with a message that names `Archive`
- **AND** it makes no write, and every item keeps its value

### Requirement: A project field is read first and written only when it differs
A plan that reads the live objects SHALL compare the field's name, options and their order with
GitHub, and nothing SHALL be written when they match. A field deleted on GitHub SHALL be planned to
be made again; a project that can't be seen SHALL fail the plan. A plan from the state alone SHALL
make no request.

#### Scenario: A matching project field is left as it is
- **WHEN** a field configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A project field changed outside Tackler is set back
- **WHEN** a field configuration is applied, `Code` is recoloured to `red` in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_field.kind` in place, changing `options` only
- **AND** exactly one write was made, and `Code` is `blue` again

#### Scenario: A project field deleted outside Tackler is made again
- **WHEN** a field configuration is applied, the field `Kind` is deleted in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to create `github_project_field.kind`, and project 2 has the field `Kind` again

#### Scenario: A project field's project that can't be seen fails the plan
- **WHEN** a field configuration is applied, project 2 is hidden in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names project `2` and `tunnel49`, and the state still holds `github_project_field.kind`

#### Scenario: Planning a project field from the state alone makes no request
- **WHEN** a field configuration is applied, its `Code` is recoloured to `pink`, and it is planned without reading the live objects with the token `none`
- **THEN** the plan proposes to update `github_project_field.kind` in place
- **AND** the fake GitHub API received no request during that plan

### Requirement: Taking a project field out of the configuration changes nothing on GitHub
Destroying a `github_project_field` SHALL send no write: the field SHALL stay with its options and
its items' values, and only the state SHALL forget the resource.

#### Scenario: A project field taken out is only forgotten
- **WHEN** a field configuration is applied, and `github_project_field.kind` is removed from it and the configuration applied
- **THEN** the apply exits 0, no write was made, project 2 still has the field `Kind`, and the state no longer holds the resource

### Requirement: GitHub's refusals of a project field say what to check
When GitHub refuses a request about a project field because the token is not accepted or lacks a
permission, the provider SHALL fail with a message that says which of the two it was, and that
holds GitHub's own message.

#### Scenario: A refused token for a project field
- **WHEN** a field configuration is planned reading the live objects after it is applied, and the fake GitHub API answers 401 with the message `Bad credentials`
- **THEN** the plan fails with a message that says the token was refused and holds `Bad credentials`

#### Scenario: A missing permission for a project field
- **WHEN** a field configuration is planned and its saved plan is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that says a permission was refused, names `tunnel49` and holds `Resource not accessible by integration`

### Requirement: An issue field is made as configured
Creating a `github_issue_field` SHALL make a single-select issue field of the `owner` organization with
the configured name, description and options, in their order, and the `visibility` `all`, in one write.
A single-select field that already has that name SHALL be taken over: only what differs is written, in
one write or none. A field of that name and another data type SHALL fail the apply, naming it, with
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
A new name, description or list of options SHALL change a `github_issue_field` in place. A write of the
options SHALL name every option that stays as the one GitHub has: the one of the same name, ignoring case,
or the one the plan shows renamed at its place, so issues keep their values. An option SHALL be removed
only when the plan showed it removed. Any other option on GitHub that the configuration lacks SHALL fail
the apply, naming it, with nothing written.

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

### Requirement: A project view shows the configured fields
A `github_project_view` with `visible_fields` SHALL show exactly the fields named there, in that order, from when it is
made. Another list SHALL change the view in place, writing nothing else about it. Without `visible_fields` the provider
SHALL neither set nor compare the fields a view shows. When a named field isn't on the project, it SHALL write nothing and
say so. An empty list, a field named twice, or a list on a `roadmap` SHALL fail the plan.

#### Scenario: A view is made with its visible fields
- **GIVEN** "a columns configuration": a view configuration whose `by_type` has the `visible_fields` `Title`, `Labels`, `Type` and `Status`, with project 2 also holding the fields `Title` and `Labels` in the fake GitHub API
- **WHEN** a columns configuration is planned and the plan applied
- **THEN** the view `By type` shows `Title`, `Labels`, `Type` and `Status`, in that order, and `Board` shows the fields GitHub gives a new view
- **AND** exactly two writes were made, one for each view

#### Scenario: Matching visible fields are left as they are
- **WHEN** a columns configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change

#### Scenario: New visible fields change the view in place
- **WHEN** a columns configuration is applied, the `visible_fields` of `By type` are changed to `Title`, `Status` and `Labels`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `visible_fields` only
- **AND** exactly one write was made, which holds the visible fields and no other setting, and the view shows `Title`, `Status` and `Labels`, in that order, and keeps its number

#### Scenario: A view that exists gets its first visible fields
- **WHEN** a view configuration is applied, `Board` is given the `visible_fields` `Title` and `Labels`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.board` in place, and the view shows `Title` and `Labels`

#### Scenario: Visible fields changed outside Tackler are set back
- **WHEN** a columns configuration is applied, `By type` is made to show `Title`, `Type`, `Status` and `Labels`, in that order, in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `visible_fields` only
- **AND** the view shows `Title`, `Labels`, `Type` and `Status`, in that order, again

#### Scenario: Visible fields nobody configured are left alone
- **WHEN** a view configuration is applied, `By type` is made to show only `Title` in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: Visible fields taken out of the configuration stay
- **WHEN** a columns configuration is applied, and `visible_fields` is taken out of it and the configuration applied
- **THEN** the view `By type` still shows `Title`, `Labels`, `Type` and `Status`, in that order, and keeps its number

#### Scenario: A visible field the project doesn't have changes nothing
- **WHEN** a view configuration is applied, `By type` is given the `visible_fields` `Title` and `Lables`, and it is planned and the plan applied
- **THEN** the apply fails with a message that names `Lables` and the fields the project has
- **AND** no write was made

#### Scenario: A list of visible fields that can't be set fails the plan
- **WHEN** a view configuration whose `by_type` has an empty `visible_fields`, in turn one that names `Title` twice, and in turn one with `Title` on a view with the layout `roadmap`, is planned
- **THEN** each plan fails with a message that names `visible_fields`
- **AND** the fake GitHub API received no request

### Requirement: Visible fields that GitHub can't name stay as recorded
When GitHub doesn't name a recorded visible field among the project's fields, reading the view SHALL keep that field at its
recorded place, as long as the fields it does name are the others, in their recorded order.

#### Scenario: A visible field GitHub can't name is no difference
- **WHEN** a columns configuration is applied, and planned again reading the live objects while GraphQL leaves `Type` out of the view's fields
- **THEN** the plan proposes no change

#### Scenario: A named field that is hidden is seen
- **WHEN** a columns configuration is applied, `Labels` is hidden from `By type` in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `visible_fields` only

### Requirement: An environment is imported as GitHub has it
An import of a `github_repository_environment` by the id `<repository>/<environment>` SHALL take the environment into
the state as GitHub has it and SHALL write nothing by itself. A plan that reads the live objects SHALL propose no change
while the environment matches. The import SHALL fail, naming what is wrong, when the environment doesn't exist or the id
has another form.

#### Scenario: A live environment is taken over without a write
- **GIVEN** "an environment configuration": a label configuration's provider with only `github_repository_environment.approve` (repository `tackler`, name `approve`, reviewers `["example-owner"]`, `prevent_self_review = false`, `admins_can_bypass = false`, branches `["main"]`) and an `import` block taking `tackler/approve` into it
- **AND**, here and in every scenario about environments unless it says otherwise, a fake GitHub API whose `tunnel49/tackler` holds the environment `approve` exactly so, and which knows the people `example-owner` and `example-second`
- **WHEN** an environment configuration is planned and the plan applied, then planned again reading the live objects
- **THEN** the first plan proposes to import `github_repository_environment.approve` and no other change, and the second proposes no change
- **AND** the state holds it with the `id` `tackler/approve`, and no write was made

#### Scenario: An environment import that finds nothing fails
- **WHEN** an environment configuration that imports `tackler/other`, which the fake GitHub API doesn't hold, is planned, and in turn one that imports `approve`
- **THEN** the first plan fails with a message that names `other` and `tunnel49/tackler`, and the second with one that gives the form `<repository>/<environment>`
- **AND** the state holds no `github_repository_environment`, and no write was made

### Requirement: An environment is set to exactly its configuration
An environment that differs from its configuration SHALL be planned as an update in place that shows each difference,
and applying it SHALL set it as configured. Without `branches`, every branch may use it. While it is being changed, it
SHALL never be without a reviewer that both the old and the new settings name, nor open to a branch that neither
allows. A refusal by GitHub SHALL fail the apply with GitHub's own message.

#### Scenario: An environment changed by hand is set back
- **WHEN** an environment configuration is applied, then in the fake GitHub API the environment gets the reviewer `example-second`, lets administrators bypass it, prevents self-review and allows the branch `other` instead of `main`, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_repository_environment.approve` in place, changing `reviewers`, `admins_can_bypass`, `prevent_self_review` and `branches` only
- **AND** the environment is then as it was first, and a plan reading the live objects proposes no change

#### Scenario: An environment stays protected while it changes
- **WHEN** an environment configuration is applied, and then one with the reviewers `example-owner` and `example-second` and the branches `main` and `release/*` in its place
- **THEN** after every request the fake GitHub API answered, the environment had `example-owner` as a reviewer, couldn't be bypassed by administrators and was open to no other branch than `main` and `release/*`

#### Scenario: Branches are listed or left out
- **WHEN** an environment configuration is applied, then one without `branches`, and then the first again
- **THEN** each plan after the first proposes to change `branches` only
- **AND** every branch may use the environment after the second apply, and only `main` after the third

#### Scenario: An environment needs no reviewer
- **WHEN** an environment configuration is applied, and then one with `reviewers` empty
- **THEN** the second plan proposes to change `reviewers` only, and the environment then has no reviewer, with its branches and `admins_can_bypass` unchanged

#### Scenario: A reviewer who doesn't exist changes nothing
- **WHEN** an environment configuration with the reviewers `example-owner` and `example-nobody` is applied
- **THEN** the apply fails with a message that names `example-nobody`, and no write was made

#### Scenario: A setting GitHub didn't take fails the apply
- **WHEN** the fake GitHub API accepts a write of the environment but leaves administrators able to bypass it, and an environment configuration is applied that has to change `admins_can_bypass` to `false`
- **THEN** the apply fails with a message that names `approve`, `tunnel49/tackler` and `admins_can_bypass`

#### Scenario: A refused environment change fails with GitHub's message
- **WHEN** an environment configuration that has to change the reviewers is applied while the fake GitHub API answers 403 to writes with the message `Resource not accessible by integration`
- **THEN** the apply fails with a message that names `approve` and `tunnel49/tackler` and holds `Resource not accessible by integration`

### Requirement: A missing environment is made, and an existing one never overwritten
A configured environment that is not in the state SHALL be made as configured, open to no branch until its reviewers are
set. If the repository already has one of that name, the apply SHALL fail with nothing written, and say to import it.

#### Scenario: A missing environment is made
- **WHEN** an environment configuration without its `import` block, its name `other`, is planned and the plan applied
- **THEN** `tunnel49/tackler` holds the environment `other` as configured, and the state holds it with the `id` `tackler/other`
- **AND** after every request the fake GitHub API answered, `other` was missing, open to no branch, or as configured

#### Scenario: An existing environment is not overwritten
- **WHEN** an environment configuration without its `import` block, with the reviewer `example-second`, is planned and the plan applied
- **THEN** the apply fails with a message that names `approve` and `tunnel49/tackler`, says that it exists and gives the import id `tackler/approve`
- **AND** no write was made

### Requirement: An environment is never deleted
Taking a `github_repository_environment` out of the configuration, or giving it another name or repository, SHALL leave
the environment on GitHub as it is, with its secrets, and take it out of the state.

#### Scenario: An environment taken out of the configuration stays
- **WHEN** an environment configuration is applied, and then planned without the resource and the plan applied
- **THEN** the state holds no `github_repository_environment`, and `tunnel49/tackler` holds the environment `approve` unchanged
- **AND** no write was made

### Requirement: An environment with a setting Tackler doesn't manage is refused
Reading an environment SHALL fail with a message that names the environment and the setting when it has one the
resource can't hold: a wait timer, a team as a reviewer, a tag among its branches, branches given as "protected
branches", or a rule of another type. Nothing SHALL be written, and the environment SHALL stay in the state.

#### Scenario: A setting Tackler doesn't manage is named
- **WHEN** an environment configuration is planned while the environment has a wait timer of 30 minutes, and in turn a team as a reviewer, the tag `v*` among its branches, only protected branches allowed, and a protection rule of the type `example_rule`
- **THEN** each plan fails with a message that names `approve`, `tunnel49/tackler` and that setting
- **AND** no write was made

### Requirement: A repository the token can't see keeps its environments in the state
When an environment isn't found, reading it SHALL take it out of the state only if its repository can be seen with the
provider's token. Otherwise it SHALL fail with a message that names the repository, and leave the state as it is.

#### Scenario: A hidden repository fails the environment's read
- **WHEN** an environment configuration is applied, then `tunnel49/tackler` is hidden in the fake GitHub API (it answers not found), and the configuration is planned reading the live objects
- **THEN** the plan fails with a message that names `tunnel49/tackler` and says it can't be seen
- **AND** the state still holds `github_repository_environment.approve`

#### Scenario: An environment deleted by hand is made again
- **WHEN** an environment configuration is applied, the environment `approve` is deleted in the fake GitHub API, and the configuration without its `import` block is planned reading the live objects
- **THEN** the plan proposes to create `github_repository_environment.approve` and no other change
