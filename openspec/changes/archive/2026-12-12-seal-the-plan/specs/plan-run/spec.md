# Spec Delta

## MODIFIED Requirements

### Requirement: The run's settings are checked before anything is called
Before using any stage the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`, `GITHUB_OUTPUT`,
`GITHUB_STEP_SUMMARY`, and the run's number `GITHUB_RUN_ID` and commit `GITHUB_SHA`, and SHALL
stop naming every one that is missing or malformed. From this change on, a valid run also has
`GITHUB_RUN_ID=555` and `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333`.

#### Scenario: Run settings are missing
- **WHEN** a valid run is made with both `SEED_PROJECT` and `GITHUB_OUTPUT` unset
- **THEN** it stops with one message that names both settings
- **AND** it uses no stage

#### Scenario: A run setting is malformed
- **WHEN** a valid run is made with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names `STATE_BUCKET`
- **AND** it uses no stage

#### Scenario: The run's number or commit is missing or malformed
- **WHEN** a valid run is made with `GITHUB_RUN_ID` unset and `GITHUB_SHA=main`, or with `GITHUB_RUN_ID=12a` and `GITHUB_SHA` unset
- **THEN** it stops with one message that names both `GITHUB_RUN_ID` and `GITHUB_SHA`
- **AND** it uses no stage, even when no stage would have changes

### Requirement: The Plan workflow only runs the command
`.github/workflows/plan.yaml` SHALL start by hand or on a push to `main`, with no inputs, no
`if:` condition, no GitHub App or Gandi token and no secret. It SHALL sign in to Google Cloud
once, as the `plan` environment and as no stage's account, SHALL plan only by running
`stage plan-run` once after that, in environment `plan` and concurrency group `tackler-state`,
and SHALL then keep what the command sealed for Apply for one day.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line's key is `inputs:` or `if:`, its `on:` holds `workflow_dispatch` and `push` with branches `[main]` and nothing else, and its `name:` is `"Setup · Plan"`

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

## ADDED Requirements

### Requirement: A run with a stage to apply seals it for Apply
When the run reports a stage to apply, it SHALL write to `sealed-plan/` exactly that stage's
saved plan, dependency lock and provider directory, under `sealed-plan/<stage>/`, and the record
`plan-meta.json` of the run, and nothing else. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json`, `1-resman/plan.tfplan`, `1-resman/.terraform.lock.hcl` and the files under `1-resman/.terraform/`, each with the same content as the file of that name in `tofu/1-resman/`
- **AND** nothing of stage `0-bootstrap` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-workloads` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, at commit `aaaabbbbccccddddeeeeffff0000111122223333`
- **THEN** `plan-id open` reports `stage=2-workloads`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-bootstrap` has changes, and `sealed-plan/1-resman/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-bootstrap/`

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the run's number,
a dash and 16 lower-case hexadecimal digits, say how to apply it, and say that it holds only while
main stays at the planned commit.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** the section that starts with `## Stage to apply: 1-resman` holds a line that matches ``^Plan ID: `555-[0-9a-f]{16}`$``
- **AND** it holds the line `To apply it, start Setup · Apply with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main is at aaaabbbbcccc, and for one day. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-workloads` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, and the plan ID appears nowhere in `GITHUB_OUTPUT`

### Requirement: Nothing is kept for Apply when there is nothing to apply
When no stage has changes, or the run stops, the run SHALL show no plan ID and SHALL leave no
`sealed-plan/`, removing one left by an earlier run.

#### Scenario: No plan ID when nothing changed
- **WHEN** a valid run is made, no stage has changes, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the command exits 0, no line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, and `sealed-plan/` does not exist afterwards

#### Scenario: No plan ID when the run stops
- **WHEN** a valid run is made, stage `1-resman`'s plan fails, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the run stops and `sealed-plan/` does not exist afterwards

### Requirement: The plan ID changes with anything sealed
The plan ID SHALL depend only on what is sealed, so two runs that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `1-resman` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `1-resman` has changes is made again with exactly one of these different: the saved plan's content, the dependency lock's content, the provider binary's content, an extra file under `.terraform/` left by `tofu init`, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the commit (`1111222233334444555566667777888899990000`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `556-`
