## MODIFIED Requirements

### Requirement: Apply finds the stage's key on the key ring by its label
The command SHALL list the keys of `KEYRING` with the job's own sign-in, before it obtains the
stage's read-write access, and use the one key labelled `tackler-role=state-<stage>`; for stage
`0-org-setup` OpenTofu SHALL get `state_keys` and `app_keys` as `stage-plan` gives them. A
missing or doubled key, or a listing that fails, SHALL stop it before the read-write access.

#### Scenario: Apply finds the key by its label
- **WHEN** a valid apply is made in which the key labelled `tackler-role=state-2-project-factory` is named `t49-k3y1rs`
- **THEN** the stage was applied and every `tofu` call's encryption uses `projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/t49-k3y1rs`
- **AND** the key ring was listed without acting as any other account, before the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` was obtained

#### Scenario: Apply's key is missing or the ring can't be listed
- **WHEN** a valid apply is made but the key ring holds no key labelled `tackler-role=state-2-project-factory`, and again but listing the keys of the key ring fails
- **THEN** it stops with a message that contains `tackler-role=state-2-project-factory` (the first time) or `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring` (the second)
- **AND** the read-write access is not obtained, the state is not read, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Stage 0's Apply gets the names of its keys
- **WHEN** `stage apply 0-org-setup` is made as a valid apply but for stage `0-org-setup`, with `PLANNED_GENERATION=1700000000000001` and that state generation
- **THEN** the stage is applied, and every `tofu` call that plans gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-workloads" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`

### Requirement: Apply gives the stage the settings Plan gives it
Every `tofu` call of `stage apply` that plans SHALL get the settings the stage declares, as
`stage-plan` gives them ("A stage gets the settings it declares"), from the same settings. When
the setting of a declared input is missing or empty, the command SHALL stop before calling
anything, naming every such setting. A caller's own value for any of these inputs SHALL NOT reach
OpenTofu.

#### Scenario: Stage 0's Apply gets its settings
- **WHEN** `stage apply 0-org-setup` is made as a valid apply but for stage `0-org-setup`, with `PLANNED_GENERATION=1700000000000001` and that state generation, `tofu/0-org-setup/` declaring the nine inputs of `stage-plan`'s table other than `owner`, and the settings `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321`, `GITHUB_REPOSITORY_OWNER_ID=12345678` and `TF_VAR_org_id=999`
- **THEN** the stage is applied, and every `tofu` call that plans gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`
- **AND** `999` reaches no `tofu` call

#### Scenario: Apply's declared setting is missing
- **WHEN** a valid apply is made in which `tofu/2-project-factory/` declares `billing_account` and `BILLING_ACCOUNT` is unset
- **THEN** it stops with a message that names `BILLING_ACCOUNT`
- **AND** it calls neither `gcloud` nor `tofu`, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Apply passes only the declared settings
- **WHEN** a valid apply is made in which `tofu/2-project-factory/` declares no input of `stage-plan`'s table, with `ORG_ID=111122223333` set
- **THEN** the stage is applied and no `tofu` call gets any input of the table

### Requirement: Stage 0's Apply starts a later stage's missing state
After stage `0-org-setup` is applied, Apply SHALL start the empty state of each later stage
whose directory exists and that has no state: as that stage's read-write account, encrypted
with that stage's key (found on the key ring by its label), holding no resource. A state that
exists SHALL be left alone. The run page SHALL name each state started. Apply of any other stage SHALL start no
state.

#### Scenario: A later stage's missing state is started
- **WHEN** `stage apply 0-org-setup` applies stage 0 and stage `2-workloads` has no state
- **THEN** the command exits 0, and OpenTofu, as `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` with `key-2`, starts a state at the prefix `2-workloads` of `example-state` from a configuration with no resource
- **AND** the run page says the empty state of stage `2-workloads` was started

#### Scenario: An existing state is left alone
- **WHEN** `stage apply 0-org-setup` applies stage 0 and every later stage has its state
- **THEN** the command exits 0, no state is started, and OpenTofu runs nowhere but in `tofu/0-org-setup/`

#### Scenario: Only stage 0's Apply starts a state
- **WHEN** a valid apply is made and stage `2-workloads` has no state
- **THEN** the command exits 0, and no state is started

### Requirement: A failed start is tried again, then stops the run
An attempt to start a state that fails SHALL be tried again after a wait, a few times; a start
that still fails SHALL stop the run with the upstream message, saying that stage 0 was applied.

#### Scenario: A failed start is tried again
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-workloads` has no state, and its first attempt fails because `tackler-workloads-rw` can't be acted as yet
- **THEN** the command exits 0 and the state of `2-workloads` is started by a later attempt

#### Scenario: A start that keeps failing stops the run
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-workloads` has no state, and every attempt to start it fails with `Error: Failed to get existing workspaces: googleapi: Error 403: denied`
- **THEN** the command exits 1, with a message that says stage 0 was applied, names stage `2-workloads` and contains `Error 403: denied`

### Requirement: A later stage's state is looked for and started at its own place
Stage 0's Apply SHALL look for a later stage's state, and start a missing one, at the place the
stage names (spec `state-move`), as that stage's read-write account, not with stage 0's access.
A state still at the place the stage moves from SHALL count as its state.

#### Scenario: A later stage's missing state is started at its own place
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-project-factory`'s `state-place.json` names the bucket labelled `iac-stage-state`, prefix `2-project-factory` and accounts `iac-pf`, with no `from`, and it has no state there
- **THEN** the command exits 0, whether the state exists is read as `iac-pf-rw@example-seed.iam.gserviceaccount.com`, and OpenTofu, as that account, starts a state at the prefix `2-project-factory` of that bucket

#### Scenario: A state still at the place it moves from is left alone
- **WHEN** `stage apply 0-org-setup` applies stage 0, and stage `2-project-factory` has no state at the place its `state-place.json` names but has one at its `from` place
- **THEN** the command exits 0 and no state is started

#### Scenario: Stage 0 at its own place finds the later stages' states
- **WHEN** `stage apply 0-org-setup` applies stage 0 whose `state-place.json` names the bucket labelled `iac-org-state` and accounts `iac-org`, and every later stage has its state
- **THEN** the command exits 0, no later stage's state is read as `iac-org-rw`, and no state is started

## ADDED Requirements

### Requirement: Apply finds stage 0's key under its former label until it is relabelled
For stage `0-org-setup`, Apply SHALL find the state key as `stage-plan` does, under its former
label `tackler-role=state-0-bootstrap` when no key carries `tackler-role=state-0-org-setup`.

#### Scenario: Apply finds stage 0's key under its former label
- **WHEN** `stage apply 0-org-setup` is made as a valid apply for stage `0-org-setup` and the key ring holds `key-0` labelled `tackler-role=state-0-bootstrap` and no key labelled `tackler-role=state-0-org-setup`
- **THEN** the stage is applied and every `tofu` call that plans uses `key-0` for its encryption
