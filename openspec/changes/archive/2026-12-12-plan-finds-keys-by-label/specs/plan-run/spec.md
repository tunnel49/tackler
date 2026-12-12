## MODIFIED Requirements

### Requirement: The run's settings are checked before anything is called
Before using any stage the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`,
`GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, and the run's number `GITHUB_RUN_ID` and commit
`GITHUB_SHA`, and SHALL stop naming every one that is missing or malformed. A valid run has
`GITHUB_RUN_ID=555`, `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` and `KEYRING`, and no
`STATE_KEY_<N>_<NAME>` setting (design.md, Decision 1).

#### Scenario: Run settings are missing
- **WHEN** a valid run is made with both `SEED_PROJECT` and `GITHUB_OUTPUT` unset
- **THEN** it stops with one message that names both settings
- **AND** it uses no stage

#### Scenario: A run setting is malformed
- **WHEN** a valid run is made with `STATE_BUCKET=gs://example-state`, and again with `KEYRING=example-ring`
- **THEN** it stops with a message that names `STATE_BUCKET` (the first time) or `KEYRING` (the second)
- **AND** it uses no stage

#### Scenario: The key ring is missing
- **WHEN** a valid run is made with `KEYRING` unset
- **THEN** it stops with a message that names `KEYRING`
- **AND** it uses no stage and calls neither `gcloud` nor `tofu`

#### Scenario: The run's number or commit is missing or malformed
- **WHEN** a valid run is made with `GITHUB_RUN_ID` unset and `GITHUB_SHA=main`, or with `GITHUB_RUN_ID=12a` and `GITHUB_SHA` unset
- **THEN** it stops with one message that names both `GITHUB_RUN_ID` and `GITHUB_SHA`
- **AND** it uses no stage, even when no stage would have changes

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-bootstrap`, `1-resman`, `2-workloads`, each as
`stage plan <stage>` plans it, and SHALL use no stage after the first stage whose plan has
changes.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** stage `0-bootstrap` is planned, then stage `1-resman`
- **AND** stage `2-workloads` is not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-bootstrap`, `1-resman` and `2-workloads` are planned, in that order

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and no stage has changes
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, the one labelled `tackler-role=state-<n>-<name>` on the key ring (`…/key-<n>`), as `stage-plan` encrypts them, and with no other stage's key
- **AND** only stage `0-bootstrap` is given the inputs `state_keys` and `app_keys`, as `stage-plan` gives them

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `1-resman` has changes, and `tofu/0-bootstrap/plan.tfplan` and `tofu/2-workloads/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/1-resman/plan.tfplan` exists and neither `tofu/0-bootstrap/plan.tfplan` nor `tofu/2-workloads/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-workloads` has changes, and a GitHub App token (`ghs_example`), a Gandi token (`example-gandi`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-workloads` is planned with the placeholder `none` as every module's GitHub token and as the Gandi token
- **AND** none of `ghs_example`, `example-gandi` and `ghs_ambient` reaches OpenTofu

## ADDED Requirements

### Requirement: A later stage is not used before it is reached
A stage's directory, read-only access and state, and OpenTofu's use of its key, SHALL come only
when the run reaches that stage. Every key's name and label SHALL be on the key ring from the
start, as stage 0, planned first, is given every key's name.

#### Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
- **WHEN** a valid run is made with `tofu/1-resman/` and `tofu/2-workloads/` missing, and stage `0-bootstrap` has changes
- **THEN** the command exits 0 and only stage `0-bootstrap` is planned
- **AND** stages `1-resman` and `2-workloads` are not used: their read-only access is not obtained, their state is not read, OpenTofu is not run in their directories, and no `tofu` call's encryption uses `key-1` or `key-2`

#### Scenario: A key is missing from the ring
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-2-workloads`
- **THEN** it stops with a message that contains `tackler-role=state-2-workloads`
- **AND** no stage is planned: stage `0-bootstrap`'s read-only access is not obtained, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A key is doubled on the ring
- **WHEN** a valid run is made but the key ring holds two keys labelled `tackler-role=state-1-resman`, `key-1` and `key-1b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-1-resman`
- **AND** no stage is planned, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A reached stage's directory is missing
- **WHEN** a valid run is made with `tofu/2-workloads/` missing
- **THEN** it stops with a message `unknown stage 2-workloads`
- **AND** stages `0-bootstrap` and `1-resman` were planned, and stage `2-workloads`'s read-only access, key and state are not used

### Requirement: The Plan workflow names the key ring, not the keys
`.github/workflows/plan.yaml` SHALL give `stage plan-run` the key ring from repository variable
`GCP_KMS_KEYRING` and SHALL read no state key variable.

#### Scenario: The workflow passes the key ring only
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** the step that runs `stage plan-run` sets `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** the file contains neither `STATE_KEY` nor `GCP_STATE_KEY`

## REMOVED Requirements

### Requirement: A later stage needs nothing before it is reached
**Reason**: The state key settings `STATE_KEY_<N>_<NAME>` it checked go: every key is found on the key ring by its label, and stage 0, planned first, is given every key's name.
**Migration**: See "A later stage is not used before it is reached": directories, read-only access, states and encryption keys are still used only on reaching a stage.
