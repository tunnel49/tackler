## ADDED Requirements

### Requirement: The plan is shown on the pull request
A Plan run of another branch than `main` SHALL keep one comment on the branch's open pull request
whose newest commit is the one planned: written the first time, updated after that. The comment
SHALL name the commit and link the run, and SHALL hold the run page's text, plan ID included, only
when the Plan succeeded. A job `comment` SHALL write it, after the job `plan`, and SHALL be the only
one that may write to pull requests; it SHALL check out no code.

#### Scenario: The comment job runs apart from the planned code
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the job `comment` needs `plan`, runs unless the run is cancelled and not for `main`, has only the permission `pull-requests: write`, no `environment:`, and no step with `uses:`
- **AND** no other line of the workflow contains `pull-requests:`

#### Scenario: One comment, updated on each push
- **WHEN** the job `comment` runs for a planned commit that is the newest of open pull request 7
- **THEN** it writes a comment on pull request 7, or edits the one it wrote before, with the commit, a link to the run, and the run page's text

#### Scenario: The Plan failed
- **WHEN** the job `comment` runs after a job `plan` that failed
- **THEN** the comment says that the Plan failed and links the run, and holds nothing of the run page's text

#### Scenario: No open pull request at the planned commit
- **WHEN** the job `comment` runs and no open pull request of the branch has the planned commit as its newest
- **THEN** it writes no comment and succeeds

#### Scenario: A plan too long for a comment
- **WHEN** the run page's text is longer than 60,000 bytes
- **THEN** the comment says that the plan is too long and holds only the text from "Stage to apply" on, plan ID included

## MODIFIED Requirements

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
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention seven days, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

#### Scenario: The workflow restores no cache
- **WHEN** `.github/workflows/plan.yaml` and `.github/actions/install-toolchain/action.yaml` are read as text
- **THEN** no step uses `actions/cache` or an action that restores a cache of its own (`actions/setup-go`, `actions/setup-node`)

### Requirement: The Plan workflow keeps the steps issue
After keeping the sealed plan, `.github/workflows/plan.yaml` SHALL run `manual-issue` (spec
`manual-steps-issue`) with the job's own GitHub token, in the directory where `stage plan-run`
left `manual-steps.json`. No other step of the job `plan` SHALL get the GitHub token.

#### Scenario: The workflow keeps the steps issue
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `manual-issue`, after the step that keeps the sealed plan, with `GITHUB_TOKEN: ${{ github.token }}`
- **AND** no other line of the job `plan` contains `github.token`
