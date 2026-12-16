## MODIFIED Requirements

### Requirement: Stage 1 makes a folder for each unit
A unit is a folder of the project-factory dataset: a directory `config/gcp/project-factory/folders/<unit>/`
holding a `.config.yaml`. For every unit, stage 1 SHALL make one folder directly inside the
folder `units`, with the unit's name as its display name, and no other folder.

#### Scenario: Each unit gets a folder inside units
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** exactly two folders are planned, with display names `weave` and `lab`, each with parent `folders/111111111111`

#### Scenario: Main's unit stays
- **WHEN** stage 1 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** a folder with display name `weave` is planned inside `folders/111111111111`

## ADDED Requirements

### Requirement: A unit folder's file names its own folder inside `units`
A unit's `.config.yaml` SHALL hold `name`, equal to the unit's directory name, and `parent`,
equal to `$folder_ids:units`, as FAST writes a folder inside another; a file whose `name` or
`parent` differs, or a `.config.yaml` deeper than `folders/<unit>/` (a folder inside a unit),
SHALL be refused, naming the file, and nothing SHALL be planned.

#### Scenario: A unit file with another name is refused
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`, but `folders/lab/.config.yaml` gives `name: Lab`
- **THEN** the plan fails with a message that names `folders/lab/.config.yaml`
- **AND** nothing is planned

#### Scenario: A unit file with another parent is refused
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`, but `folders/lab/.config.yaml` gives `parent: $folder_ids:weave`
- **THEN** the plan fails with a message that names `folders/lab/.config.yaml`
- **AND** nothing is planned

#### Scenario: A folder inside a unit is refused
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`, plus a file `folders/lab/dev/.config.yaml`
- **THEN** the plan fails with a message that names `folders/lab/dev/.config.yaml`
- **AND** nothing is planned
