## ADDED Requirements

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
The repository's configuration SHALL give project `loom` of unit `weave` exactly two secrets, both kept in `europe-north1`: `temporal-api-key`, whose value only `tunnel49/loom`'s GitHub environment `build` may read, and `claude-token`, whose value only its environment `act` may read. The organization's admin group SHALL be able to see both and add versions to them, and SHALL get no role on them that reads a value.

#### Scenario: Each of Loom's secrets, for its one environment
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly the secrets `temporal-api-key` and `claude-token`, each kept in `europe-north1` only
- **AND** `roles/secretmanager.secretAccessor` is granted exactly twice: on `temporal-api-key` to the pool's principals for `tunnel49/loom:build`, and on `claude-token` to those for `tunnel49/loom:act`
- **AND** the only other grants on the two are `roles/secretmanager.viewer` and `roles/secretmanager.secretVersionAdder` to `group:gcp-organization-admins@tunnel49.net`, on each
- **AND** the project turns on `secretmanager.googleapis.com`
