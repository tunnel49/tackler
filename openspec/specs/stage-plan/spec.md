# stage-plan Specification

## Purpose

Plan one stage: show what a stage's code would change compared with that stage's state as last
applied, with only the stage's read-only access, reading nothing but that state (and, for stage
1, the value stage 0 hands on) and creating nothing.

Conventions used in the scenarios below. "A valid run" is `stage plan 2-project-factory`, started in a
directory that holds `tofu/2-project-factory/`, with the settings `SEED_PROJECT=example-seed`,
`STATE_BUCKET=example-state`,
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring`,
and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` naming writable files; the stage's read-only
access (that of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`) can be obtained, the
state object's generation is `1700000000000001`, the key ring, listed with the job's own sign-in, holds `key-0`, `key-1`, `key-pf`, `key-2`, `key-weave` labelled `tackler-role=state-0-org-setup`, `state-1-resman` (stage 1's key, which stage 0 makes until tackler#176), `state-2-project-factory`, `state-2-github`, `state-3-weave`, and `app-readonly`, `app-repos`, `app-labels`, `app-planning` labelled `tackler-role=app-<role>`, unless the scenario says otherwise (stage `0-bootstrap`'s key is `…/keyRings/example-ring/cryptoKeys/key-0`, `2-project-factory`'s `…/key-pf`, `2-github`'s `…/key-2`), and `tofu` succeeds. How the access is obtained
is in the design (by impersonation, after the job's single sign-in). In a valid run
`config/github/apps/` holds main's App manifests (`readonly.json`, `repos.json`, `labels.json`,
`planning.json`) and beside each its client ID `<role>.client-id`, and each App key, its versions
listed with the job's own sign-in, has one enabled version, unless the scenario says otherwise;
only stage `2-github` looks at them.
Every stage's `state-place.json` names the bucket labelled `tackler-role=example-state`
(`example-state`), the stage's name as the prefix and the accounts `tackler-<name>`, unless the
scenario says otherwise.
"Stops" means: exit code 1, one line on stderr that starts with `::error::` and names the cause,
nothing written to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, and no `tofu/<stage>/plan.tfplan` left
when the stage is known.
Where a scenario plans the repository's own `tofu/2-github/`, the run also has the settings
that stage declares beyond a valid run's: `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`,
`SEED_PROJECT_NUMBER=123456789012`, `GITHUB_REPOSITORY_OWNER=tunnel49` and `SIGNIN_IMAGE=sha256:`
followed by 64 `a`.

## Requirements

### Requirement: Plan one stage with `stage plan <stage>`
The command `stage plan <stage>` SHALL plan the stage directory `tofu/<stage>/` of the current
directory against that stage's state and exit 0 when a plan was made, with or without changes. It
SHALL take exactly the two arguments `plan` and a stage, and no flags.

#### Scenario: A stage with changes is planned
- **WHEN** a valid run is made and `tofu plan` exits 2 (changes)
- **THEN** the command exits 0
- **AND** `tofu/2-project-factory/plan.tfplan` exists afterwards

#### Scenario: A stage without changes is planned
- **WHEN** a valid run is made and `tofu plan` exits 0 (no changes), having written `plan.tfplan`
- **THEN** the command exits 0
- **AND** `tofu/2-project-factory/plan.tfplan` does not exist afterwards

#### Scenario: Wrong arguments
- **WHEN** the command is run with no arguments, with only `plan`, with a first argument other than `plan`, `plan-run` and `apply`, with `plan` and more than one further argument, or with any argument starting with `-`
- **THEN** it exits 2 and prints a usage line `usage: stage plan <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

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

### Requirement: Plan creates and changes nothing
The command SHALL NOT create or change any state, lock, bucket or object, in Google Cloud or
elsewhere, beyond its saved plan and its results, and SHALL NOT change the job's Google Cloud
sign-in or configuration. Every `tofu init` and `tofu plan` SHALL hold no state lock. A stage
with objects to import (spec `stage-import`) MAY write a copy of its state only to a scratch
copy of the stage in the working directory, removed before the command ends.

#### Scenario: No lock is taken
- **WHEN** a valid run is made
- **THEN** both the `tofu init` and the `tofu plan` call have the argument `-lock=false`

#### Scenario: The stage is initialised with the committed lock's providers only
- **WHEN** a valid run is made
- **THEN** its `tofu init` call has the argument `-lockfile=readonly`, so a provider the committed dependency lock doesn't name stops the plan

#### Scenario: No writing command is called
- **WHEN** any run is made, valid or stopped
- **THEN** nothing it runs creates or changes anything in Google Cloud or in the job's Google Cloud sign-in or configuration: every `gcloud` call only reads, and no `tofu` call other than `init`, `plan` and `show` is made, but for a stage with objects to import the reading of the providers' schema, the reading of the stage's state and the writing of the seeded copy to the scratch copy's own local state
- **AND** no file other than the saved plan, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` is written, so no credential file, but the scratch copy, which does not exist afterwards

### Requirement: The state and the saved plan are encrypted with the stage's key
Every `tofu` call SHALL get the environment variable `TF_ENCRYPTION` holding OpenTofu encryption
configuration that encrypts both the state and the plan with the `gcp_kms` key found on the key
ring for the stage, with `enforced = true` for both, and no unencrypted method or fallback.

#### Scenario: Encryption uses the stage's key and is enforced
- **WHEN** a valid run is made
- **THEN** every `tofu` call's `TF_ENCRYPTION` is exactly the configuration given in design.md (Decision "Encryption"), with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-pf"`
- **AND** it holds a `state` and a `plan` block, each with `enforced = true`, and no `unencrypted` method and no `fallback`

#### Scenario: A caller's encryption configuration is replaced
- **WHEN** a valid run is made with `TF_ENCRYPTION` set to a configuration with an `unencrypted` method
- **THEN** every `tofu` call sees the command's own `TF_ENCRYPTION`, not the caller's

#### Scenario: No key, no run
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-2-project-factory`
- **THEN** it stops (as in "The stage's key is missing or doubled") before OpenTofu is run, so no plan and no state is written

### Requirement: A stage with no state is not planned
When the stage's state object does not exist, the command SHALL stop and say that the stage first
needs an approved run that reads the live objects, and SHALL NOT call `tofu`.

#### Scenario: The stage has no state yet
- **WHEN** a valid run is made but stage `2-project-factory`'s state object `gs://example-state/2-project-factory/default.tfstate` does not exist
- **THEN** it stops with a message that contains `stage 2-project-factory has no state yet` and `needs an approved run that reads the live objects`
- **AND** it calls no `tofu`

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
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with the line `## Stage 2-project-factory`, holds the lines `Changes: yes (modules: labels, repos)` and `State generation: 1700000000000001`, and holds `tofu plan`'s stdout verbatim inside a fenced block opened with ```` ````text ````
- **AND** `tofu plan`'s stdout and stderr are also passed through to the command's stdout and stderr

#### Scenario: The summary of a plan without changes
- **WHEN** a valid run is made and `tofu plan` exits 0
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with `## Stage 2-project-factory` and holds the line `Changes: none`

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
- **WHEN** a valid run is made but stage `2-project-factory`'s state can't be read (for example access is denied), or its generation is not a whole number
- **THEN** it stops with a message that contains `can't read the state of stage 2-project-factory`
- **AND** it calls no `tofu`

#### Scenario: OpenTofu init fails
- **WHEN** a valid run is made but `tofu init` exits 1
- **THEN** it stops with a message that contains `tofu init failed for stage 2-project-factory`
- **AND** `tofu plan` is not called

#### Scenario: OpenTofu plan fails
- **WHEN** a valid run is made but `tofu plan` exits 1, or any code other than 0 and 2, having written `plan.tfplan`
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-project-factory`
- **AND** `tofu/2-project-factory/plan.tfplan` does not exist afterwards

#### Scenario: Reading the saved plan fails
- **WHEN** a valid run is made, `tofu plan` exits 2, and `tofu show -json` exits 1 or prints output that is not JSON
- **THEN** it stops with a message that contains `can't read the plan of stage 2-project-factory`
- **AND** `tofu/2-project-factory/plan.tfplan` does not exist afterwards

#### Scenario: A saved plan from an earlier run is not left behind
- **WHEN** `tofu/2-project-factory/plan.tfplan` exists before a run of `stage plan 2-project-factory` that stops for any cause other than wrong arguments
- **THEN** `tofu/2-project-factory/plan.tfplan` does not exist afterwards

### Requirement: People read "stage", never "root"
Text the command writes itself (usage, messages, outputs, summary) SHALL NOT contain the word
`root` and SHALL NOT point at a "Changes made outside Tackler" option.

#### Scenario: No "root" in Tackler's own text
- **WHEN** any of the runs in this spec is made, with fakes whose own output does not contain `root`
- **THEN** none of stdout, stderr, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` contains `root` (any case) or `Changes made outside Tackler`

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), the object an earlier stage hands on, the key
ring's keys with their labels, for `2-github` the App keys' version states, and what spec
`state-move` lets a stage read. It SHALL read nothing else: no key material, no other object of
the ring, no bucket setting, no other state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/2-project-factory/default.tfstate`, and OpenTofu is run only in `tofu/2-project-factory/`, with its backend in bucket `example-state` under prefix `2-project-factory`
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage's state

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` exists
- **THEN** the only state read is `gs://example-state/2-project-factory/default.tfstate`, and no state or prefix of stage `1-resman` is read (`gs://example-state/1-resman/…`)
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`, so `gs://example-state/outputs/2-project-factory.json` is not read

#### Scenario: Stage 2 reads only the App keys' versions
- **WHEN** `stage plan 2-github` is run with valid settings and `tofu/2-github/` exists
- **THEN** the only Cloud KMS reads are one listing of the key ring's keys and one listing of the versions of each of `app-readonly`, `app-repos`, `app-labels` and `app-planning`, made with the job's own sign-in
- **AND** no state key's versions are read, no key's material or public key is read, and nothing is signed

### Requirement: OpenTofu gets no GitHub or Gandi credential
OpenTofu SHALL get the placeholder `none` as every module's GitHub token,
whatever the environment held, and SHALL get no GitHub or Gandi credential from the environment.

#### Scenario: The token placeholders are set
- **WHEN** a valid run is made
- **THEN** OpenTofu gets `none`, and nothing else, as the token of each of the modules `repos`, `labels` and `planning`

#### Scenario: The environment can't replace a placeholder
- **WHEN** a valid run is made with GitHub and Gandi credentials in its environment: `ghs_example` as the `repos` module's token, `ghs_org` as another module's token, `ghs_ambient` and `gho_ambient` as GitHub tokens, and `example-pat` as a Gandi personal access token
- **THEN** OpenTofu still gets `none` as the `repos` module's token
- **AND** none of `ghs_example`, `ghs_org`, `ghs_ambient`, `gho_ambient` and `example-pat` reaches OpenTofu

### Requirement: The plan uses only the stage's read-only access
The command SHALL plan stage `<n>-<name>`, reading its state included, with only the read-only
access of the `-ro` account its state place names (spec `state-move`), obtained by the command
itself from the job's Google Cloud sign-in; the job need not be signed in as that account. When
that access can't be obtained, the command SHALL stop, naming the account, and make no plan.

#### Scenario: A stage is planned with its read-only access
- **WHEN** a valid run is made
- **THEN** the state of stage `2-project-factory` is read and its plan is made with only the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: The read-only access follows the stage
- **WHEN** `stage plan 2-github` is run with valid settings and `tofu/2-github/` exists
- **THEN** its state is read and its plan is made with only the read-only access of `tackler-github-ro@example-seed.iam.gserviceaccount.com`, and no other stage's access is obtained

#### Scenario: The job need not be signed in as the read-only account
- **WHEN** a valid run is made in a job signed in as an identity that may act as `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` but is not that account, such as the `plan` environment's
- **THEN** the stage is planned and the command exits 0

#### Scenario: The read-only access can't be obtained
- **WHEN** a valid run is made but the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`
- **AND** the stage's state is not read and it calls no `tofu`

### Requirement: A stage that would adopt an undescribed object is not planned
When the stage's code has an `import` block for an object that is not in the stage's state and
the stage holds no description of it (spec `stage-import`), the command SHALL stop before
OpenTofu plans the stage, naming the stage and every such object and saying that a description
is needed. It SHALL tell this from the stage's code and state alone, reading no live object. An
`import` block for an object already in the state SHALL NOT stop it.

#### Scenario: The code adopts an object not yet in the state
- **WHEN** a valid run is made, `tofu/2-project-factory/adopt.tf` holds an `import` block with `to = google_folder.units` and `id = "folders/123"`, `tofu/2-project-factory/` holds no description, and the stage's state, as OpenTofu shows it, holds no resource at `google_folder.units`
- **THEN** it stops with a message that contains `stage 2-project-factory would adopt google_folder.units`, `no description` and `tofu/2-project-factory/imports/`
- **AND** OpenTofu does not plan the stage (no `tofu plan` call), nothing is read in Google Cloud but the stage's own state, and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` are unchanged

#### Scenario: Every object to adopt is named
- **WHEN** a valid run is made, `tofu/2-project-factory/` holds `import` blocks for `google_folder.units`, `google_folder.audit` and `module.repos.github_repository.repo["loom"]`, in two files, and no description, and the stage's state holds only `google_folder.audit`
- **THEN** it stops with a message that contains `stage 2-project-factory would adopt google_folder.units, module.repos.github_repository.repo["loom"]` (sorted, the object already in the state left out)
- **AND** OpenTofu does not plan the stage

#### Scenario: An object already in the state is not adopted again
- **WHEN** a valid run is made, `tofu/2-project-factory/` holds `import` blocks for `google_folder.units` and `module.repos.github_repository.repo["loom"]`, the stage's state holds both, and `tofu plan` exits 2
- **THEN** the command exits 0 and `tofu/2-project-factory/plan.tfplan` exists afterwards, as for any plan with changes

#### Scenario: Import blocks in every kind of code file count
- **WHEN** a valid run is made with the stage's state holding no `google_folder.units` and no description, and `tofu/2-project-factory/` holds an `import` block for `google_folder.units` only in `adopt.tf.json`, and again only in `adopt.tofu`, and again only in `adopt.tofu.json`
- **THEN** each time it stops with a message that contains `stage 2-project-factory would adopt google_folder.units`

#### Scenario: A commented-out import block does not count
- **WHEN** a valid run is made, `tofu/2-project-factory/main.tf` holds an `import` block for `google_folder.units` only inside comments (`#`, `//` and `/* … */`) and a string that contains `import {`, and `tofu plan` exits 2
- **THEN** the command exits 0 and the stage is planned

#### Scenario: The state can't be read for the check
- **WHEN** a valid run is made, `tofu/2-project-factory/adopt.tf` holds an `import` block for `google_folder.units`, and OpenTofu fails to show the stage's state or shows something that is not JSON
- **THEN** it stops with a message that contains `can't read the state of stage 2-project-factory`
- **AND** OpenTofu does not plan the stage

### Requirement: An adoption Plan can't check is refused
An `import` block whose object can't be told from the code alone, one with `for_each`, whose
`to` is not one literal address or whose `id` is not one literal string, SHALL stop the command
as an adoption would, before OpenTofu plans the stage, saying that each object to adopt needs
its own `import` block. A code file it can't read SHALL stop it too, naming the file.

#### Scenario: An import block with for_each or a computed address
- **WHEN** a valid run is made and `tofu/2-project-factory/adopt.tf` holds an `import` block with `for_each = var.folders` and `to = google_folder.f[each.key]`, and again one with `to = google_folder.f[local.name]` and no `for_each`, whatever the stage's state holds
- **THEN** each time it stops with a message that contains `stage 2-project-factory has an import block Plan can't check` and `its own import block`
- **AND** OpenTofu does not plan the stage

#### Scenario: An import block with a computed ID
- **WHEN** a valid run is made and `tofu/2-project-factory/maintenance.tf` holds a dated `import` block with `to = google_folder.units` and `id = "folders/${var.units_id}"`, and again `id = local.units_id`, whatever the stage's state holds
- **THEN** each time it stops with a message that contains `stage 2-project-factory has an import block Plan can't check`
- **AND** OpenTofu does not plan the stage

#### Scenario: A code file Plan can't read
- **WHEN** a valid run is made and `tofu/2-project-factory/adopt.tf` ends inside an unterminated `/*` comment, and again `tofu/2-project-factory/adopt.tf.json` holds something that is not JSON
- **THEN** each time it stops with a message that contains `can't read the code of stage 2-project-factory` and names the file
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: A saved plan that adopts is never kept
When OpenTofu's saved plan imports any object, the command SHALL stop, naming the stage and the
objects as for an adoption in the code, and SHALL keep no saved plan and report nothing.

#### Scenario: A saved plan that adopts is not kept
- **WHEN** a valid run is made with no `import` block in `tofu/2-project-factory/`, `tofu plan` exits 2, and `tofu show -json` of the saved plan lists a change at `google_folder.units` that imports it (`importing` with id `folders/123`)
- **THEN** it stops with a message that contains `stage 2-project-factory would adopt google_folder.units` and `needs an approved run that reads the live objects`
- **AND** `tofu/2-project-factory/plan.tfplan` does not exist afterwards and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` are unchanged

### Requirement: The settings, the key ring among them, and the stage are checked before anything is called
Before calling any external command the command SHALL check its settings and the stage, and
SHALL stop naming every setting that is missing or malformed, or naming the unknown stage.
A valid run has `KEYRING` and no `STATE_KEY`.

#### Scenario: A setting is missing
- **WHEN** a valid run is made with one of `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY` unset or empty
- **THEN** it stops with a message that names that setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Several settings are missing
- **WHEN** a valid run is made with both `STATE_BUCKET` and `KEYRING` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The key ring is malformed
- **WHEN** a valid run is made with `KEYRING=example-ring` (not of the form `projects/<project>/locations/<location>/keyRings/<ring>`)
- **THEN** it stops with a message that names `KEYRING` and the expected form
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The seed project or bucket is malformed
- **WHEN** a valid run is made with `SEED_PROJECT=Example Seed` or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Unknown stage
- **WHEN** the command is run as `stage plan 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage plan resman` (not of the form `<digits>-<name>`), with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: The stage's key is found on the key ring by its label
The command SHALL list the keys of `KEYRING` with the job's own Google Cloud sign-in, before it
obtains the stage's read-only access, and SHALL use as the stage's state key the one key
labelled `tackler-role=state-<stage>`. It SHALL read no state key setting.

#### Scenario: The key is found by its label, not its name
- **WHEN** a valid run is made in which the key labelled `tackler-role=state-2-project-factory` is named `t49-k3y1rs` and a key named `key-pf` carries another label
- **THEN** every `tofu` call's encryption uses `projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/t49-k3y1rs`

#### Scenario: The keys are listed with the job's own sign-in, before the read-only access
- **WHEN** a valid run is made
- **THEN** the key ring is listed once, without acting as any other account, and before the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` is obtained

#### Scenario: The stage's key is missing or doubled
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-2-project-factory`, and again but it holds two, `key-pf` and `key-pfb`
- **THEN** it stops with a message that contains `tackler-role=state-2-project-factory` and `example-ring` (the first time) or `2 keys labelled tackler-role=state-2-project-factory`, `key-pf` and `key-pfb` (the second)
- **AND** the read-only access is not obtained, the state is not read, and it calls no `tofu`

#### Scenario: The key ring can't be listed
- **WHEN** a valid run is made but listing the keys of the key ring fails (for example access is denied)
- **THEN** it stops with a message that contains `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring`
- **AND** the read-only access is not obtained, the state is not read, and it calls no `tofu`

#### Scenario: Main's state key settings have no effect
- **WHEN** a valid run is made with `STATE_KEY=projects/x/locations/y/keyRings/z/cryptoKeys/other` and `STATE_KEY_1_RESMAN=projects/x/locations/y/keyRings/z/cryptoKeys/other` set
- **THEN** the external calls are exactly the same as in the run without them, and no `gcloud` or `tofu` call sees either setting

### Requirement: Stage 0 is given the names of its keys
When the stage is `0-org-setup`, OpenTofu SHALL get stage 0's inputs `state_keys` and `app_keys`
from the key ring's listing: each stage's and each App's key name (the last part of its resource
name), found by its label. A later stage's missing state key SHALL be left out of `state_keys`
(stage 0 names it, spec `stage-code`); any other missing key, or a doubled key, SHALL stop the
command. Other stages SHALL get neither input.

#### Scenario: Stage 0 gets its key names from the ring
- **WHEN** `stage plan 0-org-setup` is run with valid settings and `tofu/0-org-setup/` exists
- **THEN** OpenTofu gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-github" = "key-2", "3-weave" = "key-weave"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`, and its encryption uses `…/cryptoKeys/key-0`

#### Scenario: A key stage 0 names is missing
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds no key labelled `tackler-role=app-planning`, and again none labelled `tackler-role=state-0-org-setup`
- **THEN** it stops with a message that contains `tackler-role=app-planning` (the first time) or `tackler-role=state-0-org-setup` (the second)
- **AND** the read-only access of `tackler-org-setup-ro@example-seed.iam.gserviceaccount.com` is not obtained and it calls no `tofu`

#### Scenario: A later stage's missing key is left out
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds no key labelled `tackler-role=state-2-github`
- **THEN** the command exits 0, and OpenTofu gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "3-weave" = "key-weave"}` and the four App keys

#### Scenario: A doubled key stops it
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds two keys labelled `tackler-role=state-2-github`, `key-2` and `key-2b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-2-github`, `key-2` and `key-2b`, and it calls no `tofu`

#### Scenario: A caller's key inputs are replaced
- **WHEN** `stage plan 0-org-setup` is run with valid settings and `TF_VAR_state_keys` and `TF_VAR_app_keys` set to other maps in its environment
- **THEN** OpenTofu gets the inputs found on the ring, not the caller's

#### Scenario: Other stages need and get no other key
- **WHEN** a valid run is made in which the key ring holds only `key-pf`, labelled `tackler-role=state-2-project-factory`, and `TF_VAR_state_keys` and `TF_VAR_app_keys` are set in its environment
- **THEN** the command exits 0, and OpenTofu gets neither input

### Requirement: A stage gets the settings it declares
For each input of this table the stage declares, OpenTofu SHALL get its setting's value:

| Input | Setting |
|---|---|
| `seed_project` | `SEED_PROJECT` |
| `seed_project_number` | `SEED_PROJECT_NUMBER` |
| `state_bucket` | `STATE_BUCKET` |
| `kms_key_ring` | `KEYRING` |
| `org_id` | `ORG_ID` |
| `billing_account` | `BILLING_ACCOUNT` |
| `alert_email` | `ALERT_EMAIL` |
| `repo_id` | `GITHUB_REPOSITORY_ID` |
| `owner_id` | `GITHUB_REPOSITORY_OWNER_ID` |
| `owner` | `GITHUB_REPOSITORY_OWNER` |

#### Scenario: Stage 0 gets its settings
- **WHEN** `stage plan 0-org-setup` is run with "the stage 0 settings": a valid run's plus `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321` and `GITHUB_REPOSITORY_OWNER_ID=12345678`, with `tofu/0-org-setup/` declaring every input of the table but `owner`
- **THEN** the command exits 0, and OpenTofu gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`, besides `state_keys` and `app_keys`

#### Scenario: Stage 2 gets the owner's login
- **WHEN** `stage plan 2-github` is run with valid settings and `GITHUB_REPOSITORY_OWNER=tunnel49`, with `tofu/2-github/` declaring `owner`, and again with `GITHUB_REPOSITORY_OWNER` unset
- **THEN** the first time the command exits 0 and OpenTofu gets `owner` = `tunnel49`
- **AND** the second time it stops with a message that names `GITHUB_REPOSITORY_OWNER`, and calls neither `gcloud` nor `tofu`

#### Scenario: Stage 0 stops without the alert address
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings but `ALERT_EMAIL` unset
- **THEN** it stops with a message that names `ALERT_EMAIL`, and calls neither `gcloud` nor `tofu`

### Requirement: A stage gets no setting it doesn't declare
OpenTofu SHALL get no input of the table in "A stage gets the settings it declares" that the
stage's code doesn't declare. The command SHALL tell what the stage declares from its code alone.

#### Scenario: A stage gets only the settings it declares
- **WHEN** a valid run is made with the stage 0 settings and `tofu/2-project-factory/` declares only `billing_account` and `state_bucket`, and again with `tofu/2-project-factory/` declaring none of the table's inputs
- **THEN** OpenTofu gets `billing_account` = `0A0A0A-1B1B1B-2C2C2C` and `state_bucket` = `example-state` and no other input of the table (the first time), and no input of the table (the second)

### Requirement: A missing setting the stage declares stops the plan
When the setting of an input the stage declares is missing or empty, the command SHALL stop before
calling anything, naming every such setting. A setting whose input the stage doesn't declare is
not needed.

#### Scenario: A declared setting is missing
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings (Scenario "Stage 0 gets its settings") but `ORG_ID` and `GITHUB_REPOSITORY_OWNER_ID` unset, and again with `BILLING_ACCOUNT` empty
- **THEN** it stops with one message that names both `ORG_ID` and `GITHUB_REPOSITORY_OWNER_ID` (the first time) or `BILLING_ACCOUNT` (the second)
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A setting the stage doesn't declare may be missing
- **WHEN** a valid run is made in which `tofu/2-project-factory/` declares only `billing_account`, with `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` and none of `SEED_PROJECT_NUMBER`, `ORG_ID`, `GITHUB_REPOSITORY_ID` and `GITHUB_REPOSITORY_OWNER_ID` set
- **THEN** the command exits 0 and the stage is planned

### Requirement: A caller can't set the settings' inputs
A caller's own value for any input of the table in "A stage gets the settings it declares" SHALL
NOT reach OpenTofu, whether or not the stage declares that input.

#### Scenario: A caller's values for the inputs are replaced
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings and `TF_VAR_seed_project=other-seed`, `TF_VAR_org_id=999` and `TF_VAR_billing_account=FFFFFF-FFFFFF-FFFFFF` in its environment, and again a valid run is made with the same three in its environment and `tofu/2-project-factory/` declaring none of the table's inputs
- **THEN** OpenTofu gets `seed_project` = `example-seed`, `org_id` = `111122223333` and `billing_account` = `0A0A0A-1B1B1B-2C2C2C` (the first time), and none of `other-seed`, `999` and `FFFFFF-FFFFFF-FFFFFF` reaches OpenTofu either time

### Requirement: Stage 2 leaves out a module whose App isn't ready
When planning `2-github`, the command SHALL leave out of the plan each module with a GitHub
credential (`repos`, `labels`, `planning`) whose App, or the read-only App, isn't ready, and plan
the rest. An App `<role>` is ready when `config/github/apps/<role>.json` is its manifest,
`<role>.client-id` beside it holds a client ID, and the one key labelled `tackler-role=app-<role>`
has an enabled version. Nothing in a module left out is planned.

#### Scenario: Every App is ready
- **WHEN** `stage plan 2-github` is run with valid settings, `tofu/2-github/` exists, `config/github/apps/` holds main's manifests and client IDs, and each App key has an enabled version
- **THEN** no module is left out: OpenTofu plans the whole stage

#### Scenario: A module's App isn't ready
- **WHEN** a run as in "Every App is ready" is made, but `config/github/apps/planning.client-id` is missing, and again but the key labelled `tackler-role=app-planning` has no enabled version (only a version pending import, disabled or destroyed), and again but no key carries that label
- **THEN** each time the command exits 0, module `planning` is left out of the plan (design.md of `missing-app-blocks-only-its-modules`, Decision 1), and modules `repos` and `labels` and everything outside the modules are planned

#### Scenario: The read-only App isn't ready
- **WHEN** a run as in "Every App is ready" is made, but the key labelled `tackler-role=app-readonly` has no enabled version
- **THEN** the command exits 0 and modules `repos`, `labels` and `planning` are all left out, and everything outside them is planned

#### Scenario: A module left out reports no changes
- **WHEN** a run as in "A module's App isn't ready" (no client ID) is made in which the stage's state holds objects of `module.planning` that its code would change, and `tofu show -json` lists changes only at `module.labels`
- **THEN** `GITHUB_OUTPUT` holds `changes=true` and `modules=labels`

#### Scenario: Other stages check no App
- **WHEN** a valid run is made with no `config/github/apps/` and a key ring whose App keys have no enabled version
- **THEN** the command exits 0, no module is left out and no key's versions are read

### Requirement: The run page names each module left out and what to do
When stage 2 leaves out a module, the command SHALL append after the stage's section a section
naming each module left out, its App, what is missing, and where to fix it: the sign-in page's
`/setup?app=<App>` (`/setup` when the App's manifest can't be read), and `Setup · Import an App
key` when the App's key is what is missing. When no module is left out, it SHALL append no such
section.

#### Scenario: A module left out for its client ID
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.client-id` missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, after the section `## Stage 2-github`, a section that starts with `## Stage 2-github: modules left out` and holds a line that starts with `` - `planning` `` and contains `t49-tackler-tracking`, `config/github/apps/planning.client-id` and `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`
- **AND** no line in it names `repos` or `labels`, and no line contains `tunnel49.github.io`

#### Scenario: A module left out for its key
- **WHEN** a run as in "A module's App isn't ready" is made with the key labelled `tackler-role=app-planning` holding no enabled version
- **THEN** the line for `planning` contains `tackler-role=app-planning`, `no enabled version`, `Setup · Import an App key` and `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`

#### Scenario: A module left out for its manifest
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.json` missing
- **THEN** the line for `planning` contains `config/github/apps/planning.json` and `https://tackler-737222645890.europe-north1.run.app/setup`, and no `?app=`

#### Scenario: Modules left out for the read-only App
- **WHEN** a run as in "The read-only App isn't ready" is made
- **THEN** the section holds a line for each of `labels`, `planning` and `repos`, in that order, each containing `t49-tackler-plan` and `tackler-role=app-readonly`

#### Scenario: No section when nothing is left out
- **WHEN** a run as in "Every App is ready" is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-github: modules left out`

### Requirement: App readiness that can't be read stops the plan
When the command can't tell whether an App key has an enabled version, it SHALL stop, naming the
key and holding Google's reason, rather than leave a module out or plan it.

#### Scenario: An App key's versions can't be listed
- **WHEN** a run as in "Every App is ready" is made, but listing the versions of the key labelled `tackler-role=app-labels` fails, `gcloud` printing `PERMISSION_DENIED: example-denial` on stderr
- **THEN** it stops with a message that contains `tackler-role=app-labels` and `PERMISSION_DENIED: example-denial`
- **AND** it calls no `tofu plan`

### Requirement: Stage 2 gets the sign-in image's digest as a setting
The input `signin_image` SHALL get the setting `SIGNIN_IMAGE` as the inputs of the table in "A
stage gets the settings it declares" get theirs: only when the stage declares it, a missing or
empty value stops the plan before anything is called, and a caller's own value never reaches
OpenTofu.

#### Scenario: Stage 2 gets the sign-in image's digest
- **WHEN** `stage plan 2-github` is run with valid settings, `GITHUB_REPOSITORY_OWNER=tunnel49` and `SIGNIN_IMAGE=sha256:` followed by 64 `a`, with `tofu/2-github/` declaring `signin_image`
- **THEN** the command exits 0 and OpenTofu gets `signin_image` = `sha256:` followed by 64 `a`

#### Scenario: Stage 2 stops without the image's digest
- **WHEN** `stage plan 2-github` is run as in "Stage 2 gets the sign-in image's digest" but with `SIGNIN_IMAGE` unset, and again empty
- **THEN** it stops with a message that names `SIGNIN_IMAGE`, and calls neither `gcloud` nor `tofu`

#### Scenario: Only a stage that declares it gets the digest
- **WHEN** a valid run is made with `SIGNIN_IMAGE` unset and `TF_VAR_signin_image=sha256:` followed by 64 `b` in its environment, `tofu/2-project-factory/` not declaring `signin_image`
- **THEN** the command exits 0, and OpenTofu gets no `signin_image`
- **AND** the caller's value reaches no `tofu` call

### Requirement: The sign-in page's address comes from the sign-in App's manifest
The address the reasons link to SHALL be the callback URL of the sign-in App's manifest,
`config/github/apps/signin.json`, without its path; when a module is left out and that address
can't be read, the command SHALL stop, naming the file.

#### Scenario: The sign-in page's address can't be read
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/signin.json` missing
- **THEN** the command stops with a message that names `config/github/apps/signin.json`

### Requirement: Stage 2 is not planned before stage 0 has handed on
When stage 0's handed-on object `tfvars/0-org-setup.auto.tfvars.json` does not exist in the seed
project's bucket labelled `tackler-role=iac-outputs`, `stage plan 2-project-factory` SHALL stop,
saying that stage 0 has handed nothing on yet and must be applied first, and SHALL NOT run
`tofu plan`. When the object can't be read for any other reason, it SHALL stop, naming the object
and the error. It SHALL read the object with the stage's read-only access.

#### Scenario: Stage 0 has handed nothing on to stage 2 yet
- **WHEN** `stage plan 2-project-factory` is run with valid settings, `tofu/2-project-factory/` exists, the seed project's bucket labelled `tackler-role=iac-outputs` is `t49-outabc`, but `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` does not exist
- **THEN** it stops with a message that contains `stage 0 has handed nothing on yet` and `apply stage 0 first`
- **AND** it runs no `tofu plan`

#### Scenario: Stage 0's handed-on object is read with stage 2's read-only access
- **WHEN** `stage plan 2-project-factory` is run with valid settings, `tofu/2-project-factory/` exists, the bucket labelled `tackler-role=iac-outputs` is `t49-outabc` and `tofu plan` exits 2
- **THEN** `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` is read with the access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`, not the job's own sign-in

#### Scenario: Stage 0's handed-on object can't be read by stage 2
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` exists, the bucket labelled `tackler-role=iac-outputs` is `t49-outabc`, but reading `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` fails for a reason other than it being missing (for example access is denied)
- **THEN** it stops with a message that contains `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` and the error
- **AND** it runs no `tofu plan`

### Requirement: A stage that declares outputs_bucket gets iac-outputs' name
When a stage declares the input `outputs_bucket`, OpenTofu SHALL get the name of the one bucket
of the seed project labelled `tackler-role=iac-outputs`. With no such bucket, or more than one,
the command SHALL stop before `tofu`, saying how many it found. A caller's own
`TF_VAR_outputs_bucket` SHALL NOT reach OpenTofu.

#### Scenario: The project factory gets iac-outputs' name
- **WHEN** `stage plan 2-project-factory` is run with valid settings, `tofu/2-project-factory/` declaring `outputs_bucket`, the seed project's bucket labelled `tackler-role=iac-outputs` being `t49-outabc`, and `TF_VAR_outputs_bucket=other` in its environment
- **THEN** the command exits 0 and OpenTofu gets `outputs_bucket` = `t49-outabc`
- **AND** `other` reaches no `tofu` call

#### Scenario: No bucket is labelled iac-outputs
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` declaring `outputs_bucket`, but no bucket of the seed project is labelled `tackler-role=iac-outputs`
- **THEN** it stops with a message that contains `0 buckets labelled tackler-role=iac-outputs`
- **AND** it runs no `tofu` call

### Requirement: Plan never holds Tackler's Temporal key
OpenTofu SHALL get the placeholder `none` as the input `token_temporal` at Plan, whatever the
environment held, and Plan SHALL read no secret.

#### Scenario: Plan gets a placeholder for the Temporal key
- **WHEN** a valid run is made with `TF_VAR_token_temporal=example-temporal-key` in its environment and `tofu/2-project-factory/` declares `token_temporal`
- **THEN** the stage is planned, and OpenTofu gets `none`, and nothing else, as `token_temporal`
- **AND** no secret is read

### Requirement: Plan never holds Tackler's Grafana key
OpenTofu SHALL get the placeholder `none` as the input `token_grafana` at Plan, whatever the environment held, and Plan SHALL read no secret.

#### Scenario: Plan gets a placeholder for the Grafana key
- **WHEN** a valid run is made with `TF_VAR_token_grafana=example-grafana-key` in its environment and `tofu/2-project-factory/` declares `token_grafana`
- **THEN** the stage is planned, and OpenTofu gets `none`, and nothing else, as `token_grafana`
- **AND** no secret is read

### Requirement: Plan never holds Grafana's key for Claude
OpenTofu SHALL get the placeholder `none` as the input `token_claude` at Plan, whatever the environment held, and Plan SHALL read no secret.

#### Scenario: Plan gets a placeholder for the key for Claude
- **WHEN** a valid run is made with `TF_VAR_token_claude=example-claude-key` in its environment and `tofu/2-project-factory/` declares `token_claude`
- **THEN** the stage is planned, and OpenTofu gets `none`, and nothing else, as `token_claude`
- **AND** no secret is read
