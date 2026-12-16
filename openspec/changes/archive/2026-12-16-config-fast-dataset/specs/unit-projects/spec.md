## MODIFIED Requirements

### Requirement: Stage 2 makes each listed project in its unit's folder
A unit's projects are the files `config/gcp/project-factory/projects/<unit>/<name>.yaml`, one
per project, each holding its APIs under `services` and its classes under `labels`, as the
labels `integrity-tier` and `data-class` they become. For every such file, stage 2 SHALL make
exactly one project in that unit's folder, as handed on by stage 1, linked to the billing
account its inputs name, and SHALL make no other project.

#### Scenario: Each listed project is planned in its unit's folder
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two projects are planned: `t49-weave-example` in folder `222222222222` and `t49-lab-trial` in folder `333333333333`
- **AND** each is linked to billing account `0A0A0A-1B1B1B-2C2C2C`

#### Scenario: Main's unit lists no project
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the plan succeeds and plans no project

### Requirement: A unit stage 1 has not handed on gets no projects, by name
Stage 2 SHALL learn each unit's folder only from what stage 1 hands on in `outputs/1-resman.json`.
A unit the configuration lists (a folder `config/gcp/project-factory/folders/<unit>/`, with or
without projects) that is not handed on SHALL get no projects, and the plan SHALL still succeed
and say, naming the unit, that stage 1 has not handed it on yet.

#### Scenario: A unit not yet handed on is named
- **WHEN** stage 2 is planned with the test inputs and the test projects but a stand-in `outputs/1-resman.json` that hands on `weave` only
- **THEN** the plan succeeds and plans `t49-weave-example` and no project in `lab`
- **AND** the plan's output names `lab` and says that stage 1 has not handed it on yet

#### Scenario: A unit with no project not yet handed on is named
- **WHEN** stage 2 is planned with the test inputs and the test projects plus a unit `docs` (`folders/docs/.config.yaml`) with no project, which the stand-in `outputs/1-resman.json` doesn't hand on
- **THEN** the plan succeeds and plans `t49-weave-example` and `t49-lab-trial`
- **AND** the plan's output names `docs` and says that stage 1 has not handed it on yet

#### Scenario: No warning when every unit is handed on
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** the plan's output says of no unit that stage 1 has not handed it on

### Requirement: A project entry that breaks the rules is refused
A project file with a missing class label, another label, a class outside main's allowed
values (integrity tier `control`, `product` or `sandbox`; data class `public`, `internal`,
`confidential` or `restricted`), or a name (its file name) that is not lowercase letters, digits
and dashes starting with a letter, or makes a display name over 30 characters, SHALL be refused,
naming the unit and the project, and nothing SHALL be planned.

#### Scenario: A project without a data class is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but `example` without the label `data-class`
- **THEN** the plan fails with a message that names `weave` and `example`
- **AND** nothing is planned

#### Scenario: A class outside the allowed values is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but `trial`'s label `integrity-tier` set to `critical`, and again with its label `data-class` set to `secret`
- **THEN** each time the plan fails with a message that names `lab` and `trial`
- **AND** nothing is planned

#### Scenario: Another label is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but `example` also labelled `team=a`
- **THEN** the plan fails with a message that names `weave`, `example` and `team`
- **AND** nothing is planned

#### Scenario: A name that doesn't fit is refused
- **WHEN** stage 2 is planned with the test inputs and the test projects but with a project file `Example.yaml` in `weave`, and again with a project in `weave` whose display name would be 31 characters long
- **THEN** each time the plan fails with a message that names `weave` and that project's name
- **AND** nothing is planned

#### Scenario: A display name of 30 characters is accepted
- **WHEN** stage 2 is planned with the test inputs and the test projects plus a project in `weave` whose display name is exactly 30 characters long
- **THEN** the plan succeeds and plans that project

## ADDED Requirements

### Requirement: A project's directory is a unit
A directory `config/gcp/project-factory/projects/<x>/` whose `<x>` is not a unit (no
`folders/<x>/.config.yaml`) SHALL be refused, naming `projects/<x>/`, and nothing SHALL be
planned.

#### Scenario: Projects of a unit the configuration doesn't list are refused
- **WHEN** stage 2 is planned with the test inputs and the test projects plus a project file `projects/loom/tool.yaml`, with no unit `loom`
- **THEN** the plan fails with a message that names `projects/loom/`
- **AND** nothing is planned
