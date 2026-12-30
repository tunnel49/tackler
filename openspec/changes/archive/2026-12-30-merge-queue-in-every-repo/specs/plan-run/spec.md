## MODIFIED Requirements

### Requirement: The Plan workflow only runs the command, before a merge or by hand
`.github/workflows/plan.yaml` SHALL start by hand, on a push to any branch but `main`, or in the merge queue, with only
the untaint inputs (spec `stage-untaint`), no `if:` in the job `plan`, no GitHub App or Gandi token and no secret. It
SHALL sign in to Google Cloud once, as the environment `plan` and no stage's account, SHALL plan only by one
`stage plan-run` after that, and SHALL keep what it sealed for Apply for seven days. It SHALL restore no cache.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line of the job `plan` has the key `if:`, the only `inputs:` key is under `workflow_dispatch` and holds exactly the two untaint inputs (spec `stage-untaint`), its `on:` holds `workflow_dispatch`, `push` that ignores the branches `main` and `gh-readonly-queue/**` only (any other branch, no tag), and `merge_group`, and nothing else, and its `name:` is `"Setup · Plan"`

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
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention seven days, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

#### Scenario: The workflow restores no cache
- **WHEN** `.github/workflows/plan.yaml` and `.github/actions/install-toolchain/action.yaml` are read as text
- **THEN** no step uses `actions/cache` or an action that restores a cache of its own (`actions/setup-go`, `actions/setup-node`)

### Requirement: The plan is shown on the pull request
A Plan run of another branch than `main` SHALL keep one comment, with the commit and a link to the run, on the branch's
open pull request whose newest commit was planned, or in the merge queue on the one that the queue's branch names. It
SHALL hold the run page's text, plan ID included, only when the Plan succeeded. A job `comment` SHALL write it after the
job `plan`, SHALL alone have the right to write to pull requests, and SHALL check out no code.

#### Scenario: The comment job runs apart from the planned code
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the job `comment` needs `plan`, runs unless the run is cancelled and not for `main`, has only the permission `pull-requests: write`, no `environment:`, and no step with `uses:`
- **AND** no other line of the workflow contains `pull-requests:`

#### Scenario: One comment, updated on each push
- **WHEN** the job `comment` runs for a planned commit that is the newest of open pull request 7
- **THEN** it writes a comment on pull request 7, or edits the one it wrote before, with the commit, a link to the run, and the run page's text

#### Scenario: The merge queue's plan is shown on its pull request
- **WHEN** the job `comment` runs in the merge queue, on the branch `gh-readonly-queue/main/pr-7-0123abcd`
- **THEN** it keeps the same one comment on pull request 7, now with the queue's commit, run and plan

#### Scenario: The Plan failed
- **WHEN** the job `comment` runs after a job `plan` that failed
- **THEN** the comment says that the Plan failed and links the run, and holds nothing of the run page's text

#### Scenario: No open pull request at the planned commit
- **WHEN** the job `comment` runs and no open pull request of the branch has the planned commit as its newest
- **THEN** it writes no comment and succeeds

#### Scenario: A plan too long for a comment
- **WHEN** the run page's text is longer than 60,000 bytes
- **THEN** the comment says that the plan is too long and holds only the text from "Stage to apply" on, plan ID included
