## RENAMED Requirements

- FROM: `### Requirement: The plan reads nothing but its own stage's state`
- TO: `### Requirement: The plan reads nothing but its own stage's state and the names of the keys`

## MODIFIED Requirements

### Requirement: The state and the saved plan are encrypted with the stage's key
Every `tofu` call SHALL get the environment variable `TF_ENCRYPTION` holding OpenTofu encryption
configuration that encrypts both the state and the plan with the `gcp_kms` key found on the key
ring for the stage, with `enforced = true` for both, and no unencrypted method or fallback.

#### Scenario: Encryption uses the stage's key and is enforced
- **WHEN** a valid run is made
- **THEN** every `tofu` call's `TF_ENCRYPTION` is exactly the configuration given in design.md (Decision "Encryption"), with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1"`
- **AND** it holds a `state` and a `plan` block, each with `enforced = true`, and no `unencrypted` method and no `fallback`

#### Scenario: A caller's encryption configuration is replaced
- **WHEN** a valid run is made with `TF_ENCRYPTION` set to a configuration with an `unencrypted` method
- **THEN** every `tofu` call sees the command's own `TF_ENCRYPTION`, not the caller's

#### Scenario: No key, no run
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-1-resman`
- **THEN** it stops (as in "The stage's key is missing or doubled") before OpenTofu is run, so no plan and no state is written

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend) and the list of the key ring's keys with
their labels. It SHALL NOT read a key's versions or material, any other object of the key ring,
the bucket's settings or another stage's state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/1-resman/default.tfstate`, and OpenTofu is run only in `tofu/1-resman/`, with its backend in bucket `example-state` under prefix `1-resman`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only state read is `gs://example-state/2-workloads/default.tfstate`, and nothing that is run names `1-resman`

## ADDED Requirements

### Requirement: The settings, the key ring among them, and the stage are checked before anything is called
Before calling any external command the command SHALL check its settings and the stage, and
SHALL stop naming every setting that is missing or malformed, or naming the unknown stage.
From this change on, a valid run has `KEYRING` (design.md, Decision 1) and no `STATE_KEY`.

#### Scenario: A setting is missing
- **WHEN** a valid run is made with one of `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY` unset or empty
- **THEN** it stops with a message that names that setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Several settings are missing
- **WHEN** a valid run is made with both `STATE_BUCKET` and `KEYRING` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The key ring is malformed
- **WHEN** a valid run is made with `KEYRING=example-ring` (not of the form `projects/<project>/locations/<location>/keyRings/<ring>`)
- **THEN** it stops with a message that names `KEYRING` and the expected form
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: The seed project or bucket is malformed
- **WHEN** a valid run is made with `SEED_PROJECT=Example Seed` or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Unknown stage
- **WHEN** the command is run as `stage plan 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage plan resman` (not of the form `<digits>-<name>`), with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: The stage's key is found on the key ring by its label
The command SHALL list the keys of `KEYRING` with the job's own Google Cloud sign-in, before it
obtains the stage's read-only access, and SHALL use as the stage's state key the one key
labelled `tackler-role=state-<stage>`. It SHALL read no state key setting.

#### Scenario: The key is found by its label, not its name
- **WHEN** a valid run is made in which the key labelled `tackler-role=state-1-resman` is named `t49-k3y1rs` and a key named `key-1` carries another label
- **THEN** every `tofu` call's encryption uses `projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/t49-k3y1rs`

#### Scenario: The keys are listed with the job's own sign-in, before the read-only access
- **WHEN** a valid run is made
- **THEN** the key ring is listed once, without acting as any other account, and before the read-only access of `tackler-resman-ro@example-seed.iam.gserviceaccount.com` is obtained

#### Scenario: The stage's key is missing or doubled
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-1-resman`, and again but it holds two, `key-1` and `key-1b`
- **THEN** it stops with a message that contains `tackler-role=state-1-resman` and `example-ring` (the first time) or `2 keys labelled tackler-role=state-1-resman`, `key-1` and `key-1b` (the second)
- **AND** the read-only access is not obtained, the state is not read, and it calls no `tofu`

#### Scenario: The key ring can't be listed
- **WHEN** a valid run is made but listing the keys of the key ring fails (for example access is denied)
- **THEN** it stops with a message that contains `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring`
- **AND** the read-only access is not obtained, the state is not read, and it calls no `tofu`

#### Scenario: Main's state key settings have no effect
- **WHEN** a valid run is made with `STATE_KEY=projects/x/locations/y/keyRings/z/cryptoKeys/other` and `STATE_KEY_1_RESMAN=projects/x/locations/y/keyRings/z/cryptoKeys/other` set
- **THEN** the external calls are exactly the same as in the run without them, and no `gcloud` or `tofu` call sees either setting

### Requirement: Stage 0 is given the names of its keys
When the stage is `0-bootstrap`, OpenTofu SHALL get stage 0's inputs `state_keys` and `app_keys`
from the key ring's listing: each stage's and each App's key name (the last part of its resource
name), found by its label. A key of either kind that is missing or doubled SHALL stop the
command. Other stages SHALL get neither input.

#### Scenario: Stage 0 gets its key names from the ring
- **WHEN** `stage plan 0-bootstrap` is run with valid settings and `tofu/0-bootstrap/` exists
- **THEN** OpenTofu gets `state_keys` = `{"0-bootstrap" = "key-0", "1-resman" = "key-1", "2-workloads" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`, and its encryption uses `…/cryptoKeys/key-0`

#### Scenario: A key stage 0 names is missing
- **WHEN** `stage plan 0-bootstrap` is run with valid settings but the key ring holds no key labelled `tackler-role=app-planning`, and again none labelled `tackler-role=state-2-workloads`
- **THEN** it stops with a message that contains `tackler-role=app-planning` (the first time) or `tackler-role=state-2-workloads` (the second)
- **AND** the read-only access of `tackler-bootstrap-ro@example-seed.iam.gserviceaccount.com` is not obtained and it calls no `tofu`

#### Scenario: A caller's key inputs are replaced
- **WHEN** `stage plan 0-bootstrap` is run with valid settings and `TF_VAR_state_keys` and `TF_VAR_app_keys` set to other maps in its environment
- **THEN** OpenTofu gets the inputs found on the ring, not the caller's

#### Scenario: Other stages need and get no other key
- **WHEN** a valid run is made in which the key ring holds only `key-1`, labelled `tackler-role=state-1-resman`, and `TF_VAR_state_keys` and `TF_VAR_app_keys` are set in its environment
- **THEN** the command exits 0, and OpenTofu gets neither input

## REMOVED Requirements

### Requirement: Settings and the stage are checked before anything is called
**Reason**: The state key setting `STATE_KEY` goes: the stage's key is found on the key ring by its label (owner's review, "Plan finds key names by label").
**Migration**: Set `KEYRING` (`projects/<project>/locations/<location>/keyRings/<ring>`) instead of `STATE_KEY`; see "The settings, the key ring among them, and the stage are checked before anything is called".
