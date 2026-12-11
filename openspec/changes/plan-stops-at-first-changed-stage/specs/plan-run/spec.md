# Spec Delta

## Purpose

The Plan run: plan the stages in order, each as the `stage-plan` capability plans one stage and
as that stage's read-only identity, and stop at the first stage with changes, so at most one stage
is reported to apply and no later stage is touched before the run reaches it.

Conventions used in the scenarios below. "The stages" are `0-bootstrap`, `1-resman`,
`2-workloads`, in that order. "A valid run" is `stage plan-run`, started in a directory that
holds `tofu/0-bootstrap/`, `tofu/1-resman/` and `tofu/2-workloads/`, with the settings
`SEED_PROJECT=example-seed`, `STATE_BUCKET=example-state`,
`WIF_PROVIDER=projects/123456789012/locations/global/workloadIdentityPools/github/providers/tackler`,
`STATE_KEY_0_BOOTSTRAP`, `STATE_KEY_1_RESMAN`, `STATE_KEY_2_WORKLOADS` set to
`projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-0`, `…/key-1`
and `…/key-2`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request?api-version=2.0`,
`ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, and `GITHUB_OUTPUT` and
`GITHUB_STEP_SUMMARY` naming writable files. `gcloud auth login` succeeds; after the run signs in
for stage `<n>-<name>`, `gcloud` answers `tackler-<name>-ro@example-seed.iam.gserviceaccount.com`
as the active account, `170000000000000<n+1>` as that stage's state generation and
`ya29.token-<n>` as the access token; `tofu` succeeds, and each stage's `tofu plan` exits 0 (no
changes) unless the scenario says it exits 2 (changes). "The calls of stage S" are
`gcloud auth login --cred-file=<file> --quiet` followed by the external calls `stage plan S` makes
(spec `stage-plan`, "Exact external calls"). "Stops" means: exit code 1, one line on stderr that
starts with `::error::` and names the cause, nothing written to `GITHUB_OUTPUT` or
`GITHUB_STEP_SUMMARY`, no `tofu/<stage>/plan.tfplan` left in any stage and no credential file
left.

## ADDED Requirements

### Requirement: Run the Plan with `stage plan-run`
The command `stage plan-run` SHALL run the Plan over the stages from the current directory and
exit 0 when every stage it reached was planned, whether or not a stage has changes. It SHALL take
no further argument and no flag.

#### Scenario: A run that finds changes succeeds
- **WHEN** a valid run is made and `tofu plan` in `tofu/1-resman/` exits 2
- **THEN** the command exits 0

#### Scenario: A run that finds no changes succeeds
- **WHEN** a valid run is made and `tofu plan` exits 0 in every stage
- **THEN** the command exits 0

#### Scenario: Wrong arguments to plan-run
- **WHEN** the command is run as `stage plan-run 1-resman`, `stage plan-run --all` or `stage plan-run -refresh=true`
- **THEN** it exits 2 and prints a usage line `usage: stage plan-run` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

### Requirement: The run's settings are checked before anything is called
Before calling any external command the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`,
`WIF_PROVIDER`, `ACTIONS_ID_TOKEN_REQUEST_URL`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN`,
`GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY`, and SHALL stop naming every one that is missing or
malformed.

#### Scenario: Run settings are missing
- **WHEN** a valid run is made with both `WIF_PROVIDER` and `ACTIONS_ID_TOKEN_REQUEST_TOKEN` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The identity provider is malformed
- **WHEN** a valid run is made with `WIF_PROVIDER=github/tackler` (not of the form `projects/<number>/locations/global/workloadIdentityPools/<pool>/providers/<provider>`)
- **THEN** it stops with a message that names `WIF_PROVIDER` and the expected form
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-bootstrap`, `1-resman`, `2-workloads`, each exactly
as `stage plan <stage>` plans it, and SHALL make no call for any stage after the first stage
whose plan has changes.

#### Scenario: Exact external calls of a run that stops at stage 1
- **WHEN** a valid run is made and `tofu plan` exits 0 in `tofu/0-bootstrap/` and 2 in `tofu/1-resman/`
- **THEN** the external calls are exactly the calls of stage `0-bootstrap` followed by the calls of stage `1-resman`, in order
- **AND** no call names `2-workloads`, `workloads` or `key-2` in its arguments, its environment, its directory or a file it was given

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and `tofu plan` exits 0 in every stage
- **THEN** the external calls are exactly the calls of stage `0-bootstrap`, then of `1-resman`, then of `2-workloads`

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and `tofu plan` exits 0 in every stage
- **THEN** every `tofu` call in `tofu/<n>-<name>/` has a `TF_ENCRYPTION` whose `kms_encryption_key` is `STATE_KEY_<N>_<NAME>`'s value (`…/key-<n>`) and whose text is otherwise the one `stage-plan` specifies
- **AND** its `GOOGLE_OAUTH_ACCESS_TOKEN` is `ya29.token-<n>`

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, `tofu plan` exits 2 in `tofu/1-resman/`, and `tofu/0-bootstrap/plan.tfplan` and `tofu/2-workloads/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/1-resman/plan.tfplan` exists and neither `tofu/0-bootstrap/plan.tfplan` nor `tofu/2-workloads/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, `tofu plan` exits 2 in `tofu/2-workloads/`, and `TF_VAR_token_repos=ghs_example`, `TF_VAR_token_gandi=example-gandi` and `GITHUB_TOKEN=ghs_ambient` are set in the run's environment
- **THEN** every `tofu` call in `tofu/2-workloads/` has `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning` and `TF_VAR_token_gandi` equal to `none` and no `GITHUB_TOKEN`
- **AND** `ghs_example`, `example-gandi` and `ghs_ambient` appear in no `tofu` call's environment

### Requirement: The run becomes each stage's read-only identity only on reaching it
On reaching stage `<n>-<name>`, and not before, the run SHALL write a credential configuration for
`tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com` through the identity provider
`WIF_PROVIDER` to a file outside the working directory, sign `gcloud` in with it, and remove the
file before it exits.

#### Scenario: The sign-in for a stage
- **WHEN** a valid run is made and `tofu plan` exits 2 in `tofu/1-resman/`
- **THEN** the run's first external call is `gcloud auth login --cred-file=<file> --quiet` with `<file>` an absolute path outside the working directory
- **AND** the second `gcloud auth login` call comes right after the last call of stage `0-bootstrap` and before any other call of stage `1-resman`

#### Scenario: The credential configuration names the stage's read-only account
- **WHEN** a valid run is made and `tofu plan` exits 2 in `tofu/1-resman/`
- **THEN** the file given to the second `gcloud auth login`, read when that call is made, is JSON with `type` `external_account`, `audience` `//iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/providers/tackler`, `subject_token_type` `urn:ietf:params:oauth:token-type:jwt`, `token_url` `https://sts.googleapis.com/v1/token` and `service_account_impersonation_url` `https://iamcredentials.googleapis.com/v1/projects/-/serviceAccounts/tackler-resman-ro@example-seed.iam.gserviceaccount.com:generateAccessToken`
- **AND** its `credential_source` has `url` `https://token.example/request?api-version=2.0&audience=https%3A%2F%2Fiam.googleapis.com%2Fprojects%2F123456789012%2Flocations%2Fglobal%2FworkloadIdentityPools%2Fgithub%2Fproviders%2Ftackler`, `headers` `{"Authorization": "Bearer example-request-token"}` and `format` `{"type": "json", "subject_token_field_name": "value"}`

#### Scenario: No credential file is left behind
- **WHEN** any run is made, valid or stopped
- **THEN** no file given to a `gcloud auth login` call exists after the command exits

#### Scenario: The request token is not shown or passed on
- **WHEN** a valid run is made
- **THEN** `example-request-token` appears nowhere in stdout, stderr, `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, in no argument of any call, and in the environment of no `tofu` call

#### Scenario: The sign-in fails
- **WHEN** a valid run is made but `gcloud auth login` exits 1 for the file of stage `1-resman`
- **THEN** it stops with a message that contains `can't sign in as tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** no call of stage `1-resman` other than that `gcloud auth login` is made, and no call of stage `2-workloads`

#### Scenario: The sign-in does not give the stage's identity
- **WHEN** a valid run is made but after signing in for stage `1-resman` the active account is `tackler-bootstrap-ro@example-seed.iam.gserviceaccount.com`
- **THEN** it stops with a message that names the expected account `tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** it calls no `tofu` in `tofu/1-resman/` and makes no call of stage `2-workloads`

### Requirement: A later stage needs nothing before it is reached
A stage's state key setting `STATE_KEY_<N>_<NAME>` and its directory SHALL be checked only when
the run reaches that stage. No call SHALL carry a later stage's key, account, state object or
directory, and no `STATE_KEY_*` setting SHALL be passed to any external command.

#### Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
- **WHEN** a valid run is made with `STATE_KEY_1_RESMAN` and `STATE_KEY_2_WORKLOADS` unset and `tofu/1-resman/` and `tofu/2-workloads/` missing, and `tofu plan` exits 2 in `tofu/0-bootstrap/`
- **THEN** the command exits 0 and the external calls are exactly the calls of stage `0-bootstrap`
- **AND** no call names `resman`, `workloads`, `key-1` or `key-2` in its arguments, its environment, its directory or a file it was given

#### Scenario: The key settings are not passed on
- **WHEN** a valid run is made and `tofu plan` exits 0 in every stage
- **THEN** no `gcloud` or `tofu` call has a variable whose name starts with `STATE_KEY_` in its environment

#### Scenario: A reached stage has no key setting
- **WHEN** a valid run is made with `STATE_KEY_1_RESMAN` unset and `tofu plan` exits 0 in `tofu/0-bootstrap/`
- **THEN** it stops with a message that names `STATE_KEY_1_RESMAN`
- **AND** the external calls are exactly the calls of stage `0-bootstrap`

#### Scenario: A reached stage's key setting is malformed
- **WHEN** a valid run is made with `STATE_KEY_1_RESMAN=key-1` and `tofu plan` exits 0 in `tofu/0-bootstrap/`
- **THEN** it stops with a message that names `STATE_KEY_1_RESMAN` and the expected form
- **AND** the external calls are exactly the calls of stage `0-bootstrap`

#### Scenario: A reached stage's directory is missing
- **WHEN** a valid run is made with `tofu/2-workloads/` missing and `tofu plan` exits 0 in `tofu/0-bootstrap/` and `tofu/1-resman/`
- **THEN** it stops with a message `unknown stage 2-workloads`
- **AND** the external calls are exactly the calls of stage `0-bootstrap` followed by the calls of stage `1-resman`

### Requirement: A stage that can't be planned fails the run
When `stage plan` would stop for a stage the run has reached, the run SHALL stop with that stage's
message, plan no later stage and report no stage to apply, even when an earlier stage was planned.

#### Scenario: A stage's plan fails
- **WHEN** a valid run is made, `tofu plan` exits 0 in `tofu/0-bootstrap/` and exits 1 in `tofu/1-resman/`
- **THEN** it stops with a message that contains `tofu plan failed for stage 1-resman`
- **AND** no call of stage `2-workloads` is made

#### Scenario: A reached stage has no state
- **WHEN** a valid run is made, `tofu plan` exits 0 in `tofu/0-bootstrap/`, and `gcloud storage objects describe gs://example-state/1-resman/default.tfstate` exits 1 with stderr containing `matched no objects`
- **THEN** it stops with a message that contains `stage 1-resman has no state yet`
- **AND** no `tofu` call is made in `tofu/1-resman/` and no call of stage `2-workloads` is made

#### Scenario: The first stage can't be planned
- **WHEN** a valid run is made but `tofu init` exits 1 in `tofu/0-bootstrap/`
- **THEN** it stops with a message that contains `tofu init failed for stage 0-bootstrap`
- **AND** no call of stage `1-resman` or `2-workloads` is made

### Requirement: The run reports at most one stage to apply
After the last stage it plans, the run SHALL append to `GITHUB_OUTPUT` exactly the lines `stage`,
`changes`, `modules` and `state-generation`, describing the stage with changes, or that there is
none.

#### Scenario: Outputs of a run that stops at a stage
- **WHEN** a valid run is made, `tofu plan` exits 2 in `tofu/1-resman/` and its `tofu show -json` lists changes at module addresses `module.labels` and `module.repos`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=1-resman`, `changes=true`, `modules=labels,repos` and `state-generation=1700000000000002`

#### Scenario: Outputs of a run with nothing to apply
- **WHEN** a valid run is made and `tofu plan` exits 0 in every stage
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=`, `changes=false`, `modules=` and `state-generation=`

#### Scenario: Run outputs are appended, not overwritten
- **WHEN** a valid run is made and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` already hold text
- **THEN** that text is kept and the run's results follow it

### Requirement: The run page says what was planned and what comes next
The run SHALL append to `GITHUB_STEP_SUMMARY` the section `stage plan` writes for each planned
stage, in order, then one section on the stage to apply: the stages not planned and that the next
run plans them, the modules needing write access when it is `2-workloads`, or nothing to apply.

#### Scenario: The run page of a run that stops at stage 1
- **WHEN** a valid run is made and `tofu plan` exits 2 in `tofu/1-resman/`
- **THEN** `GITHUB_STEP_SUMMARY` holds a `## Stage 0-bootstrap` section, then a `## Stage 1-resman` section, then a section that starts with `## Stage to apply: 1-resman` and holds the line `Not planned: 2-workloads. The next Plan run plans them, after 1-resman is applied.`
- **AND** it holds no `## Stage 2-workloads` section and no line starting with `Modules that need write access at Apply`

#### Scenario: The run page of a run that stops at stage 0
- **WHEN** a valid run is made and `tofu plan` exits 2 in `tofu/0-bootstrap/`
- **THEN** the last section starts with `## Stage to apply: 0-bootstrap` and holds the line `Not planned: 1-resman, 2-workloads. The next Plan run plans them, after 0-bootstrap is applied.`

#### Scenario: The run page when stage 2 is to apply
- **WHEN** a valid run is made, `tofu plan` exits 2 in `tofu/2-workloads/` and its `tofu show -json` lists changes at module addresses `module.repos` and `module.labels`
- **THEN** the last section starts with `## Stage to apply: 2-workloads` and holds the line `Modules that need write access at Apply: labels, repos`
- **AND** it holds no line starting with `Not planned`

#### Scenario: The run page when stage 2 is to apply with changes outside any module
- **WHEN** a valid run is made, `tofu plan` exits 2 in `tofu/2-workloads/` and its `tofu show -json` lists changes only at an empty module address
- **THEN** the last section holds the line `Modules that need write access at Apply: none`

#### Scenario: The run page when nothing changed
- **WHEN** a valid run is made and `tofu plan` exits 0 in every stage
- **THEN** `GITHUB_STEP_SUMMARY` holds the sections `## Stage 0-bootstrap`, `## Stage 1-resman` and `## Stage 2-workloads`, in order, then a section that starts with `## Nothing to apply` and holds the line `No stage has changes.`

#### Scenario: No "root" on the run page
- **WHEN** any of the runs in this spec is made, with fakes whose own output does not contain `root`
- **THEN** none of stdout, stderr, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` contains `root` (any case), `Roots to plan` or `Changes made outside Tackler`

### Requirement: No setting changes which stages are planned or how
The run SHALL NOT read any argument, setting or environment variable that selects stages, skips a
stage, or changes how a stage is planned; main's settings for this have no effect.

#### Scenario: Main's selection and refresh settings have no effect
- **WHEN** a valid run is made with `ROOTS=2-workloads`, `STAGES=2-workloads`, `REFRESH=full`, `IDENTITY=rw` and `STATE_KEY=projects/x/locations/y/keyRings/z/cryptoKeys/other` set, and `tofu plan` exits 2 in `tofu/1-resman/`
- **THEN** the external calls, their arguments and directories, and every `tofu` call's `TF_ENCRYPTION` are exactly the same as in the run without them

### Requirement: The Plan workflow only runs the command
`.github/workflows/plan.yaml` SHALL start by hand or on a push to `main`, with no inputs, no
`if:` condition, no GitHub App or Gandi token and no secret, and SHALL plan only by running
`stage plan-run` once, in environment `plan` and concurrency group `tackler-state`.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line's key is `inputs:` or `if:`, its `on:` holds `workflow_dispatch` and `push` with branches `[main]` and nothing else, and its `name:` is `"Setup · Plan"`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and its only permissions are `contents: read` and `id-token: write`

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan` and concurrency group `tackler-state`
