## MODIFIED Requirements

### Requirement: The state and plans are encrypted with the stage's key
Every `tofu` call SHALL get the encryption configuration `stage-plan` gives, with the stage's own
key found on the key ring by its label `tackler-role=state-<stage>`, replacing any the caller
set.

#### Scenario: Apply's encryption uses the stage's key
- **WHEN** a valid apply is made with `TF_ENCRYPTION` set to a configuration with an `unencrypted` method
- **THEN** every `tofu` call's `TF_ENCRYPTION` is exactly the configuration `stage-plan`'s design gives (Decision "Encryption"), with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1"`

### Requirement: Stage 2's settings are checked before anything is called
For stage `2-workloads` the command SHALL also check, before any external call and in the same
message as the other settings, `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER`, and each App's
manifest and client ID in `config/github/apps/`. Other stages SHALL need none of them.

#### Scenario: Stage 2's settings are missing or malformed
- **WHEN** a valid stage 2 apply is made with `KEYRING` and `GITHUB_REPOSITORY_OWNER` unset, and again with `GITHUB_API_URL=example-api`
- **THEN** it stops with one message that names both settings (the first time) or `GITHUB_API_URL` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: An App's manifest or client ID is missing
- **WHEN** a valid stage 2 apply is made without `config/github/apps/labels.client-id`, and again with `config/github/apps/readonly.json` holding something that is not a manifest
- **THEN** it stops with a message that names `config/github/apps/labels.client-id` (the first time) or `config/github/apps/readonly.json` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: Other stages need no GitHub settings
- **WHEN** a valid apply is made with `GITHUB_API_URL` and `GITHUB_REPOSITORY_OWNER` unset and no `config/github/apps/`
- **THEN** the command exits 0 and the stage was applied

## ADDED Requirements

### Requirement: Settings, the key ring among them, and the approved plan are checked before anything is called
Before calling any external command the command SHALL check `SEED_PROJECT`, `STATE_BUCKET`,
`KEYRING`, `PLANNED_GENERATION` and `GITHUB_STEP_SUMMARY`, the stage, and that the stage holds a
saved plan, and SHALL stop naming every problem it finds. It SHALL read no state key setting.
A valid apply has `KEYRING` and no `STATE_KEY_<N>_<NAME>` (design.md, Decision 1).

#### Scenario: Apply settings are missing
- **WHEN** a valid apply is made with both `KEYRING` and `PLANNED_GENERATION` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: An apply setting is malformed
- **WHEN** a valid apply is made with `PLANNED_GENERATION=latest`, or with `KEYRING=example-ring`, or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Main's state key settings have no effect on Apply
- **WHEN** a valid apply is made with `STATE_KEY_0_BOOTSTRAP`, `STATE_KEY_1_RESMAN` and `STATE_KEY_2_WORKLOADS` set to `projects/x/locations/y/keyRings/z/cryptoKeys/other`
- **THEN** the command exits 0 and the stage was applied, with the same external calls as without them
- **AND** no `gcloud` or `tofu` call sees any of them

#### Scenario: Unknown stage to apply
- **WHEN** the command is run as `stage apply 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage apply resman`, with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: No approved plan in the stage
- **WHEN** a valid apply is made but `tofu/1-resman/plan.tfplan` does not exist
- **THEN** it stops with a message that contains `no approved plan for stage 1-resman` and `plan-id open`
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Apply finds the stage's key on the key ring by its label
The command SHALL list the keys of `KEYRING` with the job's own sign-in, before it obtains the
stage's read-write access, and use the one key labelled `tackler-role=state-<stage>`; for stage
`0-bootstrap` OpenTofu SHALL get `state_keys` and `app_keys` as `stage-plan` gives them. A
missing or doubled key, or a listing that fails, SHALL stop it before the read-write access.

#### Scenario: Apply finds the key by its label
- **WHEN** a valid apply is made in which the key labelled `tackler-role=state-1-resman` is named `t49-k3y1rs`
- **THEN** the stage was applied and every `tofu` call's encryption uses `projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/t49-k3y1rs`
- **AND** the key ring was listed without acting as any other account, before the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com` was obtained

#### Scenario: Apply's key is missing or the ring can't be listed
- **WHEN** a valid apply is made but the key ring holds no key labelled `tackler-role=state-1-resman`, and again but listing the keys of the key ring fails
- **THEN** it stops with a message that contains `tackler-role=state-1-resman` (the first time) or `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring` (the second)
- **AND** the read-write access is not obtained, the state is not read, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Stage 0's Apply gets the names of its keys
- **WHEN** `stage apply 0-bootstrap` is made as a valid apply but for stage `0-bootstrap`, with `PLANNED_GENERATION=1700000000000001` and that state generation
- **THEN** the stage is applied, and every `tofu` call that plans gets `state_keys` = `{"0-bootstrap" = "key-0", "1-resman" = "key-1", "2-workloads" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`

### Requirement: The Apply workflow names the key ring, not the keys
`.github/workflows/apply.yaml` SHALL give `stage apply` the key ring from repository variable
`GCP_KMS_KEYRING` and SHALL read no state key variable.

#### Scenario: Apply's workflow passes the key ring only
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` sets `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** the file contains neither `STATE_KEY` nor `GCP_STATE_KEY`

## REMOVED Requirements

### Requirement: Settings and the approved plan are checked before anything is called
**Reason**: The state key setting `STATE_KEY_<N>_<NAME>` goes: Apply finds the stage's key on the key ring by its label.
**Migration**: Set `KEYRING` for every stage instead of the stage's `STATE_KEY_<N>_<NAME>`; see "Settings, the key ring among them, and the approved plan are checked before anything is called".
