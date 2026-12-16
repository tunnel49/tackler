# unit-folders Specification

## Purpose

Stage `1-resman`: one folder for each unit inside the folder `units`, what stage 2's identities
may do there, and the unit folders' IDs handed on to stage 2, without ever deleting a unit folder.

In the scenarios, "the test inputs" are seed project `example-seed` and state bucket
`example-state`, with a stand-in `outputs/0-bootstrap.json` handing on the `units` folder
`111111111111`; "units `weave` and `lab`" is a project-factory dataset
(`config/gcp/project-factory/`) whose folders are those two units.

## Requirements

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

### Requirement: Stage 2's read-write identity works inside each unit folder
On each unit folder, stage 1 SHALL grant `tackler-workloads-rw` the roles
`roles/resourcemanager.projectCreator`, `roles/resourcemanager.projectIamAdmin`,
`roles/serviceusage.serviceUsageAdmin` and `roles/resourcemanager.folderViewer`, one member at a
time, and SHALL grant nothing on any other object.

#### Scenario: The four roles on each unit folder
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** on each of the two folders `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` gets exactly those four roles

#### Scenario: Stage 1 grants nothing outside unit folders
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** every planned grant is on one of the two unit folders and names `tackler-workloads-rw`

### Requirement: No read-only identity gets anything from stage 1
Stage 1 SHALL grant no read-only identity anything; in particular `tackler-workloads-ro` SHALL
hold no role on any unit folder.

#### Scenario: Stage 2's read-only identity gets no role on a unit folder
- **WHEN** stage 1 is planned with the test inputs and units `weave` and `lab`
- **THEN** no planned grant names `tackler-workloads-ro`, `tackler-resman-ro` or `tackler-bootstrap-ro`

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
