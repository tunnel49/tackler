## ADDED Requirements

### Requirement: A row that isn't ready names the modules it blocks
Signed in, the row of an App of `APP_MANIFESTS` that isn't ready SHALL name the stage 2 modules
Plan leaves out for it: for the App whose `APP_KEYS` label is `app-readonly`, every module with a
credential (`labels`, `planning`, `repos`); for `app-<module>`, that module. A ready App's row and
the sign-in App's row SHALL name none.

#### Scenario: A module App that isn't ready blocks its module
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` names the module `labels` as blocked, and no other module

#### Scenario: The read-only App blocks every module
- **WHEN** a signed-in browser asks for `GET /`, `APP_MANIFESTS` also holding `{"name":"t49-tackler-plan"}` and `APP_KEYS` naming it with `app-readonly`, and GitHub answers 404 for `t49-tackler-plan`
- **THEN** the row of `t49-tackler-plan` names the modules `labels`, `planning` and `repos` as blocked

#### Scenario: A ready App blocks nothing
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-labels` is installed on all repositories with its manifest's permissions, its key imported
- **THEN** the row of `t49-tackler-labels` says it is ready and names no module as blocked
