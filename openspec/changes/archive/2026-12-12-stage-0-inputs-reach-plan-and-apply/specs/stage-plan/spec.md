## ADDED Requirements

### Requirement: A stage gets the settings it declares
For each input of this table that the stage's code declares, OpenTofu SHALL get the value of the
setting beside it:

| Input | Setting |
|---|---|
| `seed_project` | `SEED_PROJECT` |
| `seed_project_number` | `SEED_PROJECT_NUMBER` |
| `state_bucket` | `STATE_BUCKET` |
| `kms_key_ring` | `KEYRING` |
| `org_id` | `ORG_ID` |
| `billing_account` | `BILLING_ACCOUNT` |
| `repo_id` | `GITHUB_REPOSITORY_ID` |
| `owner_id` | `GITHUB_REPOSITORY_OWNER_ID` |

#### Scenario: Stage 0 gets its settings
- **WHEN** `stage plan 0-bootstrap` is run with "the stage 0 settings": a valid run's plus `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `GITHUB_REPOSITORY_ID=987654321` and `GITHUB_REPOSITORY_OWNER_ID=12345678`, with `tofu/0-bootstrap/` declaring the table's eight inputs
- **THEN** the command exits 0, and OpenTofu gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `repo_id` = `987654321` and `owner_id` = `12345678`, besides `state_keys` and `app_keys`

### Requirement: A stage gets no setting it doesn't declare
OpenTofu SHALL get no input of the table in "A stage gets the settings it declares" that the
stage's code doesn't declare. The command SHALL tell what the stage declares from its code alone.

#### Scenario: A stage gets only the settings it declares
- **WHEN** a valid run is made with the stage 0 settings and `tofu/1-resman/` declares only `billing_account` and `state_bucket`, and again with `tofu/1-resman/` declaring none of the table's inputs
- **THEN** OpenTofu gets `billing_account` = `0A0A0A-1B1B1B-2C2C2C` and `state_bucket` = `example-state` and no other input of the table (the first time), and no input of the table (the second)

### Requirement: A missing setting the stage declares stops the plan
When the setting of an input the stage declares is missing or empty, the command SHALL stop before
calling anything, naming every such setting. A setting whose input the stage doesn't declare is
not needed.

#### Scenario: A declared setting is missing
- **WHEN** `stage plan 0-bootstrap` is run with the stage 0 settings (Scenario "Stage 0 gets its settings") but `ORG_ID` and `GITHUB_REPOSITORY_OWNER_ID` unset, and again with `BILLING_ACCOUNT` empty
- **THEN** it stops with one message that names both `ORG_ID` and `GITHUB_REPOSITORY_OWNER_ID` (the first time) or `BILLING_ACCOUNT` (the second)
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A setting the stage doesn't declare may be missing
- **WHEN** a valid run is made in which `tofu/1-resman/` declares only `billing_account`, with `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` and none of `SEED_PROJECT_NUMBER`, `ORG_ID`, `GITHUB_REPOSITORY_ID` and `GITHUB_REPOSITORY_OWNER_ID` set
- **THEN** the command exits 0 and the stage is planned

### Requirement: A caller can't set the settings' inputs
A caller's own value for any input of the table in "A stage gets the settings it declares" SHALL
NOT reach OpenTofu, whether or not the stage declares that input.

#### Scenario: A caller's values for the inputs are replaced
- **WHEN** `stage plan 0-bootstrap` is run with the stage 0 settings and `TF_VAR_seed_project=other-seed`, `TF_VAR_org_id=999` and `TF_VAR_billing_account=FFFFFF-FFFFFF-FFFFFF` in its environment, and again a valid run is made with the same three in its environment and `tofu/1-resman/` declaring none of the table's inputs
- **THEN** OpenTofu gets `seed_project` = `example-seed`, `org_id` = `111122223333` and `billing_account` = `0A0A0A-1B1B1B-2C2C2C` (the first time), and none of `other-seed`, `999` and `FFFFFF-FFFFFF-FFFFFF` reaches OpenTofu either time
