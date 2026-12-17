# unit-folders Specification

## Purpose

Stage `1-resman`: one folder for each unit inside the folder `units`, what stage 2's identities
may do there, and the unit folders' IDs handed on to stage 2, without ever deleting a unit folder.

In the scenarios, "the test inputs" are seed project `example-seed` and state bucket
`example-state`, with a stand-in `outputs/0-bootstrap.json` handing on the `units` folder
`111111111111`; "units `weave` and `lab`" is a units configuration naming those two units.

## Requirements

### Requirement: Stage 1 makes a folder for each unit
For every unit named in `config/gcp/project-factory/`, stage 1 SHALL make one folder directly inside the
folder `units`, with the unit's name as its display name, and no other folder.

#### Scenario: Each unit gets a folder inside units
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** exactly two folders are planned, with display names `weave` and `lab`, each with parent `folders/111111111111`

#### Scenario: Main's unit stays
- **WHEN** stage 1 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** a folder with display name `weave` is planned inside `folders/111111111111`

### Requirement: Stage 1 hands the unit folders on to stage 2
When applied, stage 1 SHALL write the unit folders' IDs to the state bucket its inputs name, as
the JSON object `outputs/1-resman.json`, each unit's numeric folder ID under `units` by the
unit's name, and SHALL hand on nothing else and nothing secret.

#### Scenario: The unit folders' IDs are handed on
- **WHEN** stage 1 is planned with the test inputs, units `weave` and `lab`, and stand-in folders whose IDs are `222222222222` (`weave`) and `333333333333` (`lab`)
- **THEN** one object `outputs/1-resman.json` is planned in bucket `example-state`, with content type `application/json`
- **AND** its content is exactly `{"units":{"lab":"333333333333","weave":"222222222222"}}`

#### Scenario: Stage 1 hands on nothing else
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** no other object is planned in the state bucket

### Requirement: A plan never deletes a unit folder
A plan of stage 1 that would destroy or replace a unit folder SHALL fail, naming the unit, so a
unit taken out of the configuration stays until a person removes its folder by hand.

#### Scenario: A unit taken out of the configuration
- **WHEN** stage 1 is applied with stand-in providers, the test inputs and units `weave` and `lab`, then planned again with unit `weave` only
- **THEN** that plan fails, and its message names `lab`

### Requirement: Stage 1 grants nothing
Stage 1 SHALL grant no identity any role: the unit projects' stage, `2-project-factory`, gets
its roles on the unit folders from the folder `units` (stage 0's configuration).

#### Scenario: Stage 1 grants no role
- **WHEN** the code under `tofu/1-resman/` is read
- **THEN** it declares no grant resource, so no plan of stage 1 grants a role
