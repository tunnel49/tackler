## MODIFIED Requirements

### Requirement: The Plan workflow passes the bootstrap's settings
`.github/workflows/plan.yaml` SHALL give `stage plan-run` every setting of `stage-plan`'s table
from the repository variable the bootstrap program prints for it, `ALERT_EMAIL` from the
repository variable a person sets for it, and nothing for the repository's and its owner's IDs
and the owner's login, which the runner itself sets.

#### Scenario: The workflow passes the settings the bootstrap printed
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the step that runs `stage plan-run` sets `SEED_PROJECT` from `vars.GCP_SEED_PROJECT`, `SEED_PROJECT_NUMBER` from `vars.GCP_SEED_PROJECT_NUMBER`, `STATE_BUCKET` from `vars.GCP_STATE_BUCKET`, `KEYRING` from `vars.GCP_KMS_KEYRING`, `ORG_ID` from `vars.GCP_ORG_ID`, `BILLING_ACCOUNT` from `vars.GCP_BILLING_ACCOUNT` and `ALERT_EMAIL` from `vars.GCP_ALERT_EMAIL`
- **AND** the file sets none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`
