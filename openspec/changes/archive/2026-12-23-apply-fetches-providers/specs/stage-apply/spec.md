## REMOVED Requirements

### Requirement: Apply plans again against the live objects with the sealed providers
**Reason**: Apply fetches its providers itself.

**Migration**: See "Apply plans again against the live objects with providers it fetches itself".

## ADDED Requirements

### Requirement: Apply plans again against the live objects with providers it fetches itself
The command SHALL make its own plan of the stage, reading the live objects, from the checked-out
code in `tofu/<stage>/`, and SHALL save it as `tofu/<stage>/fresh.tfplan`. It SHALL first
initialise the stage with only the providers the committed dependency lock names, before any
other use of OpenTofu. No setting SHALL turn reading the live objects off.

#### Scenario: The new plan reads the live objects
- **WHEN** a valid apply is made with `TF_CLI_ARGS=-refresh=false` and `TF_CLI_ARGS_plan=-refresh-only` in its environment
- **THEN** the new plan is made with refresh on: its `tofu plan` call has neither `-refresh=false` nor `-refresh-only`
- **AND** no `tofu` call sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: Apply fetches the providers the committed lock names
- **WHEN** a valid apply is made
- **THEN** the first `tofu` call initialises the stage (`init`) at its state's place, refusing to change the dependency lock, and no other `tofu` call does
- **AND** every `tofu` call runs in `tofu/2-project-factory/`, and afterwards `tofu/2-project-factory/.terraform.lock.hcl` is unchanged

#### Scenario: A provider the committed lock doesn't name stops Apply
- **WHEN** a valid apply is made but initialising the stage fails with `Error: Provider dependency changes detected`
- **THEN** it stops with a message that contains that error and `nothing was applied to stage 2-project-factory`, and makes no other `tofu` call

#### Scenario: The new plan fails
- **WHEN** a valid apply is made but OpenTofu's plan exits with a code other than 0 and 2
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-project-factory`

#### Scenario: A plan can't be read
- **WHEN** a valid apply is made but showing the approved plan, or the new plan, as JSON fails or prints something that is not JSON
- **THEN** it stops with a message that contains `can't read the plan of stage 2-project-factory`
