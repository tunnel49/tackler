## RENAMED Requirements

- FROM: `### Requirement: The Plan workflow only runs the command, on every branch`
- TO: `### Requirement: The Plan workflow only runs the command, before a merge or by hand`

## MODIFIED Requirements

### Requirement: The Plan workflow only runs the command, before a merge or by hand
`.github/workflows/plan.yaml` SHALL start by hand or on a push to any branch but `main`, with no inputs but
the untaint inputs (spec `stage-untaint`), no `if:` in the job `plan`, no GitHub App or Gandi token and no secret. It SHALL sign in to Google Cloud
once, as the `plan` environment and as no stage's account, SHALL plan only by running
`stage plan-run` once after that, in environment `plan`,
and SHALL then keep what the command sealed for Apply for seven days. It SHALL restore no cache.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line of the job `plan` has the key `if:`, the only `inputs:` key is under `workflow_dispatch` and holds exactly the two untaint inputs (spec `stage-untaint`), its `on:` holds `workflow_dispatch` and `push` that ignores the branch `main` only (any other branch, no tag) and nothing else, and its `name:` is `"Setup · Plan"`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), its own permissions are only `contents: read`, `id-token: write` and `issues: write`, and the job `plan` has none of its own

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan`

#### Scenario: The workflow signs in once, as the plan environment
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for seven days
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention seven days, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

#### Scenario: The workflow restores no cache
- **WHEN** `.github/workflows/plan.yaml` and `.github/actions/install-toolchain/action.yaml` are read as text
- **THEN** no step uses `actions/cache` or an action that restores a cache of its own (`actions/setup-go`, `actions/setup-node`)

### Requirement: A branch's run page says to merge first
On another branch than `main` (`GITHUB_REF`), the run page SHALL show the plan ID as on `main`, and
SHALL say to merge the branch before starting Apply and what to do when Apply refuses the plan ID.

#### Scenario: The plan ID on a branch's run page
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/feature` and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the plan ID as on main, and after an empty line the next line is `To apply it, merge this branch first, then [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. If Apply refuses it, start Setup · Plan on main and use its plan ID.`
