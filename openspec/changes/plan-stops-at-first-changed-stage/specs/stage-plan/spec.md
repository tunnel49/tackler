# Spec Delta

## MODIFIED Requirements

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
- **WHEN** the command is run with no arguments, with only `plan`, with a first argument other than `plan` and `plan-run`, with `plan` and more than one further argument, or with any argument starting with `-`
- **THEN** it exits 2 and prints a usage line `usage: stage plan <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

### Requirement: Plan reads only its own stage's state, with the key it is given
The command SHALL make exactly the external calls listed in this requirement's scenario, in that
order, and no other: it SHALL NOT list or describe the key ring or keys, read the bucket's
settings or read another stage's state.

#### Scenario: Exact external calls of a plan with changes
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the external calls are exactly, in order:
- **AND** `gcloud auth print-access-token --impersonate-service-account=tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** `gcloud storage objects describe gs://example-state/1-resman/default.tfstate --format=value(generation) --impersonate-service-account=tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** in `tofu/1-resman/`: `tofu init -input=false -no-color -lock=false -backend-config=bucket=example-state -backend-config=prefix=1-resman`
- **AND** in `tofu/1-resman/`: `tofu plan -input=false -no-color -lock=false -refresh=false -detailed-exitcode -out=plan.tfplan`
- **AND** in `tofu/1-resman/`: `tofu show -json plan.tfplan`

#### Scenario: Exact external calls of a plan without changes
- **WHEN** a valid run is made and `tofu plan` exits 0
- **THEN** the external calls are the first four of the plan with changes, and `tofu show` is not called

### Requirement: Plan creates and changes nothing
The command SHALL NOT create or change any state, lock, bucket or object, in Google Cloud or
elsewhere, beyond its saved plan and its results. Every `tofu init` and `tofu plan` SHALL hold no
state lock.

#### Scenario: No lock is taken
- **WHEN** a valid run is made
- **THEN** both the `tofu init` and the `tofu plan` call have the argument `-lock=false`

#### Scenario: No writing command is called
- **WHEN** any run is made, valid or stopped
- **THEN** no `gcloud` call other than `auth print-access-token` and `storage objects describe` is made, and each has the argument `--impersonate-service-account=tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** no `tofu` call other than `init`, `plan` and `show` is made

### Requirement: A stage with no state is not planned
When the stage's state object does not exist, the command SHALL stop and say that the stage first
needs an approved run that reads the live objects, and SHALL NOT call `tofu`.

#### Scenario: The stage has no state yet
- **WHEN** a valid run is made but `gcloud storage objects describe gs://example-state/1-resman/default.tfstate` exits 1 with stderr containing `matched no objects`
- **THEN** it stops with a message that contains `stage 1-resman has no state yet` and `needs an approved run that reads the live objects`
- **AND** it calls no `tofu`

### Requirement: A plan that can't be trusted stops with its cause and no result
When the state can't be read or OpenTofu fails, the command SHALL stop with a message naming
the cause, and SHALL leave no saved plan and write no result.

#### Scenario: The state can't be read
- **WHEN** a valid run is made but `gcloud storage objects describe` exits 1 with stderr not containing `matched no objects` (for example `HTTPError 403`), or exits 0 with output that is not a whole number
- **THEN** it stops with a message that contains `can't read the state of stage 1-resman`
- **AND** it calls no `tofu`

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

## ADDED Requirements

### Requirement: OpenTofu gets no GitHub or Gandi credential
Every `tofu` call SHALL get `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning`
and `TF_VAR_token_gandi` set to the placeholder `none`, whatever the environment held, and SHALL
NOT see any other variable whose name starts with `TF_VAR_token_` or `GANDI_`, nor `GITHUB_TOKEN`
or `GH_TOKEN`.

#### Scenario: The token placeholders are set
- **WHEN** a valid run is made
- **THEN** every `tofu` call's environment holds exactly one value for each of `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning` and `TF_VAR_token_gandi`, and that value is `none`

#### Scenario: The environment can't replace a placeholder
- **WHEN** a valid run is made with `TF_VAR_token_repos=ghs_example`, `TF_VAR_token_gandi=example-gandi`, `TF_VAR_token_org=ghs_org`, `GITHUB_TOKEN=ghs_ambient`, `GH_TOKEN=gho_ambient` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` set in its environment
- **THEN** every `tofu` call has `TF_VAR_token_repos` and `TF_VAR_token_gandi` equal to `none` and has none of `TF_VAR_token_org`, `GITHUB_TOKEN`, `GH_TOKEN` and `GANDI_PERSONAL_ACCESS_TOKEN`
- **AND** none of `ghs_example`, `example-gandi`, `ghs_org`, `ghs_ambient`, `gho_ambient` and `example-pat` appears in any `tofu` call's environment

### Requirement: The plan acts as the stage's read-only account by impersonation
The command SHALL plan stage `<n>-<name>` acting as
`tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com` by impersonating it: every `gcloud`
call SHALL name that account in an `--impersonate-service-account=` argument, and OpenTofu SHALL
get an access token minted by impersonating that account and no other credential for every Google
call it makes. The command SHALL NOT check or change `gcloud`'s active account.

#### Scenario: The token is minted by impersonating the stage's read-only account
- **WHEN** a valid run is made
- **THEN** its first external call is `gcloud auth print-access-token --impersonate-service-account=tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** OpenTofu's environment holds `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.example-token`, the output of that call

#### Scenario: The account follows the stage
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** every `gcloud` call has the argument `--impersonate-service-account=tackler-workloads-ro@example-seed.iam.gserviceaccount.com` and no other `--impersonate-service-account=` argument
- **AND** its state object is `gs://example-state/2-workloads/default.tfstate`

#### Scenario: gcloud's active account is not checked
- **WHEN** a valid run is made while `gcloud auth list` would answer `tackler-resman-rw@example-seed.iam.gserviceaccount.com`, or no account
- **THEN** no `gcloud auth list` call is made and the external calls are exactly those of a valid run

#### Scenario: The impersonation fails
- **WHEN** a valid run is made but `gcloud auth print-access-token --impersonate-service-account=tackler-resman-ro@example-seed.iam.gserviceaccount.com` exits non-zero, or the token it prints is empty
- **THEN** it stops with a message that contains `can't act as tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** it makes no further `gcloud` call and calls no `tofu`

## REMOVED Requirements

### Requirement: The plan runs as the stage's read-only identity
**Reason**: The command no longer expects `gcloud` to be signed in as the stage's `-ro` account
and no longer checks the active account; it impersonates the account instead (design.md,
Decision 2), so the scenarios about the active account no longer hold.
**Migration**: Replaced by "The plan acts as the stage's read-only account by impersonation".
Run `stage plan <stage>` in a job whose sign-in may impersonate `tackler-<name>-ro` (the `plan`
environment), not in one signed in as that account.
