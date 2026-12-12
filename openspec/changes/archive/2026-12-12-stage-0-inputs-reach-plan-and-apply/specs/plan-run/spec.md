## ADDED Requirements

### Requirement: Each stage reached gets the settings it declares
The run SHALL give each stage it reaches the settings that stage declares, as `stage-plan` gives
them ("A stage gets the settings it declares"), and SHALL tell what a stage declares only on
reaching it. A missing setting that a reached stage declares SHALL stop the run as a stage that
can't be planned does.

#### Scenario: Each stage gets its own settings
- **WHEN** a valid run is made with `ORG_ID=111122223333` and `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` set, `tofu/0-bootstrap/` declares `org_id`, `tofu/1-resman/` declares `billing_account`, and stage `1-resman` has changes
- **THEN** stage `0-bootstrap` is planned with `org_id` = `111122223333` and no `billing_account`, and stage `1-resman` with `billing_account` = `0A0A0A-1B1B1B-2C2C2C` and no `org_id`

#### Scenario: A later stage's missing setting stops the run only when it is reached
- **WHEN** a valid run is made with `ORG_ID` unset, `tofu/2-workloads/` declares `org_id` and no other stage declares it, and `sealed-plan/plan-meta.json` exists before the run; once with no stage having changes, and once with stage `1-resman` having changes
- **THEN** the first time it stops with a message that names `ORG_ID`, after stages `0-bootstrap` and `1-resman` were planned, with stage `2-workloads` not planned and no `sealed-plan/` afterwards
- **AND** the second time the command exits 0 and `GITHUB_OUTPUT` holds `stage=1-resman`

### Requirement: The Plan workflow passes the bootstrap's settings
`.github/workflows/plan.yaml` SHALL give `stage plan-run` every setting of `stage-plan`'s table
from the repository variable the bootstrap program prints for it, except the repository's and its
owner's IDs, which the runner itself sets.

#### Scenario: The workflow passes the settings the bootstrap printed
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the step that runs `stage plan-run` sets `SEED_PROJECT` from `vars.GCP_SEED_PROJECT`, `SEED_PROJECT_NUMBER` from `vars.GCP_SEED_PROJECT_NUMBER`, `STATE_BUCKET` from `vars.GCP_STATE_BUCKET`, `KEYRING` from `vars.GCP_KMS_KEYRING`, `ORG_ID` from `vars.GCP_ORG_ID` and `BILLING_ACCOUNT` from `vars.GCP_BILLING_ACCOUNT`
- **AND** the file sets neither `GITHUB_REPOSITORY_ID` nor `GITHUB_REPOSITORY_OWNER_ID`
