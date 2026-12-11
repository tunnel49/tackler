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

### Requirement: Plan creates and changes nothing
The command SHALL NOT create or change any state, lock, bucket or object, in Google Cloud or
elsewhere, beyond its saved plan and its results, and SHALL NOT change the job's Google Cloud
sign-in or configuration. Every `tofu init` and `tofu plan` SHALL hold no state lock.

#### Scenario: No lock is taken
- **WHEN** a valid run is made
- **THEN** both the `tofu init` and the `tofu plan` call have the argument `-lock=false`

#### Scenario: No writing command is called
- **WHEN** any run is made, valid or stopped
- **THEN** nothing it runs creates or changes anything in Google Cloud or in the job's Google Cloud sign-in or configuration: every `gcloud` call only reads, and no `tofu` call other than `init`, `plan` and `show` is made
- **AND** no file other than the saved plan, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` is written, so no credential file

### Requirement: A stage with no state is not planned
When the stage's state object does not exist, the command SHALL stop and say that the stage first
needs an approved run that reads the live objects, and SHALL NOT call `tofu`.

#### Scenario: The stage has no state yet
- **WHEN** a valid run is made but stage `1-resman`'s state object `gs://example-state/1-resman/default.tfstate` does not exist
- **THEN** it stops with a message that contains `stage 1-resman has no state yet` and `needs an approved run that reads the live objects`
- **AND** it calls no `tofu`

### Requirement: A plan that can't be trusted stops with its cause and no result
When the state can't be read or OpenTofu fails, the command SHALL stop with a message naming
the cause, and SHALL leave no saved plan and write no result.

#### Scenario: The state can't be read
- **WHEN** a valid run is made but stage `1-resman`'s state can't be read (for example access is denied), or its generation is not a whole number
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

### Requirement: The plan reads nothing but its own stage's state
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), and SHALL NOT list or describe the key ring
or keys, read the bucket's settings or read another stage's state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/1-resman/default.tfstate`, and OpenTofu is run only in `tofu/1-resman/`, with its backend in bucket `example-state` under prefix `1-resman`
- **AND** nothing that is run names a key ring, a key, the bucket's settings or another stage

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only state read is `gs://example-state/2-workloads/default.tfstate`, and nothing that is run names `1-resman`

### Requirement: OpenTofu gets no GitHub or Gandi credential
OpenTofu SHALL get the placeholder `none` as every module's GitHub token and as the Gandi token,
whatever the environment held, and SHALL get no GitHub or Gandi credential from the environment.

#### Scenario: The token placeholders are set
- **WHEN** a valid run is made
- **THEN** OpenTofu gets `none`, and nothing else, as the token of each of the modules `repos`, `labels` and `planning` and as the Gandi token

#### Scenario: The environment can't replace a placeholder
- **WHEN** a valid run is made with GitHub and Gandi credentials in its environment: `ghs_example` as the `repos` module's token, `example-gandi` as the Gandi token, `ghs_org` as another module's token, `ghs_ambient` and `gho_ambient` as GitHub tokens, and `example-pat` as a Gandi personal access token
- **THEN** OpenTofu still gets `none` as the `repos` module's token and as the Gandi token
- **AND** none of `ghs_example`, `example-gandi`, `ghs_org`, `ghs_ambient`, `gho_ambient` and `example-pat` reaches OpenTofu

### Requirement: The plan uses only the stage's read-only access
The command SHALL plan stage `<n>-<name>`, reading its state included, with only the read-only
access of `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`, obtained by the command
itself from the job's Google Cloud sign-in; the job need not be signed in as that account. When
that access can't be obtained, the command SHALL stop, naming the account, and make no plan.

#### Scenario: A stage is planned with its read-only access
- **WHEN** a valid run is made
- **THEN** the state of stage `1-resman` is read and its plan is made with only the read-only access of `tackler-resman-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: The read-only access follows the stage
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** its state is read and its plan is made with only the read-only access of `tackler-workloads-ro@example-seed.iam.gserviceaccount.com`, and no other stage's access is obtained

#### Scenario: The job need not be signed in as the read-only account
- **WHEN** a valid run is made in a job signed in as an identity that may act as `tackler-resman-ro@example-seed.iam.gserviceaccount.com` but is not that account, such as the `plan` environment's
- **THEN** the stage is planned and the command exits 0

#### Scenario: The read-only access can't be obtained
- **WHEN** a valid run is made but the read-only access of `tackler-resman-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-resman-ro@example-seed.iam.gserviceaccount.com`
- **AND** the stage's state is not read and it calls no `tofu`

## REMOVED Requirements

### Requirement: The plan runs as the stage's read-only identity
**Reason**: The command no longer expects `gcloud` to be signed in as the stage's `-ro` account
and no longer checks the active account; it obtains the stage's read-only access itself by
impersonating the account (design.md, Decision 2), so the scenarios about the active account no
longer hold. How the access is obtained is design (Decisions 2 and 9), checked by unit tests.
**Migration**: Replaced by "The plan uses only the stage's read-only access". Run
`stage plan <stage>` in a job whose sign-in may impersonate `tackler-<name>-ro` (the `plan`
environment), not in one signed in as that account.

### Requirement: Plan reads only its own stage's state, with the key it is given
**Reason**: Its scenarios list the exact external calls, which change with impersonation (no
`gcloud auth list`; the token comes first; every `gcloud` call names the `-ro` account). The
calls are mechanics: they move to design.md (Decision 9) and are checked by unit tests in
`internal/stage`. The outcome, reading nothing but the stage's own state, stays as a requirement.
**Migration**: Replaced by "The plan reads nothing but its own stage's state". The key the state
is read with stays covered by "The state and the saved plan are encrypted with the stage's key".
