# stage-import Specification

## Purpose

Adopt an existing object into a stage's state as a sealed change: the object is described in a
committed file beside its `import` block, Plan plans the stage against a copy of its state that
holds the description, and Apply imports the object only when the live object matches the
description and its new plan agrees with the sealed one.

Conventions used in the scenarios below. "A description" is a file
`tofu/<stage>/imports/<YYYY-MM-DD>-<name>.json` in the form design.md (Decision 1) gives: the
object's address `to`, its import `id`, its `provider` and `schema_version`, and its
`attributes` as OpenTofu's state holds them. "The import block" is a dated `import` block in
`tofu/2-workloads/maintenance.tf` with `to = google_cloud_run_v2_service.tackler` and
`id = "projects/example-seed/locations/europe-north1/services/tackler"`; "the description" is
`tofu/2-workloads/imports/2026-12-14-signin-service.json`, describing that object with
`schema_version` 0 and attributes that include `name`, `location`, `labels` and `template`, one
of them holding the value `described-value-x`. "The schema" is the provider's schema as
OpenTofu shows it for the stage: `google_cloud_run_v2_service` at version 0, with exactly the
attributes and blocks the description holds, none sensitive.

"An import run" is a valid run (spec `plan-run`) that plans the repository's own
`tofu/2-workloads/` (with the settings `plan-run` adds for it), whose code holds the import
block and the description; stage `2-workloads`'s state holds
`module.labels.github_label.this["tackler/bug"]` and no `google_cloud_run_v2_service.tackler`;
the plan against the copy (below) proposes no change unless the scenario says so, and no earlier
stage has changes. "The seeded copy" is a state of the stage that is the stage's state with the
described objects added, as design.md (Decision 2) builds them, and nothing else different.
"Stops", "planned", "used" and "sealed" are as `plan-run` and `stage-apply` define them; a stop
leaves no copy of any stage or of its state in the working directory.

"An import apply" is a valid stage 2 apply (spec `stage-apply`) given the sealed import
`google_cloud_run_v2_service.tackler` (design.md, Decision 4), started in a checkout whose
`tofu/2-workloads/` holds the import block and the description; the stage's state holds no
`google_cloud_run_v2_service.tackler`; the approved plan proposes, besides the valid stage 2
apply's change, no change to `google_cloud_run_v2_service.tackler`; and the new plan proposes
the same and imports `google_cloud_run_v2_service.tackler` with the import block's ID, the
object it reads (its value before the change) being exactly the description's attributes,
unless the scenario says otherwise.

## Requirements

### Requirement: Each object to import needs a description
For each `import` block whose object is not in the stage's state, the stage SHALL hold exactly
one description with the block's `to` and `id`; a description SHALL have an `import` block with
its `to` in the stage's code. Otherwise Plan SHALL stop before OpenTofu plans the stage, naming
each object and file. A description that is not in the form SHALL stop it too.

#### Scenario: An import with its description is planned
- **WHEN** an import run is made
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=2-workloads` and `changes=true`, and stage `2-workloads` is sealed

#### Scenario: An import without a description
- **WHEN** an import run is made without the description
- **THEN** it stops with a message that contains `stage 2-workloads would adopt google_cloud_run_v2_service.tackler` and `no description` and `tofu/2-workloads/imports/`
- **AND** OpenTofu does not plan stage `2-workloads` and `sealed-plan/` does not exist afterwards

#### Scenario: A description without an import block
- **WHEN** an import run is made with the import block left out of `maintenance.tf`, and again with a second description `tofu/2-workloads/imports/2026-12-14-other.json` for `google_folder.other`, which no `import` block names
- **THEN** each time it stops with a message that names the description's file and says it has no `import` block
- **AND** OpenTofu does not plan stage `2-workloads`

#### Scenario: A description that doesn't match its block
- **WHEN** an import run is made with the description's `id` `projects/example-seed/locations/europe-north1/services/other`
- **THEN** it stops with a message that names the description's file, `google_cloud_run_v2_service.tackler` and `id`, and does not contain either ID's value other than as the block names it

#### Scenario: Two descriptions of one object
- **WHEN** an import run is made with a second description `tofu/2-workloads/imports/2026-12-15-signin-service.json` of the same `to`
- **THEN** it stops with a message that names `google_cloud_run_v2_service.tackler` and both files

#### Scenario: A description not in the form
- **WHEN** an import run is made with the description holding something that is not JSON, again a JSON object without `attributes`, again one with an extra key, again one whose `to` is `data.google_folder.units`, again one whose `to` holds white space (`module.labels.github_label.this["tackler/good first issue"]`), and again one whose file name has no date (`signin-service.json`) or an impossible one (`2026-02-30-signin-service.json`)
- **THEN** each time it stops with a message that contains `can't read the description` and names the file
- **AND** the one whose `to` holds white space says that an address with white space can't be imported this way
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A description of an object already in the state is left alone
- **WHEN** an import run is made in which stage `2-workloads`'s state already holds `google_cloud_run_v2_service.tackler`, and `tofu plan` exits 0
- **THEN** the command exits 0, the stage is planned against its own state (no copy), and the description's object is not counted as one to import

### Requirement: A description is complete for its resource type
Before planning against the copy, Plan SHALL check each needed description against the schema
of the stage's providers, read through OpenTofu without reading any live object: the resource
type and `schema_version` are the schema's, the attributes are exactly the type's attributes and
blocks, and the type has no sensitive attribute. It SHALL stop naming the object and the
attribute names, never values.

#### Scenario: A missing or unknown attribute
- **WHEN** an import run is made with `labels` left out of the description's attributes, and again with an extra attribute `colour`
- **THEN** each time it stops with a message that contains `google_cloud_run_v2_service.tackler` and `labels` (the first time) or `colour` (the second)
- **AND** OpenTofu does not plan stage `2-workloads`

#### Scenario: Another schema version
- **WHEN** an import run is made and the schema gives `google_cloud_run_v2_service` version 1
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.tackler`, `schema_version` and `1`

#### Scenario: A type the stage's providers don't have
- **WHEN** an import run is made with the description's and the block's `to` `google_nothing.tackler`, a type the schema doesn't hold
- **THEN** it stops with a message that contains `google_nothing`

#### Scenario: A type with a sensitive attribute is refused
- **WHEN** an import run is made and the schema marks the attribute `template` of `google_cloud_run_v2_service` sensitive
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.tackler`, `template` and `sensitive`
- **AND** `described-value-x` appears nowhere in stdout, stderr, `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

### Requirement: The stage is planned against a copy of its state that holds the described objects
Plan SHALL plan the stage as `stage-plan` plans it (its read-only access, its key, refresh off,
its settings, its code with the `import` blocks), but against the seeded copy, so the plan shows
what the import leads to and imports nothing. A stage that also has objects to untaint (spec
`stage-untaint`) SHALL be planned against one copy with both.

#### Scenario: The plan is made against the seeded copy
- **WHEN** an import run is made
- **THEN** stage `2-workloads` is planned, with refresh off, against a state that holds `google_cloud_run_v2_service.tackler` with the description's ID, schema version and attributes, under the description's provider, and holds `module.labels.github_label.this["tackler/bug"]` as in the stage's state
- **AND** every call for it is made with only the read-only access of `tackler-workloads-ro@example-seed.iam.gserviceaccount.com`, and every state and plan written is encrypted with `key-2` only

#### Scenario: An object inside a module, with an index
- **WHEN** an import run is made with the block and description instead for `module.unit["weave"].module.project["example"].google_project.this`, `id = "projects/weave-example-1a2b"`, a `google_project` the schema holds
- **THEN** in the state stage `2-workloads` is planned against, that object is an instance of resource `google_project.this` in module `module.unit["weave"].module.project["example"]`
- **AND** an object described with the address `module.labels.github_label.this["tackler/question"]` is an instance with the key `tackler/question` beside `module.labels.github_label.this["tackler/bug"]` in the same resource

#### Scenario: The code's change to an imported object is planned and sealed
- **WHEN** an import run is made and the plan against the seeded copy updates `google_cloud_run_v2_service.tackler`, changing its `labels`
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `changes=true`, `modules=` and `state-generation=1700000000000003`, stage `2-workloads` is sealed, and the stage's section shows the plan's text

#### Scenario: A saved plan made against the copy that still imports is not kept
- **WHEN** an import run is made but `tofu show -json` of the plan made against the seeded copy lists a change at `google_cloud_run_v2_service.tackler` that imports it
- **THEN** it stops with a message that contains `stage 2-workloads would adopt google_cloud_run_v2_service.tackler`
- **AND** `tofu/2-workloads/plan.tfplan` does not exist afterwards and `sealed-plan/` does not exist

#### Scenario: Untaint and import in one stage
- **WHEN** an import run is made with the untaint inputs `2-workloads` and `module.labels.github_label.this["tackler/bug"]`, which the stage's state holds tainted
- **THEN** the stage is planned once, against a state that holds `google_cloud_run_v2_service.tackler` as described and `module.labels.github_label.this["tackler/bug"]` not tainted, and is sealed with both

### Requirement: Plan changes no state when it plans an import
Planning an import SHALL NOT write the stage's state or take its lock: the seeded copy SHALL be
written only to a copy in the working directory, removed before the run ends, whether it succeeds
or stops.

#### Scenario: The stage's state is left as it was by an import
- **WHEN** an import run is made
- **THEN** every `gcloud` call only reads, no `tofu` call holds a state lock, and no `tofu` call made with stage `2-workloads`'s own backend imports, pushes or otherwise writes a state
- **AND** afterwards `tofu/` holds only the stages' directories, and `tofu/2-workloads/` holds only its own files, its `.terraform/`, its dependency lock and `plan.tfplan`

#### Scenario: The copy is removed when an import run stops
- **WHEN** an import run is made but OpenTofu's plan against the seeded copy fails
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-workloads`
- **AND** afterwards `tofu/` holds only the stages' directories, and no `tofu/2-workloads/plan.tfplan` and no `sealed-plan/` exist

### Requirement: Objects to import are something to apply
A stage with objects to import SHALL be reported with changes and kept for Apply even when the
plan against the seeded copy proposes nothing else, so `stage plan` reports `changes=true` and
`stage plan-run` stops at that stage and seals it. A module SHALL be named only for the changes
the plan proposes, never for an import alone.

#### Scenario: An import with no other change is sealed
- **WHEN** an import run is made
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `changes=true`, `modules=` and `state-generation=1700000000000003`, and the run page shows the plan ID

#### Scenario: `stage plan` keeps the plan of an import alone
- **WHEN** `stage plan 2-workloads` is run as in an import run, and `tofu plan` exits 0
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `changes=true`, `modules=` and the state generation, and `tofu/2-workloads/plan.tfplan` exists afterwards

#### Scenario: An import in an earlier stage stops the run there
- **WHEN** a valid run is made in which `tofu/2-project-factory/` holds a dated `import` block for `google_folder.audit` with `id = "folders/456"` and its description, stage `2-project-factory`'s state doesn't hold it, and the plan against the seeded copy proposes nothing
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=2-project-factory` and `changes=true`, stage `2-project-factory` is sealed and stage `2-workloads` is not used

### Requirement: The run page lists the objects to import
In the stage's section, before the plan's text, the run page SHALL list the objects Apply will
import, each with its import ID, and SHALL say when the import is the stage's only change. It
SHALL show no value of a description.

#### Scenario: The objects to import above the plan
- **WHEN** an import run is made
- **THEN** the section that starts with `## Stage 2-workloads` holds the line `Changes: import only` and, before the plan's fenced text, the line `Objects Apply will import:` followed by the line ``- `google_cloud_run_v2_service.tackler` (ID `projects/example-seed/locations/europe-north1/services/tackler`)``
- **AND** the last section starts with `## Stage to apply: 2-workloads` and holds the line `Modules that need write access at Apply: none`

#### Scenario: The import beside other changes
- **WHEN** an import run is made and the plan against the seeded copy also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** the section that starts with `## Stage 2-workloads` holds the lines `Changes: yes (modules: labels)` and `Objects Apply will import:`

#### Scenario: No import list without objects to import
- **WHEN** a valid run is made in which stage `2-project-factory` has changes and no stage holds a description
- **THEN** no line of `GITHUB_STEP_SUMMARY` starts with `Objects Apply will import`

### Requirement: The imports are sealed with the plan
The run's record SHALL hold, for each object to import, its address, its import ID, its
description's path and the SHA-256 of the description's content, sorted by address, and an empty
list when there are none, so that the plan ID covers them.

#### Scenario: The plan ID covers the descriptions
- **WHEN** an import run is made, then made again with the fakes giving the same answers but one byte of the description changed (a space added), and again with the description's file renamed `2026-12-15-signin-service.json`
- **THEN** the three run pages show three different plan IDs

#### Scenario: The record lists the imports
- **WHEN** an import run is made and `plan-id open` is given its plan ID and a copy of its `sealed-plan/`, at commit `aaaabbbbccccddddeeeeffff0000111122223333`, in a checkout holding the same description
- **THEN** `plan-id open` reports `stage=2-workloads`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=google_cloud_run_v2_service.tackler`

#### Scenario: A run without imports seals an empty list
- **WHEN** a valid run is made in which stage `2-project-factory` has changes and no stage holds a description, and `plan-id open` is given its plan ID and seal
- **THEN** `plan-id open` reports `imports=` (empty)

### Requirement: The sealed imports reach Apply only through the opened plan
`plan-id open` SHALL refuse a record whose import list is missing or malformed, and one whose
descriptions, read from the checkout at their recorded paths, are missing or don't hash to the
record, before writing any output or placing any file. Setup · Apply SHALL give `stage apply`
the sealed imports from `plan-id open` only.

#### Scenario: A record with a malformed import list is refused
- **WHEN** a valid open (spec `plan-id`) is made of files resealed so that they hash to the plan ID, whose record has no import list, an import list that is not a list of objects each with an address, an ID, a path under `tofu/<stage>/imports/` and a SHA-256, or one that holds `data.google_folder.units` or the same address twice
- **THEN** it is refused with a message that contains `the record of the sealed plan is malformed`

#### Scenario: A description that changed since the plan is refused
- **WHEN** a valid open is made of an import run's sealed plan in a checkout whose description differs by one byte from the sealed one, and again in one without the description
- **THEN** each time it is refused with a message that names the description's file and contains `run Setup · Plan again`
- **AND** `GITHUB_OUTPUT` is unchanged and no file is placed under `tofu/`

#### Scenario: A refused open names no object to import
- **WHEN** a valid open is made of an import run's sealed plan after its saved plan was changed
- **THEN** it is refused, and neither stdout nor stderr contains `google_cloud_run_v2_service.tackler`

#### Scenario: Apply is told the objects to import by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the objects to import through `env:` from the output `imports` of the step that runs `plan-id open`
- **AND** no step takes anything from `inputs.` but `inputs.plan`, and no `run:` contains `${{`

### Requirement: Apply checks the sealed imports before calling anything
Given objects to import, `stage apply` SHALL check, before calling anything, that each is one
literal resource address, given once, with an `import` block in the stage's code and exactly one
description of it in the stage's `imports/` directory, with the block's `id`, as Plan checks
them. Without objects to import it SHALL import nothing.

#### Scenario: Apply's import list is malformed
- **WHEN** an import apply is made with the objects `data.google_folder.units`, and again `-lock=false`, and again the same address twice
- **THEN** it stops with a message that names the setting (its name as in design.md) and the value
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: An object to import without its block or description
- **WHEN** an import apply is made with the description missing from the checkout, and again with the import block missing
- **THEN** each time it stops with a message that names `google_cloud_run_v2_service.tackler` and the missing part
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Apply without objects to import refuses an import
- **WHEN** a valid stage 2 apply is made without objects to import, but its new plan imports `google_cloud_run_v2_service.tackler`
- **THEN** it stops as "Apply's new plan imports exactly the sealed objects" says

### Requirement: Apply's new plan imports exactly the sealed objects
After every check `stage apply` makes today and its new plan, it SHALL stop, before comparing the
plans and before any write access, when the new plan imports an object not sealed, imports a
sealed object with another ID, or doesn't import a sealed object; and when the approved plan
imports anything.

#### Scenario: The new plan imports an object not sealed
- **WHEN** an import apply is made but the new plan also imports `module.labels.github_label.this["tackler/question"]`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and `would adopt module.labels.github_label.this["tackler/question"]`, which was not sealed
- **AND** nothing is applied, no write token is made and each token the fake GitHub API made was revoked

#### Scenario: A sealed import the new plan doesn't make
- **WHEN** an import apply is made but the new plan doesn't import `google_cloud_run_v2_service.tackler`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads`, `google_cloud_run_v2_service.tackler` and `run Setup · Plan again`

#### Scenario: The approved plan imports an object
- **WHEN** an import apply is made but the approved plan also imports `google_folder.audit`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and `would adopt google_folder.audit`

### Requirement: A live object must match its description
Before comparing the plans, `stage apply` SHALL check each imported object as the new plan reads
it against its description: the same provider and exactly the same attributes, each equal in
value. When any differs it SHALL stop, apply nothing and get no write access, naming each object
and its differing attribute names, never a value.

#### Scenario: A live object that matches is imported
- **WHEN** an import apply is made
- **THEN** the command exits 0 and the stage was applied from the new plan

#### Scenario: A live object that differs from its description
- **WHEN** an import apply is made but the live `google_cloud_run_v2_service.tackler`, as the new plan reads it, has other `labels` (`live-value-y`) and another `template` than the description
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads`, `google_cloud_run_v2_service.tackler`, `differs from its description`, `labels` and `template`
- **AND** `GITHUB_STEP_SUMMARY` gains a section that starts with `## Stage 2-workloads: not applied` and names the object and both attributes
- **AND** neither `live-value-y` nor `described-value-x` appears in stdout, stderr or `GITHUB_STEP_SUMMARY`, no write token is made and each token the fake GitHub API made was revoked

#### Scenario: Untaint and import in one stage at Apply
- **WHEN** an import apply is made given also the object to untaint `module.labels.github_label.this["tackler/bug"]`, which the stage's state holds tainted, but the live `google_cloud_run_v2_service.tackler`, as the new plan reads it, has other `labels` than the description
- **THEN** OpenTofu was asked to untaint `module.labels.github_label.this["tackler/bug"]` before the new plan, and the command stops with a message that contains `nothing was applied to stage 2-workloads`, `differs from its description`, `nothing was imported` and `module.labels.github_label.this["tackler/bug"] was untainted`
- **AND** no `tofu` call imports, no write token is made and each token the fake GitHub API made was revoked

#### Scenario: An attribute the live object has and the description doesn't
- **WHEN** an import apply is made but the object the new plan reads has an attribute `scaling` the description lacks
- **THEN** it stops with a message that contains `differs from its description` and `scaling`

#### Scenario: Null and empty are different
- **WHEN** an import apply is made but the description's `labels` is null and the live object's is an empty map
- **THEN** it stops with a message that contains `differs from its description` and `labels`

#### Scenario: Another provider
- **WHEN** an import apply is made but the new plan imports `google_cloud_run_v2_service.tackler` with the provider `registry.opentofu.org/hashicorp/google-beta`, the description naming `registry.opentofu.org/hashicorp/google`
- **THEN** it stops with a message that contains `differs from its description` and `provider`

### Requirement: A sealed import agrees with the new plan's import
When comparing the plans, `stage apply` SHALL take a change to a sealed import's object in the
approved plan and the new plan's change that imports it with the sealed ID as agreeing when they
agree in every other way `stage-apply` compares.

#### Scenario: Import only, no other change
- **WHEN** an import apply is made
- **THEN** the plans agree and the stage is applied

#### Scenario: Import with a change the approver saw
- **WHEN** an import apply is made in which both plans update `google_cloud_run_v2_service.tackler`'s `labels` to the same value, the new plan while importing it
- **THEN** the plans agree and the stage is applied

#### Scenario: Import with a change the approver didn't see
- **WHEN** an import apply is made in which the approved plan makes no change to `google_cloud_run_v2_service.tackler` but the new plan, while importing it, updates its `template`
- **THEN** it is refused for a difference that names `google_cloud_run_v2_service.tackler` and `template`

### Requirement: Apply imports by applying its own plan
When every check has passed and the plans agree, `stage apply` SHALL apply its new plan, which
imports the sealed objects; it SHALL write nothing to the state before that (no separate import
step), and the run page SHALL list the objects imported.

#### Scenario: The objects are imported with the apply
- **WHEN** an import apply is made
- **THEN** OpenTofu applied `fresh.tfplan` in `tofu/2-workloads/` once, with only the read-write access of `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` and encryption with `key-2`, and no other `tofu` call imports or writes a state
- **AND** the section that starts with `## Stage 2-workloads: applied` holds the line `Imported:` followed by ``- `google_cloud_run_v2_service.tackler` (ID `projects/example-seed/locations/europe-north1/services/tackler`)``

#### Scenario: Stage 2 imports an existing service with read credentials only
- **WHEN** an import apply is made in which the approved plan and the new plan propose nothing but the import of `google_cloud_run_v2_service.tackler`
- **THEN** the command exits 0, the stage was applied, no write token is made, the section `## Stage 2-workloads: write access` holds the line `Write access: none`, and each token the fake GitHub API made was revoked

#### Scenario: Import in a stage without module credentials
- **WHEN** a valid apply (spec `stage-apply`) is made given the sealed import `google_folder.audit`, with its `import` block in `tofu/2-project-factory/maintenance.tf` and its description, the approved plan proposing its valid change and the new plan the same plus the import of `google_folder.audit` with `folders/456`, reading exactly the described object
- **THEN** the command exits 0 and `tofu/2-project-factory/` was applied with only the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com`

### Requirement: Descriptions and the state are never shown
No run SHALL print or write a value of a description, of the stage's state or of a live object:
messages and run pages name objects, import IDs, files and attribute names only.

#### Scenario: Values are not shown by Plan
- **WHEN** an import run is made in which the stage's state holds the value `example-state-secret`, and again one that stops because the description misses an attribute
- **THEN** neither `example-state-secret` nor `described-value-x` appears in stdout, stderr, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY` or any file left in the working directory, the description itself and encrypted saved plans and states aside

#### Scenario: Values are not shown by Apply
- **WHEN** an import apply is made that succeeds, and again one that stops because the live object differs
- **THEN** neither `described-value-x` nor a value of the live object appears in stdout, stderr or `GITHUB_STEP_SUMMARY`

### Requirement: OpenTofu's own error reaches the log during an import
When an OpenTofu step of an import fails, in Plan or in Apply, the run SHALL stop with a message
that names the stage and holds OpenTofu's standard error (spec `upstream-errors`), with nothing
applied and no state written.

#### Scenario: OpenTofu's error reaches Plan's log during an import
- **WHEN** an import run is made but reading the provider's schema fails, again but reading the stage's state fails, again but writing the seeded copy fails, and again but the plan against it fails, each time OpenTofu printing `Error: example failure` on standard error
- **THEN** each time it stops with a message that contains `stage 2-workloads` and `Error: example failure`
- **AND** `tofu/` holds only the stages' directories afterwards, and no `sealed-plan/` exists

#### Scenario: The object to import doesn't exist
- **WHEN** an import apply is made but the new plan fails because the live object is missing, OpenTofu printing `Error: Cannot import non-existent remote object` on standard error
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-workloads` and `Cannot import non-existent remote object`
- **AND** nothing is applied, no write token is made and each token the fake GitHub API made was revoked

#### Scenario: The apply that imports fails
- **WHEN** an import apply is made but OpenTofu's apply exits 1, printing `Error: example failure`
- **THEN** it stops as `stage-apply` says for a failed apply, with `Error: example failure` in the log

### Requirement: The Apply workflow passes the sealed imports through the environment
`.github/workflows/apply.yaml` SHALL give `stage apply` the output `imports` of the step that runs
`plan-id open` only through `env:`, never in a shell line.

#### Scenario: The imports never reach a shell line
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` has the setting design.md (Decision 4) names in its `env:`, from `steps.<open>.outputs.imports`, and no `run:` contains `${{`

### Requirement: A described object plans as the object OpenTofu recorded
A description made from what OpenTofu records for an object SHALL, put into a state as Plan puts
it, give a plan with refresh off that proposes no change to the object, as the recorded state
does. This is checked with real OpenTofu and Tackler's provider against the fake GitHub API.

#### Scenario: A seeded label plans as the created one
- **WHEN** stage 2's labels are applied with real OpenTofu against the fake GitHub API, the instance OpenTofu recorded for `module.labels.github_label.this["tackler/tackler:smoke"]` is written as a description, a state without that instance is seeded with it as Plan seeds a description, and the stage is planned with refresh off against the seeded state
- **THEN** the plan proposes no change to `module.labels.github_label.this["tackler/tackler:smoke"]`, as a plan against the recorded state does, and the plan imports nothing
