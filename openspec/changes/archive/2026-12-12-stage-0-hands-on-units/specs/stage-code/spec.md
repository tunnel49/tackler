## ADDED Requirements

### Requirement: Stage 0 hands on the `units` folder's ID
When applied, stage 0 SHALL write the ID of the folder `units` it makes to the state bucket its
inputs name, as the JSON object `outputs/0-bootstrap.json` with the folder's numeric ID under
`units_folder`, and SHALL hand on nothing else and nothing secret.

#### Scenario: The units folder's ID is handed on
- **WHEN** stage 0 is planned with the test inputs and a stand-in `units` folder whose ID is `111111111111`
- **THEN** one object `outputs/0-bootstrap.json` is planned in the state bucket the inputs name, with content type `application/json`
- **AND** its content is exactly `{"units_folder":"111111111111"}`

#### Scenario: Stage 0 hands on nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no other planned object in the state bucket is under `outputs/`
