## MODIFIED Requirements

### Requirement: The run reports at most one stage to apply
After the last stage it plans, the run SHALL append to `GITHUB_OUTPUT` exactly the lines `stage`,
`changes`, `modules` and `state-generation`, describing the stage with changes, or that there is
none, and, when it planned stage `2-workloads`, the line `manual-steps`: the modules stage 2 left
out, each with its reason as the run page gives it, as one JSON list of objects with `module` and
`reason` (`[]` when none was left out).

#### Scenario: Outputs of a run that stops at a stage
- **WHEN** a valid run is made and stage `1-resman` has changes in modules `labels` and `repos`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=1-resman`, `changes=true`, `modules=labels,repos` and `state-generation=1700000000000002`

#### Scenario: Outputs of a run with nothing to apply
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=`, `changes=false`, `modules=`, `state-generation=` and `manual-steps=[]`

#### Scenario: Outputs of a run that leaves out a module
- **WHEN** a valid run is made of the repository's own `tofu/2-workloads/` with `config/github/apps/planning.client-id` missing, and stage `2-workloads` has changes in module `labels`
- **THEN** `GITHUB_OUTPUT` holds a line that starts with `manual-steps=` whose JSON is a list of one object with `module` `planning` and the reason the run page's line for `planning` gives

#### Scenario: Run outputs are appended, not overwritten
- **WHEN** a valid run is made and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` already hold text
- **THEN** that text is kept and the run's results follow it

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
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and its only permissions are `contents: read`, `id-token: write` and `issues: write`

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

### Requirement: The Plan workflow keeps the steps issue
After keeping the sealed plan, `.github/workflows/plan.yaml` SHALL run `manual-issue` (spec
`manual-steps-issue`) with the job's own GitHub token and the `manual-steps` output of
`stage plan-run`. Only that step SHALL get the GitHub token.

#### Scenario: The workflow keeps the steps issue
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `manual-issue`, after the step that keeps the sealed plan, with `GITHUB_TOKEN: ${{ github.token }}` and `MANUAL_STEPS` set from the `manual-steps` output of the step that runs `stage plan-run`
- **AND** no other line contains `github.token`
