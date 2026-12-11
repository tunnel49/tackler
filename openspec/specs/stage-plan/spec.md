# stage-plan Specification

## Purpose

Plan one stage: show what a stage's code would change compared with that stage's state as last
applied, as the stage's read-only identity, reading nothing but that state and creating nothing.

Conventions used in the scenarios below. "A valid run" is `stage plan 1-resman`, started in a
directory that holds `tofu/1-resman/`, with the settings `SEED_PROJECT=example-seed`,
`STATE_BUCKET=example-state`,
`STATE_KEY=projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/example-key`,
and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` naming writable files; `gcloud` answers
`tackler-resman-ro@example-seed.iam.gserviceaccount.com` as the active account, `1700000000000001`
as the state object's generation and `ya29.example-token` as the access token; `tofu` succeeds.
"Stops" means: exit code 1, one line on stderr that starts with `::error::` and names the cause,
nothing written to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, and no `tofu/<stage>/plan.tfplan` left
when the stage is known.

## Requirements

### Requirement: Plan one stage with `stage plan <stage>`
The command `stage plan <stage>` SHALL plan the stage directory `tofu/<stage>/` of the current
directory against that stage's state and exit 0 when a plan was made, with or without changes. It
SHALL take exactly the two arguments `plan` and a stage, and no flags.

#### Scenario: A stage with changes is planned
- **WHEN** a valid run is made and `tofu plan` exits 2 (changes)
- **THEN** the command exits 0
- **AND** `tofu/1-resman/plan.tfplan` exists afterwards

#### Scenario: A stage without changes is planned
- **WHEN** a valid run is made and `tofu plan` exits 0 (no changes), having written `plan.tfplan`
- **THEN** the command exits 0
- **AND** `tofu/1-resman/plan.tfplan` does not exist afterwards

#### Scenario: Wrong arguments
- **WHEN** the command is run with no arguments, with only `plan`, with a first argument other than `plan`, with more than two arguments, or with any argument starting with `-`
- **THEN** it exits 2 and prints a usage line `usage: stage plan <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

### Requirement: Settings and the stage are checked before anything is called
Before calling any external command the command SHALL check its settings and the stage, and
SHALL stop naming every setting that is missing or malformed, or naming the unknown stage.

#### Scenario: A setting is missing
- **WHEN** a valid run is made with one of `SEED_PROJECT`, `STATE_BUCKET`, `STATE_KEY`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY` unset or empty
- **THEN** it stops with a message that names that setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Several settings are missing
- **WHEN** a valid run is made with both `STATE_BUCKET` and `STATE_KEY` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The state key is malformed
- **WHEN** a valid run is made with `STATE_KEY=example-key` (not of the form `projects/<project>/locations/<location>/keyRings/<ring>/cryptoKeys/<key>`)
- **THEN** it stops with a message that names `STATE_KEY` and the expected form
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The seed project or bucket is malformed
- **WHEN** a valid run is made with `SEED_PROJECT=Example Seed` or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Unknown stage
- **WHEN** the command is run as `stage plan 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage plan resman` (not of the form `<digits>-<name>`), with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: The plan runs as the stage's read-only identity
The command SHALL plan stage `<n>-<name>` only when `gcloud` is signed in as
`tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`, and SHALL use an access token of that
account and no other credential for every Google call OpenTofu makes.

#### Scenario: Signed in as the stage's read-only identity
- **WHEN** a valid run is made
- **THEN** its first external call is `gcloud auth list --filter=status:ACTIVE --format=value(account)`
- **AND** OpenTofu's environment holds `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.example-token`, the output of `gcloud auth print-access-token`

#### Scenario: The account follows the stage
- **WHEN** `stage plan 2-workloads` is run with valid settings, `tofu/2-workloads/` exists and the active account is `tackler-workloads-ro@example-seed.iam.gserviceaccount.com`
- **THEN** the run is not stopped for its identity and its state object is `gs://example-state/2-workloads/default.tfstate`

#### Scenario: Signed in as another identity
- **WHEN** a valid run is made but the active account is `tackler-resman-rw@example-seed.iam.gserviceaccount.com`, or no account is active
- **THEN** it stops with a message that names the expected account `tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** it makes no further `gcloud` call and calls no `tofu`

#### Scenario: The identity can't be used
- **WHEN** a valid run is made but `gcloud auth list` or `gcloud auth print-access-token` exits non-zero, or the token it prints is empty
- **THEN** it stops with a message that says the stage's read-only identity can't be used
- **AND** it calls no `tofu`

### Requirement: OpenTofu gets no other Google credential
Every `tofu` call SHALL run with an environment from which every variable whose name starts with
`GOOGLE_`, `CLOUDSDK_` or `ACTIONS_ID_TOKEN_REQUEST_` has been removed, except the
`GOOGLE_OAUTH_ACCESS_TOKEN` the command sets itself.

#### Scenario: Ambient credentials are not passed on
- **WHEN** a valid run is made with `GOOGLE_APPLICATION_CREDENTIALS`, `GOOGLE_CREDENTIALS`, `GOOGLE_IMPERSONATE_SERVICE_ACCOUNT`, `GOOGLE_OAUTH_ACCESS_TOKEN=other`, `CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE`, `ACTIONS_ID_TOKEN_REQUEST_URL` and `ACTIONS_ID_TOKEN_REQUEST_TOKEN` set in its environment
- **THEN** no `tofu` call sees any of them, except `GOOGLE_OAUTH_ACCESS_TOKEN`, which is `ya29.example-token`

### Requirement: The credential never shows in the log or the results
The command SHALL ask the runner to mask the access token before anything could print it, and
SHALL NOT print, write or pass the token on a command line anywhere else.

#### Scenario: The token is masked and not printed
- **WHEN** a valid run is made
- **THEN** stdout holds the line `::add-mask::ya29.example-token`, written before the first `tofu` call
- **AND** `ya29.example-token` appears nowhere else in stdout or stderr, nowhere in `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, and in no argument of any `gcloud` or `tofu` call

### Requirement: The plan never reads the objects Tackler manages
Every `tofu plan` SHALL be made with `-refresh=false`. No argument, setting or environment
variable SHALL make the command refresh, make a refresh-only plan, or pass other arguments to
OpenTofu.

#### Scenario: Refresh is always off
- **WHEN** a valid run is made
- **THEN** the `tofu plan` call has the argument `-refresh=false` and neither `-refresh-only` nor `-refresh=true`

#### Scenario: OpenTofu's argument variables are not passed on
- **WHEN** a valid run is made with `TF_CLI_ARGS=-refresh=true` and `TF_CLI_ARGS_plan=-refresh-only` set
- **THEN** no `tofu` call sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: Main's refresh settings have no effect
- **WHEN** a valid run is made with `REFRESH=full` and `IDENTITY=rw` set
- **THEN** the external calls are exactly the same as in the run without them

### Requirement: Plan reads only its own stage's state, with the key it is given
The command SHALL make exactly the external calls listed in this requirement's scenario, in that
order, and no other: it SHALL NOT list or describe the key ring or keys, read the bucket's
settings or read another stage's state.

#### Scenario: Exact external calls of a plan with changes
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the external calls are exactly, in order:
- **AND** `gcloud auth list --filter=status:ACTIVE --format=value(account)`
- **AND** `gcloud storage objects describe gs://example-state/1-resman/default.tfstate --format=value(generation)`
- **AND** `gcloud auth print-access-token`
- **AND** in `tofu/1-resman/`: `tofu init -input=false -no-color -lock=false -backend-config=bucket=example-state -backend-config=prefix=1-resman`
- **AND** in `tofu/1-resman/`: `tofu plan -input=false -no-color -lock=false -refresh=false -detailed-exitcode -out=plan.tfplan`
- **AND** in `tofu/1-resman/`: `tofu show -json plan.tfplan`

#### Scenario: Exact external calls of a plan without changes
- **WHEN** a valid run is made and `tofu plan` exits 0
- **THEN** the external calls are the first five of the plan with changes, and `tofu show` is not called

### Requirement: Plan creates and changes nothing
The command SHALL NOT create or change any state, lock, bucket or object, in Google Cloud or
elsewhere, beyond its saved plan and its results. Every `tofu init` and `tofu plan` SHALL hold no
state lock.

#### Scenario: No lock is taken
- **WHEN** a valid run is made
- **THEN** both the `tofu init` and the `tofu plan` call have the argument `-lock=false`

#### Scenario: No writing command is called
- **WHEN** any run is made, valid or stopped
- **THEN** no `gcloud` call other than `auth list`, `storage objects describe` and `auth print-access-token` is made
- **AND** no `tofu` call other than `init`, `plan` and `show` is made

### Requirement: The state and the saved plan are encrypted with the stage's key
Every `tofu` call SHALL get the environment variable `TF_ENCRYPTION` holding OpenTofu encryption
configuration that encrypts both the state and the plan with the `gcp_kms` key `STATE_KEY`, with
`enforced = true` for both, and no unencrypted method or fallback.

#### Scenario: Encryption uses the stage's key and is enforced
- **WHEN** a valid run is made
- **THEN** every `tofu` call's `TF_ENCRYPTION` is exactly the configuration given in design.md (Decision "Encryption"), with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/example-key"`
- **AND** it holds a `state` and a `plan` block, each with `enforced = true`, and no `unencrypted` method and no `fallback`

#### Scenario: A caller's encryption configuration is replaced
- **WHEN** a valid run is made with `TF_ENCRYPTION` set to a configuration with an `unencrypted` method
- **THEN** every `tofu` call sees the command's own `TF_ENCRYPTION`, not the caller's

#### Scenario: No key, no run
- **WHEN** a run is made without `STATE_KEY`
- **THEN** it stops before any external call (as in "A setting is missing"), so no plan and no state is written

### Requirement: A stage with no state is not planned
When the stage's state object does not exist, the command SHALL stop and say that the stage first
needs an approved run that reads the live objects, and SHALL NOT call `tofu`.

#### Scenario: The stage has no state yet
- **WHEN** a valid run is made but `gcloud storage objects describe gs://example-state/1-resman/default.tfstate` exits 1 with stderr containing `matched no objects`
- **THEN** it stops with a message that contains `stage 1-resman has no state yet` and `needs an approved run that reads the live objects`
- **AND** it calls neither `gcloud auth print-access-token` nor `tofu`

### Requirement: The result is reported for the workflow and the person
A plan SHALL write the outputs `changes`, `modules` and `state-generation` to `GITHUB_OUTPUT`, and
append the plan's text under the stage's name to `GITHUB_STEP_SUMMARY`.

#### Scenario: Outputs of a plan with changes
- **WHEN** a valid run is made, `tofu plan` exits 2 and `tofu show -json` lists resource changes with actions other than `no-op` and `read` at module addresses `module.repos.module.ruleset["a"]`, `module.labels` and `module.repos`, and a `no-op` change at `module.planning`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `changes=true`, `modules=labels,repos` and `state-generation=1700000000000001`

#### Scenario: Changes outside any module
- **WHEN** a valid run is made, `tofu plan` exits 2 and `tofu show -json` lists changes only at an empty module address, or only output changes
- **THEN** `GITHUB_OUTPUT` holds `changes=true`, `modules=` (empty) and `state-generation=1700000000000001`

#### Scenario: Outputs of a plan without changes
- **WHEN** a valid run is made and `tofu plan` exits 0
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `changes=false`, `modules=` and `state-generation=1700000000000001`

#### Scenario: The plan's text is shown under the stage's name
- **WHEN** a run as in "Outputs of a plan with changes" is made and `tofu plan` prints `Plan: 1 to add, 0 to change, 0 to destroy.` on stdout
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with the line `## Stage 1-resman`, holds the lines `Changes: yes (modules: labels, repos)` and `State generation: 1700000000000001`, and holds `tofu plan`'s stdout verbatim inside a fenced block opened with ```` ````text ````
- **AND** `tofu plan`'s stdout and stderr are also passed through to the command's stdout and stderr

#### Scenario: The summary of a plan without changes
- **WHEN** a valid run is made and `tofu plan` exits 0
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with `## Stage 1-resman` and holds the line `Changes: none`

#### Scenario: The summary of changes outside any module
- **WHEN** a run as in "Changes outside any module" is made
- **THEN** `GITHUB_STEP_SUMMARY` holds the line `Changes: yes`

#### Scenario: Results are appended, not overwritten
- **WHEN** a valid run is made and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` already hold text
- **THEN** that text is kept and the run's results follow it

### Requirement: A plan that can't be trusted stops with its cause and no result
When the state can't be read or OpenTofu fails, the command SHALL stop with a message naming
the cause, and SHALL leave no saved plan and write no result.

#### Scenario: The state can't be read
- **WHEN** a valid run is made but `gcloud storage objects describe` exits 1 with stderr not containing `matched no objects` (for example `HTTPError 403`), or exits 0 with output that is not a whole number
- **THEN** it stops with a message that contains `can't read the state of stage 1-resman`
- **AND** it calls neither `gcloud auth print-access-token` nor `tofu`

#### Scenario: OpenTofu init fails
- **WHEN** a valid run is made but `tofu init` exits 1
- **THEN** it stops with a message that contains `tofu init failed for stage 1-resman`
- **AND** `tofu plan` is not called

#### Scenario: OpenTofu plan fails
- **WHEN** a valid run is made but `tofu plan` exits 1, or any code other than 0 and 2, having written `plan.tfplan`
- **THEN** it stops with a message that contains `tofu plan failed for stage 1-resman`
- **AND** `tofu/1-resman/plan.tfplan` does not exist afterwards

#### Scenario: Reading the saved plan fails
- **WHEN** a valid run is made, `tofu plan` exits 2, and `tofu show -json` exits 1 or prints output that is not JSON
- **THEN** it stops with a message that contains `can't read the plan of stage 1-resman`
- **AND** `tofu/1-resman/plan.tfplan` does not exist afterwards

#### Scenario: A saved plan from an earlier run is not left behind
- **WHEN** `tofu/1-resman/plan.tfplan` exists before a run of `stage plan 1-resman` that stops for any cause other than wrong arguments
- **THEN** `tofu/1-resman/plan.tfplan` does not exist afterwards

### Requirement: People read "stage", never "root"
Text the command writes itself (usage, messages, outputs, summary) SHALL NOT contain the word
`root` and SHALL NOT point at a "Changes made outside Tackler" option.

#### Scenario: No "root" in Tackler's own text
- **WHEN** any of the runs in this spec is made, with fakes whose own output does not contain `root`
- **THEN** none of stdout, stderr, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` contains `root` (any case) or `Changes made outside Tackler`
