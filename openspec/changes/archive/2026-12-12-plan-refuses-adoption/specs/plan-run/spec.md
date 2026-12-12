## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: An adoption in a stage not reached does not stop the run
The run SHALL look for adoptions only in the stages it reaches, so an `import` block in a later
stage's code SHALL NOT stop a run that stops at an earlier stage with changes.

#### Scenario: A later stage's adoption waits for that stage
- **WHEN** a valid run is made, stage `0-bootstrap` has changes, and `tofu/1-resman/adopt.tf` holds an `import` block for `google_folder.units` that stage `1-resman`'s state does not hold
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=0-bootstrap`, and stage `0-bootstrap` is sealed
- **AND** stage `1-resman` is not used
