# unit-projects Specification

## Purpose

Stage `2-workloads`' Google part: each unit's projects, the files
`config/gcp/project-factory/projects/<unit>/<name>.yaml`, made in
the unit's folder that stage 1 hands on, with a kept random ID, labels that say what they are,
their APIs turned on, and never deleted by a plan.

In the scenarios, "the test inputs" are state bucket `example-state`, billing account
`0A0A0A-1B1B1B-2C2C2C`, owner `tunnel49` and the placeholder `none` as every module's token, with
a stand-in `outputs/1-resman.json` handing on the unit folders `222222222222` (`weave`) and
`333333333333` (`lab`). "The test projects" is a units configuration listing, for unit `weave`,
project `example` (APIs `run.googleapis.com` and `storage.googleapis.com`, integrity tier
`product`, data class `internal`), and for unit `lab`, project `trial` (no APIs, integrity tier
`sandbox`, data class `public`). "Planned" and "applied" mean with stand-in providers.

## Requirements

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

### Requirement: A project's ID is random and kept for its life
A project's ID SHALL be `t49-` followed by six random lowercase letters or digits, made when the
project is first applied and kept in stage 2's state for the project's life. This random ID is
intended: IDs are global, never change and stay taken for 30 days after deletion, so what a
project is for goes in its display name and labels instead.

#### Scenario: A new project gets a random ID
- **WHEN** stage 2 is applied with the test inputs and the test projects
- **THEN** each project's ID matches `^t49-[a-z0-9]{6}$`, and the two IDs differ

#### Scenario: The ID is kept
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example`'s data class changed to `confidential`
- **THEN** the plan keeps both projects' IDs and changes no project ID

### Requirement: A project's display name and labels say what it is
Each project SHALL have the display name `t49-<unit>-<name>` and exactly the labels
`managed-by=tackler`, `tackler-stage=2-workloads`, `tackler-unit=<unit>`, `tackler-role=<name>`,
`integrity-tier=<its integrity tier>` and `data-class=<its data class>`.

#### Scenario: Display name and labels of a planned project
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** `t49-weave-example` carries exactly the labels `managed-by=tackler`, `tackler-stage=2-workloads`, `tackler-unit=weave`, `tackler-role=example`, `integrity-tier=product` and `data-class=internal`
- **AND** no planned project carries `tackler-root`

#### Scenario: A changed class changes the labels in place
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example`'s data class changed to `confidential`
- **THEN** the plan updates `t49-weave-example` in place, changing its label `data-class` to `confidential`, and proposes no other change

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

### Requirement: Stage 2 turns on a project's APIs and never turns one off
Stage 2 SHALL turn on, in each project, every API the project lists, one API per object, and a
plan of stage 2 SHALL never turn an API off.

#### Scenario: The listed APIs are turned on
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two APIs are turned on, `run.googleapis.com` and `storage.googleapis.com`, each as its own planned object in `t49-weave-example`, and none in `t49-lab-trial`

#### Scenario: An API taken out stays on
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 2 or destroyed, and to leave on the APIs that depend on it

### Requirement: A plan never deletes or replaces a project
A plan of stage 2 that would destroy or replace a project SHALL fail, naming it. A project
renamed in the configuration together with a `moved` block in stage 2's code SHALL keep its ID,
and only its display name and labels SHALL change.

#### Scenario: A project taken out of the configuration
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `trial` taken out of the configuration
- **THEN** that plan fails, and its message names `trial`

#### Scenario: A rename with its moved block keeps the project
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example` renamed to `demo` in the configuration and a `moved` block from the old entry to the new one
- **THEN** the plan updates the project in place, changing its display name to `t49-weave-demo` and its label `tackler-role` to `demo`, keeps its ID and destroys and creates nothing

#### Scenario: A rename without its moved block fails
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example` renamed to `demo` and no `moved` block
- **THEN** that plan fails, and its message names `example`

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

### Requirement: A project's directory is a unit
A directory `config/gcp/project-factory/projects/<x>/` whose `<x>` is not a unit (no
`folders/<x>/.config.yaml`) SHALL be refused, naming `projects/<x>/`, and nothing SHALL be
planned.

#### Scenario: Projects of a unit the configuration doesn't list are refused
- **WHEN** stage 2 is planned with the test inputs and the test projects plus a project file `projects/loom/tool.yaml`, with no unit `loom`
- **THEN** the plan fails with a message that names `projects/loom/`
- **AND** nothing is planned
