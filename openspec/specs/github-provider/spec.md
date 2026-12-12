# github-provider Specification

## Purpose

Tackler's own OpenTofu provider for GitHub, the only thing that talks to GitHub for Tackler's
stages: how OpenTofu installs it, and what its `github_label` resource reads and writes on the
GitHub API.

Conventions used in the scenarios below. "A label configuration" is an OpenTofu configuration
that requires the provider as `tunnel49.local/tackler/github`, configures it once with
`owner = "tunnel49"` and `token` from an ephemeral variable, and declares the resource
`github_label.smoke` with `repository = "tackler"`, `name = "tackler:smoke"`,
`color = "0e8a16"` and `description = "Proves the path"`. OpenTofu runs it with the provider
built from this repository and installed from a local directory, against the fake GitHub API,
in which repository `tunnel49/tackler` exists and also holds the labels `bug` (`d73a4a`) and
`loom:working` (`fbca04`), and issue 1 of `tunnel49/tackler` carries `bug`. "Applied" means a
plan of it was applied, so the state holds `github_label.smoke`. A "write" is a request to the
fake GitHub API other than `GET`. The token is `read-token` for plans and `write-token` for
applies unless a scenario says otherwise. How the provider is built and found, and which
requests it sends, are in design.md; the scenarios state only what results.

## Requirements

### Requirement: The provider is Tackler's own, with the label resource only
The provider SHALL be built from this repository and installed by OpenTofu as
`tunnel49.local/tackler/github` from a local directory, never from a registry. It SHALL offer
the resource `github_label` and no other resource or data source.

#### Scenario: OpenTofu installs the provider from a local directory
- **WHEN** `tofu init` is run on a label configuration with the network to any registry closed
- **THEN** it exits 0 and installs `tunnel49.local/tackler/github`

#### Scenario: The provider offers labels only
- **WHEN** the provider's schema is read through OpenTofu
- **THEN** it holds exactly one resource type, `github_label`, with the attributes `id`, `repository`, `name`, `color` and `description`, and no data source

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
of labels other than to create one label.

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
- **THEN** the fake GitHub API receives no `PUT` request during it, and no write that names more than one label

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

### Requirement: The provider adopts nothing
The provider SHALL NOT take an existing label into the state: an import of a `github_label`
SHALL fail, and nothing SHALL be written.

#### Scenario: An import of a label fails
- **WHEN** a label configuration with an `import` block that takes `bug` into `github_label.smoke` is planned
- **THEN** the plan fails, the state holds no `github_label`, and no write is made
