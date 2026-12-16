## MODIFIED Requirements

### Requirement: Stage 2 makes each listed project in its unit's folder
For every project a unit lists in `config/gcp/project-factory/`, stage 2 SHALL make exactly one project
in that unit's folder, as handed on by stage 1, linked to the billing account its inputs name, and
SHALL make no other project.

#### Scenario: Each listed project is planned in its unit's folder
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two projects are planned: `t49-weave-example` in folder `222222222222` and `t49-lab-trial` in folder `333333333333`
- **AND** each is linked to billing account `0A0A0A-1B1B1B-2C2C2C`

#### Scenario: Main's unit lists no project
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the plan succeeds and plans no project
