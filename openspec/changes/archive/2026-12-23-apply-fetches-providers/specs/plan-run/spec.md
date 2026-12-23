## MODIFIED Requirements

### Requirement: A run with a stage to apply seals it for Apply
When the run reports a stage to apply, it SHALL write to `sealed-plan/` exactly that stage's
saved plan, under `sealed-plan/<stage>/`, for stage
`2-github` also the record of the modules it left out and why, and the record
`plan-meta.json` of the run, and nothing else: no provider and no dependency lock. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json` and `2-project-factory/plan.tfplan`, with the same content as `tofu/2-project-factory/plan.tfplan`
- **AND** nothing of stage `0-org-setup` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-github` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, in a checkout with the tree `bbbbccccddddeeeeffff00001111222233334444`
- **THEN** `plan-id open` reports `stage=2-github`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-org-setup` has changes, and `sealed-plan/2-project-factory/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-org-setup/`

#### Scenario: The modules left out are sealed for Apply
- **WHEN** a valid run is made in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing, `plan-id open` is given its plan ID and a copy of its `sealed-plan/` in a checkout with the tree `bbbbccccddddeeeeffff00001111222233334444`, and `stage apply 2-github` (spec `stage-apply`) is then made in that directory
- **THEN** `stage apply` leaves out module `planning` and no other, and its run page gives the reason the Plan run's page gave

### Requirement: The plan ID changes with anything sealed
The plan ID SHALL depend only on what is sealed, so two runs that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: The same files at another commit give the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes, one with `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` and one with `GITHUB_SHA=1111222233334444555566667777888899990000`
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `2-project-factory` has changes is made again with exactly one of these different: the saved plan's content, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the checkout's tree (`2222333344445555666677778888999900001111`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `556-`

#### Scenario: Different modules left out give a different plan ID
- **WHEN** a valid run in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing is made again with the same answers from the fakes but `config/github/apps/repos.client-id` missing too
- **THEN** its run page shows a different plan ID from the first run's

### Requirement: Plan installs Tackler's provider from the checked-out code
The Plan workflow SHALL build Tackler's GitHub provider from the checked-out commit before the
Google sign-in, and OpenTofu SHALL install it from that local build only, never from a registry
or a download, as a file, not a link to the build. Every other
provider a stage needs SHALL be installed at the version and with a hash the stage's committed
dependency lock names, from the registry.

#### Scenario: The workflow builds the provider before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds Tackler's GitHub provider from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

#### Scenario: Stage 2 is initialised with the built provider and nothing fetched
- **WHEN** Tackler's provider is built as the Plan workflow builds it, and `tofu/2-github/` is then initialised with that build's settings, refusing to change the dependency lock, a mirror standing in for the registry for every other provider, and every network proxy pointing at a closed port
- **THEN** the initialisation succeeds, and the dependency lock names `tunnel49.local/tackler/github`
- **AND** `tofu/2-github/.terraform/` holds the provider as a regular file with the build's content, and no link to anything outside `tofu/2-github/`
- **AND** every other provider is installed at the version the committed dependency lock names, and the lock's hashes for it are unchanged

### Requirement: The Plan workflow only runs the command, on every branch
`.github/workflows/plan.yaml` SHALL start by hand or on a push to any branch, with no inputs but
the untaint inputs (spec `stage-untaint`), no `if:` in the job `plan`, no GitHub App or Gandi token and no secret. It SHALL sign in to Google Cloud
once, as the `plan` environment and as no stage's account, SHALL plan only by running
`stage plan-run` once after that, in environment `plan`,
and SHALL then keep what the command sealed for Apply for seven days. It SHALL restore no cache.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line of the job `plan` has the key `if:`, the only `inputs:` key is under `workflow_dispatch` and holds exactly the two untaint inputs (spec `stage-untaint`), its `on:` holds `workflow_dispatch` and `push` with branches `['**']` (any branch, no tag) and nothing else, and its `name:` is `"Setup · Plan"`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), its own permissions are only `contents: read`, `id-token: write` and `issues: write`, and the job `plan` has none of its own

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan`

#### Scenario: The workflow signs in once, as the plan environment
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for seven days
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention seven days, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

#### Scenario: The workflow restores no cache
- **WHEN** `.github/workflows/plan.yaml` and `.github/actions/install-toolchain/action.yaml` are read as text
- **THEN** no step uses `actions/cache` or an action that restores a cache of its own (`actions/setup-go`, `actions/setup-node`)
