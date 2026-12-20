## RENAMED Requirements

- FROM: `### Requirement: Stage 0 hands on the `units` folder's ID`
- TO: `### Requirement: Stage 0 hands on the `units` folder's and the unit folders' IDs`

## MODIFIED Requirements

### Requirement: Stage 0 hands on the `units` folder's and the unit folders' IDs
When applied, stage 0 SHALL write the ID of the folder `units` it makes and the IDs of the unit
folders it makes to the state bucket its inputs name, as the JSON object
`outputs/0-bootstrap.json`: the `units` folder's numeric ID under `units_folder`, each unit
folder's numeric ID under `units` by the unit's name. It SHALL hand on nothing else and nothing
secret.

#### Scenario: The units folder's ID is handed on
- **WHEN** stage 0 is planned with the test inputs and a stand-in `units` folder whose ID is `111111111111`
- **THEN** one object `outputs/0-bootstrap.json` is planned in the state bucket the inputs name, with content type `application/json`
- **AND** its content is a JSON object whose `units_folder` is `"111111111111"`

#### Scenario: The unit folders' IDs are handed on with it
- **WHEN** stage 0 is planned with the test inputs, the repository's `config/gcp/project-factory/`, a stand-in `units` folder whose ID is `111111111111` and a stand-in unit folder `weave` whose ID is `222222222222`
- **THEN** the content of `outputs/0-bootstrap.json` is exactly `{"units":{"weave":"222222222222"},"units_folder":"111111111111"}`

#### Scenario: Stage 0 hands on nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no other planned object in the state bucket is under `outputs/`
