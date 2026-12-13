## ADDED Requirements

### Requirement: Apply pushes the console image before applying it
When the approved plan creates or changes the Cloud Run service `console`, `stage apply` SHALL,
once the plans agree and before applying, push the image built in the job to the image reference
that plan names, with the stage's read-write access; it SHALL push nothing for another plan, and
stop, applying nothing, when the built image is not the planned one or the push fails. A stage
that declares `console_image` SHALL get it as at Plan.

#### Scenario: The planned image is pushed before the apply
- **WHEN** a valid apply of stage `0-bootstrap` is made whose approved and new plans create the service `console` with image `europe-north1-docker.pkg.dev/example-seed/tackler/console@<digest>`, and the job's built image (`CONSOLE_IMAGE`, `CONSOLE_IMAGE_DIR`) has that digest
- **THEN** the image is pushed to that repository by digest, with the stage's read-write token, after the new plan and before `tofu apply`, and the stage is applied

#### Scenario: A plan that doesn't touch the service pushes nothing
- **WHEN** a valid apply is made whose plans don't change the service `console`
- **THEN** nothing is sent to the registry and the stage is applied

#### Scenario: Another image than the planned one stops Apply
- **WHEN** the plans create the service with an image digest other than `CONSOLE_IMAGE`
- **THEN** it stops with a message naming both digests, nothing is pushed and nothing is applied

#### Scenario: A push the registry refuses stops Apply
- **WHEN** the registry refuses the upload with 403 and a message
- **THEN** it stops with the registry's status and message, and nothing is applied

#### Scenario: Plans that differ push nothing
- **WHEN** the plans differ and the approved one creates the service
- **THEN** nothing is sent to the registry

#### Scenario: Stage 0's Apply gets the image as Plan did
- **WHEN** a valid apply of stage `0-bootstrap` is made with `tofu/0-bootstrap/` declaring `console_image`, `CONSOLE_IMAGE` set and the state holding `google_artifact_registry_repository.console`
- **THEN** every `tofu` call that plans gets `console_image` = `CONSOLE_IMAGE`

### Requirement: Apply builds the console image from the checked-out code
The Apply workflow SHALL build the console image from the checked-out code before the Google
sign-in, as the Plan workflow does.

#### Scenario: Apply builds the console image
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step runs `build-console`, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`

## MODIFIED Requirements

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
- **THEN** after the checkout and the toolchain, its steps other than the ones that build Tackler's GitHub provider and the console image are, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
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
