## MODIFIED Requirements

### Requirement: Write access only for the modules the approved plan changes, after the plans agree
Write access SHALL be given only to modules the approved plan (the sealed plan the approver read)
changes, and only after the plans agree. No argument, setting or inherited value SHALL widen it.
The Gandi write token SHALL be read only when `dns` gets write access.

#### Scenario: Nothing set when Apply starts widens write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.labels.github_label.bug`, with `MODULES=repos,labels,planning,dns`, `PLANNED_MODULES=repos,dns`, `TF_VAR_token_repos=ghs_example` and `TF_VAR_token_gandi=example-gandi` in its environment
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** no token of `tunnel49-tackler-repos` or `tunnel49-tackler-planning` is made, `gandi-write` is not read, and OpenTofu applied with read tokens for `repos` and `planning` and `example-gandi-read` as the Gandi token

#### Scenario: A plan that changes no credentialed module gives no write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.unit["weave"].google_project.this`, and again in which both change only the output `units`
- **THEN** each time the stage is applied, no write token is made and `gandi-write` is not read

#### Scenario: Plans that differ give no write access
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference
- **AND** no write token is made and `gandi-write` is not read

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
- **THEN** after the checkout and the toolchain, its steps other than the one that builds Tackler's GitHub provider are, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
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

## ADDED Requirements

### Requirement: Apply installs Tackler's provider from the checked-out code
The Apply workflow SHALL build Tackler's GitHub provider from the checked-out code before the
Google sign-in, as the Plan workflow does, and OpenTofu SHALL install it from that build only.

#### Scenario: Apply installs Tackler's provider from the checked-out code
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step builds Tackler's GitHub provider from the checked-out code, as the Plan workflow's step does, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider
