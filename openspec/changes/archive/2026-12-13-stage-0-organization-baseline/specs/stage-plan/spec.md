## MODIFIED Requirements

### Requirement: A stage gets the settings it declares
For each input of this table the stage declares, OpenTofu SHALL get its setting's value:

| Input | Setting |
|---|---|
| `seed_project` | `SEED_PROJECT` |
| `seed_project_number` | `SEED_PROJECT_NUMBER` |
| `state_bucket` | `STATE_BUCKET` |
| `kms_key_ring` | `KEYRING` |
| `org_id` | `ORG_ID` |
| `billing_account` | `BILLING_ACCOUNT` |
| `alert_email` | `ALERT_EMAIL` |
| `repo_id` | `GITHUB_REPOSITORY_ID` |
| `owner_id` | `GITHUB_REPOSITORY_OWNER_ID` |
| `owner` | `GITHUB_REPOSITORY_OWNER` |

#### Scenario: Stage 0 gets its settings
- **WHEN** `stage plan 0-bootstrap` is run with "the stage 0 settings": a valid run's plus `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321` and `GITHUB_REPOSITORY_OWNER_ID=12345678`, with `tofu/0-bootstrap/` declaring every input of the table but `owner`
- **THEN** the command exits 0, and OpenTofu gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`, besides `state_keys` and `app_keys`

#### Scenario: Stage 2 gets the owner's login
- **WHEN** `stage plan 2-workloads` is run with valid settings and `GITHUB_REPOSITORY_OWNER=tunnel49`, with `tofu/2-workloads/` declaring `owner`, and again with `GITHUB_REPOSITORY_OWNER` unset
- **THEN** the first time the command exits 0 and OpenTofu gets `owner` = `tunnel49`
- **AND** the second time it stops with a message that names `GITHUB_REPOSITORY_OWNER`, and calls neither `gcloud` nor `tofu`

#### Scenario: Stage 0 stops without the alert address
- **WHEN** `stage plan 0-bootstrap` is run with the stage 0 settings but `ALERT_EMAIL` unset
- **THEN** it stops with a message that names `ALERT_EMAIL`, and calls neither `gcloud` nor `tofu`
