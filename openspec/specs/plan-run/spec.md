# plan-run Specification

## Purpose

The Plan run: plan the stages in order, each as the `stage-plan` capability plans one stage and
with only that stage's read-only access, and stop at the first stage with changes, so at most one
stage is reported to apply and no later stage is used before the run reaches it.

Conventions used in the scenarios below. "The stages" are `0-bootstrap`, `1-resman`,
`2-workloads`, in that order; stage `<n>-<name>`'s read-only access is that of its read-only
account `tackler-<name>-ro@example-seed.iam.gserviceaccount.com`. "A valid run" is
`stage plan-run`, started in a directory that holds `tofu/0-bootstrap/`, `tofu/1-resman/` and
`tofu/2-workloads/`, with the settings `SEED_PROJECT=example-seed`, `STATE_BUCKET=example-state`,
`STATE_KEY_0_BOOTSTRAP`, `STATE_KEY_1_RESMAN`, `STATE_KEY_2_WORKLOADS` set to
`projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-0`, `…/key-1`
and `…/key-2`, and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` naming writable files. In a valid
run every stage's read-only access can be obtained, every stage has a state, with generation
`170000000000000<n+1>` for stage `<n>-<name>`, OpenTofu succeeds, and no stage has changes unless
the scenario says so. A stage is "planned" when OpenTofu has planned its directory against its
state; a stage is "used" when anything is done for it: its read-only access obtained, or its key,
state or directory used. "Stops" means: exit code 1, one line on stderr that starts with
`::error::` and names the cause, nothing written to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, and
no `tofu/<stage>/plan.tfplan` left in any stage. How each stage's access is obtained and what is
passed to OpenTofu is in design.md; the scenarios state only what results.

## Requirements

### Requirement: Run the Plan with `stage plan-run`
The command `stage plan-run` SHALL run the Plan over the stages from the current directory and
exit 0 when every stage it reached was planned, whether or not a stage has changes. It SHALL take
no further argument and no flag.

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

### Requirement: The run's settings are checked before anything is called
Before using any stage the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`, `GITHUB_OUTPUT` and
`GITHUB_STEP_SUMMARY`, and SHALL stop naming every one that is missing or malformed.

#### Scenario: Run settings are missing
- **WHEN** a valid run is made with both `SEED_PROJECT` and `GITHUB_OUTPUT` unset
- **THEN** it stops with one message that names both settings
- **AND** it uses no stage

#### Scenario: A run setting is malformed
- **WHEN** a valid run is made with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names `STATE_BUCKET`
- **AND** it uses no stage

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-bootstrap`, `1-resman`, `2-workloads`, each as
`stage plan <stage>` plans it, and SHALL use no stage after the first stage whose plan has
changes.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** stage `0-bootstrap` is planned, then stage `1-resman`
- **AND** stage `2-workloads` is not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-bootstrap`, `1-resman` and `2-workloads` are planned, in that order

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and no stage has changes
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, `STATE_KEY_<N>_<NAME>`'s value (`…/key-<n>`), as `stage-plan` encrypts them, and with no other stage's key

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `1-resman` has changes, and `tofu/0-bootstrap/plan.tfplan` and `tofu/2-workloads/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/1-resman/plan.tfplan` exists and neither `tofu/0-bootstrap/plan.tfplan` nor `tofu/2-workloads/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-workloads` has changes, and a GitHub App token (`ghs_example`), a Gandi token (`example-gandi`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-workloads` is planned with the placeholder `none` as every module's GitHub token and as the Gandi token
- **AND** none of `ghs_example`, `example-gandi` and `ghs_ambient` reaches OpenTofu

### Requirement: Each stage is planned with only its own read-only access
On reaching stage `<n>-<name>`, and not before, the run SHALL obtain that stage's read-only access
(account `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`) and SHALL plan the stage,
reading its state included, with that access only. It SHALL NOT change the job's Google Cloud
sign-in or write a credential file, and SHALL NOT pass the job's own credentials to OpenTofu.

#### Scenario: Each stage is planned with only that stage's read-only access
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** stage `0-bootstrap`'s state is read and its plan is made with only the read-only access of `tackler-bootstrap-ro@example-seed.iam.gserviceaccount.com`
- **AND** stage `1-resman`'s state is read and its plan is made with only the read-only access of `tackler-resman-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: A later stage's access is not used before that stage is reached
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** stage `1-resman`'s read-only access is not obtained before stage `0-bootstrap` is planned
- **AND** stage `2-workloads`'s read-only access is never obtained

#### Scenario: The job's sign-in is left as it was
- **WHEN** any run is made, valid or stopped
- **THEN** the job's Google Cloud sign-in and configuration are unchanged afterwards and the run has written no credential file

#### Scenario: The job's own credentials don't reach OpenTofu
- **WHEN** a valid run is made with the job's sign-in in its environment: a credential file `/tmp/job-creds.json` and the runner's identity token request (`https://token.example/request`, `example-request-token`)
- **THEN** every stage is planned
- **AND** neither `job-creds.json`, `token.example` nor `example-request-token` reaches OpenTofu

#### Scenario: A stage's read-only access can't be obtained
- **WHEN** a valid run is made and stage `0-bootstrap` is planned, but the read-only access of `tackler-resman-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** stage `1-resman` is not planned and its state is not read, and stage `2-workloads` is not used

### Requirement: A later stage needs nothing before it is reached
A stage's state key setting `STATE_KEY_<N>_<NAME>` and its directory SHALL be checked only when
the run reaches that stage, and no later stage's key, read-only access, state or directory SHALL
be used before then.

#### Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
- **WHEN** a valid run is made with `STATE_KEY_1_RESMAN` and `STATE_KEY_2_WORKLOADS` unset and `tofu/1-resman/` and `tofu/2-workloads/` missing, and stage `0-bootstrap` has changes
- **THEN** the command exits 0 and only stage `0-bootstrap` is planned
- **AND** stages `1-resman` and `2-workloads` are not used: nothing that is run names `resman`, `workloads`, `key-1` or `key-2`

#### Scenario: A reached stage has no key setting
- **WHEN** a valid run is made with `STATE_KEY_1_RESMAN` unset
- **THEN** it stops with a message that names `STATE_KEY_1_RESMAN`
- **AND** only stage `0-bootstrap` was planned, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A reached stage's key setting is malformed
- **WHEN** a valid run is made with `STATE_KEY_1_RESMAN=key-1`
- **THEN** it stops with a message that names `STATE_KEY_1_RESMAN` and the expected form
- **AND** only stage `0-bootstrap` was planned, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A reached stage's directory is missing
- **WHEN** a valid run is made with `tofu/2-workloads/` missing
- **THEN** it stops with a message `unknown stage 2-workloads`
- **AND** stages `0-bootstrap` and `1-resman` were planned, and stage `2-workloads`'s read-only access, key and state are not used

### Requirement: A stage that can't be planned fails the run
When `stage plan` would stop for a stage the run has reached, the run SHALL stop with that stage's
message, use no later stage and report no stage to apply, even when an earlier stage was planned.

#### Scenario: A stage's plan fails
- **WHEN** a valid run is made and OpenTofu's plan of stage `1-resman` fails
- **THEN** it stops with a message that contains `tofu plan failed for stage 1-resman`
- **AND** stage `2-workloads` is not used

#### Scenario: A reached stage has no state
- **WHEN** a valid run is made and stage `1-resman` has no state
- **THEN** it stops with a message that contains `stage 1-resman has no state yet`
- **AND** stage `1-resman` is not planned and stage `2-workloads` is not used

#### Scenario: The first stage can't be planned
- **WHEN** a valid run is made but OpenTofu can't be initialized in stage `0-bootstrap`
- **THEN** it stops with a message that contains `tofu init failed for stage 0-bootstrap`
- **AND** stages `1-resman` and `2-workloads` are not used

### Requirement: The run reports at most one stage to apply
After the last stage it plans, the run SHALL append to `GITHUB_OUTPUT` exactly the lines `stage`,
`changes`, `modules` and `state-generation`, describing the stage with changes, or that there is
none.

#### Scenario: Outputs of a run that stops at a stage
- **WHEN** a valid run is made and stage `1-resman` has changes in modules `labels` and `repos`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=1-resman`, `changes=true`, `modules=labels,repos` and `state-generation=1700000000000002`

#### Scenario: Outputs of a run with nothing to apply
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=`, `changes=false`, `modules=` and `state-generation=`

#### Scenario: Run outputs are appended, not overwritten
- **WHEN** a valid run is made and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` already hold text
- **THEN** that text is kept and the run's results follow it

### Requirement: The run page says what was planned and what comes next
The run SHALL append to `GITHUB_STEP_SUMMARY` the section `stage plan` writes for each planned
stage, in order, then one section on the stage to apply: the stages not planned and that the next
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
stage, or changes how a stage is planned; main's settings for this have no effect.

#### Scenario: Main's selection and refresh settings have no effect
- **WHEN** a valid run is made with `ROOTS=2-workloads`, `STAGES=2-workloads`, `REFRESH=full`, `IDENTITY=rw` and `STATE_KEY=projects/x/locations/y/keyRings/z/cryptoKeys/other` set, and stage `1-resman` has changes
- **THEN** the same stages are planned, in the same order, with the same keys and read-only access, and the results are the same as in the run without them

### Requirement: The Plan workflow only runs the command
`.github/workflows/plan.yaml` SHALL start by hand or on a push to `main`, with no inputs, no
`if:` condition, no GitHub App or Gandi token and no secret. It SHALL sign in to Google Cloud
once, as the `plan` environment and as no stage's account, and SHALL plan only by running
`stage plan-run` once after that, in environment `plan` and concurrency group `tackler-state`.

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
