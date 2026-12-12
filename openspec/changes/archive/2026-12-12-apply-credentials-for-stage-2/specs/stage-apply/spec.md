# Spec Delta

## ADDED Requirements

### Requirement: Stage 2's settings are checked before anything is called
For stage `2-workloads` the command SHALL also check, before any external call and in the same
message as the other settings, `KEYRING`, `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER`, and each
App's manifest and client ID in `config/github/apps/`. Other stages SHALL need none of them.

#### Scenario: Stage 2's settings are missing or malformed
- **WHEN** a valid stage 2 apply is made with `KEYRING` and `GITHUB_REPOSITORY_OWNER` unset, and again with `KEYRING=example-ring`
- **THEN** it stops with one message that names both settings (the first time) or `KEYRING` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: An App's manifest or client ID is missing
- **WHEN** a valid stage 2 apply is made without `config/github/apps/labels.client-id`, and again with `config/github/apps/readonly.json` holding something that is not a manifest
- **THEN** it stops with a message that names `config/github/apps/labels.client-id` (the first time) or `config/github/apps/readonly.json` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

### Requirement: Stage 2 is applied with a credential for each module
`stage apply 2-workloads` SHALL verify and apply the stage as for any stage, making the new plan
with read access for every module that has a GitHub or Gandi credential (`repos`, `labels`,
`planning`, `dns`) and applying with write access for the modules the approved plan changes and
read access for the others.

#### Scenario: Stage 2 is applied
- **WHEN** a valid stage 2 apply is made
- **THEN** the command exits 0 and stage `2-workloads` was applied exactly once
- **AND** `GITHUB_STEP_SUMMARY` ends with a section that starts with the line `## Stage 2-workloads: applied`

#### Scenario: The new plan reads every module with read access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu made the new plan with a read token for `repos`, one for `labels` and one for `planning`, each reaching OpenTofu as that module's token, and with `example-gandi-read` as the Gandi token

#### Scenario: Changed modules are applied with write access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu applied with a write token for `labels` as the `labels` module's token and `example-gandi-write` as the Gandi token
- **AND** with the same read tokens for `repos` and `planning` as the new plan was made with

### Requirement: Write access only for the modules the approved plan changes, after the plans agree
Write access SHALL be given only to modules the approved plan (the sealed plan the approver read)
changes, and only after the plans agree. No argument, setting or inherited value SHALL widen it.
The Gandi write token SHALL be read only when `dns` gets write access.

#### Scenario: Nothing set when Apply starts widens write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.labels.github_issue_label.bug`, with `MODULES=repos,labels,planning,dns`, `PLANNED_MODULES=repos,dns`, `TF_VAR_token_repos=ghs_example` and `TF_VAR_token_gandi=example-gandi` in its environment
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** no token of `tunnel49-tackler-repos` or `tunnel49-tackler-planning` is made, `gandi-write` is not read, and OpenTofu applied with read tokens for `repos` and `planning` and `example-gandi-read` as the Gandi token

#### Scenario: A plan that changes no credentialed module gives no write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.unit["weave"].google_project.this`, and again in which both change only the output `units`
- **THEN** each time the stage is applied, no write token is made and `gandi-write` is not read

#### Scenario: Plans that differ give no write access
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference
- **AND** no write token is made and `gandi-write` is not read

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
- **AND** OpenTofu gets `none` as the token of each of the modules `repos`, `labels` and `planning` and as the Gandi token

### Requirement: App keys stay in Cloud KMS
The command SHALL get every App token with a login that Cloud KMS signs with the App's own key,
found in `KEYRING` by its label `tackler-role=app-<role>`, and SHALL NOT fetch, read or hold an
App's private key or any secret but `gandi-read` and `gandi-write`.

#### Scenario: Each App's login is signed by its own key
- **WHEN** a valid stage 2 apply is made in which the key labelled `tackler-role=app-labels` is named `t49-lab3ls` and the one labelled `tackler-role=app-readonly` is named `t49-r3adon`
- **THEN** every token the fake GitHub API made for `tunnel49-tackler-readonly` was asked for with a login signed with `t49-r3adon`, and the token for `tunnel49-tackler-labels` with a login signed with `t49-lab3ls`
- **AND** no key is used to sign for another App, and no secret but `gandi-read` and `gandi-write` is read

#### Scenario: No private key reaches the job
- **WHEN** a valid stage 2 apply is made
- **THEN** no argument or environment of any `gcloud` or `tofu` call, and no file under the working directory afterwards, contains `PRIVATE KEY`
- **AND** the only Cloud KMS operations used are finding the keys and signing

### Requirement: Module credentials never show
The command SHALL ask the runner to mask each module credential and each App login before
anything could print it, and SHALL NOT print, write or pass on a command line any of them.

#### Scenario: Module credentials are masked and not shown
- **WHEN** a valid stage 2 apply is made
- **THEN** stdout holds a line `::add-mask::<credential>` for each module credential, written before the first `tofu` call that gets it
- **AND** no module credential appears anywhere else in stdout or stderr, in `GITHUB_STEP_SUMMARY`, in any argument of a `gcloud` or `tofu` call, or in any file under the working directory afterwards

#### Scenario: Module credentials are not shown when Apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1, and again but the new plan also updates `module.repos.github_repository.loom`
- **THEN** each time no module credential appears in stdout (except its `::add-mask::` line), stderr or `GITHUB_STEP_SUMMARY`

### Requirement: Every GitHub token the run made is revoked
Before it exits, the command SHALL ask GitHub to revoke every token it made, whatever the outcome.
A token that can't be revoked SHALL be reported as a warning that does not show it, and SHALL NOT
change the outcome.

#### Scenario: Tokens are revoked after an apply
- **WHEN** a valid stage 2 apply is made
- **THEN** each token the fake GitHub API made was revoked exactly once, with the token itself

#### Scenario: Tokens are revoked when the plans differ
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference and each token the fake GitHub API made was revoked

#### Scenario: Tokens are revoked when the apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1
- **THEN** the command exits 1 and each token the fake GitHub API made was revoked

#### Scenario: A token that can't be revoked is a warning
- **WHEN** a valid stage 2 apply is made but the fake GitHub API answers every revocation with status 500
- **THEN** the command exits 0 and the stage is applied
- **AND** stderr holds a line that starts with `::warning::` and contains `could not be revoked` and `expires within the hour`, and no token appears in it

### Requirement: A credential that can't be obtained stops Apply before anything is written
When a credential a module needs can't be obtained, the command SHALL stop before applying, with a
message that names the module and shows no credential, secret or response from GitHub or Google.

#### Scenario: A read credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the read token for `planning` with status 422 and the body `example-refusal`, and again but `gandi-read` can't be read
- **THEN** it stops with a message that contains `can't get read access for module planning` (the first time) or `can't get read access for module dns` (the second)
- **AND** the new plan is not made, nothing is applied, and no message contains `example-refusal`

#### Scenario: A write credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the write token for `labels`, and again but `gandi-write` can't be read
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `can't get write access for module labels` (or `dns`) and `nothing was applied to stage 2-workloads`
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
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-workloads: applied`, a section that starts with the line `## Stage 2-workloads: write access` and holds the lines `Write access: dns, labels` and `Read access only: planning, repos`

#### Scenario: The write access section stays when the apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1
- **THEN** `GITHUB_STEP_SUMMARY` holds the section `## Stage 2-workloads: write access` with the line `Write access: dns, labels`

#### Scenario: No write access is said too
- **WHEN** a valid stage 2 apply is made in which both plans change only the output `units`
- **THEN** that section holds the lines `Write access: none` and `Read access only: dns, labels, planning, repos`


## MODIFIED Requirements

### Requirement: Apply uses only the stage's read-write access
The command SHALL read the stage's state and make, read and apply plans with only the read-write
access of `tackler-<name>-rw@<SEED_PROJECT>.iam.gserviceaccount.com`, obtained by the command
from the job's Google Cloud sign-in, and SHALL pass OpenTofu no other Google credential, and no
GitHub or Gandi credential but the module credentials stage `2-workloads` gets. When that access
can't be obtained it SHALL stop before reading the state.

#### Scenario: The stage is applied with its read-write access
- **WHEN** a valid apply is made
- **THEN** the state of stage `1-resman` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com`
- **AND** no read-only account's access and no other stage's access is obtained

#### Scenario: The job's own credentials don't reach OpenTofu during Apply
- **WHEN** a valid apply is made with `GOOGLE_APPLICATION_CREDENTIALS=/tmp/job-creds.json`, `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** the stage is applied
- **AND** none of `job-creds.json`, `ya29.ambient`, `token.example`, `example-request-token`, `ghs_ambient`, `ghs_example` and `example-pat` reaches OpenTofu, which gets `none` as the token of each of the modules `repos`, `labels` and `planning` and as the Gandi token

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

### Requirement: The Apply workflow only runs the commands
`.github/workflows/apply.yaml` SHALL start only by hand with a plan ID, with no `if:`, no secret
and no step that obtains a GitHub or Gandi credential: only `stage apply` obtains them. In
environment `apply` and concurrency group `tackler-state` it SHALL check the operator, check the
plan ID, fetch and open the sealed plan, and only then sign in to Google once and run
`stage apply` once.

#### Scenario: Apply starts by hand with a plan ID
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** its `on:` holds `workflow_dispatch` and nothing else, with exactly one input, `plan`, which is required
- **AND** no line's key is `if:`, and its `name:` is `"Setup · Apply"`

#### Scenario: Apply's workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and the only actions its steps use are `actions/checkout`, `./.github/actions/install-toolchain`, `actions/download-artifact` and `google-github-actions/auth`
- **AND** the workflow's only permission is `contents: read`, and the job's only permissions are `contents: read`, `actions: read` and `id-token: write`

#### Scenario: Apply's steps run in order
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** after the checkout and the toolchain, its steps are, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
- **AND** no `run:` contains `tofu `

#### Scenario: The plan ID never reaches a shell line
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the steps that run `plan-id check-run` and `plan-id open` get `PLAN_ID` from `inputs.plan` through `env:`

#### Scenario: Apply is told the stage by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the stage and `PLANNED_GENERATION` through `env:` from the outputs `stage` and `state-generation` of the step that runs `plan-id open`
- **AND** it takes nothing from the output `modules`

#### Scenario: Plan and Apply never run at the same time
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** both have concurrency group `tackler-state` with `cancel-in-progress: false`, and the Apply job has `environment: apply`

#### Scenario: Apply gets the same inputs as Plan
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** the step that runs `stage apply` sets from repository variables (`vars.`) exactly the settings that the step that runs `stage plan-run` sets from them, each from the same variable, and `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** it gets nothing from `github.token`

## REMOVED Requirements

### Requirement: Stage 2 is not applied yet
**Reason**: Apply now gets the GitHub and Gandi access stage `2-workloads` needs: read access for
every module for the new plan, write access for the changed modules after the plans agree, all
revoked when the run ends (the requirements added above).
**Migration**: `stage apply 2-workloads` applies the stage like any other; its run needs the
stage 2 settings (`KEYRING`, and `GITHUB_API_URL` and `GITHUB_REPOSITORY_OWNER`, which Actions
sets) and the App manifests and client IDs in `config/github/apps/`.
