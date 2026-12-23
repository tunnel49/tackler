## REMOVED Requirements

### Requirement: The Apply workflow names the key ring, not the keys
**Reason**: The settings come from `bootstrap.env`.

**Migration**: None.

## ADDED Requirements

### Requirement: The Apply workflow takes its settings from the branch `environment`
`.github/workflows/apply.yaml` SHALL take its settings as `.github/workflows/plan.yaml` does (spec
`plan-run`): `ALERT_EMAIL` from its repository variable, and the ones the bootstrap run made from `bootstrap.env` on the
branch `environment` only.

#### Scenario: Apply's settings come from the branch `environment`
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** of repository variables (`vars.`) the file reads only `ALERT_EMAIL`, from `vars.GCP_ALERT_EMAIL`
- **AND** the step that runs `stage apply` gets nothing from `github.token`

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
- **THEN** the job `apply`'s steps are, after the checkout and the toolchain, and other than the ones that build Tackler's GitHub provider and the sign-in image, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `requeue-plans`, which gets `GITHUB_TOKEN` from `github.token` through `env:`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; the two that get the settings from the branch `environment`; one that uses `google-github-actions/auth`, pinned by commit hash, with no `service_account`; and one whose `run:` contains `stage apply`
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
- **THEN** Plan's workflow has, for a run on `main`, concurrency group `tackler-state`, and for a run on another branch a group that holds the run's own number and so no other run, with `cancel-in-progress: false` and `queue: max`, and Apply's job `apply` has concurrency group `tackler-state` with `cancel-in-progress: false`, `queue: max` and `environment: apply`
- **AND** Apply has no other concurrency group, at the workflow's level or in another job
