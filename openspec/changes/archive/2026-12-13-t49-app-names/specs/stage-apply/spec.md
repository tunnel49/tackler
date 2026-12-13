## MODIFIED Requirements

### Requirement: Stage 2's settings are checked before anything is called
For stage `2-workloads` the command SHALL also check, before any external call and in the same
message as the other settings, `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER`, and each App's
manifest (naming the App `t49-tackler-<name>`) and client ID in `config/github/apps/`. Other stages SHALL need none of them.

#### Scenario: Stage 2's settings are missing or malformed
- **WHEN** a valid stage 2 apply is made with `KEYRING` and `GITHUB_REPOSITORY_OWNER` unset, and again with `GITHUB_API_URL=example-api`
- **THEN** it stops with one message that names both settings (the first time) or `GITHUB_API_URL` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: An App's manifest or client ID is missing
- **WHEN** a valid stage 2 apply is made without `config/github/apps/labels.client-id`, and again with `config/github/apps/readonly.json` holding something that is not a manifest
- **THEN** it stops with a message that names `config/github/apps/labels.client-id` (the first time) or `config/github/apps/readonly.json` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: Other stages need no GitHub settings
- **WHEN** a valid apply is made with `GITHUB_API_URL` and `GITHUB_REPOSITORY_OWNER` unset and no `config/github/apps/`
- **THEN** the command exits 0 and the stage was applied

### Requirement: Write access only for the modules the approved plan changes, after the plans agree
Write access SHALL be given only to modules the approved plan (the sealed plan the approver read)
changes, and only after the plans agree. No argument, setting or inherited value SHALL widen it.
The Gandi write token SHALL be read only when `dns` gets write access.

#### Scenario: Nothing set when Apply starts widens write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.labels.github_label.bug`, with `MODULES=repos,labels,planning,dns`, `PLANNED_MODULES=repos,dns`, `TF_VAR_token_repos=ghs_example` and `TF_VAR_token_gandi=example-gandi` in its environment
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** no token of `t49-tackler-repos` or `t49-tackler-tracking` is made, `gandi-write` is not read, and OpenTofu applied with read tokens for `repos` and `planning` and `example-gandi-read` as the Gandi token

#### Scenario: A plan that changes no credentialed module gives no write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.unit["weave"].module.project["example"].google_project.this`, and again in which both change only the output `units`
- **THEN** each time the stage is applied, no write token is made and `gandi-write` is not read

#### Scenario: A plan that changes projects and labels gives write access to labels only
- **WHEN** a valid stage 2 apply is made in which both plans create `module.unit["weave"].module.project["example"].google_project.this` and update `module.labels.github_label.this["tackler/tackler:smoke"]`
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** `gandi-write` is not read

#### Scenario: Plans that differ give no write access
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference
- **AND** no write token is made and `gandi-write` is not read

### Requirement: App keys stay in Cloud KMS
The command SHALL get every App token with a login that Cloud KMS signs with the App's own key,
found in `KEYRING` by its label `tackler-role=app-<role>`, and SHALL NOT fetch, read or hold an
App's private key or any secret but `gandi-read` and `gandi-write`.

#### Scenario: Each App's login is signed by its own key
- **WHEN** a valid stage 2 apply is made in which the key labelled `tackler-role=app-labels` is named `t49-lab3ls` and the one labelled `tackler-role=app-readonly` is named `t49-r3adon`
- **THEN** every token the fake GitHub API made for `t49-tackler-plan` was asked for with a login signed with `t49-r3adon`, and the token for `t49-tackler-labels` with a login signed with `t49-lab3ls`
- **AND** no key is used to sign for another App, and no secret but `gandi-read` and `gandi-write` is read

#### Scenario: No private key reaches the job
- **WHEN** a valid stage 2 apply is made
- **THEN** no argument or environment of any `gcloud` or `tofu` call, and no file under the working directory afterwards, contains `PRIVATE KEY`
- **AND** the only Cloud KMS operations used are finding the keys and signing
