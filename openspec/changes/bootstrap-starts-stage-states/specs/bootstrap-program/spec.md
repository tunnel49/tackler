## ADDED Requirements

### Requirement: The new-organization run starts the other stages' states
Before it says the organization is set up, the new-organization run SHALL make sure stages
`1-resman` and `2-workloads` each have a state at `<stage>/default.tfstate` in the state bucket,
encrypted with the key labelled `tackler-role=state-<stage>` and readable with that key alone, as
Plan reads it. It SHALL create a missing one as an empty state, without that stage's code.

#### Scenario: A new organization's run starts both states
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization, from a clone with no `tofu/1-resman/` and no `tofu/2-workloads/`
- **THEN** afterwards `gs://<bucket>/1-resman/default.tfstate` and `gs://<bucket>/2-workloads/default.tfstate` exist and hold no resource
- **AND** each was written by OpenTofu with the encryption Plan gives that stage: the key labelled `tackler-role=state-1-resman` or `tackler-role=state-2-workloads`, enforced, with no other method and no fallback
- **AND** each was then read back with that encryption alone, before the run said the organization is set up

#### Scenario: Each state uses its own stage's key only
- **WHEN** the new-organization run starts the states of `1-resman` and `2-workloads`
- **THEN** no OpenTofu call that writes or reads one of them is given the key of stage `0-bootstrap` or of the other stage, or the local state's passphrase

### Requirement: A stage's state is never touched once it exists
The new-organization run SHALL create a stage's state only when its object is missing from the
bucket. It SHALL neither write, replace nor delete a state that exists, on a first run, a
picked-up run or a run after it finished.

#### Scenario: A state already there is left as it is
- **WHEN** the new-organization run is picked up where `gs://<bucket>/1-resman/default.tfstate` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it starts the state of `2-workloads` only
- **AND** it makes no OpenTofu call with the backend of `1-resman` and no call that writes, replaces or deletes that object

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
- **AND** the second run starts the state of `2-workloads`, leaves the state of `1-resman` as it is and says the organization is set up

#### Scenario: A state that can't be looked up is not created
- **WHEN** looking up `gs://<bucket>/1-resman/default.tfstate` fails with an error other than "not found" during the new-organization run
- **THEN** it exits non-zero naming `1-resman` and the cause, and makes no OpenTofu call with the backend of `1-resman`

## MODIFIED Requirements

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, stage 0's plan limited to the
bootstrap set, the bucket and key the state will move to, the stages whose state a run would
start, and the repository variables. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints stage 0's plan limited to the addresses in `bootstrap.targets`, the bucket `gs://<bucket>/0-bootstrap/` and the key labelled `tackler-role=state-0-bootstrap` the state will move to, and the repository variables
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `gs://<bucket>/1-resman/` and `gs://<bucket>/2-workloads/`, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `1-resman` or `2-workloads`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `gs://<bucket>/1-resman/default.tfstate` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it prints that a run would start the state of `2-workloads` only, and starts none

### Requirement: The bootstrap program changes one grant at a time
Each change the access sweep makes SHALL add or remove exactly one grant (one role, one
member, one condition on one object). The new-organization run SHALL make no changing `gcloud`
call of its own: only OpenTofu changes objects, through stage 0's code and the empty states it
starts for the other stages. Neither SHALL ever replace a whole access policy or a whole object.

#### Scenario: A run adds and removes single grants only
- **WHEN** the access sweep runs without `PLAN=1` against an organization set up from main
- **THEN** every changing call it makes adds or removes one grant, one call per change line it prints
- **AND** it makes no call that sets a whole access policy

#### Scenario: The new-organization run changes objects only through stage 0's code
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** every `gcloud` call it makes only reads, and it makes no call that sets a whole access policy
