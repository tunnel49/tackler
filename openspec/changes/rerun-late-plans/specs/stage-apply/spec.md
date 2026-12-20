## MODIFIED Requirements

### Requirement: The Apply workflow only runs the commands
`.github/workflows/apply.yaml` SHALL start only by hand with a plan ID, with no `if:`, no secret
and no step that obtains a GitHub or Gandi credential: only `stage apply` obtains them. Its job
`apply`, in environment `apply` and concurrency group `tackler-state`, SHALL check the operator,
check the plan ID, fetch and open the sealed plan, and only then sign in to Google once and run
`stage apply` once.

#### Scenario: Apply starts by hand with a plan ID
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** its `on:` holds `workflow_dispatch` and nothing else, with exactly one input, `plan`, which is required
- **AND** no line's key is `if:`, and its `name:` is `"Setup · Apply"`

#### Scenario: Apply's workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and the only actions its steps use are `actions/checkout`, `./.github/actions/install-toolchain`, `actions/download-artifact` and `google-github-actions/auth`
- **AND** the workflow's only permission is `contents: read`, the job `apply`'s only permissions are `contents: read`, `actions: write` and `id-token: write`, the job `cancel-plans`'s only permissions are `contents: read` and `actions: write`, and no other block sets permissions

#### Scenario: Apply's steps run in order
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the job `apply`'s steps are, after the checkout and the toolchain, and other than the ones that build Tackler's GitHub provider and the sign-in image, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `requeue-plans`, which gets `GITHUB_TOKEN` from `github.token` and `PLAN_RUNS` from the output `late` of the job `cancel-plans` through `env:`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
- **AND** no `run:` in the workflow contains `tofu `

#### Scenario: The plan ID never reaches a shell line
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the steps that run `plan-id check-run` and `plan-id open` get `PLAN_ID` from `inputs.plan` through `env:`

#### Scenario: Apply is told the stage by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the stage and `PLANNED_GENERATION` through `env:` from the outputs `stage` and `state-generation` of the step that runs `plan-id open`
- **AND** it takes nothing from the output `modules`

#### Scenario: Plan and Apply never run at the same time
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** Plan's workflow has concurrency group `tackler-state` with `cancel-in-progress: false` and `queue: max`, and Apply's job `apply` has concurrency group `tackler-state` with `cancel-in-progress: false`, `queue: max` and `environment: apply`
- **AND** Apply has no other concurrency group, at the workflow's level or in another job

#### Scenario: Apply gets the same inputs as Plan
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** the step that runs `stage apply` sets from repository variables (`vars.`) exactly the settings that the step that runs `stage plan-run` sets from them, each from the same variable, and `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** it gets nothing from `github.token`

## ADDED Requirements

### Requirement: Apply re-runs the Plans that arrived after it started
Once its job `apply` holds the group `tackler-state` and has checked the operator, Apply SHALL
re-run, before any other check, the Plan runs that `cancel-plans` cancelled and handed on as
late (spec `requeue-plans`), so they run after the Apply whether it succeeds or fails. Plan runs
created before the Apply started SHALL NOT run again. A run waiting for the group SHALL never be
replaced by a later one.

#### Scenario: Apply re-runs the late Plans behind itself
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the job `cancel-plans` has the output `late` from its step that runs `cancel-plans`, and the job `apply`'s step that runs `requeue-plans` comes directly after its step that runs `require-operator` and before every other step but the checkout and the toolchain
- **AND** no step of the job `cancel-plans` runs `requeue-plans`
