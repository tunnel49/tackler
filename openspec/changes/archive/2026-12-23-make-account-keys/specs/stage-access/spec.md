## ADDED Requirements

### Requirement: The account of 3-weave adds keys to the units' secrets and reads none
`iac-weave-rw` SHALL be able to add a version to the secrets in the projects under the folder `units`, and SHALL get no role that reads a value, there or elsewhere.

#### Scenario: The account of 3-weave may add secret versions and read none
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** the only grant to `iac-weave-rw` on a folder, project, secret or the organization is `roles/secretmanager.secretVersionAdder` on the folder `units`
