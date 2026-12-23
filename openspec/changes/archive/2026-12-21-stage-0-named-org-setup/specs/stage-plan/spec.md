## MODIFIED Requirements

### Requirement: Stage 0 is given the names of its keys
When the stage is `0-org-setup`, OpenTofu SHALL get stage 0's inputs `state_keys` and `app_keys`
from the key ring's listing: each stage's and each App's key name (the last part of its resource
name), found by its label. A later stage's missing state key SHALL be left out of `state_keys`
(stage 0 names it, spec `stage-code`); any other missing key, or a doubled key, SHALL stop the
command. Other stages SHALL get neither input.

#### Scenario: Stage 0 gets its key names from the ring
- **WHEN** `stage plan 0-org-setup` is run with valid settings and `tofu/0-org-setup/` exists
- **THEN** OpenTofu gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-workloads" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`, and its encryption uses `…/cryptoKeys/key-0`

#### Scenario: A key stage 0 names is missing
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds no key labelled `tackler-role=app-planning`, and again none labelled `tackler-role=state-0-org-setup`
- **THEN** it stops with a message that contains `tackler-role=app-planning` (the first time) or `tackler-role=state-0-org-setup` (the second)
- **AND** the read-only access of `tackler-org-setup-ro@example-seed.iam.gserviceaccount.com` is not obtained and it calls no `tofu`

#### Scenario: A later stage's missing key is left out
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds no key labelled `tackler-role=state-2-workloads`
- **THEN** the command exits 0, and OpenTofu gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf"}` and the four App keys

#### Scenario: A doubled key stops it
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds two keys labelled `tackler-role=state-2-workloads`, `key-2` and `key-2b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-2-workloads`, `key-2` and `key-2b`, and it calls no `tofu`

#### Scenario: A caller's key inputs are replaced
- **WHEN** `stage plan 0-org-setup` is run with valid settings and `TF_VAR_state_keys` and `TF_VAR_app_keys` set to other maps in its environment
- **THEN** OpenTofu gets the inputs found on the ring, not the caller's

#### Scenario: Other stages need and get no other key
- **WHEN** a valid run is made in which the key ring holds only `key-pf`, labelled `tackler-role=state-2-project-factory`, and `TF_VAR_state_keys` and `TF_VAR_app_keys` are set in its environment
- **THEN** the command exits 0, and OpenTofu gets neither input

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
- **WHEN** `stage plan 0-org-setup` is run with "the stage 0 settings": a valid run's plus `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321` and `GITHUB_REPOSITORY_OWNER_ID=12345678`, with `tofu/0-org-setup/` declaring every input of the table but `owner`
- **THEN** the command exits 0, and OpenTofu gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`, besides `state_keys` and `app_keys`

#### Scenario: Stage 2 gets the owner's login
- **WHEN** `stage plan 2-workloads` is run with valid settings and `GITHUB_REPOSITORY_OWNER=tunnel49`, with `tofu/2-workloads/` declaring `owner`, and again with `GITHUB_REPOSITORY_OWNER` unset
- **THEN** the first time the command exits 0 and OpenTofu gets `owner` = `tunnel49`
- **AND** the second time it stops with a message that names `GITHUB_REPOSITORY_OWNER`, and calls neither `gcloud` nor `tofu`

#### Scenario: Stage 0 stops without the alert address
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings but `ALERT_EMAIL` unset
- **THEN** it stops with a message that names `ALERT_EMAIL`, and calls neither `gcloud` nor `tofu`

### Requirement: A missing setting the stage declares stops the plan
When the setting of an input the stage declares is missing or empty, the command SHALL stop before
calling anything, naming every such setting. A setting whose input the stage doesn't declare is
not needed.

#### Scenario: A declared setting is missing
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings (Scenario "Stage 0 gets its settings") but `ORG_ID` and `GITHUB_REPOSITORY_OWNER_ID` unset, and again with `BILLING_ACCOUNT` empty
- **THEN** it stops with one message that names both `ORG_ID` and `GITHUB_REPOSITORY_OWNER_ID` (the first time) or `BILLING_ACCOUNT` (the second)
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A setting the stage doesn't declare may be missing
- **WHEN** a valid run is made in which `tofu/2-project-factory/` declares only `billing_account`, with `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` and none of `SEED_PROJECT_NUMBER`, `ORG_ID`, `GITHUB_REPOSITORY_ID` and `GITHUB_REPOSITORY_OWNER_ID` set
- **THEN** the command exits 0 and the stage is planned

### Requirement: A caller can't set the settings' inputs
A caller's own value for any input of the table in "A stage gets the settings it declares" SHALL
NOT reach OpenTofu, whether or not the stage declares that input.

#### Scenario: A caller's values for the inputs are replaced
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings and `TF_VAR_seed_project=other-seed`, `TF_VAR_org_id=999` and `TF_VAR_billing_account=FFFFFF-FFFFFF-FFFFFF` in its environment, and again a valid run is made with the same three in its environment and `tofu/2-project-factory/` declaring none of the table's inputs
- **THEN** OpenTofu gets `seed_project` = `example-seed`, `org_id` = `111122223333` and `billing_account` = `0A0A0A-1B1B1B-2C2C2C` (the first time), and none of `other-seed`, `999` and `FFFFFF-FFFFFF-FFFFFF` reaches OpenTofu either time

## ADDED Requirements

### Requirement: Stage 0's key is found under its former label until it is relabelled
For stage `0-org-setup`, when the key ring holds no key labelled
`tackler-role=state-0-org-setup`, the command SHALL use the one key labelled with stage 0's
former label `tackler-role=state-0-bootstrap`, as its state key and as `0-org-setup` in
`state_keys`. A key under each of the two labels SHALL stop it before the read-only access.

#### Scenario: Plan finds stage 0's key under its former label
- **WHEN** `stage plan 0-org-setup` is run with valid settings and the key ring holds `key-0` labelled `tackler-role=state-0-bootstrap` and no key labelled `tackler-role=state-0-org-setup`
- **THEN** the command exits 0, every `tofu` call's encryption uses `key-0`, and OpenTofu gets `state_keys` with `"0-org-setup" = "key-0"`

#### Scenario: Two keys under stage 0's labels stop the run
- **WHEN** `stage plan 0-org-setup` is run with valid settings and the key ring holds `key-0` labelled `tackler-role=state-0-org-setup` and `key-old` labelled `tackler-role=state-0-bootstrap`
- **THEN** it stops with a message that contains `tackler-role=state-0-org-setup` and `tackler-role=state-0-bootstrap`
- **AND** the read-only access is not obtained and it calls no `tofu`
