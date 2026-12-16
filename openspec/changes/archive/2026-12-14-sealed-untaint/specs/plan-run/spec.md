## MODIFIED Requirements

### Requirement: Run the Plan with `stage plan-run`
The command `stage plan-run` SHALL run the Plan over the stages from the current directory and
exit 0 when every stage it reached was planned, whether or not a stage has changes, except that a
run given objects to untaint stops at an earlier stage with changes (spec `stage-untaint`). It
SHALL take no further argument and no flag.

#### Scenario: A run that finds changes succeeds
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** the command exits 0

#### Scenario: A run that finds no changes succeeds
- **WHEN** a valid run is made and no stage has changes
- **THEN** the command exits 0

#### Scenario: Wrong arguments to plan-run
- **WHEN** the command is run as `stage plan-run 1-resman`, `stage plan-run --all` or `stage plan-run -refresh=true`
- **THEN** it exits 2 and prints a usage line `usage: stage plan-run` on stderr
- **AND** it uses no stage and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-bootstrap`, `1-resman`, `2-workloads`, each as
`stage plan <stage>` plans it but the stage named to untaint in, which is planned against an
untainted copy of its state (spec `stage-untaint`), and SHALL use no stage after the first stage
whose plan has changes, or after the stage named to untaint in.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** stage `0-bootstrap` is planned, then stage `1-resman`
- **AND** stage `2-workloads` is not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-bootstrap`, `1-resman` and `2-workloads` are planned, in that order

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and no stage has changes
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, the one labelled `tackler-role=state-<n>-<name>` on the key ring (`…/key-<n>`), as `stage-plan` encrypts them, and with no other stage's key
- **AND** only stage `0-bootstrap` is given the inputs `state_keys` and `app_keys`, as `stage-plan` gives them

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `1-resman` has changes, and `tofu/0-bootstrap/plan.tfplan` and `tofu/2-workloads/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/1-resman/plan.tfplan` exists and neither `tofu/0-bootstrap/plan.tfplan` nor `tofu/2-workloads/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-workloads` has changes, and a GitHub App token (`ghs_example`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-workloads` is planned with the placeholder `none` as every module's GitHub token
- **AND** none of `ghs_example` and `ghs_ambient` reaches OpenTofu

### Requirement: The run page says what was planned and what comes next
The run SHALL append to `GITHUB_STEP_SUMMARY` the section `stage plan` writes for each planned
stage (for the stage named to untaint in, with the objects to untaint, as spec `stage-untaint`
says), in order, then one section on the stage to apply: the stages not planned and that the next
run plans them, the modules needing write access when it is `2-workloads`, or nothing to apply.

#### Scenario: The run page of a run that stops at stage 1
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds a `## Stage 0-bootstrap` section, then a `## Stage 1-resman` section, then a section that starts with `## Stage to apply: 1-resman` and holds the line `Not planned: 2-workloads. The next Plan run plans them, after 1-resman is applied.`
- **AND** it holds no `## Stage 2-workloads` section and no line starting with `Modules that need write access at Apply`

#### Scenario: The run page of a run that stops at stage 0
- **WHEN** a valid run is made and stage `0-bootstrap` has changes
- **THEN** the last section starts with `## Stage to apply: 0-bootstrap` and holds the line `Not planned: 1-resman, 2-workloads. The next Plan run plans them, after 0-bootstrap is applied.`

#### Scenario: The run page when stage 2 is to apply
- **WHEN** a valid run is made and stage `2-workloads` has changes in modules `repos` and `labels`
- **THEN** the last section starts with `## Stage to apply: 2-workloads` and holds the line `Modules that need write access at Apply: labels, repos`
- **AND** it holds no line starting with `Not planned`

#### Scenario: The run page when stage 2 is to apply with changes outside any module
- **WHEN** a valid run is made and stage `2-workloads` has changes only outside any module
- **THEN** the last section holds the line `Modules that need write access at Apply: none`

#### Scenario: The run page when nothing changed
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds the sections `## Stage 0-bootstrap`, `## Stage 1-resman` and `## Stage 2-workloads`, in order, then a section that starts with `## Nothing to apply` and holds the line `No stage has changes.`

#### Scenario: No "root" on the run page
- **WHEN** any of the runs in this spec is made, with fakes whose own output does not contain `root`
- **THEN** none of stdout, stderr, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` contains `root` (any case), `Roots to plan` or `Changes made outside Tackler`

### Requirement: No setting changes which stages are planned or how
The run SHALL NOT read any argument, setting or environment variable that selects stages, skips a
stage, or changes how a stage is planned, other than the stage to untaint in and the objects to
untaint (spec `stage-untaint`); main's settings for this have no effect.

#### Scenario: Main's selection and refresh settings have no effect
- **WHEN** a valid run is made with `ROOTS=2-workloads`, `STAGES=2-workloads`, `REFRESH=full`, `IDENTITY=rw` and `STATE_KEY=projects/x/locations/y/keyRings/z/cryptoKeys/other` set, and stage `1-resman` has changes
- **THEN** the same stages are planned, in the same order, with the same keys and read-only access, and the results are the same as in the run without them

### Requirement: The Plan workflow only runs the command
`.github/workflows/plan.yaml` SHALL start by hand or on a push to `main`, with no inputs but
the untaint inputs (spec `stage-untaint`), no `if:` condition, no GitHub App or Gandi token and no secret. It SHALL sign in to Google Cloud
once, as the `plan` environment and as no stage's account, SHALL plan only by running
`stage plan-run` once after that, in environment `plan` and concurrency group `tackler-state`,
and SHALL then keep what the command sealed for Apply for one day.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line's key is `if:`, the only `inputs:` key is under `workflow_dispatch` and holds exactly the two untaint inputs (spec `stage-untaint`), its `on:` holds `workflow_dispatch` and `push` with branches `[main]` and nothing else, and its `name:` is `"Setup · Plan"`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and its only permissions are `contents: read` and `id-token: write`

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan` and concurrency group `tackler-state`

#### Scenario: The workflow signs in once, as the plan environment
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for a day
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention one day, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

### Requirement: Nothing is kept for Apply when there is nothing to apply
When no stage has changes and no object is to be untainted, or the run stops, the run SHALL show
no plan ID and SHALL leave no
`sealed-plan/`, removing one left by an earlier run.

#### Scenario: No plan ID when nothing changed
- **WHEN** a valid run is made, no stage has changes, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the command exits 0, no line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, and `sealed-plan/` does not exist afterwards

#### Scenario: No plan ID when the run stops
- **WHEN** a valid run is made, stage `1-resman`'s plan fails, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the run stops and `sealed-plan/` does not exist afterwards
