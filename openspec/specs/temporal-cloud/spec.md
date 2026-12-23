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
The stage SHALL declare no object that keeps a Temporal API key, and SHALL take Tackler's own only as an
ephemeral, sensitive input, so that no key is ever in code, plan or state.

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

### Requirement: Tackler makes and renews each service account's key
For each service account the configuration lists, an Apply of the stage SHALL make a key at Temporal that lasts 548 days and add it to the secret `key_secret` names. A plan SHALL show the key as an object to create, with its secret and never its value, and SHALL replace it when the account or the secret changes and once a year, on 2 July, so that a new key is in place at least five months before the old one expires.

#### Scenario: The plan shows the key
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan creates one key for `loom-build`, for Loom's secret `temporal-api-key`, and names the year it is for

### Requirement: A made key goes only into its secret
The program that makes a key SHALL add it to the secret as its newest version, and SHALL never show it, nor either of the tokens it uses.

#### Scenario: The key is made and stored
- **WHEN** the program is run for `loom-build`, the secret can be written, and Temporal makes the key
- **THEN** it exits 0, one key was made for that account, expiring in 548 days, and the secret's newest version is that key
- **AND** the output holds neither the key nor a token

### Requirement: A key that can't be stored isn't left behind
Before it makes a key, the program SHALL check that it may add a version to the secret. When a key was made but isn't stored, it SHALL delete the key at Temporal. Either way it SHALL fail with the service's own message.

#### Scenario: The secret can't be written
- **WHEN** the program is run and its Google account may not add a version to the secret
- **THEN** it fails naming the secret and the missing permission, and no key was made

#### Scenario: Temporal refuses to make the key
- **WHEN** the program is run and Temporal refuses to make a key
- **THEN** it fails with Temporal's message, and the secret got no version

#### Scenario: Storing the key fails
- **WHEN** the program is run, Temporal makes the key and Google refuses to add the version
- **THEN** it fails with Google's message, and the key was deleted

#### Scenario: Temporal doesn't finish making the key
- **WHEN** the program is run and Temporal says that making the key failed
- **THEN** it fails with Temporal's reason, the key was deleted, and the secret got no version
