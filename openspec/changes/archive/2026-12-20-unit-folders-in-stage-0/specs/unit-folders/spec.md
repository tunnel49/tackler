## ADDED Requirements

### Requirement: Stage 0 makes a folder for each unit
For every unit named in `config/gcp/project-factory/`, stage 0 SHALL make one folder directly
inside the folder `units` it makes, with the unit's name as its display name, and no other
folder inside `units`.

#### Scenario: Each unit gets a folder inside units
- **WHEN** stage 0 is planned with its test inputs, a stand-in `units` folder `folders/111111111111` and units `weave` and `lab`
- **THEN** exactly two folders are planned inside `units`, with display names `weave` and `lab`, each with parent `folders/111111111111`

#### Scenario: Main's unit stays
- **WHEN** stage 0 is planned with its test inputs, a stand-in `units` folder `folders/111111111111` and the repository's `config/gcp/project-factory/`
- **THEN** a folder with display name `weave` is planned inside `folders/111111111111`

### Requirement: Stage 1 makes no folder and lets its folders go
Stage 1 SHALL make no folder. It SHALL take the unit folders out of its state without deleting
them, so stage 0 holds them.

#### Scenario: Stage 1 makes no folder
- **WHEN** the code under `tofu/1-resman/` is read
- **THEN** it declares no folder resource

#### Scenario: Stage 1 forgets its folders without deleting them
- **WHEN** the code under `tofu/1-resman/` is read
- **THEN** it takes `google_folder.unit` out of its state with a `removed` block whose lifecycle has `destroy = false`

## MODIFIED Requirements

### Requirement: Stage 1 hands the unit folders on to stage 2
When applied, stage 1 SHALL write the unit folders' IDs that stage 0 hands on to the state bucket
its inputs name, as the JSON object `outputs/1-resman.json`, each unit's numeric folder ID under
`units` by the unit's name, and SHALL hand on nothing else and nothing secret.

#### Scenario: The unit folders' IDs are handed on
- **WHEN** stage 1 is planned with the test inputs and a stand-in `outputs/0-bootstrap.json` handing on the `units` folder `111111111111` and the unit folders `222222222222` (`weave`) and `333333333333` (`lab`)
- **THEN** one object `outputs/1-resman.json` is planned in bucket `example-state`, with content type `application/json`
- **AND** its content is exactly `{"units":{"lab":"333333333333","weave":"222222222222"}}`

#### Scenario: Stage 1 hands on nothing else
- **WHEN** stage 1 is planned with the test inputs
- **THEN** no other object is planned in the state bucket

### Requirement: A plan never deletes a unit folder
A plan of stage 0 that would destroy or replace a unit folder SHALL fail, naming the unit, so a
unit taken out of the configuration stays until a person removes its folder by hand.

#### Scenario: A unit taken out of the configuration
- **WHEN** stage 0 is applied with stand-in providers, its test inputs and units `weave` and `lab`, then planned again with unit `weave` only
- **THEN** that plan fails, and its message names `lab`

## REMOVED Requirements

### Requirement: Stage 1 makes a folder for each unit
**Reason**: Stage 0 makes the unit folders (tackler#175, FAST's `0-org-setup`).
**Migration**: "Stage 0 makes a folder for each unit"; the live folders are imported into stage 0 and forgotten by stage 1.
