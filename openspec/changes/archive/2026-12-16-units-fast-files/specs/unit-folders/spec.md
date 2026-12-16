## MODIFIED Requirements

### Requirement: Stage 1 makes a folder for each unit
For every unit named in `config/gcp/project-factory/`, stage 1 SHALL make one folder directly inside the
folder `units`, with the unit's name as its display name, and no other folder.

#### Scenario: Each unit gets a folder inside units
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** exactly two folders are planned, with display names `weave` and `lab`, each with parent `folders/111111111111`

#### Scenario: Main's unit stays
- **WHEN** stage 1 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** a folder with display name `weave` is planned inside `folders/111111111111`
