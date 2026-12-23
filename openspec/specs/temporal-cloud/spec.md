# temporal-cloud Specification

## Purpose

What Tackler sets up at Temporal Cloud, in the application weave's stage `3-weave`: the
namespaces `config/weave/temporal.yaml` lists and the service accounts that reach only one of them.
"Applied" and "planned" mean with a stand-in provider and the placeholder `none` as the key.

## Requirements

### Requirement: Loom's namespace and its Worker's account are set up at Temporal Cloud
The repository's configuration SHALL give Temporal Cloud exactly one namespace, `loom`, in Google
Cloud's `europe-west3`, that takes API keys, keeps a closed workflow's history for 90 days and is
protected against deletion at Temporal, and exactly one service account, `loom-build`, that can reach
only that namespace, with the permission `write`.

#### Scenario: The namespace loom and its one account
- **WHEN** the stage is applied with the repository's configuration
- **THEN** exactly one namespace is made, `loom`, only in the region `gcp-europe-west3`, with API key sign-in on, 90 days of history and Temporal's delete protection on
- **AND** exactly one service account is made, `loom-build`, scoped to that namespace with `write` and with no role on the account

### Requirement: A plan never deletes a namespace
A plan that would delete or replace a namespace SHALL fail, naming it: its histories can't be made
again.

#### Scenario: A namespace taken out of the configuration
- **WHEN** the stage is applied with the repository's configuration, then planned again with `loom` taken out of `config/weave/temporal.yaml`
- **THEN** the plan fails with a message that names the namespace `loom`

### Requirement: No Temporal key is in the state
The stage SHALL make no Temporal API key, and SHALL take Tackler's own only as an ephemeral, sensitive
input, so that no key is ever in code, plan or state.

#### Scenario: The stage makes no key and keeps none
- **WHEN** the code of stage `3-weave` is read
- **THEN** it declares no Temporal API key
- **AND** its input `token_temporal` is declared with `ephemeral = true` and `sensitive = true`

### Requirement: Weave's namespaces are in weave's own project at Temporal
Every namespace SHALL be made in the Temporal project `config/weave/temporal.yaml` names by its ID. A plan SHALL fail when the file names none, so that no namespace ends up in the account's default project, which Tackler's account can't reach.

#### Scenario: The namespace is in the project
- **WHEN** the stage is applied with the repository's configuration
- **THEN** the namespace `loom` is made in the project whose ID the configuration gives

#### Scenario: A namespace without a project
- **WHEN** the stage is planned with the project's ID taken out of `config/weave/temporal.yaml`
- **THEN** the plan fails with a message that names `project_id`
