## MODIFIED Requirements

### Requirement: Apply uses only the stage's read-write access
The command SHALL read the stage's state and make, read and apply plans with only the read-write
access of `tackler-<name>-rw@<SEED_PROJECT>.iam.gserviceaccount.com`, obtained by the command
from the job's Google Cloud sign-in, and SHALL pass OpenTofu no other Google credential, and no
GitHub credential but the module credentials stage `2-workloads` gets. When that access
can't be obtained it SHALL stop before reading the state.

#### Scenario: The stage is applied with its read-write access
- **WHEN** a valid apply is made
- **THEN** the state of stage `1-resman` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com`
- **AND** no read-only account's access and no other stage's access is obtained

#### Scenario: The job's own credentials don't reach OpenTofu during Apply
- **WHEN** a valid apply is made with `GOOGLE_APPLICATION_CREDENTIALS=/tmp/job-creds.json`, `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** the stage is applied
- **AND** none of `job-creds.json`, `ya29.ambient`, `token.example`, `example-request-token`, `ghs_ambient`, `ghs_example` and `example-pat` reaches OpenTofu, which gets `none` as the token of each of the modules `repos`, `labels` and `planning`

#### Scenario: The read-write token is masked and not shown
- **WHEN** a valid apply is made
- **THEN** stdout holds the line `::add-mask::ya29.token-rw`, written before OpenTofu is first run
- **AND** `ya29.token-rw` appears nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any `gcloud` or `tofu` call

#### Scenario: Only the approver's own first run can act as the stage
- **WHEN** a valid apply is made but the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-resman-rw@example-seed.iam.gserviceaccount.com` and `only the approver's own first attempt of Setup · Apply`
- **AND** the stage's state is not read and it calls no `tofu`

#### Scenario: Stage 2 is applied with its read-write access
- **WHEN** a valid stage 2 apply is made
- **THEN** the state of stage `2-workloads` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` as Google credential

### Requirement: Stage 2 is applied with a credential for each module
`stage apply 2-workloads` SHALL verify and apply the stage as for any stage, making the new plan
with read access for every module that has a GitHub credential (`repos`, `labels`,
`planning`) and applying with write access for the modules the approved plan changes and
read access for the others.

#### Scenario: Stage 2 is applied
- **WHEN** a valid stage 2 apply is made
- **THEN** the command exits 0 and stage `2-workloads` was applied exactly once
- **AND** `GITHUB_STEP_SUMMARY` ends with a section that starts with the line `## Stage 2-workloads: applied`

#### Scenario: The new plan reads every module with read access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu made the new plan with a read token for `repos`, one for `labels` and one for `planning`, each reaching OpenTofu as that module's token

#### Scenario: Changed modules are applied with write access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu applied with a write token for `labels` as the `labels` module's token
- **AND** with the same read tokens for `repos` and `planning` as the new plan was made with

### Requirement: Write access only for the modules the approved plan changes, after the plans agree
Write access SHALL be given only to modules the approved plan (the sealed plan the approver read)
changes, and only after the plans agree. No argument, setting or inherited value SHALL widen it.

#### Scenario: Nothing set when Apply starts widens write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.labels.github_label.bug`, with `MODULES=repos,labels,planning`, `PLANNED_MODULES=repos` and `TF_VAR_token_repos=ghs_example` in its environment
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** no token of `t49-tackler-repos` or `t49-tackler-tracking` is made, and OpenTofu applied with read tokens for `repos` and `planning`

#### Scenario: A plan that changes no credentialed module gives no write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.unit["weave"].module.project["example"].google_project.this`, and again in which both change only the output `units`
- **THEN** each time the stage is applied and no write token is made

#### Scenario: A plan that changes projects and labels gives write access to labels only
- **WHEN** a valid stage 2 apply is made in which both plans create `module.unit["weave"].module.project["example"].google_project.this` and update `module.labels.github_label.this["tackler/tackler:smoke"]`
- **THEN** the stage is applied, and the only write token made is one for `labels`

#### Scenario: Plans that differ give no write access
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference
- **AND** no write token is made

### Requirement: A module's credential reaches only that module
Each module credential SHALL reach OpenTofu only as its own module's token. No other GitHub or
Gandi credential SHALL reach OpenTofu, whatever the environment holds.

#### Scenario: Each credential reaches one module only
- **WHEN** a valid stage 2 apply is made with `GITHUB_TOKEN=ghs_ambient`, `GH_TOKEN=gho_ambient`, `TF_VAR_token_org=ghs_org` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** in every `tofu` call each module credential that reaches OpenTofu does so only as one module's token, and as no other variable
- **AND** none of `ghs_ambient`, `gho_ambient`, `ghs_org` and `example-pat` reaches OpenTofu

#### Scenario: Stages 0 and 1 get no module credential
- **WHEN** a valid apply is made with `KEYRING` set as in a valid stage 2 apply, `GITHUB_REPOSITORY_OWNER=tunnel49` and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the stage is applied, the fake GitHub API gets no request, no key is used to sign and no secret is read
- **AND** OpenTofu gets `none` as the token of each of the modules `repos`, `labels` and `planning`

### Requirement: App keys stay in Cloud KMS
The command SHALL get every App token with a login that Cloud KMS signs with the App's own key,
found in `KEYRING` by its label `tackler-role=app-<role>`, and SHALL NOT fetch, read or hold an
App's private key or any secret.

#### Scenario: Each App's login is signed by its own key
- **WHEN** a valid stage 2 apply is made in which the key labelled `tackler-role=app-labels` is named `t49-lab3ls` and the one labelled `tackler-role=app-readonly` is named `t49-r3adon`
- **THEN** every token the fake GitHub API made for `t49-tackler-plan` was asked for with a login signed with `t49-r3adon`, and the token for `t49-tackler-labels` with a login signed with `t49-lab3ls`
- **AND** no key is used to sign for another App, and no secret is read

#### Scenario: No private key reaches the job
- **WHEN** a valid stage 2 apply is made
- **THEN** no argument or environment of any `gcloud` or `tofu` call, and no file under the working directory afterwards, contains `PRIVATE KEY`
- **AND** the only Cloud KMS operations used are finding the keys and signing

### Requirement: A credential that can't be obtained stops Apply with the upstream reason
When a credential a module needs can't be obtained, the command SHALL stop before applying, with a message that names the module and holds GitHub's or Google's reason, and shows no credential or secret.

#### Scenario: A read credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the read token for `planning` with status 422 and the body `example-refusal`
- **THEN** it stops with a message that contains `can't get read access for module planning` and `example-refusal`
- **AND** the new plan is not made and nothing is applied

#### Scenario: A write credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the write token for `labels`
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `can't get write access for module labels` and `nothing was applied to stage 2-workloads`
- **AND** nothing is applied, `GITHUB_STEP_SUMMARY` gains no section, and each token the fake GitHub API made was revoked

#### Scenario: An App's login can't be signed
- **WHEN** a valid stage 2 apply is made but the key ring holds no key labelled `tackler-role=app-labels`, and again but it holds two, and again but Cloud KMS refuses to sign with it
- **THEN** each time the command exits 1 with a message that contains `can't get write access for module labels`, and nothing is applied

### Requirement: The run page names the modules given write access
For stage `2-workloads`, once the plans agree and every credential is obtained, and before
OpenTofu applies, the command SHALL append a section to the run page naming the modules given
write access and those given read access only.

#### Scenario: The run page lists write access
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-workloads: applied`, a section that starts with the line `## Stage 2-workloads: write access` and holds the lines `Write access: labels` and `Read access only: planning, repos`

#### Scenario: The write access section stays when the apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1
- **THEN** `GITHUB_STEP_SUMMARY` holds the section `## Stage 2-workloads: write access` with the line `Write access: labels`

#### Scenario: No write access is said too
- **WHEN** a valid stage 2 apply is made in which both plans change only the output `units`
- **THEN** that section holds the lines `Write access: none` and `Read access only: labels, planning, repos`

### Requirement: Apply adopts nothing
Apply SHALL NOT be how an existing object gets into a stage's state. When the approved plan or
the new plan imports any object, the command SHALL stop before comparing the plans, before any
write access is obtained and before anything is applied, naming the stage and every object
either plan imports and saying that adopting needs an approved run that reads the live objects.

#### Scenario: The new plan adopts an object
- **WHEN** a valid apply is made but the new plan also imports `google_folder.audit` (`importing` with id `folders/456`), with no other change to it
- **THEN** it stops with a message that contains `nothing was applied to stage 1-resman`, `would adopt google_folder.audit` and `needs an approved run that reads the live objects`
- **AND** nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: The approved plan adopts an object
- **WHEN** a valid apply is made but both the approved plan and the new plan also import `google_folder.audit` with id `folders/456`
- **THEN** it stops with a message that contains `nothing was applied to stage 1-resman` and `would adopt google_folder.audit`
- **AND** nothing is applied

#### Scenario: Stage 2 gets no write access for a plan that adopts
- **WHEN** a valid stage 2 apply is made but the new plan also imports `module.repos.github_repository.repo["loom"]`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and `would adopt module.repos.github_repository.repo["loom"]`
- **AND** no write token is made, nothing is applied, and each token the fake GitHub API made was revoked

