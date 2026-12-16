## ADDED Requirements

### Requirement: The service is given the key ring, the App keys' labels and the import page
The service SHALL be given `KEYRING`, stage 2's input `kms_key_ring`; `APP_KEYS`, a JSON object
naming each App of `APP_MANIFESTS` with `app-<role>` for its `config/github/apps/<role>.json`;
and `APP_IMPORT_URL`, `https://github.com/<owner>/tackler/actions/workflows/app-import.yaml`.

#### Scenario: The service is given the key ring, the App keys' labels and the import page
- **WHEN** stage 2 is planned with the stage 2 test inputs and `kms_key_ring` = `projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa`
- **THEN** the service's container is given `KEYRING` = that key ring, `APP_IMPORT_URL` = `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`, and `APP_KEYS` whose value is a JSON object naming the App of each of `labels.json`, `planning.json`, `readonly.json` and `repos.json` with `app-labels`, `app-planning`, `app-readonly` and `app-repos`
