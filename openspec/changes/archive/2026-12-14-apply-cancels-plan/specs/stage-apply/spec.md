## ADDED Requirements

### Requirement: Apply cancels the Plan runs that haven't finished before it waits
`.github/workflows/apply.yaml` SHALL start with a job `cancel-plans` that checks the operator and
then runs `cancel-plans` (spec `cancel-plans`), with no environment, no Google sign-in and no
concurrency group, and its job `apply` SHALL need that job. So an Apply never waits for a Plan,
which it would leave out of date anyway, and doesn't apply when the Plans couldn't be cancelled.

#### Scenario: Apply's first job cancels the Plan runs
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** it has exactly two jobs, `cancel-plans` and `apply`, and `apply` has `needs: cancel-plans`
- **AND** the job `cancel-plans` has no `environment:` and no `concurrency:`, and its steps are, in this order and each exactly once: one that uses `actions/checkout`, pinned by commit hash; one that uses `./.github/actions/install-toolchain`; one whose `run:` contains `require-operator`; and one whose `run:` contains `cancel-plans`, which gets `GITHUB_TOKEN` from `github.token` through `env:`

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
- **AND** the workflow's only permission is `contents: read`, the job `apply`'s only permissions are `contents: read`, `actions: read` and `id-token: write`, the job `cancel-plans`'s only permissions are `contents: read` and `actions: write`, and no other block sets permissions

#### Scenario: Apply's steps run in order
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the job `apply`'s steps are, after the checkout and the toolchain, and other than the ones that build Tackler's GitHub provider and the sign-in image, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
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
- **THEN** Plan's workflow has concurrency group `tackler-state` with `cancel-in-progress: false`, and Apply's job `apply` has concurrency group `tackler-state` with `cancel-in-progress: false` and `environment: apply`
- **AND** Apply has no other concurrency group, at the workflow's level or in another job

#### Scenario: Apply gets the same inputs as Plan
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** the step that runs `stage apply` sets from repository variables (`vars.`) exactly the settings that the step that runs `stage plan-run` sets from them, each from the same variable, and `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** it gets nothing from `github.token`

### Requirement: Apply installs Tackler's provider from the checked-out code
The Apply workflow's job `apply` SHALL build Tackler's GitHub provider from the checked-out code
before the Google sign-in, as the Plan workflow does, and OpenTofu SHALL install it from that
build only.

#### Scenario: Apply installs Tackler's provider from the checked-out code
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` builds Tackler's GitHub provider from the checked-out code, as the Plan workflow's step does, after that job's step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

### Requirement: Apply builds the sign-in image from the checked-out code
The Apply workflow's job `apply` SHALL build the sign-in image (spec `signin-image`) from the
checked-out code before the Google sign-in, as the Plan workflow does, so that `stage apply` gets
its digest and layout from that build only.

#### Scenario: Apply builds the image before signing in
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` builds the sign-in image from the checked-out code, as the Plan workflow's step does, after that job's step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step sets `SIGNIN_IMAGE` or `SIGNIN_IMAGE_LAYOUT` from anything but that build, and no step pushes an image or uses a container tool
