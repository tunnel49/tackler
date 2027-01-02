# grafana-cloud Specification

## Purpose

How Tackler makes keys at Grafana Cloud. In the scenarios Grafana and Google are fakes, and the program is given Tackler's
key and Google's access token as an Apply gives them.

## Requirements

### Requirement: A Grafana key goes only into its secret
The program that makes a Grafana key SHALL make it for the access policy, name and number of days it is given, and add it to the secret as its
newest version. It SHALL never show the key, nor either of the tokens it uses.

#### Scenario: A Grafana key is made and stored
- **WHEN** the program is run for the policy `example-policy` in the region `prod-eu-west-2`, with the name `loom-builds` and 548 days, and the secret can be written
- **THEN** it exits 0, one key was made for that policy in that region, expiring in 548 days, and the secret's newest version is that key
- **AND** the output holds neither the key nor a token

#### Scenario: A second key of the same name
- **WHEN** the program is run again a year later with the same arguments, while the first key still exists
- **THEN** it exits 0, and the two keys have different names, both beginning with `loom-builds`

#### Scenario: The program is run at Plan
- **WHEN** the program is run with `none` as Tackler's key
- **THEN** it fails, says that the key is missing, and calls neither Grafana nor Google

### Requirement: A Grafana key that can't be stored isn't left behind
Before it makes a key, the program SHALL check that it may add a version to the secret. When a key was made but isn't stored, it SHALL delete
the key at Grafana. Either way it SHALL fail with the service's own message.

#### Scenario: The secret for a Grafana key can't be written
- **WHEN** the program is run and its Google account may not add a version to the secret
- **THEN** it fails naming the secret and the missing permission, and no key was made

#### Scenario: Grafana refuses to make the key
- **WHEN** the program is run and Grafana refuses to make a key
- **THEN** it fails with Grafana's message, and the secret got no version

#### Scenario: Storing a Grafana key fails
- **WHEN** the program is run, Grafana makes the key and Google refuses to add the version
- **THEN** it fails with Google's message, and the key was deleted

#### Scenario: Deleting a Grafana key fails too
- **WHEN** the program is run, Google refuses to add the version, and Grafana refuses to delete the key
- **THEN** it fails with both messages and the ID of the key to delete by hand, and the output doesn't hold the key

### Requirement: Tackler makes and renews the builds' Grafana key
For each access policy the configuration lists, an Apply of `3-weave` SHALL make a key at Grafana that lasts 548 days and add it to the secret
`key_secret` names. A plan SHALL show the key as an object to create, with its secret and never its value, and SHALL replace it when the policy
or the secret changes and once a year, on 2 July.

#### Scenario: The plan shows the Grafana key
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan creates one key for `loom-builds`, for the secret `grafana-write-key`, and one for `renovate-log`, for the secret
  `renovate-grafana-key`, and names the year each is for

### Requirement: No Grafana key is in the state
The stage `3-weave` SHALL make nothing but access policies with Grafana's provider, and SHALL take Tackler's own key only as an ephemeral,
sensitive input, so that no key is ever in code, plan or state.

#### Scenario: The stage makes no Grafana key and keeps none
- **WHEN** the code of stage `3-weave` is read
- **THEN** the only objects of Grafana's provider it declares are access policies
- **AND** its input `token_grafana` is declared with `ephemeral = true` and `sensitive = true`

### Requirement: Grafana is told which repository holds its dashboards
The program that sets up a repository SHALL make our Grafana read dashboards from the folder and branch of the public GitHub repository it is
given, once a minute, without a key to GitHub and without the right to write there. When Grafana already has a repository of that name, the
program SHALL change it to what it is given. It SHALL never show the tokens it uses.

#### Scenario: Grafana gets a repository to read
- **WHEN** the program is run for the stack `tunnel49` with the repository `weave`, its branch `main` and its folder `grafana/`
- **THEN** it exits 0 once Grafana has read the folder
- **AND** Grafana has one repository, `weave`, with that address, branch and folder, read once a minute, with no GitHub token and no way to write
- **AND** the output holds no token

#### Scenario: Grafana already reads the repository
- **WHEN** the program is run again with another folder
- **THEN** it exits 0, and Grafana still has one repository, `weave`, which now has the new folder

#### Scenario: The program for a repository is run at Plan
- **WHEN** the program is run with `none` as Tackler's key
- **THEN** it fails, says that the key is missing, and doesn't call Grafana

### Requirement: A repository Grafana can't read fails the program
The program SHALL fail with Grafana's own message when Grafana refuses the repository, can't reach it or can't use a file in it, and when
Grafana hasn't read it within two minutes.

#### Scenario: Grafana can't reach the repository
- **WHEN** the program is run and Grafana says that it can't reach the repository
- **THEN** it fails with Grafana's message

#### Scenario: Grafana can't use a file
- **WHEN** the program is run and Grafana says that a file in the folder is no dashboard
- **THEN** it fails with Grafana's message, which names the file

#### Scenario: Grafana doesn't get to reading the repository
- **WHEN** the program is run and Grafana hasn't read the repository after two minutes
- **THEN** it fails and says so

### Requirement: The sign-in to our Grafana doesn't outlive the program
The program SHALL sign in to our Grafana with a service account that it makes for itself, whose token lasts ten minutes at most. It SHALL delete
the account before it ends, also when a step fails.

#### Scenario: The service account is gone after a run
- **WHEN** the program has run and exited 0
- **THEN** the service account it made is deleted

#### Scenario: The service account is gone after a failure
- **WHEN** the program is run and Grafana refuses the repository
- **THEN** it fails with Grafana's message, and the service account it made is deleted

#### Scenario: Deleting the service account fails
- **WHEN** the program is run and Grafana refuses to delete the service account
- **THEN** it fails with Grafana's message and the ID of the account to delete by hand, and the output holds no token

### Requirement: Our Grafana reads the dashboards in weave
For each repository the configuration lists, an Apply of `3-weave` SHALL tell the Grafana of our stack to read dashboards from it, and SHALL do so
again when its address, branch, folder or title changes. The repository's configuration SHALL list exactly one, `weave`: the folder `grafana/`
on `main` of `https://github.com/tunnel49/weave`.

#### Scenario: The plan shows the repository Grafana reads
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan sets up exactly one repository, `weave`, for the stack `1978734`, and names its address, branch and folder

### Requirement: Loom's builds may only write traces, metrics and rules to our stack
The repository's configuration SHALL give Grafana Cloud an access policy `loom-builds`, for our stack `tunnel49` alone (its ID is
`1978734`), with the scopes `traces:write`, `metrics:write` and `rules:write` alone.

#### Scenario: The access policy of Loom's builds
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** the access policy `loom-builds` is made, for the stack `1978734` alone, with the scopes `traces:write`,
  `metrics:write` and `rules:write` alone

### Requirement: Renovate's log job may only write logs to our stack
The repository's configuration SHALL give Grafana Cloud an access policy `renovate-log`, for our stack `tunnel49` alone (its ID is `1978734`),
with the scope `logs:write` alone, and SHALL list no other policy beside it and `loom-builds`.

#### Scenario: The access policy of Renovate's log job
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** exactly two access policies are made, `loom-builds` and `renovate-log`
- **AND** `renovate-log` is for the stack `1978734` alone, with the scope `logs:write` alone
