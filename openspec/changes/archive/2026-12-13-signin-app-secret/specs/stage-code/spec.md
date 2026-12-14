## ADDED Requirements

### Requirement: Stage 0 makes the sign-in App's secret, never a version
Stage 0 SHALL make the Secret Manager secret `github-app-signin` in the seed project, kept in the stage's location, and SHALL declare no secret version of any secret, so that no secret's value is ever in its plan or state.

#### Scenario: The sign-in secret is planned without a value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a secret `github-app-signin` is planned in the seed project the inputs name, replicated only in the location the inputs name
- **AND** no secret version is planned

#### Scenario: Stage code declares no secret version
- **WHEN** the code of stage 0 is read
- **THEN** it declares no Secret Manager secret version resource and no input that holds a secret's value
