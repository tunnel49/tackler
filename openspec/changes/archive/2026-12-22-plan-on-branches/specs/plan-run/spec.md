## ADDED Requirements

### Requirement: The Plan workflow only runs the command, on every branch
`.github/workflows/plan.yaml` SHALL start by hand or on a push to any branch, with no inputs but
the untaint inputs (spec `stage-untaint`), no `if:` condition, no GitHub App or Gandi token and no secret. It SHALL sign in to Google Cloud
once, as the `plan` environment and as no stage's account, SHALL plan only by running
`stage plan-run` once after that, in environment `plan`,
and SHALL then keep what the command sealed for Apply for seven days. It SHALL restore no cache of an earlier run.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line's key is `if:`, the only `inputs:` key is under `workflow_dispatch` and holds exactly the two untaint inputs (spec `stage-untaint`), its `on:` holds `workflow_dispatch` and `push` with branches `['**']` (any branch, no tag) and nothing else, and its `name:` is `"Setup · Plan"`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and its only permissions are `contents: read`, `id-token: write` and `issues: write`

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan`

#### Scenario: The workflow signs in once, as the plan environment
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for seven days
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention seven days, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

#### Scenario: The workflow restores no cache
- **WHEN** `.github/workflows/plan.yaml` and `.github/actions/install-toolchain/action.yaml` are read as text
- **THEN** no step uses `actions/cache` or an action that restores a cache of its own (`actions/setup-go`, `actions/setup-node`)

### Requirement: The run knows its branch
Before using any stage the run SHALL check that `GITHUB_REF`, the ref it runs on, is set, and SHALL
stop naming it when it is missing. A valid run has `GITHUB_REF=refs/heads/main`.

#### Scenario: The run's branch is missing
- **WHEN** a valid run is made with `GITHUB_REF` unset
- **THEN** it stops with a message that names `GITHUB_REF`
- **AND** it uses no stage

### Requirement: A branch's run page says to merge first
On another branch than `main` (`GITHUB_REF`), the run page SHALL show the plan ID as on `main`, and
SHALL say to merge the branch before starting Apply and what to do when Apply refuses the plan ID.

#### Scenario: The plan ID on a branch's run page
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/feature` and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the plan ID as on main, and after an empty line the next line is `To apply it, merge this branch first, then [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. If Apply refuses it, use the plan ID of main's own Setup · Plan run.`

## MODIFIED Requirements

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the run's number,
a colon and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main has the planned files, whichever commit holds them.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^555:[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-github` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`

## REMOVED Requirements

### Requirement: The Plan workflow only runs the command
**Reason**: Plan runs on every branch, and keeps the sealed plan for seven days instead of one.
**Migration**: "The Plan workflow only runs the command, on every branch" holds every scenario, with the concurrency group in spec `stage-apply`, "Plan and Apply never run at the same time".
