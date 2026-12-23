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

#### Scenario: The stage is initialised with the committed lock's providers only
- **WHEN** a valid run is made
- **THEN** its `tofu init` call has the argument `-lockfile=readonly`, so a provider the committed dependency lock doesn't name stops the plan

#### Scenario: No writing command is called
- **WHEN** any run is made, valid or stopped
- **THEN** nothing it runs creates or changes anything in Google Cloud or in the job's Google Cloud sign-in or configuration: every `gcloud` call only reads, and no `tofu` call other than `init`, `plan` and `show` is made, but for a stage with objects to import the reading of the providers' schema, the reading of the stage's state and the writing of the seeded copy to the scratch copy's own local state
- **AND** no file other than the saved plan, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` is written, so no credential file, but the scratch copy, which does not exist afterwards
