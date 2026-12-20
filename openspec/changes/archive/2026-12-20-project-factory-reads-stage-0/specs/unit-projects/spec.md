## ADDED Requirements

### Requirement: A unit stage 0 has not handed on gets no projects, by name
Stage 2 SHALL learn each unit's folder only from what stage 0 hands on in
`outputs/0-bootstrap.json` (`units`). A unit the configuration lists that is not handed on
SHALL get no projects, and the plan SHALL still succeed and say, naming the unit, that stage 0
has not handed it on yet.

#### Scenario: A unit stage 0 has not handed on is named
- **WHEN** stage 2 is planned with the test inputs and the test projects but a stand-in `outputs/0-bootstrap.json` that hands on `weave` only
- **THEN** the plan succeeds and plans `t49-weave-example` and no project in `lab`
- **AND** the plan's output names `lab` and says that stage 0 has not handed it on yet

#### Scenario: No warning when stage 0 has handed on every unit
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** the plan's output says of no unit that it has not been handed on

## MODIFIED Requirements

### Requirement: Stage 2 makes exactly the listed projects, each in its unit's folder
For every project a unit lists in `config/gcp/project-factory/`, stage 2 SHALL make exactly one project
in that unit's folder, as handed on by stage 0, linked to the billing account its inputs name, and
SHALL make no other project.

#### Scenario: Each listed project is planned in its unit's folder
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two projects are planned: `t49-weave-example` in folder `222222222222` and `t49-lab-trial` in folder `333333333333`
- **AND** each is linked to billing account `0A0A0A-1B1B1B-2C2C2C`

#### Scenario: Main's units list Loom's project only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the plan succeeds and plans exactly one project, `t49-weave-loom` in folder `222222222222`

## REMOVED Requirements

### Requirement: A unit stage 1 has not handed on gets no projects, by name
**Reason**: Stage 2 reads what stage 0 hands on (tackler#230).
**Migration**: "A unit stage 0 has not handed on gets no projects, by name".
