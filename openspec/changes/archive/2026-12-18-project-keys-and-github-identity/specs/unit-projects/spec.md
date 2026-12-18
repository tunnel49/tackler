## ADDED Requirements

### Requirement: Stage 2 makes exactly the listed projects, each in its unit's folder
For every project a unit lists in `config/gcp/project-factory/`, stage 2 SHALL make exactly one project
in that unit's folder, as handed on by stage 1, linked to the billing account its inputs name, and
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
The repository's configuration SHALL give unit `weave` a project `loom` holding one key, `sandbox`/`artifacts`, whose only grant is Cloud KMS encrypt/decrypt to `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize`, through a provider that admits only `tunnel49/loom` (repository ID `1489577150`, owner ID `4225280`) on `main`.

#### Scenario: The sandbox's key, for Loom's main environments only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly one key, labelled `tackler-role=sandbox-artifacts`, and exactly three grants on it, all `roles/cloudkms.cryptoKeyEncrypterDecrypter`, to the pool's principals for `tunnel49/loom:prepare`, `tunnel49/loom:act` and `tunnel49/loom:finalize`
- **AND** its one provider admits only repository `tunnel49/loom`, repository ID `1489577150`, owner ID `4225280`, on `refs/heads/main`

## REMOVED Requirements

### Requirement: Stage 2 makes each listed project in its unit's folder
**Reason**: Main's configuration now lists a project (Loom's), so its scenario "Main's unit lists no project" no longer holds; the requirement comes back unchanged under a new name with that scenario replaced.
**Migration**: None; see "Stage 2 makes exactly the listed projects, each in its unit's folder".

