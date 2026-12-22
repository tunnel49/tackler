## MODIFIED Requirements

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-org-setup`, `2-project-factory`, `2-github`,
each as
`stage plan <stage>` plans it but the stage named to untaint in, which is planned against an
untainted copy of its state (spec `stage-untaint`), and SHALL use no stage after the first stage
whose plan has changes, or after the stage named to untaint in. It SHALL NOT use stage
`1-resman`, which folded into stage 0, even where its directory exists or its key is on the key
ring.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `0-org-setup` is planned, then stage `2-project-factory`
- **AND** stage `2-github` is not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-org-setup`, `2-project-factory` and `2-github` are planned, in that order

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
(account `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`) and SHALL plan the stage,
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

### Requirement: The run page says what was planned and what comes next
The run SHALL append to `GITHUB_STEP_SUMMARY` the section `stage plan` writes for each planned
stage (for the stage named to untaint in, with the objects to untaint, as spec `stage-untaint`
says), in order, then one section on the stage to apply: the stages not planned and that the next
run plans them, the modules needing write access when it is `2-github`, or nothing to apply.

#### Scenario: The run page of a run that stops at the project factory stage
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds a `## Stage 0-org-setup` section, then a `## Stage 2-project-factory` section, then a section that starts with `## Stage to apply: 2-project-factory` and holds the line `Not planned: 2-github. The next Plan run plans them, after 2-project-factory is applied.`
- **AND** it holds no `## Stage 2-github` section and no line starting with `Modules that need write access at Apply`

#### Scenario: The run page of a run that stops at stage 0
- **WHEN** a valid run is made and stage `0-org-setup` has changes
- **THEN** the last section starts with `## Stage to apply: 0-org-setup` and holds the line `Not planned: 2-project-factory, 2-github. The next Plan run plans them, after 0-org-setup is applied.`

#### Scenario: The run page when stage 2 is to apply
- **WHEN** a valid run is made and stage `2-github` has changes in modules `repos` and `labels`
- **THEN** the last section starts with `## Stage to apply: 2-github` and holds the line `Modules that need write access at Apply: labels, repos`
- **AND** it holds no line starting with `Not planned`

#### Scenario: The run page when stage 2 is to apply with changes outside any module
- **WHEN** a valid run is made and stage `2-github` has changes only outside any module
- **THEN** the last section holds the line `Modules that need write access at Apply: none`

#### Scenario: The run page when nothing changed
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds the sections `## Stage 0-org-setup`, `## Stage 2-project-factory` and `## Stage 2-github`, in order, then a section that starts with `## Nothing to apply` and holds the line `No stage has changes.`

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
saved plan, dependency lock and provider directory, under `sealed-plan/<stage>/`, for stage
`2-github` also the record of the modules it left out and why, and the record
`plan-meta.json` of the run, and nothing else. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json`, `2-project-factory/plan.tfplan`, `2-project-factory/.terraform.lock.hcl` and the files under `2-project-factory/.terraform/`, each with the same content as the file of that name in `tofu/2-project-factory/`
- **AND** nothing of stage `0-org-setup` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-github` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, at commit `aaaabbbbccccddddeeeeffff0000111122223333`
- **THEN** `plan-id open` reports `stage=2-github`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-org-setup` has changes, and `sealed-plan/2-project-factory/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-org-setup/`

#### Scenario: The modules left out are sealed for Apply
- **WHEN** a valid run is made in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing, `plan-id open` is given its plan ID and a copy of its `sealed-plan/` at commit `aaaabbbbccccddddeeeeffff0000111122223333`, and `stage apply 2-github` (spec `stage-apply`) is then made in that directory
- **THEN** `stage apply` leaves out module `planning` and no other, and its run page gives the reason the Plan run's page gave

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the run's number,
a colon and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main stays at the planned commit.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^555:[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main is at aaaabbbbcccc, and for one day. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-github` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`

### Requirement: The plan ID changes with anything sealed
The plan ID SHALL depend only on what is sealed, so two runs that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `2-project-factory` has changes is made again with exactly one of these different: the saved plan's content, the dependency lock's content, the provider binary's content, an extra file under `.terraform/` left by `tofu init`, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the commit (`1111222233334444555566667777888899990000`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `556-`

#### Scenario: Different modules left out give a different plan ID
- **WHEN** a valid run in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing is made again with the same answers from the fakes but `config/github/apps/repos.client-id` missing too
- **THEN** its run page shows a different plan ID from the first run's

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
- **WHEN** Tackler's provider is built as the Plan workflow builds it, and `tofu/2-github/` is then initialised with that build's settings, a mirror standing in for the registry for every other provider, and every network proxy pointing at a closed port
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
