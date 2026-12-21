# stage-untaint Specification

## Purpose

Clear OpenTofu's taint on objects of a stage that are right but were left tainted (a create that
failed after the object existed), as a sealed operation: given to Plan, checked and sealed with
the plan, and carried out by Apply only in the approver's own run, from the plan ID.

Conventions used in the scenarios below. "The untaint inputs" are the stage to untaint in and the
objects' addresses, separated by spaces, given to `stage plan-run` as design.md (Decision 3)
says. "An untaint run" is a valid run (spec `plan-run`) that plans the repository's own
`tofu/2-workloads/` (with the settings `plan-run` adds for it) and is given the untaint inputs
`2-workloads` and `google_cloud_run_v2_service.tackler`. In it, stage `2-workloads`'s state holds
`google_cloud_run_v2_service.tackler` and `module.labels.github_label.this["tackler/bug"]`, both
tainted, and `module.unit["weave"].module.project["example"].google_project.this`, not tainted;
the plan of stage `2-workloads` has no changes unless the scenario says so, and no earlier stage
has changes. "The untainted copy" is a state of the stage that is the stage's state with the
given objects not tainted and nothing else different. "Stops", "planned", "used" and "sealed" are
as `plan-run` and `stage-apply` define them; a stop of `stage plan-run` leaves no copy of any
stage or of its state in the working directory.

"An untaint apply" is a valid stage 2 apply (spec `stage-apply`) given the address
`google_cloud_run_v2_service.tackler` to untaint, as design.md (Decision 3) says; in it the
stage's state holds `google_cloud_run_v2_service.tackler` and
`module.labels.github_label.this["tackler/bug"]`, both tainted, and the approved plan and the new
plan both propose no change unless the scenario says so. An object "was untainted" when OpenTofu
was asked, in `tofu/2-workloads/`, to clear the taint of exactly that address in the stage's
state.

## Requirements

### Requirement: Plan takes objects to untaint as optional inputs
`stage plan-run` SHALL take, as optional settings, a stage to untaint in and the addresses of the
objects to untaint there. Without them, empty, or with the stage `none` and no addresses, the run
SHALL be exactly as without this capability.

#### Scenario: A run without untaint inputs is as before
- **WHEN** a valid run in which stage `2-project-factory` has changes is made with the untaint inputs unset, again with both empty (as a push to main gives them), and again with the stage `none` and no addresses
- **THEN** the three runs make the same external calls and write the same `GITHUB_OUTPUT`, run page and `sealed-plan/`
- **AND** `plan-id open` of that seal reports `untaint=` (empty)

#### Scenario: An untaint with no other changes is sealed
- **WHEN** an untaint run is made
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `changes=true`, `modules=` and `state-generation=1700000000000003`
- **AND** stage `2-workloads` is sealed, and the run page shows its plan ID

### Requirement: The untaint inputs are checked before anything is called
Before using any stage the run SHALL check the untaint inputs with its other settings and SHALL
stop when the stage is not a known stage, an address is not one literal resource address or is
given twice, or addresses are given without a stage or a stage without addresses.

#### Scenario: Unknown stage to untaint in
- **WHEN** an untaint run is made with the stage `3-nothing`, again with `resman`, and again with `1-resman` (folded into stage 0)
- **THEN** it stops with a message that contains `unknown stage` and the stage given
- **AND** it uses no stage and leaves no `sealed-plan/`, even when `sealed-plan/plan-meta.json` existed before the run

#### Scenario: Not a resource address
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service`, `data.google_storage_bucket_object_content.handed_on`, `module.labels`, `module.labels.github_label.this[*]` or `-lock=false`
- **THEN** it stops with a message that contains `is not a resource address` and the value given
- **AND** it uses no stage

#### Scenario: An address given twice
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service.tackler google_cloud_run_v2_service.tackler`
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.tackler` and `given twice`
- **AND** it uses no stage

#### Scenario: A stage without addresses or addresses without a stage
- **WHEN** a valid run is made with the stage `2-workloads` and no addresses, and again with the address `google_cloud_run_v2_service.tackler` and the stage unset, empty or `none`
- **THEN** each time it stops with a message that contains `needs both a stage and the addresses to untaint`
- **AND** it uses no stage

#### Scenario: The untaint inputs can't add lines to the log
- **WHEN** an untaint run is made with an address made of `x`, a line break and `::warning::injected`
- **THEN** it stops, stderr holds exactly one line, and no line of stdout or stderr starts with `::warning::`

### Requirement: Stages before the named stage must have no changes
The run SHALL plan the stages before the stage named to untaint in as it plans every stage, and
when one of them has changes it SHALL stop, naming that stage, so that no earlier stage is sealed
in place of the untaint.

#### Scenario: An earlier stage has changes
- **WHEN** an untaint run is made and stage `2-project-factory` has changes, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** it stops with a message that contains `can't untaint in stage 2-workloads before stage 2-project-factory is applied` and `Setup · Plan`
- **AND** stages `0-org-setup` and `2-project-factory` were planned, stage `2-workloads` is not used, and `sealed-plan/` does not exist afterwards

#### Scenario: Untaint in the first stage
- **WHEN** a valid run is made with the untaint inputs `0-org-setup` and `google_folder.units`, stage `0-org-setup`'s state holds `google_folder.units` tainted, and stage `2-project-factory` would have changes
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=0-org-setup`, and stage `0-org-setup` is sealed
- **AND** stages `2-project-factory` and `2-workloads` are not used

#### Scenario: The run stops at the named stage
- **WHEN** a valid run is made with the untaint inputs `2-project-factory` and `google_folder.units`, stage `2-project-factory`'s state holds `google_folder.units` tainted, and no stage has other changes
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=2-project-factory` and `changes=true`, and stage `2-project-factory` is sealed
- **AND** stage `2-workloads` is not used

### Requirement: Only tainted objects in the state are untainted
On reaching the named stage, and before planning it, the run SHALL check with the stage's
read-only access that every address is an object in the stage's state and is tainted, and SHALL
stop naming each address that is not and why. It SHALL never show the state.

#### Scenario: An address not in the state
- **WHEN** an untaint run is made with the address `google_cloud_run_v2_service.missing`
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.missing` and `is not in the state of stage 2-workloads`
- **AND** stage `2-workloads` is not planned

#### Scenario: An object that isn't tainted
- **WHEN** an untaint run is made with the address `module.unit["weave"].module.project["example"].google_project.this`
- **THEN** it stops with a message that contains that address and `is not tainted`
- **AND** stage `2-workloads` is not planned

#### Scenario: Every refused address is named
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service.missing module.unit["weave"].module.project["example"].google_project.this google_cloud_run_v2_service.tackler`
- **THEN** it stops with one message that names `google_cloud_run_v2_service.missing` as not in the state and `module.unit["weave"].module.project["example"].google_project.this` as not tainted, and does not name `google_cloud_run_v2_service.tackler`

#### Scenario: The state is never shown by Plan
- **WHEN** an untaint run is made in which the state holds the value `example-state-secret`, and again one that stops because an address is not tainted
- **THEN** `example-state-secret` appears nowhere in stdout, stderr, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY` or any file left in the working directory, encrypted saved plans and states aside

### Requirement: The named stage is planned against an untainted copy of its state
The run SHALL plan the named stage as `stage-plan` plans a stage (its read-only access, its key,
refresh off, its settings), but against the untainted copy of its state, and SHALL seal it even
when that plan proposes no other change.

#### Scenario: The plan is made against the untainted copy
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`
- **THEN** stage `2-workloads` is planned, with refresh off, against a state in which neither of the two objects is tainted and `module.unit["weave"].module.project["example"].google_project.this` is as in the stage's state
- **AND** every call for it is made with only the read-only access of `tackler-workloads-ro@example-seed.iam.gserviceaccount.com`, and every state and plan written is encrypted with `key-2` only

#### Scenario: Only the given objects are untainted in the copy
- **WHEN** an untaint run is made
- **THEN** in the state stage `2-workloads` is planned against, `google_cloud_run_v2_service.tackler` is not tainted and `module.labels.github_label.this["tackler/bug"]` still is

#### Scenario: The plan's other changes are sealed with the untaint
- **WHEN** an untaint run is made and the plan against the untainted copy also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `changes=true`, `modules=labels` and `state-generation=1700000000000003`, and stage `2-workloads` is sealed

### Requirement: Plan changes no state when it plans an untaint
Planning an untaint SHALL NOT write the stage's state or take its lock: every write of the
untainted copy SHALL go to a copy in the working directory, removed before the run ends, whether
it succeeds or stops.

#### Scenario: The stage's state is left as it was
- **WHEN** an untaint run is made
- **THEN** every `gcloud` call only reads, no `tofu` call holds a state lock, and no `tofu` call made with stage `2-workloads`'s own backend untaints, pushes or otherwise writes a state
- **AND** afterwards `tofu/` holds only the stages' directories, and `tofu/2-workloads/` holds only its own files, its `.terraform/`, its dependency lock and `plan.tfplan`

#### Scenario: The copy is removed when the run stops
- **WHEN** an untaint run is made but OpenTofu's plan against the untainted copy fails
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-workloads`
- **AND** afterwards `tofu/` holds only the stages' directories, and no `tofu/2-workloads/plan.tfplan` and no `sealed-plan/` exist

### Requirement: The untaint is sealed with the plan
The run's record SHALL hold the addresses to untaint, in the order given, empty when there are
none, so that the plan ID covers them and `plan-id open` hands them on.

#### Scenario: The record tells Apply what to untaint
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`, and `plan-id open` is given its plan ID and a copy of its `sealed-plan/`, at commit `aaaabbbbccccddddeeeeffff0000111122223333`
- **THEN** `plan-id open` reports `stage=2-workloads`, `state-generation=1700000000000003`, `modules=` and `untaint=google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`

#### Scenario: The plan ID covers the objects to untaint
- **WHEN** an untaint run is made, then made again with the fakes giving the same answers but the addresses `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`, and again with `module.labels.github_label.this["tackler/bug"] google_cloud_run_v2_service.tackler`
- **THEN** the three run pages show three different plan IDs

### Requirement: The run page lists the objects to untaint
In the named stage's section, before the plan's text, the run page SHALL list the objects Apply
will untaint, and SHALL say when the untaint is the stage's only change. The "Stage to apply"
section SHALL be as for any sealed stage.

#### Scenario: The objects to untaint above the plan
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`
- **THEN** the section that starts with `## Stage 2-workloads` holds the line `Changes: untaint only` and, before the plan's fenced text, the line `Objects Apply will untaint:` followed by the lines ``- `google_cloud_run_v2_service.tackler` `` and ``- `module.labels.github_label.this["tackler/bug"]` ``
- **AND** the last section starts with `## Stage to apply: 2-workloads`, holds the line `Modules that need write access at Apply: none` and shows the plan ID as `plan-run` shows it

#### Scenario: The untaint beside other changes
- **WHEN** an untaint run is made and the plan against the untainted copy also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** the section that starts with `## Stage 2-workloads` holds the lines `Changes: yes (modules: labels)` and `Objects Apply will untaint:`

#### Scenario: No untaint list without untaint inputs
- **WHEN** a valid run is made in which stage `2-project-factory` has changes, without untaint inputs
- **THEN** no line of `GITHUB_STEP_SUMMARY` starts with `Objects Apply will untaint`

### Requirement: The sealed objects reach Apply only through the opened plan
`plan-id open` SHALL hand on the record's addresses to untaint and SHALL refuse a record whose
untaint list is missing or holds anything but distinct literal resource addresses. Setup · Apply
SHALL give `stage apply` the addresses to untaint from `plan-id open` only.

#### Scenario: A record with a malformed untaint list is refused
- **WHEN** a valid open (spec `plan-id`) is made of files resealed so that they hash to the plan ID, whose record has no untaint list, an untaint list that is not a list of strings, or one that holds `data.google_folder.units` or the same address twice
- **THEN** it is refused with a message that contains `the record of the sealed plan is malformed`

#### Scenario: A refused open names no object to untaint
- **WHEN** a valid open is made of an untaint run's sealed plan after its saved plan was changed
- **THEN** it is refused, and neither stdout nor stderr contains `google_cloud_run_v2_service.tackler`

#### Scenario: Apply is told the objects to untaint by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the addresses to untaint through `env:` from the output `untaint` of the step that runs `plan-id open`
- **AND** no step takes anything from `inputs.` but `inputs.plan`, and no `run:` contains `${{`

### Requirement: Apply untaints only tainted objects it was given
Given addresses to untaint, `stage apply` SHALL check their form before calling anything and,
after every check it makes today, that each is still an object in the stage's state and tainted,
stopping with nothing changed otherwise. Without addresses it SHALL untaint nothing.

#### Scenario: Apply without objects to untaint untaints nothing
- **WHEN** a valid stage 2 apply is made, without addresses to untaint, whose state holds `google_cloud_run_v2_service.tackler` tainted
- **THEN** the stage is applied as `stage-apply` says and nothing was untainted

#### Scenario: Apply's untaint list is malformed
- **WHEN** an untaint apply is made with the addresses `data.google_folder.units`, and again `-lock=false`, and again the same address twice
- **THEN** it stops with a message that names the setting (its name as in design.md) and the value
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: Apply's existing checks come first
- **WHEN** an untaint apply is made but the state object's generation is `1700000000000009`, and again but the read-write access of `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` is refused
- **THEN** it stops as `stage-apply` says for each, calls no `tofu`, and nothing was untainted

#### Scenario: An object no longer in the state
- **WHEN** an untaint apply is made but the state no longer holds `google_cloud_run_v2_service.tackler`
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.tackler`, `is not in the state of stage 2-workloads` and `run Setup · Plan again`
- **AND** nothing was untainted, nothing is applied, no write token is made and each token the fake GitHub API made was revoked

#### Scenario: An object no longer tainted
- **WHEN** an untaint apply is made but `google_cloud_run_v2_service.tackler` is no longer tainted in the state
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.tackler`, `is not tainted` and `run Setup · Plan again`
- **AND** nothing was untainted and nothing is applied

#### Scenario: The state is never shown by Apply
- **WHEN** an untaint apply is made in which the state holds the value `example-state-secret`, and again one that stops because the object is no longer tainted
- **THEN** `example-state-secret` appears nowhere in stdout, stderr, `GITHUB_STEP_SUMMARY` or any file left in the working directory, encrypted states aside

### Requirement: Apply untaints before its new plan
Once every check has passed and every credential for the new plan is obtained, and before the new
plan is made, `stage apply` SHALL untaint exactly the given objects in the stage's state, with the
stage's read-write access and key, and SHALL list them on the run page.

#### Scenario: The objects are untainted, then planned and applied
- **WHEN** an untaint apply is made
- **THEN** the command exits 0, `google_cloud_run_v2_service.tackler` was untainted exactly once, with only the read-write access of `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` and encryption with `key-2`, after the state generation was checked and before the new plan was made
- **AND** the stage was applied from the new plan, once, and `module.labels.github_label.this["tackler/bug"]` was not untainted
- **AND** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-workloads: applied`, a section that starts with the line `## Stage 2-workloads: untainted` and holds the line ``- `google_cloud_run_v2_service.tackler` ``

#### Scenario: Several objects are untainted
- **WHEN** an untaint apply is made with the addresses `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`
- **THEN** each was untainted exactly once, in that order, before the new plan was made, and the stage is applied

#### Scenario: The untaint waits for the read credentials
- **WHEN** an untaint apply is made but the fake GitHub API refuses the read token for `planning`
- **THEN** it stops as `stage-apply` says ("A read credential can't be obtained") and nothing was untainted

#### Scenario: Untaint in a stage without module credentials
- **WHEN** a valid apply (spec `stage-apply`) is made given the address `google_folder.units` to untaint, its approved and new plans both proposing no change, and stage `2-project-factory`'s state holding `google_folder.units` tainted
- **THEN** the command exits 0, `google_folder.units` was untainted in `tofu/2-project-factory/` with only the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com`, and the stage was applied

### Requirement: Plans that disagree after an untaint say the state changed
When the plans disagree after the untaint, `stage apply` SHALL be refused for a difference as
`stage-apply` says, and its message and run page SHALL also say which objects were untainted and
that the state changed, so a new Plan is needed.

#### Scenario: The new plan differs after the untaint
- **WHEN** an untaint apply is made but the new plan also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** it is refused for a difference, and its message also contains `google_cloud_run_v2_service.tackler was untainted` and `run Setup · Plan again`
- **AND** the section `## Stage 2-workloads: not applied` holds the line `Untainted before the plans were compared: google_cloud_run_v2_service.tackler. The state has changed: run Setup · Plan again.`
- **AND** no write token is made and each token the fake GitHub API made was revoked

### Requirement: OpenTofu's own error reaches the log
When an OpenTofu step of an untaint fails, in Plan or in Apply, the run SHALL stop with a message
that names the stage and holds OpenTofu's standard error (spec `upstream-errors`), and SHALL say
which objects, if any, were untainted.

#### Scenario: OpenTofu's error reaches Plan's log
- **WHEN** an untaint run is made but reading stage `2-workloads`'s state fails, again but preparing the untainted copy fails, and again but the plan against it fails, each time OpenTofu printing `Error: example failure` on standard error
- **THEN** each time it stops with a message that contains `stage 2-workloads` and `Error: example failure`
- **AND** `tofu/` holds only the stages' directories afterwards, and no `sealed-plan/` exists

#### Scenario: OpenTofu's error reaches Apply's log
- **WHEN** an untaint apply is made but reading the state fails, and again but clearing the taint fails, each time OpenTofu printing `Error: example failure` on standard error
- **THEN** each time it stops with a message that contains `stage 2-workloads` and `Error: example failure`, the second time also `tofu untaint failed for stage 2-workloads`
- **AND** nothing is applied

#### Scenario: A stop after the untaint says what was untainted
- **WHEN** an untaint apply is made but the new plan fails, and again but applying the new plan fails, each time OpenTofu printing `Error: example failure` on standard error
- **THEN** each time it stops with a message that contains `Error: example failure`, `google_cloud_run_v2_service.tackler was untainted` and `run Setup · Plan again`

#### Scenario: A later untaint fails
- **WHEN** an untaint apply is made with the addresses `google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]`, but clearing the second taint fails with `Error: example failure`
- **THEN** it stops with a message that contains `tofu untaint failed for stage 2-workloads`, `module.labels.github_label.this["tackler/bug"]`, `Error: example failure` and `google_cloud_run_v2_service.tackler was untainted`
- **AND** the new plan is not made and nothing is applied

### Requirement: The Plan workflow passes the untaint inputs through the environment
`.github/workflows/plan.yaml` SHALL, when started by hand, take two optional inputs, the stage to
untaint in (a choice) and the addresses (a string), and SHALL give them to `stage plan-run` only
through `env:`, never in a shell line.

#### Scenario: Plan's untaint inputs
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** `workflow_dispatch` holds exactly two inputs, named as design.md (Decision 3) says, neither required: the stage, a `choice` of `none`, `0-org-setup`, `2-project-factory` and `2-workloads` with default `none`, and the addresses, a `string` with an empty default

#### Scenario: The untaint inputs never reach a shell line
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage plan-run` gets both untaint inputs through `env:` from `inputs.`, as the settings design.md (Decision 3) names
