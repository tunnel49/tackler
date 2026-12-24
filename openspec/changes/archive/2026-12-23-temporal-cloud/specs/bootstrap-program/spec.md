## MODIFIED Requirements

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, the plan of the whole of
stage 0, the place (a bucket not made yet by its label) and key the state will move to, the stages whose state a run would
start, and the settings to commit. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints the plan of the whole of stage 0, limited to no address, the place `0-org-setup/` in the bucket labelled `tackler-role=iac-org-state` and the key labelled `tackler-role=state-0-org-setup` the state will move to, and the settings to commit
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `2-project-factory/` in the bucket labelled `tackler-role=iac-stage-state` and `2-github/` and `3-weave/` in the same bucket, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `2-project-factory`, `2-github` or `3-weave`, and names no state of `1-resman`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `2-project-factory/default.tfstate` and `3-weave/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exist and `2-github/default.tfstate` in it does not
- **THEN** it prints that a run would start the state of `2-github` only, and starts none

### Requirement: The new-organization run starts the other stages' states
Before it says the organization is set up, the new-organization run SHALL make sure stages
`2-project-factory`, `2-github` and `3-weave` each have a state at the place the stage names
(`tofu/<stage>/state-place.json`), encrypted with the key labelled `tackler-role=state-<stage>` and readable with that key alone, as
Plan reads it. It SHALL create a missing one as an empty state, without that stage's code. A stage that
names no place SHALL stop the run before it changes anything.

#### Scenario: A new organization's run starts every state
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization, from a clone whose `tofu/2-project-factory/`, `tofu/2-github/` and `tofu/3-weave/` hold only their state places
- **THEN** afterwards `2-project-factory/default.tfstate`, `2-github/default.tfstate` and `3-weave/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exist and hold no resource
- **AND** it starts no state of `1-resman`, which folded into stage 0
- **AND** each was written by OpenTofu with the encryption Plan gives that stage: the key labelled `tackler-role=state-<stage>` of its own stage, enforced, with no other method and no fallback
- **AND** each was then read back with that encryption alone, before the run said the organization is set up

#### Scenario: Each state uses its own stage's key only
- **WHEN** the new-organization run starts the states of `2-project-factory`, `2-github` and `3-weave`
- **THEN** no OpenTofu call that writes or reads one of them is given the key of stage `0-org-setup` or of another stage, or the local state's passphrase

#### Scenario: A stage that names no place stops the run before it changes anything
- **WHEN** the new-organization run runs from a clone with no `tofu/2-github/state-place.json`
- **THEN** it exits non-zero naming `tofu/2-github/state-place.json`, and makes no `gcloud` or `tofu` call

### Requirement: A stage's state is never touched once it exists
The new-organization run SHALL create a stage's state only when its object is missing from its
place. It SHALL neither write, replace nor delete a state that exists, on a first run, a
picked-up run or a run after it finished.

#### Scenario: A state already there is left as it is
- **WHEN** the new-organization run is picked up where `2-project-factory/default.tfstate` and `3-weave/default.tfstate` in the bucket labelled `tackler-role=iac-stage-state` exist and `2-github/default.tfstate` in it does not
- **THEN** it starts the state of `2-github` only
- **AND** it makes no OpenTofu call with the backend of `2-project-factory` and no call that writes, replaces or deletes that object

#### Scenario: A finished run starts no state
- **WHEN** the new-organization run runs again, with `PLAN=1` or without, after a run that finished
- **THEN** it makes no `tofu` call and does not look for or write any stage's state
