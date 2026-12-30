# plan-run Specification

## Purpose

The Plan run: plan the stages in order, each as the `stage-plan` capability plans one stage and
with only that stage's read-only access, and stop at the first stage with changes, so at most one
stage is reported to apply and no later stage is used before the run reaches it.

Conventions used in the scenarios below. "The stages" are `0-org-setup`, `2-project-factory`,
`2-github`, `3-weave`, in that order. Every stage's `state-place.json` names the bucket labelled `tackler-role=example-state`
(`example-state`), the stage's name as the prefix and the accounts `tackler-<name>`, unless the
scenario says otherwise. Stage `<n>-<name>`'s read-only access is that of its read-only
account `tackler-<name>-ro@example-seed.iam.gserviceaccount.com`. "A valid run" is
`stage plan-run`, started in a directory that holds `tofu/0-org-setup/`, `tofu/2-project-factory/`,
`tofu/2-github/` and `tofu/3-weave/`, with the settings `SEED_PROJECT=example-seed`, `STATE_BUCKET=example-state`,
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring`, `GITHUB_RUN_ID=555`,
`GITHUB_SERVER_URL=https://github.com`, `GITHUB_REPOSITORY=tunnel49/tackler`, and
`GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` naming writable files. In a valid run the key ring, listed with the job's own sign-in, holds `key-0`, `key-1`, `key-pf`, `key-2`, `key-weave` labelled `tackler-role=state-0-org-setup`, `state-1-resman` (stage 1's key, which stage 0 makes until tackler#176), `state-2-project-factory`, `state-2-github`, `state-3-weave`, and `app-readonly`, `app-repos`, `app-labels`, `app-planning` labelled `tackler-role=app-<role>`, unless the scenario says otherwise (stage `0-org-setup`'s key is `…/keyRings/example-ring/cryptoKeys/key-0`, `2-project-factory`'s `…/key-pf`, `2-github`'s `…/key-2`, `3-weave`'s `…/key-weave`); every stage's
read-only access can be obtained, every stage has a state, with generation
`170000000000000<n+1>` for stage `<n>-<name>` and `1700000000000002` for `2-project-factory`, `config/github/apps/` holds main's App manifests and
a client ID for each and each App key has an enabled version (spec `stage-plan`), OpenTofu succeeds (its initialization leaves a
dependency lock and a provider binary naming the stage), and no stage has changes unless the
scenario says so. A stage is "planned" when OpenTofu has planned its directory against its
state; a stage is "used" when anything is done for it: its read-only access obtained, or its key,
state or directory used. "Stops" means: exit code 1, one line on stderr that starts with
`::error::` and names the cause, nothing written to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`, and
no `tofu/<stage>/plan.tfplan` left in any stage and no `sealed-plan/` left. How each stage's access is obtained and what is
passed to OpenTofu is in design.md; the scenarios state only what results.
Where a scenario plans the repository's own `tofu/2-github/`, the run also has the settings
that stage declares beyond a valid run's: `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`,
`SEED_PROJECT_NUMBER=123456789012`, `GITHUB_REPOSITORY_OWNER=tunnel49` and `SIGNIN_IMAGE=sha256:`
followed by 64 `a`.

## Requirements

### Requirement: Run the Plan with `stage plan-run`
The command `stage plan-run` SHALL run the Plan over the stages from the current directory and
exit 0 when every stage it reached was planned, whether or not a stage has changes, except that a
run given objects to untaint stops at an earlier stage with changes (spec `stage-untaint`). It
SHALL take no further argument and no flag.

#### Scenario: A run that finds changes succeeds
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** the command exits 0

#### Scenario: A run that finds no changes succeeds
- **WHEN** a valid run is made and no stage has changes
- **THEN** the command exits 0

#### Scenario: Wrong arguments to plan-run
- **WHEN** the command is run as `stage plan-run 2-project-factory`, `stage plan-run --all` or `stage plan-run -refresh=true`
- **THEN** it exits 2 and prints a usage line `usage: stage plan-run` on stderr
- **AND** it uses no stage and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-org-setup`, `2-project-factory`, `2-github`,
`3-weave`, each as `stage plan <stage>` plans it but the stage named to untaint in, which is planned against an
untainted copy of its state (spec `stage-untaint`), and SHALL use no stage after the first stage
whose plan has changes, or after the stage named to untaint in. It SHALL NOT use stage
`1-resman`, which folded into stage 0, even where its directory exists or its key is on the key
ring.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `0-org-setup` is planned, then stage `2-project-factory`
- **AND** stages `2-github` and `3-weave` are not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-org-setup`, `2-project-factory`, `2-github` and `3-weave` are planned, in that order

#### Scenario: Stage 1 is not planned
- **WHEN** a valid run is made in a directory that also holds `tofu/1-resman/`, with the key `key-1` labelled `tackler-role=state-1-resman` on the key ring, and no stage has changes
- **THEN** stage `1-resman` is not used
- **AND** stage `0-org-setup` is still given `key-1` as stage `1-resman`'s key name in `state_keys`

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and no stage has changes
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, the one labelled `tackler-role=state-<n>-<name>` on the key ring, as `stage-plan` encrypts them, and with no other stage's key
- **AND** only stage `0-org-setup` is given the inputs `state_keys` and `app_keys`, as `stage-plan` gives them

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `2-project-factory` has changes, and `tofu/0-org-setup/plan.tfplan` and `tofu/2-github/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/2-project-factory/plan.tfplan` exists and neither `tofu/0-org-setup/plan.tfplan` nor `tofu/2-github/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-github` has changes, and a GitHub App token (`ghs_example`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-github` is planned with the placeholder `none` as every module's GitHub token
- **AND** none of `ghs_example` and `ghs_ambient` reaches OpenTofu

### Requirement: Each stage is planned with only its own read-only access
On reaching stage `<n>-<name>`, and not before, the run SHALL obtain that stage's read-only access
(the `-ro` account its state place names, spec `state-move`) and SHALL plan the stage,
reading its state included, with that access only. It SHALL NOT change the job's Google Cloud
sign-in or write a credential file, and SHALL NOT pass the job's own credentials to OpenTofu.

#### Scenario: Each stage is planned with only that stage's read-only access
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `0-org-setup`'s state is read and its plan is made with only the read-only access of `tackler-org-setup-ro@example-seed.iam.gserviceaccount.com`
- **AND** stage `2-project-factory`'s state is read and its plan is made with only the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: A later stage's access is not used before that stage is reached
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `2-project-factory`'s read-only access is not obtained before stage `0-org-setup` is planned
- **AND** stage `2-github`'s read-only access is never obtained

#### Scenario: The job's sign-in is left as it was
- **WHEN** any run is made, valid or stopped
- **THEN** the job's Google Cloud sign-in and configuration are unchanged afterwards and the run has written no credential file

#### Scenario: The job's own credentials don't reach OpenTofu
- **WHEN** a valid run is made with the job's sign-in in its environment: a credential file `/tmp/job-creds.json` and the runner's identity token request (`https://token.example/request`, `example-request-token`)
- **THEN** every stage is planned
- **AND** neither `job-creds.json`, `token.example` nor `example-request-token` reaches OpenTofu

#### Scenario: A stage's read-only access can't be obtained
- **WHEN** a valid run is made and stage `0-org-setup` is planned, but the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`
- **AND** stage `2-project-factory` is not planned and its state is not read, and stage `2-github` is not used

### Requirement: A stage that can't be planned fails the run
When `stage plan` would stop for a stage the run has reached, the run SHALL stop with that stage's
message, use no later stage and report no stage to apply, even when an earlier stage was planned.
This includes a reached stage whose code would adopt an object not yet in its state without a
description of it (spec `stage-import`).

#### Scenario: A stage's plan fails
- **WHEN** a valid run is made and OpenTofu's plan of stage `2-project-factory` fails
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-project-factory`
- **AND** stage `2-github` is not used

#### Scenario: A reached stage has no state
- **WHEN** a valid run is made and stage `2-project-factory` has no state
- **THEN** it stops with a message that contains `stage 2-project-factory has no state yet`
- **AND** stage `2-project-factory` is not planned and stage `2-github` is not used

#### Scenario: The first stage can't be planned
- **WHEN** a valid run is made but OpenTofu can't be initialized in stage `0-org-setup`
- **THEN** it stops with a message that contains `tofu init failed for stage 0-org-setup`
- **AND** stages `2-project-factory` and `2-github` are not used

#### Scenario: A reached stage would adopt an object
- **WHEN** a valid run is made, `tofu/2-project-factory/adopt.tf` holds an `import` block for `google_folder.units`, `tofu/2-project-factory/` holds no description of it, stage `2-project-factory`'s state holds no `google_folder.units`, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** it stops with a message that contains `stage 2-project-factory would adopt google_folder.units` and `no description`
- **AND** stage `0-org-setup` was planned, stage `2-project-factory` is not planned, stage `2-github` is not used, and `sealed-plan/` does not exist afterwards

### Requirement: The run reports at most one stage to apply
After the last stage it plans, the run SHALL append to `GITHUB_OUTPUT` exactly the lines `stage`,
`changes`, `modules` and `state-generation`, describing the stage with changes, or that there is
none.

#### Scenario: Outputs of a run that stops at a stage
- **WHEN** a valid run is made and stage `2-project-factory` has changes in modules `labels` and `repos`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-project-factory`, `changes=true`, `modules=labels,repos` and `state-generation=1700000000000002`

#### Scenario: Outputs of a run with nothing to apply
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=`, `changes=false`, `modules=` and `state-generation=`

#### Scenario: Run outputs are appended, not overwritten
- **WHEN** a valid run is made and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` already hold text
- **THEN** that text is kept and the run's results follow it

### Requirement: The run page says what was planned and what comes next
The run SHALL append to `GITHUB_STEP_SUMMARY` the section `stage plan` writes for each planned
stage (for the stage named to untaint in, with the objects to untaint, as spec `stage-untaint`
says), in order, then one section on the stage to apply: the stages not planned and that the next
run plans them, the modules needing write access when it is `2-github`, or nothing to apply.

#### Scenario: The run page of a run that stops at the project factory stage
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds a `## Stage 0-org-setup` section, then a `## Stage 2-project-factory` section, then a section that starts with `## Stage to apply: 2-project-factory` and holds the line `Not planned: 2-github, 3-weave. The next Plan run plans them, after 2-project-factory is applied.`
- **AND** it holds no `## Stage 2-github` section and no line starting with `Modules that need write access at Apply`

#### Scenario: The run page of a run that stops at stage 0
- **WHEN** a valid run is made and stage `0-org-setup` has changes
- **THEN** the last section starts with `## Stage to apply: 0-org-setup` and holds the line `Not planned: 2-project-factory, 2-github, 3-weave. The next Plan run plans them, after 0-org-setup is applied.`

#### Scenario: The run page when stage 2 is to apply
- **WHEN** a valid run is made and stage `2-github` has changes in modules `repos` and `labels`
- **THEN** the last section starts with `## Stage to apply: 2-github` and holds the line `Modules that need write access at Apply: labels, repos`
- **AND** it holds the line `Not planned: 3-weave. The next Plan run plans them, after 2-github is applied.`

#### Scenario: The run page when the last stage is to apply
- **WHEN** a valid run is made and stage `3-weave` has changes
- **THEN** the last section starts with `## Stage to apply: 3-weave`, and holds no line starting with `Not planned` or `Modules that need write access`

#### Scenario: The run page when stage 2 is to apply with changes outside any module
- **WHEN** a valid run is made and stage `2-github` has changes only outside any module
- **THEN** the last section holds the line `Modules that need write access at Apply: none`

#### Scenario: The run page when nothing changed
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds the sections `## Stage 0-org-setup`, `## Stage 2-project-factory`, `## Stage 2-github` and `## Stage 3-weave`, in order, then a section that starts with `## Nothing to apply` and holds the line `No stage has changes.`

#### Scenario: No "root" on the run page
- **WHEN** any of the runs in this spec is made, with fakes whose own output does not contain `root`
- **THEN** none of stdout, stderr, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` contains `root` (any case), `Roots to plan` or `Changes made outside Tackler`

### Requirement: No setting changes which stages are planned or how
The run SHALL NOT read any argument, setting or environment variable that selects stages, skips a
stage, or changes how a stage is planned, other than the stage to untaint in and the objects to
untaint (spec `stage-untaint`); main's settings for this have no effect.

#### Scenario: Main's selection and refresh settings have no effect
- **WHEN** a valid run is made with `ROOTS=2-github`, `STAGES=2-github`, `REFRESH=full`, `IDENTITY=rw` and `STATE_KEY=projects/x/locations/y/keyRings/z/cryptoKeys/other` set, and stage `2-project-factory` has changes
- **THEN** the same stages are planned, in the same order, with the same keys and read-only access, and the results are the same as in the run without them

### Requirement: A run with a stage to apply seals it for Apply
When the run reports a stage to apply, it SHALL write to `sealed-plan/` exactly that stage's
saved plan, under `sealed-plan/<stage>/`, for stage
`2-github` also the record of the modules it left out and why, and the record
`plan-meta.json` of the run, and nothing else: no provider and no dependency lock. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json` and `2-project-factory/plan.tfplan`, with the same content as `tofu/2-project-factory/plan.tfplan`
- **AND** nothing of stage `0-org-setup` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-github` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, in a checkout with the tree `bbbbccccddddeeeeffff00001111222233334444`
- **THEN** `plan-id open` reports `stage=2-github`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-org-setup` has changes, and `sealed-plan/2-project-factory/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-org-setup/`

#### Scenario: The modules left out are sealed for Apply
- **WHEN** a valid run is made in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing, `plan-id open` is given its plan ID and a copy of its `sealed-plan/` in a checkout with the tree `bbbbccccddddeeeeffff00001111222233334444`, and `stage apply 2-github` (spec `stage-apply`) is then made in that directory
- **THEN** `stage apply` leaves out module `planning` and no other, and its run page gives the reason the Plan run's page gave

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the name of the run's
branch, a colon, the run's number, a colon and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main has the planned files, whichever commit holds them.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^main:555:[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-github` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`

### Requirement: Nothing is kept for Apply when there is nothing to apply
When no stage has changes and no object is to be untainted, or the run stops, the run SHALL show
no plan ID and SHALL leave no
`sealed-plan/`, removing one left by an earlier run.

#### Scenario: No plan ID when nothing changed
- **WHEN** a valid run is made, no stage has changes, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the command exits 0, no line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, and `sealed-plan/` does not exist afterwards

#### Scenario: No plan ID when the run stops
- **WHEN** a valid run is made, stage `2-project-factory`'s plan fails, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the run stops and `sealed-plan/` does not exist afterwards

### Requirement: The plan ID changes with anything sealed
A plan ID SHALL depend only on the run's branch and on what is sealed, so two runs of one branch that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: The same files at another commit give the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes, one with `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` and one with `GITHUB_SHA=1111222233334444555566667777888899990000`
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `2-project-factory` has changes is made again with exactly one of these different: the saved plan's content, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the checkout's tree (`2222333344445555666677778888999900001111`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `main:556:`

#### Scenario: Different modules left out give a different plan ID
- **WHEN** a valid run in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing is made again with the same answers from the fakes but `config/github/apps/repos.client-id` missing too
- **THEN** its run page shows a different plan ID from the first run's

### Requirement: An adoption in a stage not reached does not stop the run
The run SHALL look for adoptions only in the stages it reaches, so an `import` block in a later
stage's code SHALL NOT stop a run that stops at an earlier stage with changes.

#### Scenario: A later stage's adoption waits for that stage
- **WHEN** a valid run is made, stage `0-org-setup` has changes, and `tofu/2-project-factory/adopt.tf` holds an `import` block for `google_folder.units` that stage `2-project-factory`'s state does not hold
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=0-org-setup`, and stage `0-org-setup` is sealed
- **AND** stage `2-project-factory` is not used

### Requirement: A later stage is not used before it is reached
A stage's directory, read-only access and state, and OpenTofu's use of its key, SHALL come only
when the run reaches that stage. Stage 0's own key and every App key SHALL be on the key ring
from the start; a later stage's key may be missing until stage 0 makes it (stage 0, planned
first, is given every key on the ring), and the run SHALL stop when it reaches that stage
without its key.

#### Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
- **WHEN** a valid run is made with `tofu/2-project-factory/` and `tofu/2-github/` missing, and stage `0-org-setup` has changes
- **THEN** the command exits 0 and only stage `0-org-setup` is planned
- **AND** stages `2-project-factory` and `2-github` are not used: their read-only access is not obtained, their state is not read, OpenTofu is not run in their directories, and no `tofu` call's encryption uses `key-pf` or `key-2`

#### Scenario: A key is missing from the ring
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=app-planning`
- **THEN** it stops with a message that contains `tackler-role=app-planning`
- **AND** no stage is planned: stage `0-org-setup`'s read-only access is not obtained, and stages `2-project-factory` and `2-github` are not used

#### Scenario: A later stage's key is not on the ring yet
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-2-github`, and again the same way with stage `0-org-setup` having changes
- **THEN** the first time it stops with a message that contains `tackler-role=state-2-github`, stages `0-org-setup` and `2-project-factory` were planned, and stage `2-github`'s read-only access and state are not used
- **AND** the second time it exits 0 with stage `0-org-setup` sealed, and stages `2-project-factory` and `2-github` are not used

#### Scenario: A key is doubled on the ring
- **WHEN** a valid run is made but the key ring holds two keys labelled `tackler-role=state-2-project-factory`, `key-pf` and `key-pfb`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-2-project-factory`
- **AND** no stage is planned, and stages `2-project-factory` and `2-github` are not used

#### Scenario: A reached stage's directory is missing
- **WHEN** a valid run is made with `tofu/2-github/` missing
- **THEN** it stops with a message `unknown stage 2-github`
- **AND** stages `0-org-setup` and `2-project-factory` were planned, and stage `2-github`'s read-only access, key and state are not used

### Requirement: Each stage reached gets the settings it declares
The run SHALL give each stage it reaches the settings that stage declares, as `stage-plan` gives
them ("A stage gets the settings it declares"), and SHALL tell what a stage declares only on
reaching it. A missing setting that a reached stage declares SHALL stop the run as a stage that
can't be planned does.

#### Scenario: Each stage gets its own settings
- **WHEN** a valid run is made with `ORG_ID=111122223333` and `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` set, `tofu/0-org-setup/` declares `org_id`, `tofu/2-project-factory/` declares `billing_account`, and stage `2-project-factory` has changes
- **THEN** stage `0-org-setup` is planned with `org_id` = `111122223333` and no `billing_account`, and stage `2-project-factory` with `billing_account` = `0A0A0A-1B1B1B-2C2C2C` and no `org_id`

#### Scenario: A later stage's missing setting stops the run only when it is reached
- **WHEN** a valid run is made with `ORG_ID` unset, `tofu/2-github/` declares `org_id` and no other stage declares it, and `sealed-plan/plan-meta.json` exists before the run; once with no stage having changes, and once with stage `2-project-factory` having changes
- **THEN** the first time it stops with a message that names `ORG_ID`, after stages `0-org-setup` and `2-project-factory` were planned, with stage `2-github` not planned and no `sealed-plan/` afterwards
- **AND** the second time the command exits 0 and `GITHUB_OUTPUT` holds `stage=2-project-factory`

### Requirement: The Plan workflow takes its settings from the branch `environment`
`.github/workflows/plan.yaml` SHALL take the settings the bootstrap run printed, the sign-in provider
and the alert address among them, from `bootstrap.env` on the branch `environment` and from nowhere
else. It SHALL read no repository variable, and SHALL set nothing for the
repository's and its owner's IDs and the owner's login, which the runner itself sets.

#### Scenario: Plan's settings come from the branch `environment`
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step of the job `plan` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** the file reads no repository variable (`vars.`)
- **AND** the file sets none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`

### Requirement: Plan installs Tackler's provider from the checked-out code
The Plan workflow SHALL build Tackler's GitHub provider from the checked-out commit before the
Google sign-in, and OpenTofu SHALL install it from that local build only, never from a registry
or a download, as a file, not a link to the build. Every other
provider a stage needs SHALL be installed at the version and with a hash the stage's committed
dependency lock names, from the registry.

#### Scenario: The workflow builds the provider before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds Tackler's GitHub provider from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

#### Scenario: Stage 2 is initialised with the built provider and nothing fetched
- **WHEN** Tackler's provider is built as the Plan workflow builds it, and `tofu/2-github/` is then initialised with that build's settings, refusing to change the dependency lock, a mirror standing in for the registry for every other provider, and every network proxy pointing at a closed port
- **THEN** the initialisation succeeds, and the dependency lock names `tunnel49.local/tackler/github`
- **AND** `tofu/2-github/.terraform/` holds the provider as a regular file with the build's content, and no link to anything outside `tofu/2-github/`
- **AND** every other provider is installed at the version the committed dependency lock names, and the lock's hashes for it are unchanged

### Requirement: The run page's last section names the modules left out
When the run plans stage `2-github` and that stage leaves out a module (spec `stage-plan`), the
run page SHALL keep stage 2's section on the modules left out, and its last section SHALL name
them, whether or not there is a stage to apply. In these scenarios `config/github/apps/` holds
main's manifests and client IDs and each App key has an enabled version, unless they say otherwise.

#### Scenario: Modules left out when stage 2 is to apply
- **WHEN** a valid run is made in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing
- **THEN** `GITHUB_STEP_SUMMARY` holds, after the section `## Stage 2-github`, the section `## Stage 2-github: modules left out`
- **AND** the last section starts with `## Stage to apply: 2-github` and holds the lines `Modules that need write access at Apply: labels` and `Left out until their Apps are ready: planning`

#### Scenario: Modules left out when nothing changed
- **WHEN** a valid run is made in which no stage has changes and `config/github/apps/planning.client-id` is missing
- **THEN** the last section starts with `## Nothing to apply` and holds the line `Left out until their Apps are ready: planning`

#### Scenario: No line when nothing is left out
- **WHEN** a valid run is made in which stage `2-github` has changes in module `labels`
- **THEN** no line of `GITHUB_STEP_SUMMARY` starts with `Left out until their Apps are ready`

### Requirement: Leaving out every credentialed module is a valid result
A run in which stage `2-github` leaves out every module with a GitHub credential SHALL be a run
like any other: it SHALL exit 0, report a stage to apply only if something outside those modules
changes, and say on its run page that they were left out.

#### Scenario: Every module left out and nothing else changes
- **WHEN** a valid run is made in which no stage has changes outside modules `repos`, `labels` and `planning`, the key labelled `tackler-role=app-readonly` has no enabled version, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=` and `changes=false`, and `sealed-plan/` does not exist afterwards
- **AND** the last section starts with `## Nothing to apply` and holds the line `Left out until their Apps are ready: labels, planning, repos`

#### Scenario: Every module left out and a project changes
- **WHEN** a valid run is made as in "Every module left out and nothing else changes", but stage `2-github` plans to create `module.unit["weave"].module.project["example"].google_project.this`
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=2-github`, `changes=true` and `modules=unit`, and the stage is sealed
- **AND** the last section holds the lines `Modules that need write access at Apply: unit` and `Left out until their Apps are ready: labels, planning, repos`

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

### Requirement: The Plan workflow keeps the steps issue
After keeping the sealed plan, `.github/workflows/plan.yaml` SHALL run `manual-issue` (spec
`manual-steps-issue`) with the job's own GitHub token, in the directory where `stage plan-run`
left `manual-steps.json`. No other step of the job `plan` SHALL get the GitHub token.

#### Scenario: The workflow keeps the steps issue
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `manual-issue`, after the step that keeps the sealed plan, with `GITHUB_TOKEN: ${{ github.token }}`
- **AND** no other line of the job `plan` contains `github.token`

### Requirement: The run hands on stage 2's modules left out
When the run planned stage `2-github`, it SHALL write `manual-steps.json` in its working
directory: the modules stage 2 left out, each with the reason the run page gives, as a JSON list
of objects with `module` and `reason` (`[]` when none was left out). Otherwise, and when the run
stops, no `manual-steps.json` SHALL be left, not even an earlier run's.

#### Scenario: Stage 2 planned with nothing left out
- **WHEN** a valid run is made and no stage has changes
- **THEN** `manual-steps.json` holds `[]`

#### Scenario: Stage 2 planned with a module left out
- **WHEN** a valid run is made of the repository's own `tofu/2-github/` with `config/github/apps/planning.client-id` missing, and stage `2-github` has changes in module `labels`
- **THEN** `manual-steps.json` holds a list of one object with `module` `planning` and the reason the run page's line for `planning` gives

#### Scenario: Stage 2 not reached
- **WHEN** a valid run is made in which an earlier run left `manual-steps.json`, and stage `2-project-factory` has changes
- **THEN** no `manual-steps.json` is left

#### Scenario: A stopped run leaves no steps
- **WHEN** a valid run is made in which an earlier run left `manual-steps.json`, and stage `2-github` can't be planned because OpenTofu fails
- **THEN** the run stops and no `manual-steps.json` is left

### Requirement: The run's settings and files are checked before any stage is used
Before using any stage the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`,
`GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, and the run's number `GITHUB_RUN_ID`, and SHALL stop naming every one that is missing or malformed. A valid run has
`GITHUB_RUN_ID=555` and `KEYRING`, and no `STATE_KEY_<N>_<NAME>` setting (design.md, Decision 1),
and its checkout has the git tree `bbbbccccddddeeeeffff00001111222233334444`. The run SHALL
read that tree before using any stage, and SHALL stop when it can't.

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

#### Scenario: The run's number is missing or malformed
- **WHEN** a valid run is made with `GITHUB_RUN_ID` unset, and again with `GITHUB_RUN_ID=12a`
- **THEN** each time it stops with a message that names `GITHUB_RUN_ID`
- **AND** it uses no stage, even when no stage would have changes

#### Scenario: The checkout's tree can't be read
- **WHEN** a valid run is made but `git` fails with `fatal: not a git repository`
- **THEN** it stops with a message that contains `fatal: not a git repository`
- **AND** it uses no stage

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

### Requirement: The run knows its branch
Before using any stage the run SHALL check that `GITHUB_REF`, the ref it runs on, is set, and SHALL
stop naming it when it is missing. A valid run has `GITHUB_REF=refs/heads/main`.

#### Scenario: The run's branch is missing
- **WHEN** a valid run is made with `GITHUB_REF` unset
- **THEN** it stops with a message that names `GITHUB_REF`
- **AND** it uses no stage

### Requirement: A branch's run page says to merge first
On another branch than `main` (`GITHUB_REF`), the run page SHALL show the plan ID as on `main`, and
SHALL say to merge the branch before starting Apply and what to do when Apply refuses the plan ID.

#### Scenario: The plan ID on a branch's run page
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/fix/Labels` and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the plan ID as on main, but starting with `fix/Labels:555:`, and after an empty line the next line is `To apply it, merge this branch first, then [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. If Apply refuses it, start Setup · Plan on main and use its plan ID.`

### Requirement: A branch's Plan run is titled with the branch
A run of `.github/workflows/plan.yaml` on another branch than `main` SHALL be titled with the
branch's name. A run on `main` SHALL keep the title GitHub gives it.

#### Scenario: The title of a branch's run
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** its `run-name:` is the ref's name on another ref than `refs/heads/main`, and empty, which gives GitHub's own title, on `refs/heads/main`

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
