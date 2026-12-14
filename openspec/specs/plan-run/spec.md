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
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring`, `GITHUB_RUN_ID=555`, `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333`,
`GITHUB_SERVER_URL=https://github.com`, `GITHUB_REPOSITORY=tunnel49/tackler`, and
`GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` naming writable files. In a valid run the key ring, listed with the job's own sign-in, holds `key-0`, `key-1`, `key-2` labelled `tackler-role=state-0-bootstrap`, `state-1-resman`, `state-2-workloads`, and `app-readonly`, `app-repos`, `app-labels`, `app-planning` labelled `tackler-role=app-<role>`, unless the scenario says otherwise (stage `<n>-<name>`'s key is `…/keyRings/example-ring/cryptoKeys/key-<n>`); every stage's
read-only access can be obtained, every stage has a state, with generation
`170000000000000<n+1>` for stage `<n>-<name>`, OpenTofu succeeds (its initialization leaves a
dependency lock and a provider binary naming the stage), and no stage has changes unless the
scenario says so. A stage is "planned" when OpenTofu has planned its directory against its
state; a stage is "used" when anything is done for it: its read-only access obtained, or its key,
state or directory used. "Stops" means: exit code 1, one line on stderr that starts with
`::error::` and names the cause, nothing written to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, and
no `tofu/<stage>/plan.tfplan` left in any stage and no `sealed-plan/` left. How each stage's access is obtained and what is
passed to OpenTofu is in design.md; the scenarios state only what results.
Where a scenario plans the repository's own `tofu/2-workloads/`, the run also has the settings
that stage declares beyond a valid run's: `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`,
`SEED_PROJECT_NUMBER=123456789012`, `GITHUB_REPOSITORY_OWNER=tunnel49` and `SIGNIN_IMAGE=sha256:`
followed by 64 `a`.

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
Before using any stage the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`,
`GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, and the run's number `GITHUB_RUN_ID` and commit
`GITHUB_SHA`, and SHALL stop naming every one that is missing or malformed. A valid run has
`GITHUB_RUN_ID=555`, `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` and `KEYRING`, and no
`STATE_KEY_<N>_<NAME>` setting (design.md, Decision 1).

#### Scenario: Run settings are missing
- **WHEN** a valid run is made with both `SEED_PROJECT` and `GITHUB_OUTPUT` unset
- **THEN** it stops with one message that names both settings
- **AND** it uses no stage

#### Scenario: A run setting is malformed
- **WHEN** a valid run is made with `STATE_BUCKET=gs://example-state`, and again with `KEYRING=example-ring`
- **THEN** it stops with a message that names `STATE_BUCKET` (the first time) or `KEYRING` (the second)
- **AND** it uses no stage

#### Scenario: The key ring is missing
- **WHEN** a valid run is made with `KEYRING` unset
- **THEN** it stops with a message that names `KEYRING`
- **AND** it uses no stage and calls neither `gcloud` nor `tofu`

#### Scenario: The run's number or commit is missing or malformed
- **WHEN** a valid run is made with `GITHUB_RUN_ID` unset and `GITHUB_SHA=main`, or with `GITHUB_RUN_ID=12a` and `GITHUB_SHA` unset
- **THEN** it stops with one message that names both `GITHUB_RUN_ID` and `GITHUB_SHA`
- **AND** it uses no stage, even when no stage would have changes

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
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, the one labelled `tackler-role=state-<n>-<name>` on the key ring (`…/key-<n>`), as `stage-plan` encrypts them, and with no other stage's key
- **AND** only stage `0-bootstrap` is given the inputs `state_keys` and `app_keys`, as `stage-plan` gives them

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `1-resman` has changes, and `tofu/0-bootstrap/plan.tfplan` and `tofu/2-workloads/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/1-resman/plan.tfplan` exists and neither `tofu/0-bootstrap/plan.tfplan` nor `tofu/2-workloads/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-workloads` has changes, and a GitHub App token (`ghs_example`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-workloads` is planned with the placeholder `none` as every module's GitHub token
- **AND** none of `ghs_example` and `ghs_ambient` reaches OpenTofu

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

### Requirement: A stage that can't be planned fails the run
When `stage plan` would stop for a stage the run has reached, the run SHALL stop with that stage's
message, use no later stage and report no stage to apply, even when an earlier stage was planned.
This includes a reached stage whose code would adopt an object not yet in its state.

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

#### Scenario: A reached stage would adopt an object
- **WHEN** a valid run is made, `tofu/1-resman/adopt.tf` holds an `import` block for `google_folder.units`, stage `1-resman`'s state holds no `google_folder.units`, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.units` and `needs an approved run that reads the live objects`
- **AND** stage `0-bootstrap` was planned, stage `1-resman` is not planned, stage `2-workloads` is not used, and `sealed-plan/` does not exist afterwards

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
`.github/workflows/plan.yaml` SHALL start by hand (optional inputs `stage` and `operations`,
passed through the environment) or on a push to `main`, with no `if:`, App or Gandi token or
secret. It SHALL sign in to Google once, as environment `plan`, run `stage plan-run` once in
concurrency group `tackler-state`, and keep what it sealed for one day.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line's key is `if:`, its `on:` holds `workflow_dispatch` and `push` with branches `[main]` and nothing else, and its `name:` is `"Setup · Plan"`
- **AND** `workflow_dispatch` has exactly the inputs `stage` and `operations`, each of type `string` and not required

#### Scenario: The maintenance inputs never reach a shell line
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage plan-run` gets `OPERATIONS_STAGE` from `inputs.stage` and `OPERATIONS` from `inputs.operations` through `env:`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and its only permissions are `contents: read` and `id-token: write`

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan` and concurrency group `tackler-state`

#### Scenario: The workflow signs in once, as the plan environment
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for a day
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention one day, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

### Requirement: A run with a stage to apply seals it for Apply
When the run reports a stage to apply, it SHALL write to `sealed-plan/` exactly that stage's
saved plan, dependency lock and provider directory, under `sealed-plan/<stage>/`, and the record
`plan-meta.json` of the run, and nothing else. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json`, `1-resman/plan.tfplan`, `1-resman/.terraform.lock.hcl` and the files under `1-resman/.terraform/`, each with the same content as the file of that name in `tofu/1-resman/`
- **AND** nothing of stage `0-bootstrap` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-workloads` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, at commit `aaaabbbbccccddddeeeeffff0000111122223333`
- **THEN** `plan-id open` reports `stage=2-workloads`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-bootstrap` has changes, and `sealed-plan/1-resman/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-bootstrap/`

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the run's number,
a dash and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main stays at the planned commit.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** the section that starts with `## Stage to apply: 1-resman` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^555-[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main is at aaaabbbbcccc, and for one day. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-workloads` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`

### Requirement: Nothing is kept for Apply when there is nothing to apply
When no stage has changes, or the run stops, the run SHALL show no plan ID and SHALL leave no
`sealed-plan/`, removing one left by an earlier run.

#### Scenario: No plan ID when nothing changed
- **WHEN** a valid run is made, no stage has changes, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the command exits 0, no line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, and `sealed-plan/` does not exist afterwards

#### Scenario: No plan ID when the run stops
- **WHEN** a valid run is made, stage `1-resman`'s plan fails, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the run stops and `sealed-plan/` does not exist afterwards

### Requirement: The plan ID changes with anything sealed
The plan ID SHALL depend only on what is sealed, so two runs that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `1-resman` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `1-resman` has changes is made again with exactly one of these different: the saved plan's content, the dependency lock's content, the provider binary's content, an extra file under `.terraform/` left by `tofu init`, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the commit (`1111222233334444555566667777888899990000`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `556-`

### Requirement: An adoption in a stage not reached does not stop the run
The run SHALL look for adoptions only in the stages it reaches, so an `import` block in a later
stage's code SHALL NOT stop a run that stops at an earlier stage with changes.

#### Scenario: A later stage's adoption waits for that stage
- **WHEN** a valid run is made, stage `0-bootstrap` has changes, and `tofu/1-resman/adopt.tf` holds an `import` block for `google_folder.units` that stage `1-resman`'s state does not hold
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=0-bootstrap`, and stage `0-bootstrap` is sealed
- **AND** stage `1-resman` is not used

### Requirement: A later stage is not used before it is reached
A stage's directory, read-only access and state, and OpenTofu's use of its key, SHALL come only
when the run reaches that stage. Every key's name and label SHALL be on the key ring from the
start, as stage 0, planned first, is given every key's name.

#### Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
- **WHEN** a valid run is made with `tofu/1-resman/` and `tofu/2-workloads/` missing, and stage `0-bootstrap` has changes
- **THEN** the command exits 0 and only stage `0-bootstrap` is planned
- **AND** stages `1-resman` and `2-workloads` are not used: their read-only access is not obtained, their state is not read, OpenTofu is not run in their directories, and no `tofu` call's encryption uses `key-1` or `key-2`

#### Scenario: A key is missing from the ring
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-2-workloads`
- **THEN** it stops with a message that contains `tackler-role=state-2-workloads`
- **AND** no stage is planned: stage `0-bootstrap`'s read-only access is not obtained, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A key is doubled on the ring
- **WHEN** a valid run is made but the key ring holds two keys labelled `tackler-role=state-1-resman`, `key-1` and `key-1b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-1-resman`
- **AND** no stage is planned, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A reached stage's directory is missing
- **WHEN** a valid run is made with `tofu/2-workloads/` missing
- **THEN** it stops with a message `unknown stage 2-workloads`
- **AND** stages `0-bootstrap` and `1-resman` were planned, and stage `2-workloads`'s read-only access, key and state are not used

### Requirement: The Plan workflow names the key ring, not the keys
`.github/workflows/plan.yaml` SHALL give `stage plan-run` the key ring from repository variable
`GCP_KMS_KEYRING` and SHALL read no state key variable.

#### Scenario: The workflow passes the key ring only
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the step that runs `stage plan-run` sets `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** the file contains neither `STATE_KEY` nor `GCP_STATE_KEY`

### Requirement: Each stage reached gets the settings it declares
The run SHALL give each stage it reaches the settings that stage declares, as `stage-plan` gives
them ("A stage gets the settings it declares"), and SHALL tell what a stage declares only on
reaching it. A missing setting that a reached stage declares SHALL stop the run as a stage that
can't be planned does.

#### Scenario: Each stage gets its own settings
- **WHEN** a valid run is made with `ORG_ID=111122223333` and `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` set, `tofu/0-bootstrap/` declares `org_id`, `tofu/1-resman/` declares `billing_account`, and stage `1-resman` has changes
- **THEN** stage `0-bootstrap` is planned with `org_id` = `111122223333` and no `billing_account`, and stage `1-resman` with `billing_account` = `0A0A0A-1B1B1B-2C2C2C` and no `org_id`

#### Scenario: A later stage's missing setting stops the run only when it is reached
- **WHEN** a valid run is made with `ORG_ID` unset, `tofu/2-workloads/` declares `org_id` and no other stage declares it, and `sealed-plan/plan-meta.json` exists before the run; once with no stage having changes, and once with stage `1-resman` having changes
- **THEN** the first time it stops with a message that names `ORG_ID`, after stages `0-bootstrap` and `1-resman` were planned, with stage `2-workloads` not planned and no `sealed-plan/` afterwards
- **AND** the second time the command exits 0 and `GITHUB_OUTPUT` holds `stage=1-resman`

### Requirement: The Plan workflow passes the bootstrap's settings
`.github/workflows/plan.yaml` SHALL give `stage plan-run` every setting of `stage-plan`'s table
from the repository variable the bootstrap program prints for it, `ALERT_EMAIL` from the
repository variable a person sets for it, and nothing for the repository's and its owner's IDs
and the owner's login, which the runner itself sets.

#### Scenario: The workflow passes the settings the bootstrap printed
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the step that runs `stage plan-run` sets `SEED_PROJECT` from `vars.GCP_SEED_PROJECT`, `SEED_PROJECT_NUMBER` from `vars.GCP_SEED_PROJECT_NUMBER`, `STATE_BUCKET` from `vars.GCP_STATE_BUCKET`, `KEYRING` from `vars.GCP_KMS_KEYRING`, `ORG_ID` from `vars.GCP_ORG_ID`, `BILLING_ACCOUNT` from `vars.GCP_BILLING_ACCOUNT` and `ALERT_EMAIL` from `vars.GCP_ALERT_EMAIL`
- **AND** the file sets none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`

### Requirement: Plan installs Tackler's provider from the checked-out code
The Plan workflow SHALL build Tackler's GitHub provider from the checked-out commit before the
Google sign-in, and OpenTofu SHALL install it from that local build only, never from a registry
or a download, as a file the sealed plan carries to Apply, not a link to the build. Every other
provider a stage needs SHALL be installed at the version and with a hash the stage's committed
dependency lock names, from the registry.

#### Scenario: The workflow builds the provider before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds Tackler's GitHub provider from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

#### Scenario: Stage 2 is initialised with the built provider and nothing fetched
- **WHEN** Tackler's provider is built as the Plan workflow builds it, and `tofu/2-workloads/` is then initialised with that build's settings, a mirror standing in for the registry for every other provider, and every network proxy pointing at a closed port
- **THEN** the initialisation succeeds, and the dependency lock names `tunnel49.local/tackler/github`
- **AND** `tofu/2-workloads/.terraform/` holds the provider as a regular file with the build's content, and no link to anything outside `tofu/2-workloads/`
- **AND** every other provider is installed at the version the committed dependency lock names, and the lock's hashes for it are unchanged

### Requirement: Plan builds the sign-in image from the checked-out code
The Plan workflow SHALL build the sign-in image (spec `signin-image`) from the checked-out
commit before the Google sign-in, so that `stage plan-run` gets its digest, and SHALL push it
nowhere.

#### Scenario: The workflow builds the image before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds the sign-in image from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step sets `SIGNIN_IMAGE` from anything but that build, and no step pushes an image or uses a container tool

### Requirement: The run knows its repository's address
Before using any stage the run SHALL check `GITHUB_SERVER_URL` (`https://` and a host, nothing
after it) and `GITHUB_REPOSITORY` (`<owner>/<name>`), and SHALL stop naming every one that is
missing or malformed. A valid run has `GITHUB_SERVER_URL=https://github.com` and
`GITHUB_REPOSITORY=tunnel49/tackler`.

#### Scenario: The repository's address is missing or malformed
- **WHEN** a valid run is made with `GITHUB_SERVER_URL` unset and `GITHUB_REPOSITORY=tackler`, or with `GITHUB_SERVER_URL=github.com` and `GITHUB_REPOSITORY` unset
- **THEN** it stops with one message that names both `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY`
- **AND** it uses no stage, even when no stage would have changes

### Requirement: Maintenance operations are read and checked before anything is called
The run SHALL read operations from `OPERATIONS` and their stage from `OPERATIONS_STAGE` (both
empty: as before). Before any call it SHALL stop when only one is set, the stage is unknown, or
an operation (separated by line ends or `;`) is not `untaint <address>`, `import <address> <id>`,
`forget <address>` or `move <from> <to>` with literal addresses and a plain id (design.md); a
`forget` address has no instance key. An address SHALL appear in one operation at most.

#### Scenario: Operations without a stage
- **WHEN** a valid run is made with `OPERATIONS=untaint google_folder.units` and `OPERATIONS_STAGE` unset, and again with `OPERATIONS_STAGE=1-resman` and `OPERATIONS` empty, and again with `OPERATIONS_STAGE=3-other`
- **THEN** each time it stops with a message that names `OPERATIONS_STAGE` or `OPERATIONS`
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A malformed operation
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS` one of `taint google_folder.units`, `untaint`, `untaint google_folder.units extra`, `import google_folder.units`, `forget google_folder.f[local.name]`, `move google_folder.a`, `untaint -lock=false`, `import google_folder.units -folders/1`, `import google_folder.units folders/"1"`, `forget google_folder.f["a"]` (OpenTofu's `removed` block takes no instance key)
- **THEN** each time it stops with a message that contains `operation` and quotes the malformed operation
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Operations one per line or separated by semicolons
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS` holding `untaint google_folder.units`, a blank line, and `forget google_folder.old; move google_folder.a google_folder.b` on the next line, and the stage's state and code allow all three
- **THEN** the run seals the three operations, in that order

#### Scenario: One address, one operation
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=forget google_folder.units; import google_folder.units folders/1`, and again with `untaint google_folder.a; move google_folder.a google_folder.b`
- **THEN** each time it stops with a message that contains `google_folder.units` (`google_folder.a`) and `more than one operation`
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Operations are sealed only for a stage the run reaches with nothing before it to apply
With operations, the run SHALL plan the stages before the operations' stage as it does without
them. When one of them has changes, the run SHALL stop, naming that stage and saying that the
operations were not sealed and that it is to be applied first. The stages after the operations'
stage SHALL NOT be used.

#### Scenario: An earlier stage has changes
- **WHEN** a valid run is made with `OPERATIONS_STAGE=2-workloads`, `OPERATIONS=untaint google_cloud_run_v2_service.tackler`, and stage `1-resman` has changes
- **THEN** it stops with a message that contains `stage 1-resman has changes`, `the operations for stage 2-workloads were not sealed` and `apply stage 1-resman first`
- **AND** stage `2-workloads` is not used and no `sealed-plan/` is left

#### Scenario: Later stages are not used
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and an operation the stage allows
- **THEN** stage `2-workloads` is not used

### Requirement: Each operation is checked against the stage's state and code before it is planned
The run SHALL first plan the operations' stage as without operations and tell from that plan
alone whether each operation can be done: `untaint` needs its address in the state and tainted;
`import` not in the state and in the code; `forget` in the state and no longer in the code;
`move` its first address as `forget` and its second as `import`. Otherwise it SHALL stop, naming
the operation and why, before the operations are planned.

#### Scenario: Untaint of an object not in the state or not tainted
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman`, `OPERATIONS=untaint google_folder.units`, and the stage's state holds no `google_folder.units`, and again holds it untainted
- **THEN** it stops with a message that contains `untaint google_folder.units` and `is not in the state of stage 1-resman`, and again `is not tainted`
- **AND** no `sealed-plan/` is left

#### Scenario: Import of an object in the state or not in the code
- **WHEN** a valid run is made with `OPERATIONS=import google_folder.units folders/1` for stage `1-resman`, and the state holds `google_folder.units`, and again the state doesn't hold it and the stage's plan would not create it
- **THEN** it stops with a message that contains `import google_folder.units` and `is already in the state of stage 1-resman`, and again `is not in the code of stage 1-resman`

#### Scenario: Forget of an object not in the state or still in the code
- **WHEN** a valid run is made with `OPERATIONS=forget google_folder.old` for stage `1-resman`, and the state holds no `google_folder.old`, and again holds it and the stage's plan would not destroy it
- **THEN** it stops with a message that contains `forget google_folder.old` and `is not in the state of stage 1-resman`, and again `is still in the code of stage 1-resman`

#### Scenario: Move between the wrong addresses
- **WHEN** a valid run is made with `OPERATIONS=move google_folder.a google_folder.b` for stage `1-resman`, where `google_folder.a` is not in the state; again where it is but is still in the code; again where `google_folder.b` is already in the state; and again where the stage's plan would not create `google_folder.b`
- **THEN** each time it stops with a message that contains `move google_folder.a google_folder.b` and the reason: `google_folder.a is not in the state`, `google_folder.a is still in the code`, `google_folder.b is already in the state`, `google_folder.b is not in the code`

### Requirement: The operations are planned on the runner only
The run SHALL plan the operations' stage with the operations: `import`, `forget` and `move` as
OpenTofu's `import`, `removed` (the object not destroyed) and `moved` blocks in a file that exists
only during the run, and `untaint` on a copy of the stage's state on the runner. It SHALL NOT
write the stage's state in the bucket, nor leave the copy or the file behind. OpenTofu reads the
object an import operation names to import it; no other live object is read.

#### Scenario: Untaint is planned on a copy of the state
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman`, `OPERATIONS=untaint google_folder.units` and the stage's state holds `google_folder.units` tainted
- **THEN** OpenTofu untaints `google_folder.units` only in a copy of the stage taken onto the runner, with no lock, before planning that copy with `-refresh=false`
- **AND** no `tofu` call in `tofu/1-resman/` is other than `init`, `plan` and `show`, and no directory or file the run made is left but `tofu/1-resman/plan.tfplan` and `sealed-plan/`

#### Scenario: The plan of the operations is the one sealed
- **WHEN** a valid run is made with operations for stage `1-resman`, the stage's plan without them saves `plan without operations` and the plan with them saves `plan with operations`
- **THEN** `sealed-plan/1-resman/plan.tfplan` holds `plan with operations`

#### Scenario: A plan that imports more than the import operations is not kept
- **WHEN** a valid run is made with `OPERATIONS=import google_folder.units folders/1` for stage `1-resman` and the plan with the operations also imports `google_folder.audit`
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.audit`

### Requirement: The operations are sealed with the plan
With operations, the run SHALL report their stage to apply and seal it, even when its plan has
no other changes, with the operations in the record, in their order, one canonical line each
(words separated by one space). Without operations the record SHALL be as before, so the same
seal gives the same plan ID.

#### Scenario: The record holds the operations
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=untaint   google_folder.units`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, at the run's commit
- **THEN** `plan-id open` reports `stage=1-resman` and `operations=untaint google_folder.units`

#### Scenario: Operations are sealed without other changes
- **WHEN** a valid run is made with operations for stage `1-resman` that the stage allows, and the plan with them has no changes (`tofu plan` exits 0)
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=1-resman` and `changes=true`, and the run page shows a plan ID

#### Scenario: Other operations give another plan ID
- **WHEN** two valid runs with the same plan are made with operations `untaint google_folder.units` and `untaint google_folder.audit` for stage `1-resman`
- **THEN** their plan IDs differ

### Requirement: The run page lists the operations first
With operations, the run page SHALL start with a section `## Operations for stage <stage>` that
lists each operation in its canonical form, in a code block, before any stage's section.

#### Scenario: The operations on the run page
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=untaint google_folder.units; forget google_folder.old`
- **THEN** the run page's first section is `## Operations for stage 1-resman`, holding the lines `untaint google_folder.units` and `forget google_folder.old` in a code block, followed by `## Stage 0-bootstrap` and `## Stage 1-resman`

### Requirement: Stage 2's tainted sign-in service is cleared through Plan and Apply
The production case SHALL work through the sealed operations: stage 2's Cloud Run service
`google_cloud_run_v2_service.tackler`, tainted in the state, is untainted by a Plan run with
`untaint google_cloud_run_v2_service.tackler` and the Apply of its plan ID.

#### Scenario: Plan seals the untaint and a plan without the replace
- **WHEN** a valid run is made with the repository's `tofu/2-workloads/`, `OPERATIONS_STAGE=2-workloads` and `OPERATIONS=untaint google_cloud_run_v2_service.tackler`, no earlier stage has changes, the stage's state holds that service tainted, the stage's plan without the operation replaces it, and the plan with the operation updates it in place
- **THEN** the run seals stage `2-workloads` with the operation, the sealed plan is the plan with the operation, and the run page lists the operation first and shows that plan's text
