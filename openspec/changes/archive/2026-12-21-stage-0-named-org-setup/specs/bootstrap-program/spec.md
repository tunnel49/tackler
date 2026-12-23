## MODIFIED Requirements

### Requirement: The new-organization preview shows the run and changes nothing
With `PLAN=1`, the new-organization run SHALL print the names, the plan of the whole of
stage 0, the bucket and key the state will move to, the stages whose state a run would
start, and the repository variables. It SHALL apply nothing, move no state, start no stage's
state, make no changing `gcloud` call and leave no local state.

#### Scenario: The preview shows the plan and applies nothing
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints the plan of the whole of stage 0, limited to no address, the bucket `gs://<bucket>/0-bootstrap/` and the key labelled `tackler-role=state-0-org-setup` the state will move to, and the repository variables
- **AND** it exits 0, runs no `tofu apply` and no state migration, makes no `gcloud` call that changes anything, and leaves no local state

#### Scenario: The preview names the states a run would start
- **WHEN** the new-organization run starts with `PLAN=1` against a new organization
- **THEN** it prints that a run would start the states `gs://<bucket>/1-resman/` and `gs://<bucket>/2-workloads/`, each with the key labelled `tackler-role=state-<stage>` of its stage
- **AND** it makes no OpenTofu call with the backend of `1-resman` or `2-workloads`

#### Scenario: The preview of a picked-up run names only the missing states
- **WHEN** the new-organization run starts with `PLAN=1` where stage 0's state is in the bucket, `gs://<bucket>/1-resman/default.tfstate` exists and `gs://<bucket>/2-workloads/default.tfstate` does not
- **THEN** it prints that a run would start the state of `2-workloads` only, and starts none

### Requirement: The state moves into the bucket under stage 0's key
After the apply, the new-organization run SHALL move stage 0's state to `0-bootstrap/` in the
new bucket, encrypted with the key labelled `tackler-role=state-0-org-setup`, read it back with
that key alone, and only then remove the local state and passphrase. A failed step SHALL keep both.

#### Scenario: The state ends in the bucket, readable with the stage's key alone
- **WHEN** the new-organization run applies stage 0 on a new organization
- **THEN** it moves the state into `gs://<bucket>/0-bootstrap/` with the state key as the encryption and the passphrase only to read the local state
- **AND** it then reads that state with the state key alone, and afterwards the local state and passphrase are gone

#### Scenario: A failed move keeps the local state
- **WHEN** moving the state into the bucket fails during the new-organization run
- **THEN** it exits non-zero naming the step, and the local state and passphrase are kept

#### Scenario: A state that can't be read back keeps the local state
- **WHEN** reading the moved state with the state key alone fails during the new-organization run
- **THEN** it exits non-zero naming the step, and the local state and passphrase are kept

### Requirement: The new-organization run starts the other stages' states
Before it says the organization is set up, the new-organization run SHALL make sure stages
`1-resman`, `2-project-factory` and `2-workloads` each have a state at `<stage>/default.tfstate` in the state bucket,
encrypted with the key labelled `tackler-role=state-<stage>` and readable with that key alone, as
Plan reads it. It SHALL create a missing one as an empty state, without that stage's code.

#### Scenario: A new organization's run starts both states
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization, from a clone with no `tofu/1-resman/`, no `tofu/2-project-factory/` and no `tofu/2-workloads/`
- **THEN** afterwards `gs://<bucket>/1-resman/default.tfstate`, `gs://<bucket>/2-project-factory/default.tfstate` and `gs://<bucket>/2-workloads/default.tfstate` exist and hold no resource
- **AND** each was written by OpenTofu with the encryption Plan gives that stage: the key labelled `tackler-role=state-<stage>` of its own stage, enforced, with no other method and no fallback
- **AND** each was then read back with that encryption alone, before the run said the organization is set up

#### Scenario: Each state uses its own stage's key only
- **WHEN** the new-organization run starts the states of `1-resman`, `2-project-factory` and `2-workloads`
- **THEN** no OpenTofu call that writes or reads one of them is given the key of stage `0-org-setup` or of another stage, or the local state's passphrase

### Requirement: The new-organization run applies the whole of stage 0's own code
Without `PLAN=1`, the new-organization run SHALL plan the whole of stage 0's code from the clone
it runs in, limited to no address, with its settings (the alert address among them), the seed
project's number and its names as stage 0's inputs, print that plan and apply exactly it. The
plan SHALL take the seed project it runs in into stage 0's state, and SHALL import nothing the
clone's state maintenance names (`tofu/0-org-setup/maintenance.tf` and `imports/`).

#### Scenario: Stage 0 is applied whole
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** it plans stage 0 with no target, giving it the settings, the alert address, the seed project's number read from Google Cloud and the names it picked
- **AND** it prints that plan and applies that saved plan, not a new one

#### Scenario: The seed project is taken into stage 0
- **WHEN** the new-organization run plans stage 0 for the seed project `t49-abc123` from a clone whose `tofu/0-org-setup/maintenance.tf` imports another project and whose `imports/` describes it
- **THEN** the code it plans imports `google_project.seed` with the ID `t49-abc123` and nothing else

#### Scenario: A failed apply stops it before the state moves
- **WHEN** applying stage 0 fails during the new-organization run
- **THEN** it exits non-zero naming the step, moves no state, and keeps the local state and passphrase
