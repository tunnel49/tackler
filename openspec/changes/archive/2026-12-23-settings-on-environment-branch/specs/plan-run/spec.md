## REMOVED Requirements

### Requirement: The Plan workflow names the key ring, not the keys
**Reason**: The settings come from `bootstrap.env`.

**Migration**: None.

### Requirement: The Plan workflow passes the bootstrap's settings
**Reason**: The settings come from `bootstrap.env`.

**Migration**: None.

## ADDED Requirements

### Requirement: The Plan workflow takes its settings from the branch `environment`
`.github/workflows/plan.yaml` SHALL take the settings the bootstrap run printed, the sign-in provider
among them, from `bootstrap.env` on the
branch `environment` and from nowhere else. It SHALL
take `ALERT_EMAIL` from the repository variable a person sets for it, and SHALL set nothing for the
repository's and its owner's IDs and the owner's login, which the runner itself sets.

#### Scenario: Plan's settings come from the branch `environment`
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step of the job `plan` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** of repository variables (`vars.`) the file reads only `ALERT_EMAIL`, from `vars.GCP_ALERT_EMAIL`
- **AND** the file sets none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`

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
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for seven days
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention seven days, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

#### Scenario: The workflow restores no cache
- **WHEN** `.github/workflows/plan.yaml` and `.github/actions/install-toolchain/action.yaml` are read as text
- **THEN** no step uses `actions/cache` or an action that restores a cache of its own (`actions/setup-go`, `actions/setup-node`)
