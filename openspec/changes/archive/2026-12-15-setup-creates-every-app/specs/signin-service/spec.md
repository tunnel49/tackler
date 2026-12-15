## ADDED Requirements

### Requirement: The service is given every other App's manifest
The service SHALL be given the setting `APP_MANIFESTS`: a JSON array holding the manifest of
every `config/github/apps/<role>.json` but `signin.json`, in the order of their file names.

#### Scenario: The service is given the other Apps' manifests
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service's container is given the setting `APP_MANIFESTS`, whose value is a JSON array equal to the manifests `labels.json`, `planning.json`, `readonly.json` and `repos.json` of `config/github/apps/`, in that order
