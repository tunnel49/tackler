## MODIFIED Requirements

### Requirement: The plan never reads the objects Tackler manages
Every `tofu plan` SHALL be made with `-refresh=false`. No argument, setting or environment
variable SHALL make the command refresh, make a refresh-only plan, or pass other arguments to
OpenTofu. The one live object a plan reads is the object an import operation of the Plan run
(spec `plan-run`) names, which OpenTofu reads to import it.

#### Scenario: Refresh is always off
- **WHEN** a valid run is made
- **THEN** the `tofu plan` call has the argument `-refresh=false` and neither `-refresh-only` nor `-refresh=true`

#### Scenario: OpenTofu's argument variables are not passed on
- **WHEN** a valid run is made with `TF_CLI_ARGS=-refresh=true` and `TF_CLI_ARGS_plan=-refresh-only` set
- **THEN** no `tofu` call sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: Main's refresh settings have no effect
- **WHEN** a valid run is made with `REFRESH=full` and `IDENTITY=rw` set
- **THEN** the external calls are exactly the same as in the run without them

### Requirement: A stage that would adopt an object is not planned
When the stage's code has an `import` block for an object that is not in the stage's state, the
command SHALL stop before OpenTofu plans the stage, naming the stage and every such object and
saying that the stage needs an approved run that reads the live objects: an import operation of
Setup · Plan. It SHALL tell this from
the stage's code and state alone, reading no live object. An `import` block for an object already
in the state SHALL NOT stop it.

#### Scenario: The code adopts an object not yet in the state
- **WHEN** a valid run is made, `tofu/1-resman/adopt.tf` holds an `import` block with `to = google_folder.units` and `id = "folders/123"`, and the stage's state, as OpenTofu shows it, holds no resource at `google_folder.units`
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.units`, `needs an approved run that reads the live objects` and `an import operation of Setup · Plan`
- **AND** OpenTofu does not plan the stage (no `tofu plan` call), nothing is read in Google Cloud but the stage's own state, and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` are unchanged

#### Scenario: Every object to adopt is named
- **WHEN** a valid run is made, `tofu/1-resman/` holds `import` blocks for `google_folder.units`, `google_folder.audit` and `module.repos.github_repository.repo["loom"]`, in two files, and the stage's state holds only `google_folder.audit`
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.units, module.repos.github_repository.repo["loom"]` (sorted, the object already in the state left out)
- **AND** OpenTofu does not plan the stage

#### Scenario: An object already in the state is not adopted again
- **WHEN** a valid run is made, `tofu/1-resman/` holds `import` blocks for `google_folder.units` and `module.repos.github_repository.repo["loom"]`, the stage's state holds both, and `tofu plan` exits 2
- **THEN** the command exits 0 and `tofu/1-resman/plan.tfplan` exists afterwards, as for any plan with changes

#### Scenario: Import blocks in every kind of code file count
- **WHEN** a valid run is made with the stage's state holding no `google_folder.units`, and `tofu/1-resman/` holds an `import` block for `google_folder.units` only in `adopt.tf.json`, and again only in `adopt.tofu`, and again only in `adopt.tofu.json`
- **THEN** each time it stops with a message that contains `stage 1-resman would adopt google_folder.units`

#### Scenario: A commented-out import block does not count
- **WHEN** a valid run is made, `tofu/1-resman/main.tf` holds an `import` block for `google_folder.units` only inside comments (`#`, `//` and `/* … */`) and a string that contains `import {`, and `tofu plan` exits 2
- **THEN** the command exits 0 and the stage is planned

#### Scenario: The state can't be read for the check
- **WHEN** a valid run is made, `tofu/1-resman/adopt.tf` holds an `import` block for `google_folder.units`, and OpenTofu fails to show the stage's state or shows something that is not JSON
- **THEN** it stops with a message that contains `can't read the state of stage 1-resman`
- **AND** OpenTofu does not plan the stage

### Requirement: A saved plan that adopts is never kept
When OpenTofu's saved plan imports any object that is not an import operation of the Plan run
(spec `plan-run`), the command SHALL stop, naming the stage and the
objects as for an adoption in the code, and SHALL keep no saved plan and report nothing.

#### Scenario: A saved plan that adopts is not kept
- **WHEN** a valid run is made with no `import` block in `tofu/1-resman/`, `tofu plan` exits 2, and `tofu show -json` of the saved plan lists a change at `google_folder.units` that imports it (`importing` with id `folders/123`)
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.units` and `needs an approved run that reads the live objects`
- **AND** `tofu/1-resman/plan.tfplan` does not exist afterwards and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` are unchanged

#### Scenario: An import operation's import is kept
- **WHEN** a Plan run (spec `plan-run`) is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=import google_folder.units folders/123`, the stage's plan without it would create `google_folder.units`, and the plan with it imports `google_folder.units`
- **THEN** the run exits 0 and seals stage `1-resman`
