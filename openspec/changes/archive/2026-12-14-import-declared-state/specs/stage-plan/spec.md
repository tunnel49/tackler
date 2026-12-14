## RENAMED Requirements

- FROM: `### Requirement: A stage that would adopt an object is not planned`
- TO: `### Requirement: A stage that would adopt an undescribed object is not planned`

## MODIFIED Requirements

### Requirement: Plan creates and changes nothing
The command SHALL NOT create or change any state, lock, bucket or object, in Google Cloud or
elsewhere, beyond its saved plan and its results, and SHALL NOT change the job's Google Cloud
sign-in or configuration. Every `tofu init` and `tofu plan` SHALL hold no state lock. A stage
with objects to import (spec `stage-import`) MAY write a copy of its state only to a scratch
copy of the stage in the working directory, removed before the command ends.

#### Scenario: No lock is taken
- **WHEN** a valid run is made
- **THEN** both the `tofu init` and the `tofu plan` call have the argument `-lock=false`

#### Scenario: No writing command is called
- **WHEN** any run is made, valid or stopped
- **THEN** nothing it runs creates or changes anything in Google Cloud or in the job's Google Cloud sign-in or configuration: every `gcloud` call only reads, and no `tofu` call other than `init`, `plan` and `show` is made, but for a stage with objects to import the reading of the providers' schema, the reading of the stage's state and the writing of the seeded copy to the scratch copy's own local state
- **AND** no file other than the saved plan, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` is written, so no credential file, but the scratch copy, which does not exist afterwards

### Requirement: A stage that would adopt an undescribed object is not planned
When the stage's code has an `import` block for an object that is not in the stage's state and
the stage holds no description of it (spec `stage-import`), the command SHALL stop before
OpenTofu plans the stage, naming the stage and every such object and saying that a description
is needed. It SHALL tell this from the stage's code and state alone, reading no live object. An
`import` block for an object already in the state SHALL NOT stop it.

#### Scenario: The code adopts an object not yet in the state
- **WHEN** a valid run is made, `tofu/1-resman/adopt.tf` holds an `import` block with `to = google_folder.units` and `id = "folders/123"`, `tofu/1-resman/` holds no description, and the stage's state, as OpenTofu shows it, holds no resource at `google_folder.units`
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.units`, `no description` and `tofu/1-resman/imports/`
- **AND** OpenTofu does not plan the stage (no `tofu plan` call), nothing is read in Google Cloud but the stage's own state, and `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` are unchanged

#### Scenario: Every object to adopt is named
- **WHEN** a valid run is made, `tofu/1-resman/` holds `import` blocks for `google_folder.units`, `google_folder.audit` and `module.repos.github_repository.repo["loom"]`, in two files, and no description, and the stage's state holds only `google_folder.audit`
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.units, module.repos.github_repository.repo["loom"]` (sorted, the object already in the state left out)
- **AND** OpenTofu does not plan the stage

#### Scenario: An object already in the state is not adopted again
- **WHEN** a valid run is made, `tofu/1-resman/` holds `import` blocks for `google_folder.units` and `module.repos.github_repository.repo["loom"]`, the stage's state holds both, and `tofu plan` exits 2
- **THEN** the command exits 0 and `tofu/1-resman/plan.tfplan` exists afterwards, as for any plan with changes

#### Scenario: Import blocks in every kind of code file count
- **WHEN** a valid run is made with the stage's state holding no `google_folder.units` and no description, and `tofu/1-resman/` holds an `import` block for `google_folder.units` only in `adopt.tf.json`, and again only in `adopt.tofu`, and again only in `adopt.tofu.json`
- **THEN** each time it stops with a message that contains `stage 1-resman would adopt google_folder.units`

#### Scenario: A commented-out import block does not count
- **WHEN** a valid run is made, `tofu/1-resman/main.tf` holds an `import` block for `google_folder.units` only inside comments (`#`, `//` and `/* … */`) and a string that contains `import {`, and `tofu plan` exits 2
- **THEN** the command exits 0 and the stage is planned

#### Scenario: The state can't be read for the check
- **WHEN** a valid run is made, `tofu/1-resman/adopt.tf` holds an `import` block for `google_folder.units`, and OpenTofu fails to show the stage's state or shows something that is not JSON
- **THEN** it stops with a message that contains `can't read the state of stage 1-resman`
- **AND** OpenTofu does not plan the stage

### Requirement: An adoption Plan can't check is refused
An `import` block whose object can't be told from the code alone, one with `for_each`, whose
`to` is not one literal address or whose `id` is not one literal string, SHALL stop the command
as an adoption would, before OpenTofu plans the stage, saying that each object to adopt needs
its own `import` block. A code file it can't read SHALL stop it too, naming the file.

#### Scenario: An import block with for_each or a computed address
- **WHEN** a valid run is made and `tofu/1-resman/adopt.tf` holds an `import` block with `for_each = var.folders` and `to = google_folder.f[each.key]`, and again one with `to = google_folder.f[local.name]` and no `for_each`, whatever the stage's state holds
- **THEN** each time it stops with a message that contains `stage 1-resman has an import block Plan can't check` and `its own import block`
- **AND** OpenTofu does not plan the stage

#### Scenario: An import block with a computed ID
- **WHEN** a valid run is made and `tofu/1-resman/maintenance.tf` holds a dated `import` block with `to = google_folder.units` and `id = "folders/${var.units_id}"`, and again `id = local.units_id`, whatever the stage's state holds
- **THEN** each time it stops with a message that contains `stage 1-resman has an import block Plan can't check`
- **AND** OpenTofu does not plan the stage

#### Scenario: A code file Plan can't read
- **WHEN** a valid run is made and `tofu/1-resman/adopt.tf` ends inside an unterminated `/*` comment, and again `tofu/1-resman/adopt.tf.json` holds something that is not JSON
- **THEN** each time it stops with a message that contains `can't read the code of stage 1-resman` and names the file
- **AND** it calls neither `gcloud` nor `tofu`
