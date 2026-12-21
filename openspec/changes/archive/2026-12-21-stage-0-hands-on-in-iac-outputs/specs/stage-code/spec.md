## ADDED Requirements

### Requirement: Stage 0 hands on the same values in iac-outputs
When applied, stage 0 SHALL also write the values it hands on to FAST's bucket `iac-outputs`, as
the JSON object `tfvars/0-org-setup.auto.tfvars.json`, with the same content as
`outputs/0-bootstrap.json`. It SHALL write nothing else to `iac-outputs`.

#### Scenario: The handed-on values are written to iac-outputs
- **WHEN** stage 0 is planned with the test inputs, the repository's `config/gcp/project-factory/`, a stand-in `units` folder whose ID is `111111111111` and a stand-in unit folder `weave` whose ID is `222222222222`
- **THEN** one object `tfvars/0-org-setup.auto.tfvars.json` is planned in the bucket `iac-outputs`, with content type `application/json`
- **AND** its content is exactly `{"units":{"weave":"222222222222"},"units_folder":"111111111111"}`

#### Scenario: Stage 0 writes nothing else to iac-outputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no other planned object is in the bucket `iac-outputs`
