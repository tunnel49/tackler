# unit-folders Specification

## Purpose

Stage 0: one folder for each unit inside the folder `units`, never deleted by a plan. (Stage
`1-resman` held them before it folded into stage 0, tackler#175.)

"The test inputs" are stage 0's test inputs. "Units `weave` and `lab`" is a units configuration
naming those two units.

## Requirements

### Requirement: A plan never deletes a unit folder
A plan of stage 0 that would destroy or replace a unit folder SHALL fail, naming the unit, so a
unit taken out of the configuration stays until a person removes its folder by hand.

#### Scenario: A unit taken out of the configuration
- **WHEN** stage 0 is applied with stand-in providers, its test inputs and units `weave` and `lab`, then planned again with unit `weave` only
- **THEN** that plan fails, and its message names `lab`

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
