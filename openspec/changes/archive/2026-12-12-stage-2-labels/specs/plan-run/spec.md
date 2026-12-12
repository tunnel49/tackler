## MODIFIED Requirements

### Requirement: The Plan workflow passes the bootstrap's settings
`.github/workflows/plan.yaml` SHALL give `stage plan-run` every setting of `stage-plan`'s table
from the repository variable the bootstrap program prints for it, except the repository's and its
owner's IDs and the owner's login, which the runner itself sets.

#### Scenario: The workflow passes the settings the bootstrap printed
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the step that runs `stage plan-run` sets `SEED_PROJECT` from `vars.GCP_SEED_PROJECT`, `SEED_PROJECT_NUMBER` from `vars.GCP_SEED_PROJECT_NUMBER`, `STATE_BUCKET` from `vars.GCP_STATE_BUCKET`, `KEYRING` from `vars.GCP_KMS_KEYRING`, `ORG_ID` from `vars.GCP_ORG_ID` and `BILLING_ACCOUNT` from `vars.GCP_BILLING_ACCOUNT`
- **AND** the file sets none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`

## ADDED Requirements

### Requirement: Plan installs Tackler's provider from the checked-out code
The Plan workflow SHALL build Tackler's GitHub provider from the checked-out commit before the
Google sign-in, and OpenTofu SHALL install it from that local build only, never from a registry
or a download, as a file the sealed plan carries to Apply, not a link to the build.

#### Scenario: The workflow builds the provider before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds Tackler's GitHub provider from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

#### Scenario: Stage 2 is initialised with the built provider and nothing fetched
- **WHEN** Tackler's provider is built as the Plan workflow builds it, and `tofu/2-workloads/` is then initialised with that build's settings and every network proxy pointing at a closed port
- **THEN** the initialisation succeeds, and the dependency lock names `tunnel49.local/tackler/github`
- **AND** `tofu/2-workloads/.terraform/` holds the provider as a regular file with the build's content, and no link to anything outside `tofu/2-workloads/`
