# unit-projects Specification

## Purpose

Stage `2-project-factory` ("stage 2" in this spec): the projects each unit lists in `config/gcp/project-factory/` (Fabric FAST's project-factory
dataset: `folders/<unit>/<name>.yaml`), made in
the unit's folder that stage 0 hands on, with a kept random ID, labels that say what they are,
their APIs turned on, and never deleted by a plan.

In the scenarios, "the test inputs" are outputs bucket `example-outputs`, billing account
`0A0A0A-1B1B1B-2C2C2C`, with a stand-in `tfvars/0-org-setup.auto.tfvars.json` handing on the unit folders `222222222222` (`weave`) and
`333333333333` (`lab`). "The test projects" is a units configuration listing, for unit `weave`,
project `example` (APIs `run.googleapis.com` and `storage.googleapis.com`, integrity tier
`product`, data class `internal`), and for unit `lab`, project `trial` (no APIs, integrity tier
`sandbox`, data class `public`). "Planned" and "applied" mean with stand-in providers.

## Requirements

### Requirement: A project's ID is random and kept for its life
A project's ID SHALL be `t49-` followed by six random lowercase letters or digits, made when the
project is first applied and kept in stage 2's state for the project's life. This random ID is
intended: IDs are global, never change and stay taken for 30 days after deletion, so what a
project is for goes in its display name and labels instead.

#### Scenario: A new project gets a random ID
- **WHEN** stage 2 is applied with the test inputs and the test projects
- **THEN** each project's ID matches `^t49-[a-z0-9]{6}$`, and the two IDs differ

#### Scenario: The ID is kept
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example`'s data class changed to `confidential`
- **THEN** the plan keeps both projects' IDs and changes no project ID

### Requirement: A project's display name and labels say what it is
Each project SHALL have the display name `t49-<unit>-<name>` and exactly the labels
`managed-by=tackler`, `tackler-stage=2-project-factory`, `tackler-unit=<unit>`, `tackler-role=<name>`,
`integrity-tier=<its integrity tier>` and `data-class=<its data class>`.

#### Scenario: Display name and labels of a planned project
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** `t49-weave-example` carries exactly the labels `managed-by=tackler`, `tackler-stage=2-project-factory`, `tackler-unit=weave`, `tackler-role=example`, `integrity-tier=product` and `data-class=internal`
- **AND** no planned project carries `tackler-root`

#### Scenario: A changed class changes the labels in place
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example`'s data class changed to `confidential`
- **THEN** the plan updates `t49-weave-example` in place, changing its label `data-class` to `confidential`, and proposes no other change

### Requirement: A project entry that breaks the rules is refused
A project entry with a missing class, a class outside main's allowed values (integrity tier
`control`, `product` or `sandbox`; data class `public`, `internal`, `confidential` or
`restricted`), or a name that is not lowercase letters, digits and dashes starting with a letter
with a display name of at most 30 characters, SHALL be refused when the stage is checked, naming
the entry, and nothing SHALL be planned.

#### Scenario: A project without a data class is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but `example` without a data class
- **THEN** the plan fails with a message that names `weave` and `example`
- **AND** nothing is planned

#### Scenario: A class outside the allowed values is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but `trial`'s integrity tier set to `critical`, and again with its data class set to `secret`
- **THEN** each time the plan fails with a message that names `lab` and `trial`
- **AND** nothing is planned

#### Scenario: A name that doesn't fit is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but with a project named `Example` in `weave`, and again with a project in `weave` whose display name would be 31 characters long
- **THEN** each time the plan fails with a message that names `weave` and that project's name
- **AND** nothing is planned

#### Scenario: A display name of 30 characters is accepted
- **WHEN** stage 2 is planned with the test inputs and the test projects plus a project in `weave` whose display name is exactly 30 characters long
- **THEN** the plan succeeds and plans that project

### Requirement: Stage 2 turns on a project's APIs and never turns one off
Stage 2 SHALL turn on, in each project, every API the project lists, one API per object, and a
plan of stage 2 SHALL never turn an API off.

#### Scenario: The listed APIs are turned on
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two APIs are turned on, `run.googleapis.com` and `storage.googleapis.com`, each as its own planned object in `t49-weave-example`, and none in `t49-lab-trial`

#### Scenario: An API taken out stays on
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 2 or destroyed, and to leave on the APIs that depend on it

### Requirement: A plan never deletes or replaces a project
A plan of stage 2 that would destroy or replace a project SHALL fail, naming it. A project
renamed in the configuration together with a `moved` block in stage 2's code SHALL keep its ID,
and only its display name and labels SHALL change.

#### Scenario: A project taken out of the configuration
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `trial` taken out of the configuration
- **THEN** that plan fails, and its message names `trial`

#### Scenario: A rename with its moved block keeps the project
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example` renamed to `demo` in the configuration and a `moved` block from the old entry to the new one
- **THEN** the plan updates the project in place, changing its display name to `t49-weave-demo` and its label `tackler-role` to `demo`, keeps its ID and destroys and creates nothing

#### Scenario: A rename without its moved block fails
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example` renamed to `demo` and no `moved` block
- **THEN** that plan fails, and its message names `example`

### Requirement: Stage 2 makes exactly the listed projects, each in its unit's folder
For every project a unit lists in `config/gcp/project-factory/`, stage 2 SHALL make exactly one project
in that unit's folder, as handed on by stage 0, linked to the billing account its inputs name, and
SHALL make no other project.

#### Scenario: Each listed project is planned in its unit's folder
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two projects are planned: `t49-weave-example` in folder `222222222222` and `t49-lab-trial` in folder `333333333333`
- **AND** each is linked to billing account `0A0A0A-1B1B1B-2C2C2C`

#### Scenario: Main's units list Loom's project only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the plan succeeds and plans exactly one project, `t49-weave-loom` in folder `222222222222`

### Requirement: Stage 2 makes a project's listed keys, opaque and kept
For each key a project lists under `kms.keyrings.<ring>.keys.<key>`, stage 2 SHALL make one key ring per listed ring in the project, at the ring's `location`, and one symmetric encrypt/decrypt key in it. Ring and key SHALL be named `t49-` and six random lowercase letters or digits, kept for their life; the key SHALL carry the labels `managed-by=tackler`, `tackler-stage=2-project-factory` and `tackler-role=<ring>-<key>`. A plan that would destroy or replace one SHALL fail, naming it.

#### Scenario: A listed key is planned in its key ring
- **WHEN** stage 2 is planned with the test inputs and the test projects, `example` listing key ring `vault` at `europe-north1` with key `files`
- **THEN** exactly one key ring is planned, in `t49-weave-example`'s project at `europe-north1`, its name matching `^t49-[a-z0-9]{6}$`
- **AND** exactly one key is planned in it, its name matching `^t49-[a-z0-9]{6}$`, for symmetric encryption and decryption, with exactly the labels `managed-by=tackler`, `tackler-stage=2-project-factory` and `tackler-role=vault-files`

#### Scenario: A key taken out of the configuration
- **WHEN** stage 2 is applied with the test inputs and the test projects, `example` listing key ring `vault` with key `files`, then planned again with the key taken out
- **THEN** that plan fails, and its message names `files`

### Requirement: A project's GitHub provider is made as its configuration says
For each provider a project lists under `workload_identity_pools.<pool>.providers.<provider>` with FAST's `identity_provider.oidc.template: github`, stage 2 SHALL make the pool in the project and a provider in it for GitHub Actions' tokens (issuer `https://token.actions.githubusercontent.com`), whose condition is the provider's `attribute_condition` as written and whose attribute mapping is FAST's GitHub mapping merged with the provider's `attribute_mapping`.

#### Scenario: A GitHub provider as configured
- **WHEN** stage 2 is planned with the test inputs and the test projects, `example` listing pool `github` with provider `demo` (template `github`, condition `assertion.repository == 'acme/demo' && assertion.ref == 'refs/heads/main'`, mapping `attribute.repo_env` to `assertion.repository + ':' + assertion.environment`)
- **THEN** exactly one pool `github` is planned in `t49-weave-example`'s project, with one provider `demo` whose issuer is `https://token.actions.githubusercontent.com`
- **AND** the provider's condition is exactly the configured one
- **AND** its mapping holds `attribute.repo_env` as configured and FAST's `google.subject` from `assertion.sub`

### Requirement: A key's grants go to the listed members and GitHub environments
For each role a key lists under `iam`, stage 2 SHALL grant that role on the key to each listed member, adding the member and never setting the key's whole policy. A member written `$github_environment:<pool>/<owner>/<repo>:<environment>` SHALL stand for the runs of that environment admitted by the project's pool of that name; any other member SHALL be granted as written. Nothing else SHALL be granted on the key.

#### Scenario: A key granted to a GitHub environment
- **WHEN** stage 2 is planned with the test inputs and the test projects, `example` (project number `123456789012`) listing pool `github` and key `vault`/`files` with role `roles/cloudkms.cryptoKeyEncrypterDecrypter` for `$github_environment:github/acme/demo:build`
- **THEN** exactly one grant is planned on the key: `roles/cloudkms.cryptoKeyEncrypterDecrypter` to `principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/acme/demo:build`

### Requirement: Loom's project holds the sandbox's artifact key
The repository's configuration SHALL give unit `weave` a project `loom` holding one key, `sandbox`/`artifacts`, whose only grant is Cloud KMS encrypt/decrypt to `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize`, through the provider `loom`, which admits only `tunnel49/loom` (repository ID `1489577150`, owner ID `4225280`) on `main`.

#### Scenario: The sandbox's key, for Loom's main environments only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly one key, labelled `tackler-role=sandbox-artifacts`, and exactly three grants on it, all `roles/cloudkms.cryptoKeyEncrypterDecrypter`, to the pool's principals for `tunnel49/loom:prepare`, `tunnel49/loom:act` and `tunnel49/loom:finalize`
- **AND** its provider `loom` admits no run but of repository `tunnel49/loom`, repository ID `1489577150`, owner ID `4225280`, on `refs/heads/main`

### Requirement: A unit stage 0 has not handed on gets no projects, by name
Stage 2 SHALL learn each unit's folder only from what stage 0 hands on in
`tfvars/0-org-setup.auto.tfvars.json` (`units`). A unit the configuration lists that is not handed on
SHALL get no projects, and the plan SHALL still succeed and say, naming the unit, that stage 0
has not handed it on yet.

#### Scenario: A unit stage 0 has not handed on is named
- **WHEN** stage 2 is planned with the test inputs and the test projects but a stand-in `tfvars/0-org-setup.auto.tfvars.json` that hands on `weave` only
- **THEN** the plan succeeds and plans `t49-weave-example` and no project in `lab`
- **AND** the plan's output names `lab` and says that stage 0 has not handed it on yet

#### Scenario: No warning when stage 0 has handed on every unit
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** the plan's output says of no unit that it has not been handed on

### Requirement: Stage 2 makes a project's listed secrets, without a value
For each secret a project lists under `secrets.<name>`, stage 2 SHALL make one Secret Manager secret of that name in the project, kept only in the locations listed under `global_replica_locations`, with exactly the labels `managed-by=tackler`, `tackler-stage=2-project-factory` and `tackler-role=<name>`. Stage 2 SHALL never make or read a secret's version, so no value is in its code, plan or state. A plan that would destroy or replace a secret SHALL fail, naming it.

#### Scenario: A listed secret is planned in its project
- **WHEN** stage 2 is planned with the test inputs and the test projects, `example` listing secret `api-key` with replica location `europe-north1`
- **THEN** exactly one secret is planned, `api-key` in `t49-weave-example`'s project, kept in `europe-north1` only, with exactly the labels `managed-by=tackler`, `tackler-stage=2-project-factory` and `tackler-role=api-key`

#### Scenario: Stage 2 has no secret's value
- **WHEN** the stage's code is read
- **THEN** it declares no secret version, neither to make nor to read

#### Scenario: A secret taken out of the configuration
- **WHEN** stage 2 is applied with the test inputs and the test projects, `example` listing secret `api-key`, then planned again with the secret taken out
- **THEN** that plan fails, and its message names `api-key`

### Requirement: A secret's grants go to the listed members and GitHub environments
For each role a secret lists under `iam`, stage 2 SHALL grant that role on the secret to each listed member, adding the member and never setting the secret's whole policy. A member SHALL be written and resolved as in a key's `iam`. Nothing else SHALL be granted on the secret.

#### Scenario: A secret granted to a GitHub environment and a group
- **WHEN** stage 2 is planned with the test inputs and the test projects, `example` (project number `123456789012`) listing pool `github` and secret `api-key` with role `roles/secretmanager.secretAccessor` for `$github_environment:github/acme/demo:build` and `roles/secretmanager.secretVersionAdder` for `group:admins@example.com`
- **THEN** exactly two grants are planned on the secret: `roles/secretmanager.secretAccessor` to `principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/acme/demo:build` and `roles/secretmanager.secretVersionAdder` to `group:admins@example.com`

### Requirement: Loom's project holds Loom's secrets
The repository's configuration SHALL give project `loom` of unit `weave` exactly four secrets in `europe-north1`: `temporal-api-key` and `grafana-write-key`, whose values only `tunnel49/loom`'s GitHub environment `build` may read, `claude-token` (only its `act`) and `renovate-grafana-key` (only `tunnel49/weave`'s `renovate-log`). The organization's admin group SHALL see them and add versions, and SHALL get no role that reads a value.

#### Scenario: Each of Loom's secrets, for its one environment
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly the secrets `temporal-api-key`, `claude-token`, `grafana-write-key` and `renovate-grafana-key`, each kept in `europe-north1` only
- **AND** `roles/secretmanager.secretAccessor` is granted exactly four times: on `temporal-api-key` and on `grafana-write-key` to the pool's principals for `tunnel49/loom:build`, on `claude-token` to those for `tunnel49/loom:act`, and on `renovate-grafana-key` to those for `tunnel49/weave:renovate-log`
- **AND** the only other grants on the four are `roles/secretmanager.viewer` and `roles/secretmanager.secretVersionAdder` to `group:gcp-organization-admins@tunnel49.net`, on each
- **AND** the project turns on `secretmanager.googleapis.com`

### Requirement: The sandbox's jobs sign in only from a flow's run or a push
The repository's configuration SHALL let `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize` sign in to Google Cloud only in the first attempt of a run that a workflow started with its own token (event `workflow_dispatch`, actor `github-actions[bot]`, ID `41898282`), or in any attempt of a run that a push started. For every other environment it SHALL not matter who started the run, or how.

#### Scenario: The sandbox's jobs, by who started the run
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the condition of `t49-weave-loom`'s provider `loom` admits environments `prepare`, `act` and `finalize` only when the event is `push`, or when it is `workflow_dispatch`, the actor's ID is `41898282` and the attempt is `1`
- **AND** it asks nothing about the event, the actor or the attempt for any other environment

### Requirement: Weave's Renovate log job signs in to read its one secret
The repository's configuration SHALL give project `loom`'s pool `github` exactly two providers: `loom`, and `weave`, which SHALL admit only `tunnel49/weave` (repository ID `1508440092`, owner ID `4225280`) on `main` in the GitHub environment `renovate-log`. Reading `renovate-grafana-key` SHALL be the only right that environment gets.

#### Scenario: Renovate's log job signs in from weave's main only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly the providers `loom` and `weave`
- **AND** the condition of `weave` admits no run but of repository `tunnel49/weave`, repository ID `1508440092`, owner ID `4225280`, on `refs/heads/main`, in the environment `renovate-log`
- **AND** the only grant to `tunnel49/weave:renovate-log`, on any key or secret, is `roles/secretmanager.secretAccessor` on `renovate-grafana-key`
