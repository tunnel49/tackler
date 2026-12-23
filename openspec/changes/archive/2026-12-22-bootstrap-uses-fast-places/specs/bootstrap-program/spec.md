## MODIFIED Requirements

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, the plan of the whole of
stage 0, the place (a bucket not made yet by its label) and key the state will move to, the stages whose state a run would
start, and the repository variables. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints the plan of the whole of stage 0, limited to no address, the place `0-org-setup/` in the bucket labelled `tackler-role=iac-org-state` and the key labelled `tackler-role=state-0-org-setup` the state will move to, and the repository variables
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `2-project-factory/` in the bucket labelled `tackler-role=iac-stage-state` and `gs://<bucket>/2-workloads/`, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `2-project-factory` or `2-workloads`, and names no state of `1-resman`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it prints that a run would start the state of `2-workloads` only, and starts none

### Requirement: The state moves into the bucket under stage 0's key
After the apply, the new-organization run SHALL move stage 0's state to the
place stage 0 names (`tofu/0-org-setup/state-place.json`: `0-org-setup/` in the bucket labelled
`tackler-role=iac-org-state`), where Plan looks for it, encrypted with the key labelled `tackler-role=state-0-org-setup`, read it back with
that key alone, and only then remove the local state and passphrase. A failed step SHALL keep both.

#### Scenario: The state ends in the bucket, readable with the stage's key alone
- **WHEN** the new-organization run applies stage 0 on a new organization
- **THEN** it moves the state into `0-org-setup/` in the bucket labelled `tackler-role=iac-org-state` with the state key as the encryption and the passphrase only to read the local state
- **AND** it then reads that state at that same place with the state key alone, and afterwards the local state and passphrase are gone

#### Scenario: A failed move keeps the local state
- **WHEN** moving the state into the bucket fails during the new-organization run
- **THEN** it exits non-zero naming the step, and the local state and passphrase are kept

#### Scenario: A state that can't be read back keeps the local state
- **WHEN** reading the moved state with the state key alone fails during the new-organization run
- **THEN** it exits non-zero naming the step, and the local state and passphrase are kept

#### Scenario: The state's bucket can't be found
- **WHEN** the new-organization run has applied stage 0 and no bucket of the seed project, or more than one, is labelled `tackler-role=iac-org-state`
- **THEN** it exits non-zero saying how many buckets carry the label, moves no state, and keeps the local state and passphrase

### Requirement: The new-organization run starts the other stages' states
Before it says the organization is set up, the new-organization run SHALL make sure stages
`2-project-factory` and `2-workloads` each have a state at the place the stage names
(`tofu/<stage>/state-place.json`; without one, `<stage>/` in the state bucket), encrypted with the key labelled `tackler-role=state-<stage>` and readable with that key alone, as
Plan reads it. It SHALL create a missing one as an empty state, without that stage's code.

#### Scenario: A new organization's run starts both states
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization, from a clone whose `tofu/2-project-factory/` holds only its state place and with no `tofu/2-workloads/`
- **THEN** afterwards `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` and `gs://<bucket>/2-workloads/default.tfstate` exist and hold no resource
- **AND** it starts no state of `1-resman`, which folded into stage 0
- **AND** each was written by OpenTofu with the encryption Plan gives that stage: the key labelled `tackler-role=state-<stage>` of its own stage, enforced, with no other method and no fallback
- **AND** each was then read back with that encryption alone, before the run said the organization is set up

#### Scenario: Each state uses its own stage's key only
- **WHEN** the new-organization run starts the states of `2-project-factory` and `2-workloads`
- **THEN** no OpenTofu call that writes or reads one of them is given the key of stage `0-org-setup` or of another stage, or the local state's passphrase

### Requirement: A stage's state is never touched once it exists
The new-organization run SHALL create a stage's state only when its object is missing from its
place. It SHALL neither write, replace nor delete a state that exists, on a first run, a
picked-up run or a run after it finished.

#### Scenario: A state already there is left as it is
- **WHEN** the new-organization run is picked up where `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it starts the state of `2-workloads` only
- **AND** it makes no OpenTofu call with the backend of `2-project-factory` and no call that writes, replaces or deletes that object

#### Scenario: A finished run starts no state
- **WHEN** the new-organization run runs again, with `PLAN=1` or without, after a run that finished
- **THEN** it makes no `tofu` call and does not look for or write any stage's state

### Requirement: A stage's state that can't be started stops the run
When it can't tell whether a stage's state exists, or creating or reading back a stage's state
fails, the new-organization run SHALL exit non-zero naming the stage and the step, SHALL not say
the organization is set up, and a later run SHALL pick up from there.

#### Scenario: A failed creation is picked up
- **WHEN** creating the state of `2-workloads` fails during the new-organization run, and the run is then made again
- **THEN** the first run exits non-zero naming `2-workloads` and does not say the organization is set up
- **AND** the second run starts the state of `2-workloads`, leaves the state of `2-project-factory` as it is and says the organization is set up

#### Scenario: A state that can't be looked up is not created
- **WHEN** looking up `2-project-factory/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` fails with an error other than "not found" during the new-organization run
- **THEN** it exits non-zero naming `2-project-factory` and the cause, and makes no OpenTofu call with the backend of `2-project-factory`
