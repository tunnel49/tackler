## MODIFIED Requirements

### Requirement: The new-organization run applies the whole of stage 0's own code
Without `PLAN=1`, the new-organization run SHALL plan the whole of stage 0's code from the clone
it runs in, limited to no address, with its settings (the alert address among them), the seed
project's number and its names as stage 0's inputs, print that plan and apply exactly it. The
plan SHALL take the seed project it runs in into stage 0's state, and SHALL import nothing the
clone's state maintenance names (`tofu/0-bootstrap/maintenance.tf` and `imports/`).

#### Scenario: Stage 0 is applied whole
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** it plans stage 0 with no target, giving it the settings, the alert address, the seed project's number read from Google Cloud and the names it picked
- **AND** it prints that plan and applies that saved plan, not a new one

#### Scenario: The seed project is taken into stage 0
- **WHEN** the new-organization run plans stage 0 for the seed project `t49-abc123` from a clone whose `tofu/0-bootstrap/maintenance.tf` imports another project and whose `imports/` describes it
- **THEN** the code it plans imports `google_project.seed` with the ID `t49-abc123` and nothing else

#### Scenario: A failed apply stops it before the state moves
- **WHEN** applying stage 0 fails during the new-organization run
- **THEN** it exits non-zero naming the step, moves no state, and keeps the local state and passphrase
